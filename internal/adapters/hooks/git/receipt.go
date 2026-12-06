package githooks

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"strings"

	"github.com/soulcodex/valado/internal/application/changeguard"
	"github.com/soulcodex/valado/internal/application/localhooks"
)

const (
	receiptName     = "valado-pre-commit.json"
	preCommitName   = "pre-commit"
	launcherMarker  = "# valado-managed-hook/v1"
	maxReceiptBytes = 64 * 1024
)

type receiptWire struct {
	Schema     string       `json:"schema"`
	Executable string       `json:"executable"`
	Base       string       `json:"base"`
	Policy     string       `json:"policy"`
	Controls   *[]string    `json:"controls"`
	Context    *contextWire `json:"context"`
}

type contextWire struct {
	GoVersion string `json:"goVersion"`
	GOOS      string `json:"goos"`
	GOARCH    string `json:"goarch"`
	CGO       bool   `json:"cgo"`
}

func encodeReceipt(receipt localhooks.Receipt) []byte {
	controls := append([]string{}, receipt.Controls...)
	context := contextWire{
		GoVersion: receipt.Context.GoVersion,
		GOOS:      receipt.Context.GOOS,
		GOARCH:    receipt.Context.GOARCH,
		CGO:       receipt.Context.CGO,
	}
	wire := receiptWire{
		Schema:     localhooks.ReceiptSchema,
		Executable: receipt.Executable,
		Base:       receipt.Base,
		Policy:     receipt.Policy,
		Controls:   &controls,
		Context:    &context,
	}
	encoded, err := json.Marshal(wire)
	if err != nil {
		return nil
	}
	return append(encoded, '\n')
}

func decodeReceipt(data []byte) (localhooks.Receipt, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var wire receiptWire
	if err := decoder.Decode(&wire); err != nil {
		return localhooks.Receipt{}, localhooks.ErrInstallationInvalid
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return localhooks.Receipt{}, localhooks.ErrInstallationInvalid
	}
	if wire.Schema != localhooks.ReceiptSchema || wire.Controls == nil || wire.Context == nil {
		return localhooks.Receipt{}, localhooks.ErrInstallationInvalid
	}
	return localhooks.NewReceipt(
		wire.Executable,
		wire.Base,
		wire.Policy,
		*wire.Controls,
		changeguard.ExpectedContext{
			GoVersion: wire.Context.GoVersion,
			GOOS:      wire.Context.GOOS,
			GOARCH:    wire.Context.GOARCH,
			CGO:       wire.Context.CGO,
		},
	)
}

func launcher(receipt localhooks.Receipt, digest string) []byte {
	var buffer strings.Builder
	buffer.WriteString("#!/bin/sh\n")
	buffer.WriteString(launcherMarker)
	buffer.WriteString("\n")
	buffer.WriteString("exec ")
	buffer.WriteString(shellQuote(receipt.Executable))
	buffer.WriteString(" hooks check --receipt-sha256 ")
	buffer.WriteString(shellQuote(digest))
	buffer.WriteString("\n")
	return []byte(buffer.String())
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func receiptDigest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
