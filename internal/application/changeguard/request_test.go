package changeguard_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	applicationchangeguard "github.com/soulcodex/valado/internal/application/changeguard"
)

func TestNewRequestIsImmutableToCallerControls(t *testing.T) {
	controls := []string{"controls/tool.txt"}
	request, err := applicationchangeguard.NewRequest(applicationchangeguard.RequestInput{
		Base:      strings.Repeat("a", 40),
		Candidate: strings.Repeat("b", 40),
		Controls:  controls,
		Expected: applicationchangeguard.NewGoExpectedContext(applicationchangeguard.GoContext{
			GoVersion: "go1.27.4",
			GOOS:      "darwin",
			GOARCH:    "arm64",
			CGO:       true,
		}),
	})
	require.NoError(t, err)
	controls[0] = "controls/other.txt"
	require.Equal(t, []string{"controls/tool.txt"}, request.Controls())
}
