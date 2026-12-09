use oxc_ast::ast::{
    CallExpression, ExportAllDeclaration, ExportFromDeclaration, Expression, ImportDeclaration,
    ImportDeclarationSpecifier, ImportExpression, ImportOrExportKind, Program,
    TSImportEqualsDeclaration, TSImportType, TSModuleReference,
};
use oxc_ast_visit::{Visit, walk};
use oxc_semantic::Scoping;
use oxc_span::Span;

use crate::binding::Bindings;
use crate::forms::{UrlShape, argument_literal, file_url, literal};
use crate::profile::{Mode, Preset};
use crate::protocol::wire::{DiagnosticCode, Form, SourceFormat};

pub struct Draft {
    pub span: Span,
    pub raw: String,
    pub specifier: String,
    pub form: Form,
    pub type_only: bool,
    pub mode: Mode,
    pub file_url: bool,
}

pub struct ExtractDiagnostic {
    pub code: DiagnosticCode,
    pub span: Span,
}

pub struct Extraction {
    pub drafts: Vec<Draft>,
    pub diagnostics: Vec<ExtractDiagnostic>,
}

pub fn extract(
    source_text: &str,
    program: &Program,
    scoping: &Scoping,
    bindings: &Bindings,
    preset: Preset,
    format: SourceFormat,
) -> Extraction {
    let mut visitor = Extractor {
        source_text,
        scoping,
        bindings,
        preset,
        format,
        drafts: Vec::new(),
        diagnostics: Vec::new(),
    };
    visitor.visit_program(program);
    Extraction {
        drafts: visitor.drafts,
        diagnostics: visitor.diagnostics,
    }
}

struct Extractor<'a> {
    source_text: &'a str,
    scoping: &'a Scoping,
    bindings: &'a Bindings,
    preset: Preset,
    format: SourceFormat,
    drafts: Vec<Draft>,
    diagnostics: Vec<ExtractDiagnostic>,
}

impl Extractor<'_> {
    fn static_mode(&self) -> Mode {
        if self.preset == Preset::Bundler || self.format == SourceFormat::Module {
            Mode::Import
        } else {
            Mode::Require
        }
    }

    fn push(
        &mut self,
        span: Span,
        specifier: Option<String>,
        form: Form,
        type_only: bool,
        mode: Mode,
    ) {
        let Some(specifier) = specifier else {
            self.diagnostics.push(ExtractDiagnostic {
                code: DiagnosticCode::UnsupportedForm,
                span,
            });
            return;
        };
        let raw = self
            .source_text
            .get(span.start as usize..span.end as usize)
            .unwrap_or_default()
            .to_string();
        self.drafts.push(Draft {
            span,
            raw,
            specifier,
            form,
            type_only,
            mode,
            file_url: form == Form::FileUrl,
        });
    }

    fn push_literal(&mut self, expression: &Expression, form: Form, type_only: bool, mode: Mode) {
        if let Some(literal) = literal(expression) {
            self.push(literal.span, Some(literal.value), form, type_only, mode);
        }
    }
}

impl<'a> Visit<'a> for Extractor<'_> {
    fn visit_import_declaration(&mut self, declaration: &ImportDeclaration<'a>) {
        let type_only = declaration.import_kind == ImportOrExportKind::Type
            || declaration.specifiers.as_ref().is_some_and(|specifiers| {
                !specifiers.is_empty()
                    && specifiers.iter().all(|specifier| {
                        matches!(
                            specifier,
                            ImportDeclarationSpecifier::ImportSpecifier(specifier)
                                if specifier.import_kind == ImportOrExportKind::Type
                        )
                    })
            });
        let form = if declaration.specifiers.is_none() {
            Form::SideEffectImport
        } else {
            Form::StaticImport
        };
        self.push(
            declaration.source.span,
            declaration.source.value.as_str().map(str::to_string),
            form,
            type_only,
            self.static_mode(),
        );
        walk::walk_import_declaration(self, declaration);
    }

    fn visit_export_from_declaration(&mut self, declaration: &ExportFromDeclaration<'a>) {
        let type_only = declaration.export_kind == ImportOrExportKind::Type
            || (!declaration.specifiers.is_empty()
                && declaration
                    .specifiers
                    .iter()
                    .all(|specifier| specifier.export_kind == ImportOrExportKind::Type));
        self.push(
            declaration.source.span,
            declaration.source.value.as_str().map(str::to_string),
            Form::ReExport,
            type_only,
            self.static_mode(),
        );
        walk::walk_export_from_declaration(self, declaration);
    }

    fn visit_export_all_declaration(&mut self, declaration: &ExportAllDeclaration<'a>) {
        self.push(
            declaration.source.span,
            declaration.source.value.as_str().map(str::to_string),
            Form::ReExport,
            declaration.export_kind == ImportOrExportKind::Type,
            self.static_mode(),
        );
        walk::walk_export_all_declaration(self, declaration);
    }

    fn visit_ts_import_type(&mut self, import: &TSImportType<'a>) {
        self.push(
            import.source.span,
            import.source.value.as_str().map(str::to_string),
            Form::ImportType,
            true,
            self.static_mode(),
        );
        walk::walk_ts_import_type(self, import);
    }

    fn visit_ts_import_equals_declaration(&mut self, declaration: &TSImportEqualsDeclaration<'a>) {
        if let TSModuleReference::ExternalModuleReference(reference) = &declaration.module_reference
        {
            self.push(
                reference.expression.span,
                reference.expression.value.as_str().map(str::to_string),
                Form::ImportEquals,
                declaration.import_kind == ImportOrExportKind::Type,
                Mode::Require,
            );
        }
        walk::walk_ts_import_equals_declaration(self, declaration);
    }

    fn visit_import_expression(&mut self, import: &ImportExpression<'a>) {
        match file_url(&import.source, self.scoping) {
            UrlShape::Supported(literal) => {
                self.push(
                    literal.span,
                    Some(literal.value),
                    Form::FileUrl,
                    false,
                    Mode::Import,
                );
            }
            UrlShape::Unsupported(span) => self.diagnostics.push(ExtractDiagnostic {
                code: DiagnosticCode::UnsupportedForm,
                span,
            }),
            UrlShape::None => {
                self.push_literal(&import.source, Form::DynamicImport, false, Mode::Import)
            }
        }
        walk::walk_import_expression(self, import);
    }

    fn visit_call_expression(&mut self, call: &CallExpression<'a>) {
        if let Expression::Identifier(callee) = &call.callee {
            let name = callee.name.as_str();
            let symbol = callee
                .reference_id
                .get()
                .and_then(|reference| self.scoping.get_reference(reference).symbol_id());
            if name == "require" && symbol.is_none() {
                if let Some(argument) = argument_literal(call) {
                    self.push(
                        argument.span,
                        Some(argument.value),
                        Form::Require,
                        false,
                        Mode::Require,
                    );
                }
            } else if symbol.is_some_and(|symbol| self.bindings.loaders.contains(&symbol))
                && let Some(argument) = argument_literal(call)
            {
                self.push(
                    argument.span,
                    Some(argument.value),
                    Form::CreateRequire,
                    false,
                    Mode::Require,
                );
            }
        }
        walk::walk_call_expression(self, call);
    }
}
