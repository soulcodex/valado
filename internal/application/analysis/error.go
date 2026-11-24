package analysis

import (
	"errors"
	"fmt"
)

var ErrIncomplete = errors.New("analysis evidence incomplete")

type IncompleteReason string

const (
	ReasonCancelled       IncompleteReason = "cancelled"
	ReasonBackPressure    IncompleteReason = "back-pressure"
	ReasonClosed          IncompleteReason = "closed"
	ReasonSequence        IncompleteReason = "sequence"
	ReasonMissingStart    IncompleteReason = "missing-start"
	ReasonUnexpectedStart IncompleteReason = "unexpected-start"
	ReasonAfterTerminal   IncompleteReason = "after-terminal"
	ReasonMissingTerminal IncompleteReason = "missing-terminal"
	ReasonMalformedRecord IncompleteReason = "malformed-record"
	ReasonDigestMismatch  IncompleteReason = "digest-mismatch"
	ReasonCountMismatch   IncompleteReason = "count-mismatch"
	ReasonSummaryMismatch IncompleteReason = "summary-mismatch"
	ReasonHashFailure     IncompleteReason = "hash-failure"
	ReasonAdapterFailure  IncompleteReason = "adapter-failure"
	ReasonConsumerFailure IncompleteReason = "consumer-failure"
)

func (r IncompleteReason) String() string { return string(r) }

type IncompleteError struct {
	reason IncompleteReason
	detail string
	cause  error
}

func (e *IncompleteError) Error() string {
	message := fmt.Sprintf("%s (%s)", ErrIncomplete, e.reason)
	if e.detail != "" {
		message += ": " + e.detail
	}
	if e.cause != nil {
		message += ": " + e.cause.Error()
	}
	return message
}

func (e *IncompleteError) Unwrap() []error {
	errs := []error{ErrIncomplete}
	if e.cause != nil {
		errs = append(errs, e.cause)
	}
	return errs
}

func (e *IncompleteError) Reason() IncompleteReason { return e.reason }

func newIncomplete(reason IncompleteReason, cause error, format string, args ...any) *IncompleteError {
	return &IncompleteError{
		reason: reason,
		detail: fmt.Sprintf(format, args...),
		cause:  cause,
	}
}
