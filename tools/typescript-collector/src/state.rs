use std::collections::{BTreeMap, BTreeSet, VecDeque};
use std::path::{Path, PathBuf};

use crate::config::{ConfigContext, ContextIdentity};
use crate::protocol::wire::{Diagnostic, Occurrence, Source};
use crate::util::{claim_logical, wire_path};

pub struct State {
    pub owners: BTreeMap<PathBuf, Vec<(String, ContextIdentity)>>,
    pub logical: BTreeMap<String, PathBuf>,
    pub conflicts: BTreeSet<PathBuf>,
    pub queue: VecDeque<(PathBuf, String)>,
    pub completed: BTreeSet<PathBuf>,
    pub sources: BTreeMap<PathBuf, Source>,
    pub occurrences: BTreeMap<(String, u32, u32, u8), Occurrence>,
    pub diagnostics: Vec<Diagnostic>,
}

impl State {
    pub fn ensure_source(
        &mut self,
        root: &Path,
        path: &Path,
        context: &ConfigContext,
        context_ids: &[String],
    ) -> Option<bool> {
        claim_logical(&mut self.logical, root, path)?;
        let entry = self.owners.entry(path.to_path_buf()).or_default();
        if let Some((_, existing)) = entry.first()
            && existing != &context.identity
        {
            self.conflicts.insert(path.to_path_buf());
            if let Some(wire) = wire_path(root, path) {
                self.occurrences
                    .retain(|(source, _, _, _), _| source != &wire);
            }
            return Some(false);
        }
        let is_new = entry.is_empty();
        let ids = if context_ids.is_empty() {
            std::slice::from_ref(&context.id)
        } else {
            context_ids
        };
        for id in ids {
            if !entry.iter().any(|(existing, _)| existing == id) {
                entry.push((id.clone(), context.identity.clone()));
            }
        }
        if is_new {
            self.queue
                .push_back((path.to_path_buf(), context.id.clone()));
        }
        Some(true)
    }
}
