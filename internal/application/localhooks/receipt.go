package localhooks

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/soulcodex/valado/internal/application/changeguard"
)

// ReceiptSchema is the exact versioned managed-hook receipt schema.
const ReceiptSchema = "valado-local-hooks/v1"

// Receipt is the immutable typed payload bound to the generated launcher.
type Receipt struct {
	Executable string
	Base       string
	Policy     string
	Controls   []string
	Context    changeguard.ExpectedContext
}

// NewReceipt validates and copies one trusted receipt payload.
func NewReceipt(
	executable, base, policy string,
	controls []string,
	context changeguard.ExpectedContext,
) (Receipt, error) {
	if !validExecutable(executable) {
		return Receipt{}, ErrInstallationInvalid
	}
	request, err := changeguard.NewRequest(changeguard.RequestInput{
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
		Executable: executable,
		Base:       request.Base(),
		Policy:     request.PolicyPath(),
		Controls:   request.Controls(),
		Context:    request.Expected(),
	}, nil
}

// Equal reports whether two validated receipts bind identical data.
func (r Receipt) Equal(other Receipt) bool {
	return r.Executable == other.Executable &&
		r.Base == other.Base &&
		r.Policy == other.Policy &&
		slices.Equal(r.Controls, other.Controls) &&
		r.Context == other.Context
}

func validExecutable(value string) bool {
	if value == "" || !filepath.IsAbs(value) || filepath.Clean(value) != value {
		return false
	}
	return !strings.ContainsAny(value, "\x00\r\n")
}
