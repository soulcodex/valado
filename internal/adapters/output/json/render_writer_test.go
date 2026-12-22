package jsonoutput_test

import (
	"errors"
	"io"
	"testing"

	"github.com/stretchr/testify/require"

	adapterjsonoutput "github.com/soulcodex/valado/internal/adapters/output/json"
	applicationchangeguard "github.com/soulcodex/valado/internal/application/changeguard"
	applicationcheck "github.com/soulcodex/valado/internal/application/check"
	applicationconfigcheck "github.com/soulcodex/valado/internal/application/configcheck"
	applicationexplain "github.com/soulcodex/valado/internal/application/explain"
	applicationpolicydiff "github.com/soulcodex/valado/internal/application/policydiff"
)

type failingWriter struct {
	err error
}

func (w failingWriter) Write([]byte) (int, error) {
	return 0, w.err
}

type shortWriter struct{}

func (shortWriter) Write(data []byte) (int, error) {
	if len(data) == 0 {
		return 0, nil
	}
	return len(data) - 1, nil
}

func TestRendererShouldPropagateWriterFailures(t *testing.T) {
	renderer := adapterjsonoutput.Renderer{}
	sentinel := errors.New("writer failure")
	cases := []struct {
		name   string
		render func(io.Writer) error
	}{
		{"config check", func(writer io.Writer) error {
			return renderer.Render(writer, applicationconfigcheck.Result{})
		}},
		{"check", func(writer io.Writer) error {
			return renderer.RenderCheck(writer, applicationcheck.Result{})
		}},
		{"policy diff", func(writer io.Writer) error {
			return renderer.RenderDiff(writer, applicationpolicydiff.Result{})
		}},
		{"explain", func(writer io.Writer) error {
			return renderer.RenderExplain(writer, applicationexplain.Result{})
		}},
		{"guard", func(writer io.Writer) error {
			return renderer.RenderGuard(writer, applicationchangeguard.Result{})
		}},
	}
	for _, test := range cases {
		t.Run("should propagate writer errors for "+test.name, func(t *testing.T) {
			require.ErrorIs(t, test.render(failingWriter{err: sentinel}), sentinel)
		})
		t.Run("should reject short writes for "+test.name, func(t *testing.T) {
			require.ErrorIs(t, test.render(shortWriter{}), io.ErrShortWrite)
		})
	}
}
