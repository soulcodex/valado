use std::collections::BTreeSet;
use std::path::Path;

use oxc_allocator::Allocator;
use oxc_ast::ast::{IdentifierReference, Program};
use oxc_ast_visit::Visit;
use oxc_parser::Source;
use oxc_semantic::{Scoping, SemanticBuilder};
use oxc_span::{SourceType, Span};

use crate::analysis::Analysis;
use crate::binding::{self, Bindings};
use crate::diagnostics;
use crate::extract::{self, Draft};
use crate::location::Locations;
use crate::profile::Preset;
use crate::protocol::wire::{Diagnostic, DiagnosticCode, Form, SourceFormat};
use crate::sfc::vue::{ScriptBlock, ScriptRole, VueScan};

struct BlockFacts {
    start: usize,
    role: ScriptRole,
    drafts: Vec<Draft>,
    extraction_diagnostics: Vec<extract::ExtractDiagnostic>,
    declared: BTreeSet<String>,
    loaders: BTreeSet<String>,
    free_references: Vec<(String, Span)>,
}

pub fn analyze_sfc(
    root: &Path,
    path: &Path,
    text: &str,
    scan: &VueScan,
    format: SourceFormat,
    preset: Preset,
    locations: &Locations,
) -> Analysis {
    let mut analysis = Analysis {
        drafts: Vec::new(),
        diagnostics: Vec::new(),
    };
    if scan.blocks.is_empty() {
        return analysis;
    }
    let allocator = Allocator::default();
    let mut source = Source::from_str(text, SourceType::default(), &allocator);
    let section = SectionContext {
        root,
        path,
        format,
        preset,
        locations,
    };
    let mut blocks = Vec::with_capacity(scan.blocks.len());
    for block in &scan.blocks {
        let Some(facts) = section.parse_block(block, &mut source, &mut analysis.diagnostics) else {
            continue;
        };
        blocks.push(facts);
    }
    apply_cross_block_gate(root, path, locations, &mut blocks, &mut analysis);
    shift_sections(root, path, &mut blocks, locations, &mut analysis);
    analysis
}

struct SectionContext<'a> {
    root: &'a Path,
    path: &'a Path,
    format: SourceFormat,
    preset: Preset,
    locations: &'a Locations,
}

impl SectionContext<'_> {
    fn parse_block<'s>(
        &self,
        block: &ScriptBlock,
        source: &mut Source<'s>,
        diagnostics_out: &mut Vec<Diagnostic>,
    ) -> Option<BlockFacts> {
        let parsed = source.parse_section(block.language.source_type(), block.start, block.end);
        if parsed.diagnostics.has_errors() {
            for error in parsed.diagnostics.errors() {
                diagnostics_out.push(diagnostics::from_oxc(
                    DiagnosticCode::ParseError,
                    self.root,
                    self.path,
                    self.locations,
                    block.start,
                    error,
                ));
            }
            return None;
        }
        let semantic = SemanticBuilder::new().build(&parsed.program);
        for error in semantic.diagnostics.errors() {
            diagnostics_out.push(diagnostics::from_oxc(
                DiagnosticCode::SemanticError,
                self.root,
                self.path,
                self.locations,
                block.start,
                error,
            ));
        }
        let scoping = semantic.semantic.scoping();
        let bindings = binding::collect(&parsed.program, scoping);
        let extraction = extract::extract(
            parsed.program.source_text,
            &parsed.program,
            scoping,
            &bindings,
            self.preset,
            self.format,
        );
        let mut facts = BlockFacts {
            start: block.start,
            role: block.role,
            drafts: extraction.drafts,
            extraction_diagnostics: extraction.diagnostics,
            declared: BTreeSet::new(),
            loaders: BTreeSet::new(),
            free_references: Vec::new(),
        };
        match block.role {
            ScriptRole::Normal => collect_normal_scope(scoping, &bindings, &mut facts),
            ScriptRole::Setup => {
                facts.free_references = collect_free_references(&parsed.program, scoping);
            }
        }
        Some(facts)
    }
}

fn collect_normal_scope(scoping: &Scoping, bindings: &Bindings, facts: &mut BlockFacts) {
    let root_scope = scoping.root_scope_id();
    for (name, symbol) in scoping.get_bindings(root_scope) {
        if scoping.symbol_flags(*symbol).is_value() {
            facts.declared.insert(name.as_str().to_string());
        }
    }
    for symbol in bindings
        .create_require
        .iter()
        .chain(bindings.loaders.iter())
    {
        if scoping.symbol_flags(*symbol).is_value() {
            facts
                .loaders
                .insert(scoping.symbol_name(*symbol).to_string());
        }
    }
}

struct FreeReferenceCollector<'s> {
    scoping: &'s Scoping,
    references: Vec<(String, Span)>,
}

impl<'a> Visit<'a> for FreeReferenceCollector<'_> {
    fn visit_identifier_reference(&mut self, identifier: &IdentifierReference<'a>) {
        let unresolved = identifier
            .reference_id
            .get()
            .is_some_and(|id| self.scoping.get_reference(id).symbol_id().is_none());
        if unresolved {
            self.references
                .push((identifier.name.as_str().to_string(), identifier.span));
        }
    }
}

fn collect_free_references(program: &Program<'_>, scoping: &Scoping) -> Vec<(String, Span)> {
    let mut collector = FreeReferenceCollector {
        scoping,
        references: Vec::new(),
    };
    collector.visit_program(program);
    collector.references
}

fn apply_cross_block_gate(
    root: &Path,
    path: &Path,
    locations: &Locations,
    blocks: &mut [BlockFacts],
    analysis: &mut Analysis,
) {
    let Some(normal) = blocks.iter().find(|block| block.role == ScriptRole::Normal) else {
        return;
    };
    let declared = normal.declared.clone();
    let loaders = normal.loaders.clone();
    let Some(setup) = blocks
        .iter_mut()
        .find(|block| block.role == ScriptRole::Setup)
    else {
        return;
    };
    for (name, span) in &setup.free_references {
        let shadowed = (matches!(name.as_str(), "require" | "URL") && declared.contains(name))
            || loaders.contains(name);
        if !shadowed {
            continue;
        }
        let abs = base_offset(setup.start, span.start);
        let (line, column) = locations.position(abs);
        analysis.diagnostics.push(diagnostics::at(
            root,
            DiagnosticCode::UnsupportedSource,
            Some(path),
            Some(line),
            Some(column),
        ));
    }
    if declared.contains("require") {
        setup.drafts.retain(|draft| draft.form != Form::Require);
    }
    if declared.contains("URL") {
        setup.drafts.retain(|draft| draft.form != Form::FileUrl);
    }
}

fn shift_sections(
    root: &Path,
    path: &Path,
    blocks: &mut [BlockFacts],
    locations: &Locations,
    analysis: &mut Analysis,
) {
    for block in blocks {
        let base = u32::try_from(block.start).unwrap_or(u32::MAX);
        for diagnostic in &block.extraction_diagnostics {
            let span = shift_span(diagnostic.span, base);
            let (line, column) = locations.position(span.start);
            analysis.diagnostics.push(diagnostics::at(
                root,
                diagnostic.code,
                Some(path),
                Some(line),
                Some(column),
            ));
        }
        for draft in &mut block.drafts {
            draft.span = shift_span(draft.span, base);
        }
        analysis.drafts.append(&mut block.drafts);
    }
}

fn base_offset(base: usize, offset: u32) -> u32 {
    u32::try_from(base)
        .unwrap_or(u32::MAX)
        .saturating_add(offset)
}

fn shift_span(span: Span, base: u32) -> Span {
    Span::new(
        base.saturating_add(span.start),
        base.saturating_add(span.end),
    )
}
