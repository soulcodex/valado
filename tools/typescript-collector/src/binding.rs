use std::collections::HashSet;

use oxc_ast::ast::{
    BindingPattern, Expression, ImportDeclarationSpecifier, ImportOrExportKind, ModuleExportName,
    Program, VariableDeclarationKind,
};
use oxc_ast_visit::{Visit, walk};
use oxc_semantic::{Scoping, SymbolId};

#[derive(Default)]
pub struct Bindings {
    pub create_require: HashSet<SymbolId>,
    pub loaders: HashSet<SymbolId>,
}

pub fn collect(program: &Program, scoping: &Scoping) -> Bindings {
    let mut imports = ImportCollector::default();
    imports.visit_program(program);
    let mut loaders = LoaderCollector {
        create_require: &imports.create_require,
        loaders: HashSet::new(),
        scoping,
    };
    loaders.visit_program(program);
    Bindings {
        create_require: imports.create_require.clone(),
        loaders: loaders.loaders,
    }
}

#[derive(Default)]
struct ImportCollector {
    create_require: HashSet<SymbolId>,
}

impl<'a> Visit<'a> for ImportCollector {
    fn visit_import_declaration(&mut self, declaration: &oxc_ast::ast::ImportDeclaration<'a>) {
        if is_module_source(declaration.source.value.as_str())
            && let Some(specifiers) = &declaration.specifiers
        {
            for specifier in specifiers {
                let ImportDeclarationSpecifier::ImportSpecifier(specifier) = specifier else {
                    continue;
                };
                if specifier.import_kind == ImportOrExportKind::Type {
                    continue;
                }
                let imported = match &specifier.imported {
                    ModuleExportName::IdentifierName(name) => name.name.as_str(),
                    ModuleExportName::StringLiteral(literal) => {
                        literal.value.as_str().unwrap_or_default()
                    }
                    ModuleExportName::IdentifierReference(name) => name.name.as_str(),
                };
                if imported == "createRequire"
                    && let Some(symbol) = specifier.local.symbol_id.get()
                {
                    self.create_require.insert(symbol);
                }
            }
        }
        walk::walk_import_declaration(self, declaration);
    }
}

struct LoaderCollector<'s> {
    create_require: &'s HashSet<SymbolId>,
    loaders: HashSet<SymbolId>,
    scoping: &'s Scoping,
}

impl<'a> Visit<'a> for LoaderCollector<'_> {
    fn visit_variable_declaration(&mut self, declaration: &oxc_ast::ast::VariableDeclaration<'a>) {
        if declaration.kind == VariableDeclarationKind::Const {
            for declarator in &declaration.declarations {
                let BindingPattern::BindingIdentifier(id) = &declarator.id else {
                    continue;
                };
                let Some(init) = &declarator.init else {
                    continue;
                };
                if !is_loader_factory(init, self.create_require, self.scoping) {
                    continue;
                }
                if let Some(symbol) = id.symbol_id.get() {
                    self.loaders.insert(symbol);
                }
            }
        }
        walk::walk_variable_declaration(self, declaration);
    }
}

fn is_module_source(source: Option<&str>) -> bool {
    matches!(source, Some("module" | "node:module"))
}

fn is_loader_factory(
    expression: &Expression,
    create_require: &HashSet<SymbolId>,
    scoping: &Scoping,
) -> bool {
    let Expression::CallExpression(call) = expression else {
        return false;
    };
    let Expression::Identifier(callee) = &call.callee else {
        return false;
    };
    let Some(reference) = callee.reference_id.get() else {
        return false;
    };
    if !scoping
        .get_reference(reference)
        .symbol_id()
        .is_some_and(|symbol| create_require.contains(&symbol))
    {
        return false;
    }
    call.arguments.len() == 1 && import_meta_url(call.arguments[0].to_expression())
}

pub fn import_meta_url(expression: &Expression) -> bool {
    let Expression::StaticMemberExpression(member) = expression else {
        return false;
    };
    member.property.name.as_str() == "url" && matches!(&member.object, Expression::ImportMeta(_))
}
