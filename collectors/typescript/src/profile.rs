use serde::Serialize;

pub const PROTOCOL: &str = "valado-typescript-facts/v1";
pub const PROFILE: &str = "oxc-static-v2";
pub const BUILD_ID: &str = concat!(env!("CARGO_PKG_NAME"), "/", env!("CARGO_PKG_VERSION"));
pub const LOCK_FILE: &str = include_str!("../Cargo.lock");

pub const MAX_REQUEST_BYTES: usize = 1_048_576;
pub const MAX_FRAME_BYTES: usize = 8_388_608;
pub const MAX_STDERR_BYTES: usize = 65_536;
pub const MAX_SOURCE_BYTES: u64 = 67_108_864;
pub const MAX_REQUIRED_SOURCES: usize = 100_000;
pub const MAX_OCCURRENCES: usize = 1_000_000;

pub const TS_EXTENSIONS: &[&str] = &[
    ".ts", ".tsx", ".d.ts", ".js", ".jsx", ".mts", ".d.mts", ".mjs", ".cts", ".d.cts", ".cjs",
];

pub const SFC_EXTENSIONS: &[&str] = &[".vue"];

pub const EXTENSION_ALIASES: &[(&str, &[&str])] = &[
    (".js", &[".ts", ".tsx", ".d.ts", ".js"]),
    (".mjs", &[".mts", ".d.mts", ".mjs"]),
    (".cjs", &[".cts", ".d.cts", ".cjs"]),
];

#[derive(Clone, Copy, Debug, PartialEq, Eq, Serialize)]
#[serde(rename_all = "lowercase")]
pub enum Preset {
    Node16,
    NodeNext,
    Bundler,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Mode {
    Import,
    Require,
}

impl Preset {
    pub const fn name(self) -> &'static str {
        match self {
            Self::Node16 => "node16",
            Self::NodeNext => "nodenext",
            Self::Bundler => "bundler",
        }
    }

    pub const fn conditions(self, mode: Mode) -> &'static [&'static str] {
        match (self, mode) {
            (Self::Node16 | Self::NodeNext, Mode::Import) => &["types", "node", "import"],
            (Self::Node16 | Self::NodeNext, Mode::Require) => &["types", "node", "require"],
            (Self::Bundler, Mode::Import) => &["types", "import"],
            (Self::Bundler, Mode::Require) => &["types", "require"],
        }
    }

    pub const fn enforces_extension(self, mode: Mode) -> bool {
        matches!((self, mode), (Self::Node16 | Self::NodeNext, Mode::Import))
    }
}

pub fn target_labels() -> (&'static str, &'static str) {
    let os = if cfg!(target_os = "macos") {
        "darwin"
    } else if cfg!(target_os = "linux") {
        "linux"
    } else {
        "unknown"
    };
    let arch = if cfg!(target_arch = "aarch64") {
        "arm64"
    } else if cfg!(target_arch = "x86_64") {
        "amd64"
    } else {
        "unknown"
    };
    (os, arch)
}
