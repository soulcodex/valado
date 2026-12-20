mod document;
pub mod vue;
mod vue_template;

use oxc_span::SourceType;

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum ScriptLanguage {
    Js,
    Jsx,
    Ts,
    Tsx,
}

impl ScriptLanguage {
    pub const fn source_type(self) -> SourceType {
        match self {
            Self::Js => SourceType::unambiguous(),
            Self::Jsx => SourceType::unambiguous().with_jsx(true),
            Self::Ts => SourceType::ts(),
            Self::Tsx => SourceType::tsx(),
        }
    }

    pub(super) fn from_vue_attr(value: &str) -> Option<Self> {
        match value {
            "js" => Some(Self::Js),
            "jsx" => Some(Self::Jsx),
            "ts" => Some(Self::Ts),
            "tsx" => Some(Self::Tsx),
            _ => None,
        }
    }
}
