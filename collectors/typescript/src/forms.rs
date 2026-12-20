use oxc_ast::ast::{Argument, CallExpression, Expression, NewExpression};
use oxc_semantic::Scoping;
use oxc_span::Span;

use crate::binding::import_meta_url;

pub struct Literal {
    pub span: Span,
    pub value: String,
}

pub fn literal(expression: &Expression) -> Option<Literal> {
    match expression {
        Expression::StringLiteral(literal) => Some(Literal {
            span: literal.span,
            value: literal.value.as_str()?.to_string(),
        }),
        Expression::TemplateLiteral(template)
            if template.expressions.is_empty() && template.quasis.len() == 1 =>
        {
            Some(Literal {
                span: template.span,
                value: template.quasis[0].value.cooked?.as_str()?.to_string(),
            })
        }
        Expression::ParenthesizedExpression(expression) => literal(&expression.expression),
        Expression::TSAsExpression(expression) => literal(&expression.expression),
        Expression::TSSatisfiesExpression(expression) => literal(&expression.expression),
        Expression::TSTypeAssertion(expression) => literal(&expression.expression),
        Expression::TSNonNullExpression(expression) => literal(&expression.expression),
        Expression::TSInstantiationExpression(expression) => literal(&expression.expression),
        _ => None,
    }
}

pub fn argument_literal(call: &CallExpression) -> Option<Literal> {
    let argument = call.arguments.first()?;
    if matches!(argument, Argument::SpreadElement(_)) {
        return None;
    }
    literal(argument.to_expression())
}

pub enum UrlShape {
    Supported(Literal),
    Unsupported(Span),
    None,
}

pub fn file_url(expression: &Expression, scoping: &Scoping) -> UrlShape {
    let Expression::StaticMemberExpression(member) = expression else {
        return UrlShape::None;
    };
    if member.property.name.as_str() != "href" {
        return UrlShape::None;
    }
    let Expression::NewExpression(constructor) = &member.object else {
        return UrlShape::None;
    };
    if !is_global_url(constructor, scoping) {
        return UrlShape::None;
    }
    if constructor.arguments.len() != 2 {
        return UrlShape::Unsupported(constructor.span);
    }
    let second = &constructor.arguments[1];
    if matches!(second, Argument::SpreadElement(_)) || !import_meta_url(second.to_expression()) {
        return UrlShape::Unsupported(constructor.span);
    }
    let first = &constructor.arguments[0];
    if matches!(first, Argument::SpreadElement(_)) {
        return UrlShape::Unsupported(constructor.span);
    }
    let Some(literal) = literal(first.to_expression()) else {
        // Nonliteral targets are excluded computed loading, not unsupported evidence.
        return UrlShape::None;
    };
    if !valid_url_path(&literal.value) {
        return UrlShape::Unsupported(literal.span);
    }
    UrlShape::Supported(literal)
}

fn is_global_url(constructor: &NewExpression, scoping: &Scoping) -> bool {
    let Expression::Identifier(callee) = &constructor.callee else {
        return false;
    };
    if callee.name.as_str() != "URL" {
        return false;
    }
    callee
        .reference_id
        .get()
        .and_then(|reference| scoping.get_reference(reference).symbol_id())
        .is_none()
}

fn valid_url_path(value: &str) -> bool {
    (value.starts_with("./") || value.starts_with("../"))
        && value == value.trim()
        && !value
            .chars()
            .any(|character| matches!(character, '%' | '?' | '#' | '\\') || character.is_control())
}
