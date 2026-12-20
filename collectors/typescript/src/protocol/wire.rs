use serde::Serialize;

use crate::profile::Preset;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
#[serde(rename_all = "lowercase")]
pub enum FrameKind {
    Start,
    Context,
    Input,
    Source,
    Occurrence,
    Diagnostic,
    End,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
#[serde(rename_all = "kebab-case")]
pub enum InputRole {
    Config,
    PackageManifest,
    WorkspaceLink,
    SourceDirectory,
    ResolutionProbe,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
#[serde(rename_all = "lowercase")]
pub enum InputState {
    File,
    Missing,
    Symlink,
    Directory,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
#[serde(rename_all = "lowercase")]
pub enum InputEntryType {
    File,
    Directory,
    Symlink,
    Other,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
pub enum SourceMedia {
    #[serde(rename = "script")]
    Script,
    #[serde(rename = "declaration")]
    Declaration,
    #[serde(rename = "JSON")]
    Json,
    #[serde(rename = "vue")]
    Vue,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
#[serde(rename_all = "lowercase")]
pub enum SourceGoal {
    Module,
    CommonJs,
    Unambiguous,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
#[serde(rename_all = "lowercase")]
pub enum SourceFormat {
    Module,
    CommonJs,
    Json,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
#[serde(rename_all = "kebab-case")]
pub enum Form {
    StaticImport,
    SideEffectImport,
    ReExport,
    ImportType,
    DynamicImport,
    Require,
    ImportEquals,
    CreateRequire,
    FileUrl,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
#[serde(rename_all = "kebab-case")]
pub enum DiagnosticCode {
    UnsupportedProfile,
    ConfigLoad,
    ConfigDiagnostic,
    MissingRequiredSource,
    UnsupportedSource,
    ParseError,
    SemanticError,
    UnresolvedTarget,
    UnsupportedForm,
    UnrepresentablePath,
    InputRead,
    LimitExceeded,
    ConflictingContext,
    Internal,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct BuildTarget {
    pub os: String,
    pub arch: String,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Start {
    pub schema: String,
    pub profile: String,
    #[serde(rename = "buildID")]
    pub build_id: String,
    #[serde(rename = "lockSHA256")]
    pub lock_sha256: String,
    pub target: BuildTarget,
    pub projects: Vec<String>,
    pub required_sources: usize,
    pub context_count: usize,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Context {
    pub id: String,
    pub references: Vec<String>,
    pub module: String,
    pub preset: Preset,
    pub import_conditions: Vec<String>,
    pub require_conditions: Vec<String>,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct InputEntry {
    pub name: String,
    #[serde(rename = "type")]
    pub entry_type: InputEntryType,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Input {
    pub path: String,
    pub role: InputRole,
    pub state: InputState,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub sha256: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub link_target: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub entries: Option<Vec<InputEntry>>,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Source {
    pub path: String,
    pub sha256: String,
    pub media: SourceMedia,
    pub contexts: Vec<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub parse_goal: Option<SourceGoal>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub format: Option<SourceFormat>,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
pub struct Span {
    pub start: u32,
    pub end: u32,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
#[serde(
    tag = "kind",
    rename_all = "kebab-case",
    rename_all_fields = "camelCase"
)]
pub enum Target {
    Project {
        unit: String,
        lexical_path: String,
        real_path: String,
    },
    External {
        identity: String,
        lexical_path: String,
        real_path: String,
    },
    StandardLibrary {
        identity: String,
    },
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Occurrence {
    pub source: String,
    pub span: Span,
    pub raw: String,
    pub specifier: String,
    pub form: Form,
    pub type_only: bool,
    pub line: u32,
    pub column: u32,
    pub target: Target,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Diagnostic {
    pub code: DiagnosticCode,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub path: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub line: Option<u32>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub column: Option<u32>,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct End {
    pub required_sources: usize,
    pub completed_sources: usize,
    pub contexts: usize,
    pub inputs: usize,
    pub sources: usize,
    pub occurrences: usize,
    pub diagnostics: usize,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Frame<T> {
    pub sequence: u64,
    pub kind: FrameKind,
    pub payload: T,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
#[serde(untagged)]
pub enum WireFrame {
    Start(Frame<Start>),
    Context(Frame<Context>),
    Input(Frame<Input>),
    Source(Frame<Source>),
    Occurrence(Frame<Occurrence>),
    Diagnostic(Frame<Diagnostic>),
    End(Frame<End>),
}
