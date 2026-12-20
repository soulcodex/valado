use std::path::Path;

use oxc_diagnostics::OxcDiagnostic;

use crate::location::Locations;
use crate::protocol::wire::{Diagnostic, DiagnosticCode};
use crate::util::wire_path;

pub fn at(
    root: &Path,
    code: DiagnosticCode,
    path: Option<&Path>,
    line: Option<u32>,
    column: Option<u32>,
) -> Diagnostic {
    Diagnostic {
        code,
        path: path.and_then(|path| wire_path(root, path)),
        line,
        column,
    }
}

pub fn from_oxc(
    code: DiagnosticCode,
    root: &Path,
    path: &Path,
    locations: &Locations,
    base: usize,
    error: &OxcDiagnostic,
) -> Diagnostic {
    let position = error.labels.first().map(|label| {
        let base = u32::try_from(base).unwrap_or(u32::MAX);
        locations.position(base.saturating_add(label.offset()))
    });
    at(
        root,
        code,
        Some(path),
        position.map(|(line, _)| line),
        position.map(|(_, column)| column),
    )
}
