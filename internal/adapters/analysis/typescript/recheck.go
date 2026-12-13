package typescript

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
)

const maxSourceBytes = 64 * 1024 * 1024

func recheck(ctx context.Context, root string, stream *collectorStream) error {
	tree, err := openContainedTree(root)
	if err != nil {
		return fmt.Errorf("open selected root: %w", err)
	}
	return errors.Join(recheckContents(ctx, tree, stream), tree.close())
}

func recheckContents(ctx context.Context, tree *containedTree, stream *collectorStream) error {
	next := 0
	for _, source := range stream.sources {
		if err := ctx.Err(); err != nil {
			return err
		}
		data, err := tree.readFile(source.Path, maxSourceBytes)
		if err != nil {
			return fmt.Errorf("recheck source %q: %w", source.Path, err)
		}
		if hex.EncodeToString(sha256Bytes(data)) != source.SHA256 {
			return fmt.Errorf("source %q changed after observation", source.Path)
		}
		start := next
		for next < len(stream.occurrences) && stream.occurrences[next].Source == source.Path {
			next++
		}
		if err := recheckOccurrences(source.Path, data, stream.occurrences[start:next]); err != nil {
			return err
		}
	}
	if next != len(stream.occurrences) {
		return fmt.Errorf("occurrence source %q is not declared", stream.occurrences[next].Source)
	}
	for _, input := range stream.inputs {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := recheckInput(tree, input); err != nil {
			return err
		}
	}
	return nil
}

func recheckOccurrences(source string, data []byte, occurrences []collectorOccurrence) error {
	line, lineStart, units := 1, 0, 0
	cursor := 0
	for _, occurrence := range occurrences {
		if occurrence.span.Start >= occurrence.span.End ||
			occurrence.span.End > uint64(len(data)) {
			return fmt.Errorf("occurrence span for %q is outside its source", source)
		}
		start, end := int(occurrence.span.Start), int(occurrence.span.End)
		if string(data[start:end]) != occurrence.Raw {
			return fmt.Errorf("occurrence raw bytes for %q do not match its span", source)
		}
		var err error
		line, lineStart, units, err = advanceLocation(data, cursor, start, line, lineStart, units)
		if err != nil {
			return fmt.Errorf("occurrence location for %q: %w", source, err)
		}
		if occurrence.Line != uint64(line) || occurrence.Column != uint64(units-lineStart+1) {
			return fmt.Errorf("occurrence location for %q does not match the producer", source)
		}
		cursor = start
	}
	return nil
}

func recheckInput(tree *containedTree, input collectorInput) error {
	switch input.State {
	case "file":
		data, err := tree.readFile(input.Path, maxSourceBytes)
		if err != nil {
			return fmt.Errorf("recheck input %q: %w", input.Path, err)
		}
		if hex.EncodeToString(sha256Bytes(data)) != input.SHA256 {
			return fmt.Errorf("input %q changed after observation", input.Path)
		}
	case "missing":
		if err := tree.missing(input.Path); err != nil {
			return err
		}
	case "symlink":
		target, err := tree.linkTarget(input.Path)
		if err != nil {
			return fmt.Errorf("recheck link %q: %w", input.Path, err)
		}
		if target != input.LinkTarget {
			return fmt.Errorf("link %q changed after observation", input.Path)
		}
	case "directory":
		observed, err := tree.readDirectory(input.Path)
		if err != nil {
			return fmt.Errorf("recheck directory %q: %w", input.Path, err)
		}
		if err := compareEntries(input.Path, observed, input.entries); err != nil {
			return err
		}
	}
	return nil
}

func compareEntries(logical string, observed, declared []collectorEntry) error {
	if len(observed) != len(declared) {
		return fmt.Errorf("directory %q changed after observation", logical)
	}
	for index, entry := range observed {
		if entry != declared[index] {
			return fmt.Errorf("directory %q changed after observation", logical)
		}
	}
	return nil
}

func entryKind(entry os.DirEntry) string {
	switch fileType := entry.Type(); {
	case fileType&os.ModeSymlink != 0:
		return "symlink"
	case fileType.IsDir():
		return "directory"
	case fileType.IsRegular():
		return "file"
	default:
		return "other"
	}
}
