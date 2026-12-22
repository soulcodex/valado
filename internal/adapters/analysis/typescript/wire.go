package typescript

import (
	"errors"
	"fmt"
	"io"

	adaptercollector "github.com/soulcodex/valado/internal/adapters/analysis/collector"
)

const (
	rankStart = iota
	rankContext
	rankInput
	rankSource
	rankOccurrence
	rankDiagnostic
	rankEnd
	rankDone
)

var frameRanks = map[string]int{
	"start": rankStart, "context": rankContext, "input": rankInput, "source": rankSource,
	"occurrence": rankOccurrence, "diagnostic": rankDiagnostic, "end": rankEnd,
}

func kindRank(kind string) (int, error) {
	rank, ok := frameRanks[kind]
	if !ok {
		return 0, fmt.Errorf("unknown frame kind %q", kind)
	}
	return rank, nil
}

func decodeStream(
	child *adaptercollector.Process,
	admission profileAdmission,
	projects []string,
	writer *recordWriter,
) (*collectorStream, error) {
	stream := &collectorStream{}
	phase := rankStart - 1
	count := uint64(0)
	ended := false
	for {
		line, err := child.NextLine(maxFrameBytes)
		if errors.Is(err, io.EOF) {
			if !ended {
				return nil, fmt.Errorf("typescript collector ended without a terminal frame")
			}
			return stream, nil
		}
		if err != nil {
			return nil, err
		}
		if ended {
			return nil, fmt.Errorf("typescript collector emitted output after the terminal frame")
		}
		frame := collectorFrame{}
		if err := adaptercollector.DecodeExactObject(
			line,
			[]string{"sequence", "kind", "payload"},
			[]string{"sequence", "kind", "payload"},
			&frame,
		); err != nil {
			return nil, fmt.Errorf("frame %d: %w", count, err)
		}
		if frame.Sequence != count {
			return nil, fmt.Errorf("frame sequence %d is not contiguous", frame.Sequence)
		}
		rank, err := kindRank(frame.Kind)
		if err != nil {
			return nil, err
		}
		if count == 0 && rank != rankStart {
			return nil, fmt.Errorf("typescript stream does not begin with a start frame")
		}
		if rank == rankStart && count != 0 {
			return nil, fmt.Errorf("typescript stream declares more than one start frame")
		}
		if rank < phase {
			return nil, fmt.Errorf("frame %q is out of order", frame.Kind)
		}
		phase = rank
		count++
		if err := stream.accept(frame, admission, projects, writer); err != nil {
			return nil, fmt.Errorf("frame %d %s: %w", frame.Sequence, frame.Kind, err)
		}
		if rank == rankEnd {
			ended = true
		}
	}
}

func (s *collectorStream) accept(
	frame collectorFrame,
	admission profileAdmission,
	projects []string,
	writer *recordWriter,
) error {
	switch frame.Kind {
	case "start":
		return s.acceptStart(frame.Payload, admission, projects, writer)
	case "context":
		payload, err := decodeContext(frame.Payload)
		if err != nil {
			return err
		}
		s.contexts = append(s.contexts, payload)
	case "input":
		payload, err := decodeInput(frame.Payload)
		if err != nil {
			return err
		}
		s.inputs = append(s.inputs, payload)
	case "source":
		payload, err := decodeSource(frame.Payload)
		if err != nil {
			return err
		}
		if len(s.sources) >= maxRequiredSources {
			return fmt.Errorf("source count exceeds the admitted limit")
		}
		s.sources = append(s.sources, payload)
	case "occurrence":
		payload, err := decodeOccurrence(frame.Payload)
		if err != nil {
			return err
		}
		if len(s.occurrences) >= maxOccurrences {
			return fmt.Errorf("occurrence count exceeds the admitted limit")
		}
		s.occurrences = append(s.occurrences, payload)
	case "diagnostic":
		payload, err := decodeDiagnostic(frame.Payload)
		if err != nil {
			return err
		}
		s.diagnostics = append(s.diagnostics, payload)
	case "end":
		payload, err := decodeEnd(frame.Payload)
		if err != nil {
			return err
		}
		s.end = payload
	}
	return nil
}

func (s *collectorStream) acceptStart(
	payload []byte,
	admission profileAdmission,
	projects []string,
	writer *recordWriter,
) error {
	if err := adaptercollector.DecodeExactObject(
		payload,
		[]string{"schema", "profile", "buildID", "lockSHA256", "target", "projects", "requiredSources", "contextCount"},
		[]string{"schema", "profile", "buildID", "lockSHA256", "target", "projects", "requiredSources", "contextCount"},
		&s.start,
	); err != nil {
		return err
	}
	if err := adaptercollector.DecodeExactObject(
		s.start.Target, []string{"os", "arch"}, []string{"os", "arch"}, &s.start.target,
	); err != nil {
		return fmt.Errorf("start target: %w", err)
	}
	if err := admission.acceptsStart(s.start, projects); err != nil {
		return err
	}
	return writer.writeStart()
}
