package cobracli

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestPromptHooksConsentRequiresCompletedAffirmativeLine(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "yes newline", input: "yes\n", want: true},
		{name: "y newline", input: "y\n", want: true},
		{name: "uppercase yes newline", input: "YES\n", want: true},
		{name: "yes EOF without newline", input: "yes", want: false},
		{name: "y EOF without newline", input: "y", want: false},
		{name: "empty EOF", input: "", want: false},
		{name: "empty line", input: "\n", want: false},
		{name: "no newline", input: "no\n", want: false},
		{name: "n newline", input: "n\n", want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			command := consentCommand(t, t.Context(), strings.NewReader(test.input))
			allowed, err := promptHooksConsent(command)
			require.NoError(t, err)
			require.Equal(t, test.want, allowed)
		})
	}
}

func TestPromptHooksConsentReadAndCancellationFailClosed(t *testing.T) {
	command := consentCommand(t, t.Context(), failingConsentReader{})
	allowed, err := promptHooksConsent(command)
	require.False(t, allowed)
	require.ErrorIs(t, err, errExecution)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	command = consentCommand(t, ctx, strings.NewReader("yes\n"))
	allowed, err = promptHooksConsent(command)
	require.False(t, allowed)
	require.ErrorIs(t, err, errExecution)
}

func consentCommand(t *testing.T, ctx context.Context, input io.Reader) *cobra.Command {
	t.Helper()
	command := &cobra.Command{}
	command.SetContext(ctx)
	command.SetIn(input)
	command.SetOut(&bytes.Buffer{})
	return command
}

type failingConsentReader struct{}

func (failingConsentReader) Read([]byte) (int, error) {
	return 0, errors.New("consent read failed")
}
