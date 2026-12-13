use std::collections::{BTreeMap, BTreeSet, VecDeque};
use std::path::{Path, PathBuf};

use crate::config::{ConfigContext, ContextIdentity};
use crate::diagnostics;
use crate::discovery;
use crate::observation::ObservedFs;
use crate::profile::MAX_OCCURRENCES;
use crate::protocol::wire::{Diagnostic, DiagnosticCode, Occurrence, Source};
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
    pub fn register_seeds(
        &mut self,
        root: &Path,
        context: &ConfigContext,
        fs: &ObservedFs,
    ) -> BTreeSet<PathBuf> {
        let seeds = discovery::seeds(root, context, fs);
        self.diagnostics.extend(seeds.diagnostics);
        let mut required: BTreeSet<PathBuf> = seeds.required.into_iter().collect();
        for file in seeds.files {
            required.insert(file.clone());
            let owners = self.owners.entry(file.clone()).or_default();
            if owners
                .first()
                .is_some_and(|(_, identity)| identity != &context.identity)
            {
                self.conflicts.insert(file.clone());
                self.diagnostics.push(diagnostics::at(
                    root,
                    DiagnosticCode::ConflictingContext,
                    Some(&file),
                    None,
                    None,
                ));
            }
            owners.push((context.id.clone(), context.identity.clone()));
        }
        required
    }

    pub fn start_queue(&mut self) {
        self.queue = self
            .owners
            .iter()
            .filter_map(|(path, owners)| owners.first().map(|(id, _)| (path.clone(), id.clone())))
            .collect();
    }

    pub fn insert_occurrence(
        &mut self,
        root: &Path,
        source: String,
        occurrence: Occurrence,
        line: u32,
        column: u32,
    ) {
        if self.occurrences.len() >= MAX_OCCURRENCES {
            self.diagnostics.push(diagnostics::at(
                root,
                DiagnosticCode::LimitExceeded,
                None,
                Some(line),
                Some(column),
            ));
            return;
        }
        let key = (
            source.clone(),
            occurrence.span.start,
            occurrence.span.end,
            occurrence.form as u8,
        );
        if let Some(existing) = self.occurrences.get(&key) {
            if existing.target != occurrence.target {
                self.diagnostics.push(Diagnostic {
                    code: DiagnosticCode::ConflictingContext,
                    path: Some(source),
                    line: Some(line),
                    column: Some(column),
                });
            }
            return;
        }
        self.occurrences.insert(key, occurrence);
    }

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
