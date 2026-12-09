use crate::config;
use crate::discovery;
use crate::frames::Facts;
use crate::inputs;
use crate::observation::{Log, ObservedFs};
use crate::processor::Processor;
use crate::profile::{BUILD_ID, LOCK_FILE, MAX_REQUIRED_SOURCES, PROFILE, PROTOCOL, target_labels};
use crate::protocol::Request;
use crate::protocol::wire::{BuildTarget, Context, Diagnostic, DiagnosticCode, Start};
use crate::resolve::Resolvers;
use crate::state::State;
use crate::util::sha256_hex;
use std::collections::{BTreeMap, BTreeSet, VecDeque};

#[derive(Debug)]
pub enum CollectError {
    Root,
}

pub fn collect(request: &Request) -> Result<Facts, CollectError> {
    let root = std::fs::canonicalize(&request.root).map_err(|_| CollectError::Root)?;
    if !root.is_dir() {
        return Err(CollectError::Root);
    }
    let log = Log::default();
    let fs = ObservedFs::with_log(log.clone());
    let configs = config::load(&root, &request.projects, &fs);
    let mut state = State {
        owners: BTreeMap::new(),
        logical: BTreeMap::new(),
        conflicts: BTreeSet::new(),
        queue: VecDeque::new(),
        completed: BTreeSet::new(),
        sources: BTreeMap::new(),
        occurrences: BTreeMap::new(),
        diagnostics: configs.diagnostics,
    };
    let mut resolvers = BTreeMap::<String, Resolvers>::new();
    let mut required = BTreeSet::new();
    for context in &configs.contexts {
        resolvers.insert(context.id.clone(), Resolvers::new(context, &fs));
        let seeds = discovery::seeds(&root, context);
        state.diagnostics.extend(seeds.diagnostics);
        required.extend(seeds.required);
        for file in seeds.files {
            required.insert(file.clone());
            let owners = state.owners.entry(file.clone()).or_default();
            if owners
                .first()
                .is_some_and(|(_, identity)| identity != &context.identity)
            {
                state.conflicts.insert(file.clone());
                state.diagnostics.push(crate::diagnostics::at(
                    &root,
                    crate::protocol::wire::DiagnosticCode::ConflictingContext,
                    Some(&file),
                    None,
                    None,
                ));
            }
            owners.push((context.id.clone(), context.identity.clone()));
        }
    }
    let mut queue = VecDeque::new();
    for (path, owners) in &state.owners {
        if let Some((id, _)) = owners.first() {
            queue.push_back((path.clone(), id.clone()));
        }
    }
    state.queue = queue;
    let contexts: BTreeMap<&str, &config::ConfigContext> = configs
        .contexts
        .iter()
        .map(|context| (context.id.as_str(), context))
        .collect();
    let mut processor = Processor::new(&root, &fs, &resolvers, state);
    while let Some((path, context_id)) = processor.state.queue.pop_front() {
        let Some(context) = contexts.get(context_id.as_str()) else {
            continue;
        };
        processor.run(path, context);
    }
    let mut state = processor.state;
    required.extend(state.owners.keys().cloned());
    let required_sources = required.len();
    let mut built = inputs::build_inputs(&root, &log.snapshot(), &configs.config_paths);
    state.diagnostics.append(&mut built.diagnostics);
    let inputs = built.inputs;
    let contexts: Vec<Context> = configs.contexts.iter().map(context_wire).collect();
    let mut diagnostics = state.diagnostics;
    if required_sources > MAX_REQUIRED_SOURCES {
        diagnostics.push(Diagnostic {
            code: DiagnosticCode::LimitExceeded,
            path: None,
            line: None,
            column: None,
        });
    }
    diagnostics.sort_by_key(diagnostic_key);
    diagnostics.dedup_by_key(|diagnostic| diagnostic_key(diagnostic));
    let mut sources: Vec<_> = state.sources.into_values().collect();
    sources.sort_by(|left, right| left.path.cmp(&right.path));
    let mut occurrences: Vec<_> = state.occurrences.into_values().collect();
    occurrences.sort_by(|left, right| {
        (
            &left.source,
            left.span.start,
            left.span.end,
            left.form as u8,
        )
            .cmp(&(
                &right.source,
                right.span.start,
                right.span.end,
                right.form as u8,
            ))
    });
    let start = Start {
        schema: PROTOCOL.to_string(),
        profile: PROFILE.to_string(),
        build_id: BUILD_ID.to_string(),
        lock_sha256: sha256_hex(LOCK_FILE.as_bytes()),
        target: BuildTarget {
            os: target_labels().0.to_string(),
            arch: target_labels().1.to_string(),
        },
        projects: request
            .projects
            .iter()
            .map(|project| project.to_string_lossy().to_string())
            .collect(),
        required_sources,
        context_count: contexts.len(),
    };
    Ok(Facts {
        start,
        contexts,
        inputs,
        sources,
        occurrences,
        diagnostics,
    })
}

fn context_wire(context: &config::ConfigContext) -> Context {
    Context {
        id: context.id.clone(),
        references: context.references.clone(),
        module: context.module.clone(),
        preset: context.preset,
        import_conditions: context
            .preset
            .conditions(crate::profile::Mode::Import)
            .iter()
            .map(|value| (*value).to_string())
            .collect(),
        require_conditions: context
            .preset
            .conditions(crate::profile::Mode::Require)
            .iter()
            .map(|value| (*value).to_string())
            .collect(),
    }
}

fn diagnostic_key(diagnostic: &Diagnostic) -> (u8, String, u32, u32) {
    (
        diagnostic.code as u8,
        diagnostic.path.clone().unwrap_or_default(),
        diagnostic.line.unwrap_or_default(),
        diagnostic.column.unwrap_or_default(),
    )
}
