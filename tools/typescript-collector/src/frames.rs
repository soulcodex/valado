use crate::protocol::wire::{
    Context, Diagnostic, End, Frame, FrameKind, Input, Occurrence, Source, Start, WireFrame,
};

pub struct Facts {
    pub(crate) start: Start,
    pub(crate) contexts: Vec<Context>,
    pub(crate) inputs: Vec<Input>,
    pub(crate) sources: Vec<Source>,
    pub(crate) occurrences: Vec<Occurrence>,
    pub(crate) diagnostics: Vec<Diagnostic>,
}

impl Facts {
    pub fn frames(self) -> Vec<WireFrame> {
        let required_sources = self.start.required_sources;
        let completed_sources = self.sources.len();
        let contexts = self.contexts.len();
        let inputs = self.inputs.len();
        let sources = self.sources.len();
        let occurrences = self.occurrences.len();
        let diagnostics = self.diagnostics.len();
        let mut frames =
            Vec::with_capacity(1 + contexts + inputs + sources + occurrences + diagnostics + 1);
        let mut sequence = 0;
        frames.push(WireFrame::Start(Frame {
            sequence,
            kind: FrameKind::Start,
            payload: self.start,
        }));
        sequence += 1;
        for payload in self.contexts {
            frames.push(WireFrame::Context(Frame {
                sequence,
                kind: FrameKind::Context,
                payload,
            }));
            sequence += 1;
        }
        for payload in self.inputs {
            frames.push(WireFrame::Input(Frame {
                sequence,
                kind: FrameKind::Input,
                payload,
            }));
            sequence += 1;
        }
        for payload in self.sources {
            frames.push(WireFrame::Source(Frame {
                sequence,
                kind: FrameKind::Source,
                payload,
            }));
            sequence += 1;
        }
        for payload in self.occurrences {
            frames.push(WireFrame::Occurrence(Frame {
                sequence,
                kind: FrameKind::Occurrence,
                payload,
            }));
            sequence += 1;
        }
        for payload in self.diagnostics {
            frames.push(WireFrame::Diagnostic(Frame {
                sequence,
                kind: FrameKind::Diagnostic,
                payload,
            }));
            sequence += 1;
        }
        frames.push(WireFrame::End(Frame {
            sequence,
            kind: FrameKind::End,
            payload: End {
                required_sources,
                completed_sources,
                contexts,
                inputs,
                sources,
                occurrences,
                diagnostics,
            },
        }));
        frames
    }
}
