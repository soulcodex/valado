package localhooks

import (
	"path/filepath"
	"slices"
	"strings"

	applicationchangeguard "github.com/soulcodex/valado/internal/application/changeguard"
)

const (
	ReceiptSchemaV1 = "valado-local-hooks/v1"
	ReceiptSchemaV2 = "valado-local-hooks/v2"
)

// Receipt is the immutable typed payload bound to the generated launcher.
type Receipt struct {
	schema     string
	Executable string
	Base       string
	Policy     string
	Controls   []string
	Context    applicationchangeguard.ExpectedContext
}

// NewReceipt validates and copies one trusted receipt payload.
func NewReceipt(
	executable, base, policy string,
	controls []string,
	context applicationchangeguard.ExpectedContext,
) (Receipt, error) {
	schema := ReceiptSchemaV1
	switch context.Language() {
	case applicationchangeguard.ContextLanguageGo:
	case applicationchangeguard.ContextLanguageTypeScript:
		schema = ReceiptSchemaV2
		if !completeTypeScriptContext(context) {
			return Receipt{}, ErrInstallationInvalid
		}
	default:
		return Receipt{}, ErrInstallationInvalid
	}
	if !validExecutable(executable) {
		return Receipt{}, ErrInstallationInvalid
	}
	request, err := applicationchangeguard.NewRequest(applicationchangeguard.RequestInput{
		Base:     base,
		Staged:   true,
		Config:   policy,
		Controls: controls,
		Expected: context,
	})
	if err != nil {
		return Receipt{}, ErrInstallationInvalid
	}
	return Receipt{
		schema:     schema,
		Executable: executable,
		Base:       request.Base(),
		Policy:     request.PolicyPath(),
		Controls:   request.Controls(),
		Context:    request.Expected(),
	}, nil
}

func (r Receipt) Schema() string { return r.schema }

// Equal reports whether two validated receipts bind identical data.
func (r Receipt) Equal(other Receipt) bool {
	return r.schema == other.schema &&
		r.Executable == other.Executable &&
		r.Base == other.Base &&
		r.Policy == other.Policy &&
		slices.Equal(r.Controls, other.Controls) &&
		r.Context.Equal(other.Context)
}

func completeTypeScriptContext(context applicationchangeguard.ExpectedContext) bool {
	if context.Language() != applicationchangeguard.ContextLanguageTypeScript {
		return false
	}
	typeScript, ok := context.TypeScript()
	if !ok || typeScript.Protocol != applicationchangeguard.TypeScriptProtocol ||
		typeScript.Profile != applicationchangeguard.TypeScriptProfile ||
		!validNativeBuildID(typeScript.BuildID) ||
		!validDigest(typeScript.LockSHA256) ||
		!validDigest(typeScript.ExecutableSHA256) ||
		typeScript.Target == "" {
		return false
	}
	return true
}

func validNativeBuildID(value string) bool {
	version, ok := strings.CutPrefix(value, "valado-typescript-collector/")
	if !ok || version == "" {
		return false
	}
	parts := strings.Split(version, ".")
	if len(parts) != 3 {
		return false
	}
	for _, part := range parts {
		if part == "" {
			return false
		}
		for _, character := range part {
			if character < '0' || character > '9' {
				return false
			}
		}
	}
	return true
}

func validExecutable(value string) bool {
	if value == "" || !filepath.IsAbs(value) || filepath.Clean(value) != value {
		return false
	}
	return !strings.ContainsAny(value, "\x00\r\n")
}
