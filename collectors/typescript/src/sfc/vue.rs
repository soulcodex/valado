use super::ScriptLanguage;
use super::document::{self, OpenTag};

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum ScriptRole {
    Normal,
    Setup,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct ScriptBlock {
    pub start: usize,
    pub end: usize,
    pub role: ScriptRole,
    pub language: ScriptLanguage,
}

pub struct VueScan {
    pub blocks: Vec<ScriptBlock>,
    pub problems: Vec<usize>,
}

#[derive(Default)]
struct State {
    blocks: Vec<ScriptBlock>,
    problems: Vec<usize>,
    seen_template: bool,
    seen_normal: bool,
    seen_setup: bool,
}

struct ScriptSpec {
    role: ScriptRole,
    language: ScriptLanguage,
}

pub fn scan(text: &str) -> VueScan {
    let mut state = State::default();
    let mut pos = if text.starts_with('\u{feff}') { 3 } else { 0 };
    loop {
        pos = document::skip_whitespace(text, pos);
        if pos >= text.len() {
            break;
        }
        let Some(next) = step(text, pos, &mut state) else {
            break;
        };
        pos = next;
    }
    VueScan {
        blocks: state.blocks,
        problems: state.problems,
    }
}

fn step(text: &str, pos: usize, state: &mut State) -> Option<usize> {
    if text.as_bytes().get(pos) != Some(&b'<') {
        state.problems.push(pos);
        return None;
    }
    if text[pos..].starts_with("<!--") {
        return match document::skip_comment(text, pos) {
            Ok(next) => Some(next),
            Err(offset) => fail(state, offset),
        };
    }
    if text[pos..].starts_with("</")
        || text[pos..].starts_with("<!")
        || text[pos..].starts_with("<?")
    {
        return fail(state, pos);
    }
    let tag = match document::open_tag(text, pos) {
        Ok(tag) => tag,
        Err(offset) => return fail(state, offset),
    };
    if !tag
        .name
        .bytes()
        .all(|byte| byte.is_ascii_lowercase() || byte.is_ascii_digit() || byte == b'-')
    {
        return fail(state, tag.start);
    }
    match tag.name {
        "template" => template_block(text, &tag, state),
        "script" => script_block(text, &tag, state),
        _ => raw_block(text, &tag, state),
    }
}

fn fail(state: &mut State, offset: usize) -> Option<usize> {
    state.problems.push(offset);
    None
}

fn raw_block(text: &str, tag: &OpenTag<'_>, state: &mut State) -> Option<usize> {
    if tag.self_closing {
        return Some(tag.end);
    }
    match document::find_raw_close(text, tag.end, tag.name) {
        Ok(Some((_, after))) => Some(after),
        Ok(None) => fail(state, tag.start),
        Err(offset) => fail(state, offset),
    }
}

fn template_block(text: &str, tag: &OpenTag<'_>, state: &mut State) -> Option<usize> {
    if tag.self_closing {
        return fail(state, tag.start);
    }
    match super::vue_template::skip_template(text, tag) {
        Ok(next) => {
            if std::mem::replace(&mut state.seen_template, true) {
                state.problems.push(tag.start);
            }
            Some(next)
        }
        Err(offset) => fail(state, offset),
    }
}

fn script_block(text: &str, tag: &OpenTag<'_>, state: &mut State) -> Option<usize> {
    if tag.self_closing {
        return fail(state, tag.start);
    }
    let (close_lt, after) = match document::find_raw_close(text, tag.end, "script") {
        Ok(Some(close)) => close,
        Ok(None) => return fail(state, tag.start),
        Err(offset) => return fail(state, offset),
    };
    let Some(spec) = script_spec(tag, state) else {
        return Some(after);
    };
    let seen = match spec.role {
        ScriptRole::Normal => &mut state.seen_normal,
        ScriptRole::Setup => &mut state.seen_setup,
    };
    if std::mem::replace(seen, true) {
        state.problems.push(tag.start);
        return Some(after);
    }
    state.blocks.push(ScriptBlock {
        start: tag.end,
        end: close_lt,
        role: spec.role,
        language: spec.language,
    });
    Some(after)
}

fn script_spec(tag: &OpenTag<'_>, state: &mut State) -> Option<ScriptSpec> {
    let mut setup = false;
    let mut seen_setup = false;
    let mut seen_lang = false;
    let mut language = ScriptLanguage::Js;
    let mut valid = true;
    for attribute in &tag.attributes {
        match attribute.name {
            "setup" => {
                if seen_setup {
                    state.problems.push(attribute.name_start);
                    valid = false;
                }
                seen_setup = true;
                setup = true;
            }
            "lang" => {
                if seen_lang {
                    state.problems.push(attribute.name_start);
                    valid = false;
                }
                seen_lang = true;
                if let Some(value) = &attribute.value {
                    match ScriptLanguage::from_vue_attr(value.text) {
                        Some(parsed) => language = parsed,
                        None => {
                            state.problems.push(value.start);
                            valid = false;
                        }
                    }
                } else {
                    state.problems.push(attribute.name_start);
                    valid = false;
                }
            }
            "src" => {
                state.problems.push(attribute.name_start);
                valid = false;
            }
            name => {
                if dynamic_attribute(name) || control_case_variant(name) {
                    state.problems.push(attribute.name_start);
                    valid = false;
                }
            }
        }
    }
    valid.then_some(ScriptSpec {
        role: if setup {
            ScriptRole::Setup
        } else {
            ScriptRole::Normal
        },
        language,
    })
}

fn dynamic_attribute(name: &str) -> bool {
    name.starts_with(':')
        || name.starts_with('@')
        || name.starts_with('#')
        || name.starts_with('[')
        || name == "v-bind"
        || name.starts_with("v-")
}

fn control_case_variant(name: &str) -> bool {
    ["setup", "lang", "src"]
        .iter()
        .any(|control| name.eq_ignore_ascii_case(control))
}
