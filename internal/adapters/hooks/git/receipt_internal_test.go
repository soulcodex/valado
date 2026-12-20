package githooks

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/soulcodex/valado/internal/application/changeguard"
	"github.com/soulcodex/valado/internal/application/localhooks"
)

func TestV1ReceiptBytesAreUnchanged(t *testing.T) {
	receipt, err := localhooks.NewReceipt(
		"/opt/valado/bin/valado",
		strings.Repeat("a", 40),
		"valado.yaml",
		[]string{"controls/tool.txt"},
		changeguard.NewGoExpectedContext(changeguard.GoContext{
			GoVersion: "go1.27.4", GOOS: "linux", GOARCH: "amd64", CGO: true,
		}),
	)
	require.NoError(t, err)
	want := `{"schema":"valado-local-hooks/v1","executable":"/opt/valado/bin/valado",` +
		`"base":"` + strings.Repeat("a", 40) + `","policy":"valado.yaml",` +
		`"controls":["controls/tool.txt"],` +
		`"context":{"goVersion":"go1.27.4","goos":"linux","goarch":"amd64","cgo":true}}` + "\n"
	encoded := encodeReceipt(receipt)
	require.Equal(t, want, string(encoded))
	decoded, err := decodeReceipt(encoded)
	require.NoError(t, err)
	require.True(t, decoded.Equal(receipt))
}

func TestV2ReceiptRoundTripsAndRejectsIncompleteCompatibility(t *testing.T) {
	context, err := changeguard.NewTypeScriptExpectedContext(changeguard.TypeScriptContext{
		Protocol:         changeguard.TypeScriptProtocol,
		Profile:          changeguard.TypeScriptProfile,
		Projects:         []string{"packages/a/tsconfig.json", "tsconfig.json"},
		BuildID:          "valado-typescript-collector/0.1.0",
		LockSHA256:       strings.Repeat("a", 64),
		Target:           "linux/amd64",
		ExecutableSHA256: strings.Repeat("b", 64),
	})
	require.NoError(t, err)
	receipt, err := localhooks.NewReceipt(
		"/opt/valado/bin/valado", strings.Repeat("c", 40), "valado.yaml", nil, context,
	)
	require.NoError(t, err)
	require.Equal(t, localhooks.ReceiptSchemaV2, receipt.Schema())
	encoded := encodeReceipt(receipt)
	decoded, err := decodeReceipt(encoded)
	require.NoError(t, err)
	require.True(t, decoded.Equal(receipt))

	fields := map[string]any{}
	require.NoError(t, json.Unmarshal(encoded, &fields))
	delete(fields, "context")
	broken, err := json.Marshal(fields)
	require.NoError(t, err)
	_, err = decodeReceipt(broken)
	require.ErrorIs(t, err, localhooks.ErrInstallationInvalid)

	_, err = localhooks.NewReceipt(
		"/opt/valado/bin/valado", strings.Repeat("c", 40), "valado.yaml", nil,
		changeguard.NewGoExpectedContext(changeguard.GoContext{}),
	)
	require.ErrorIs(t, err, localhooks.ErrInstallationInvalid)
}

func TestV2ReceiptRejectsUnknownOrDuplicateCompatibility(t *testing.T) {
	context, err := changeguard.NewTypeScriptExpectedContext(changeguard.TypeScriptContext{
		Protocol:         changeguard.TypeScriptProtocol,
		Profile:          changeguard.TypeScriptProfile,
		Projects:         []string{"tsconfig.json"},
		BuildID:          "valado-typescript-collector/0.1.0",
		LockSHA256:       strings.Repeat("a", 64),
		Target:           "linux/amd64",
		ExecutableSHA256: strings.Repeat("b", 64),
	})
	require.NoError(t, err)
	receipt, err := localhooks.NewReceipt(
		"/opt/valado/bin/valado", strings.Repeat("c", 40), "valado.yaml", nil, context,
	)
	require.NoError(t, err)
	encoded := string(encodeReceipt(receipt))

	unknown := strings.Replace(encoded, `"context":{`, `"context":{"unknown":"x",`, 1)
	_, err = decodeReceipt([]byte(unknown))
	require.ErrorIs(t, err, localhooks.ErrInstallationInvalid)

	duplicate := strings.Replace(encoded, `"profile":"oxc-static"`,
		`"profile":"oxc-static","profile":"oxc-static"`, 1)
	_, err = decodeReceipt([]byte(duplicate))
	require.ErrorIs(t, err, localhooks.ErrInstallationInvalid)

	incomplete := strings.Replace(encoded, `"buildId":"valado-typescript-collector/0.1.0"`, `"buildId":""`, 1)
	_, err = decodeReceipt([]byte(incomplete))
	require.ErrorIs(t, err, localhooks.ErrInstallationInvalid)
}

func TestV2ReceiptRejectsPreviousProfileLabel(t *testing.T) {
	context, err := changeguard.NewTypeScriptExpectedContext(changeguard.TypeScriptContext{
		Protocol:         changeguard.TypeScriptProtocol,
		Profile:          changeguard.TypeScriptProfile,
		Projects:         []string{"tsconfig.json"},
		BuildID:          "valado-typescript-collector/0.1.0",
		LockSHA256:       strings.Repeat("a", 64),
		Target:           "linux/amd64",
		ExecutableSHA256: strings.Repeat("b", 64),
	})
	require.NoError(t, err)
	receipt, err := localhooks.NewReceipt(
		"/opt/valado/bin/valado", strings.Repeat("c", 40), "valado.yaml", nil, context,
	)
	require.NoError(t, err)
	encoded := string(encodeReceipt(receipt))
	previous := strings.Replace(encoded, `"profile":"oxc-static"`, `"profile":"oxc-static-v2"`, 1)
	require.NotEqual(t, encoded, previous)
	_, err = decodeReceipt([]byte(previous))
	require.ErrorIs(t, err, localhooks.ErrInstallationInvalid)
}
