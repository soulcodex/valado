use std::collections::BTreeMap;
use std::path::{Path, PathBuf};

use oxc_allocator::Allocator;
use oxc_parser::Parser;
use oxc_semantic::SemanticBuilder;

use crate::binding;
use crate::config::ConfigContext;
use crate::diagnostics;
use crate::discovery::media_kind;
use crate::extract;
use crate::location::Locations;
use crate::observation::ObservedFs;
use crate::profile::{MAX_OCCURRENCES, Mode};
use crate::protocol::wire::{Diagnostic, DiagnosticCode, Occurrence, Source, Span};
use crate::resolve::{self, ResolveFailure, Resolvers, TargetFacts, file_url_target, target_wire};
use crate::source::{self, LoadedSource, source_format};
use crate::state::State;
use crate::util::claim_logical;

pub struct Processor<'a> {
    root: &'a Path,
    fs: &'a ObservedFs,
    resolvers: &'a BTreeMap<String, Resolvers>,
    pub state: State,
}

impl<'a> Processor<'a> {
    pub fn new(
        root: &'a Path,
        fs: &'a ObservedFs,
        resolvers: &'a BTreeMap<String, Resolvers>,
        state: State,
    ) -> Self {
        Self {
            root,
            fs,
            resolvers,
            state,
        }
    }

    pub fn run(&mut self, path: PathBuf, context: &ConfigContext) {
        if !self.state.completed.insert(path.clone()) {
            return;
        }
        let conflicted = self.state.conflicts.contains(&path);
        let Some(source_wire) = claim_logical(&mut self.state.logical, self.root, &path) else {
            self.diagnostic(DiagnosticCode::UnrepresentablePath, Some(&path), None, None);
            return;
        };
        let Some(format) = source_format(self.root, &path, self.fs) else {
            self.diagnostic(DiagnosticCode::UnsupportedSource, Some(&path), None, None);
            return;
        };
        let loaded = match source::load(&path, format, self.fs) {
            Ok(loaded) => loaded,
            Err(error) => {
                let code = match error {
                    source::SourceError::Read => DiagnosticCode::InputRead,
                    source::SourceError::TooLarge => DiagnosticCode::LimitExceeded,
                    source::SourceError::InvalidUtf8 | source::SourceError::Unsupported => {
                        DiagnosticCode::UnsupportedSource
                    }
                };
                self.diagnostic(code, Some(&path), None, None);
                return;
            }
        };
        let contexts = self
            .state
            .owners
            .get(&path)
            .map(|owners| owners.iter().map(|(id, _)| id.clone()).collect())
            .unwrap_or_else(|| vec![context.id.clone()]);
        self.state.sources.insert(
            path.clone(),
            Source {
                path: source_wire.clone(),
                sha256: loaded.sha256.clone(),
                media: loaded.media,
                contexts: contexts.clone(),
                parse_goal: loaded.parse_goal,
                format: if loaded.parse_goal.is_some() {
                    Some(loaded.format)
                } else {
                    None
                },
            },
        );
        if loaded.source_type.is_some() && !conflicted {
            self.process_code(&path, context, &loaded, &source_wire, &contexts);
        }
    }

    fn process_code(
        &mut self,
        path: &Path,
        context: &ConfigContext,
        loaded: &LoadedSource,
        source_wire: &str,
        source_contexts: &[String],
    ) {
        let preset = context.preset;
        let Some(source_type) = loaded.source_type else {
            return;
        };
        let locations = Locations::new(&loaded.text);
        let allocator = Allocator::default();
        let parsed = Parser::new(&allocator, &loaded.text, source_type).parse();
        if parsed.diagnostics.has_errors() {
            for error in parsed.diagnostics.errors() {
                self.push_diagnostic(diagnostics::from_oxc(
                    DiagnosticCode::ParseError,
                    self.root,
                    path,
                    &locations,
                    error,
                ));
            }
            return;
        }
        let semantic = SemanticBuilder::new().build(&parsed.program);
        for error in semantic.diagnostics.errors() {
            self.push_diagnostic(diagnostics::from_oxc(
                DiagnosticCode::SemanticError,
                self.root,
                path,
                &locations,
                error,
            ));
        }
        let bindings = binding::collect(&parsed.program, semantic.semantic.scoping());
        let extraction = extract::extract(
            &loaded.text,
            &parsed.program,
            semantic.semantic.scoping(),
            &bindings,
            preset,
            loaded.format,
        );
        for error in extraction.diagnostics {
            let (line, column) = locations.position(error.span.start);
            self.diagnostic(error.code, Some(path), Some(line), Some(column));
        }
        let Some(resolvers) = self.resolvers.get(&context.id) else {
            return;
        };
        for draft in extraction.drafts {
            let target = if draft.file_url {
                file_url_target(self.root, path, &draft.specifier)
            } else {
                let resolver = if draft.mode == Mode::Import {
                    &resolvers.import
                } else {
                    &resolvers.require
                };
                resolve::resolve(
                    resolver,
                    self.root,
                    path.parent().unwrap_or(self.root),
                    &draft.specifier,
                    &context.tsconfig,
                    preset.enforces_extension(draft.mode),
                    self.fs,
                )
            };
            let target = match target {
                Ok(target) => target,
                Err(failure) => {
                    let code = match failure {
                        ResolveFailure::Unresolved => DiagnosticCode::UnresolvedTarget,
                        _ => DiagnosticCode::UnrepresentablePath,
                    };
                    let (line, column) = locations.position(draft.span.start);
                    self.diagnostic(code, Some(path), Some(line), Some(column));
                    continue;
                }
            };
            if let TargetFacts::Project { real_path, .. } = &target {
                if media_kind(real_path).is_none() {
                    self.diagnostic(
                        DiagnosticCode::UnsupportedSource,
                        Some(real_path),
                        None,
                        None,
                    );
                    continue;
                }
                match self
                    .state
                    .ensure_source(self.root, real_path, context, source_contexts)
                {
                    None => {
                        self.diagnostic(
                            DiagnosticCode::UnrepresentablePath,
                            Some(real_path),
                            None,
                            None,
                        );
                        continue;
                    }
                    Some(false) => {
                        let (line, column) = locations.position(draft.span.start);
                        self.diagnostic(
                            DiagnosticCode::ConflictingContext,
                            Some(path),
                            Some(line),
                            Some(column),
                        );
                    }
                    Some(true) => {}
                }
            }
            let (line, column) = locations.position(draft.span.start);
            let occurrence = Occurrence {
                source: source_wire.to_string(),
                span: Span {
                    start: draft.span.start,
                    end: draft.span.end,
                },
                raw: draft.raw,
                specifier: draft.specifier,
                form: draft.form,
                type_only: draft.type_only,
                line,
                column,
                target: target_wire(target),
            };
            self.insert_occurrence(source_wire.to_string(), occurrence, line, column);
        }
    }

    fn insert_occurrence(
        &mut self,
        source: String,
        occurrence: Occurrence,
        line: u32,
        column: u32,
    ) {
        if self.state.occurrences.len() >= MAX_OCCURRENCES {
            self.diagnostic(
                DiagnosticCode::LimitExceeded,
                None,
                Some(line),
                Some(column),
            );
            return;
        }
        let key = (
            source.clone(),
            occurrence.span.start,
            occurrence.span.end,
            occurrence.form as u8,
        );
        if let Some(existing) = self.state.occurrences.get(&key) {
            if existing.target != occurrence.target {
                self.state.diagnostics.push(Diagnostic {
                    code: DiagnosticCode::ConflictingContext,
                    path: Some(source),
                    line: Some(line),
                    column: Some(column),
                });
            }
            return;
        }
        self.state.occurrences.insert(key, occurrence);
    }

    fn diagnostic(
        &mut self,
        code: DiagnosticCode,
        path: Option<&Path>,
        line: Option<u32>,
        column: Option<u32>,
    ) {
        self.state
            .diagnostics
            .push(diagnostics::at(self.root, code, path, line, column));
    }

    fn push_diagnostic(&mut self, diagnostic: Diagnostic) {
        self.state.diagnostics.push(diagnostic);
    }
}
