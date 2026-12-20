use std::path::Path;

use oxc_allocator::Allocator;
use oxc_parser::Parser;
use oxc_semantic::SemanticBuilder;
use oxc_span::SourceType;

use crate::binding;
use crate::config::ConfigContext;
use crate::diagnostics;
use crate::extract::{self, Draft};
use crate::location::Locations;
use crate::profile::Preset;
use crate::protocol::wire::{Diagnostic, DiagnosticCode, SourceFormat};
use crate::sfc;
use crate::sfc_process;
use crate::source::{LoadedSource, SourceContent};

pub struct Analysis {
    pub drafts: Vec<Draft>,
    pub diagnostics: Vec<Diagnostic>,
}

impl Analysis {
    fn empty() -> Self {
        Self {
            drafts: Vec::new(),
            diagnostics: Vec::new(),
        }
    }
}

pub fn analyze(
    root: &Path,
    path: &Path,
    loaded: &LoadedSource,
    context: &ConfigContext,
    locations: &Locations,
) -> Analysis {
    match loaded.content {
        SourceContent::Json => Analysis::empty(),
        SourceContent::Code {
            source_type,
            format,
            ..
        } => analyze_code(
            root,
            path,
            &loaded.text,
            source_type,
            format,
            context.preset,
            locations,
        ),
        SourceContent::Sfc { format } => {
            analyze_sfc(root, path, loaded, format, context.preset, locations)
        }
    }
}

fn analyze_code(
    root: &Path,
    path: &Path,
    text: &str,
    source_type: SourceType,
    format: SourceFormat,
    preset: Preset,
    locations: &Locations,
) -> Analysis {
    let allocator = Allocator::default();
    let parsed = Parser::new(&allocator, text, source_type).parse();
    let mut analysis = Analysis::empty();
    if parsed.diagnostics.has_errors() {
        for error in parsed.diagnostics.errors() {
            analysis.diagnostics.push(diagnostics::from_oxc(
                DiagnosticCode::ParseError,
                root,
                path,
                locations,
                0,
                error,
            ));
        }
        return analysis;
    }
    let semantic = SemanticBuilder::new().build(&parsed.program);
    for error in semantic.diagnostics.errors() {
        analysis.diagnostics.push(diagnostics::from_oxc(
            DiagnosticCode::SemanticError,
            root,
            path,
            locations,
            0,
            error,
        ));
    }
    let scoping = semantic.semantic.scoping();
    let bindings = binding::collect(&parsed.program, scoping);
    let extraction = extract::extract(text, &parsed.program, scoping, &bindings, preset, format);
    for error in extraction.diagnostics {
        let (line, column) = locations.position(error.span.start);
        analysis.diagnostics.push(diagnostics::at(
            root,
            error.code,
            Some(path),
            Some(line),
            Some(column),
        ));
    }
    analysis.drafts = extraction.drafts;
    analysis
}

fn analyze_sfc(
    root: &Path,
    path: &Path,
    loaded: &LoadedSource,
    format: SourceFormat,
    preset: Preset,
    locations: &Locations,
) -> Analysis {
    let scan = sfc::vue::scan(&loaded.text);
    let mut structural = Vec::new();
    for offset in &scan.problems {
        let offset = u32::try_from(*offset).unwrap_or(u32::MAX);
        let (line, column) = locations.position(offset);
        structural.push(diagnostics::at(
            root,
            DiagnosticCode::UnsupportedSource,
            Some(path),
            Some(line),
            Some(column),
        ));
    }
    let mut analysis =
        sfc_process::analyze_sfc(root, path, &loaded.text, &scan, format, preset, locations);
    structural.append(&mut analysis.diagnostics);
    analysis.diagnostics = structural;
    analysis
}
