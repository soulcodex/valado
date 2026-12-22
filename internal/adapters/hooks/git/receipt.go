package githooks

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"strings"

	"github.com/gowebpki/jcs"
	applicationchangeguard "github.com/soulcodex/valado/internal/application/changeguard"
	applicationlocalhooks "github.com/soulcodex/valado/internal/application/localhooks"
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

type receiptWireV2 struct {
	Schema     string        `json:"schema"`
	Executable string        `json:"executable"`
	Base       string        `json:"base"`
	Policy     string        `json:"policy"`
	Controls   *[]string     `json:"controls"`
	Context    *contextWire2 `json:"context"`
}

type contextWire2 struct {
	Adapter          string    `json:"adapter"`
	Protocol         string    `json:"protocol"`
	Profile          string    `json:"profile"`
	Projects         *[]string `json:"projects"`
	BuildID          string    `json:"buildId"`
	LockSHA256       string    `json:"lockSha256"`
	Target           string    `json:"target"`
	ExecutableSHA256 string    `json:"executableSha256"`
}

func encodeReceipt(receipt applicationlocalhooks.Receipt) []byte {
	switch receipt.Schema() {
	case applicationlocalhooks.ReceiptSchemaV1:
		return encodeReceiptV1(receipt)
	case applicationlocalhooks.ReceiptSchemaV2:
		return encodeReceiptV2(receipt)
	default:
		return nil
	}
}

func encodeReceiptV1(receipt applicationlocalhooks.Receipt) []byte {
	goContext, ok := receipt.Context.Go()
	if !ok {
		return nil
	}
	controls := append([]string{}, receipt.Controls...)
	context := contextWire{
		GoVersion: goContext.GoVersion,
		GOOS:      goContext.GOOS,
		GOARCH:    goContext.GOARCH,
		CGO:       goContext.CGO,
	}
	wire := receiptWire{
		Schema:     applicationlocalhooks.ReceiptSchemaV1,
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

func encodeReceiptV2(receipt applicationlocalhooks.Receipt) []byte {
	typeScript, ok := receipt.Context.TypeScript()
	if !ok {
		return nil
	}
	controls := append([]string{}, receipt.Controls...)
	projects := append([]string{}, typeScript.Projects...)
	context := contextWire2{
		Adapter:          applicationchangeguard.TypeScriptAdapterIdentity,
		Protocol:         typeScript.Protocol,
		Profile:          typeScript.Profile,
		Projects:         &projects,
		BuildID:          typeScript.BuildID,
		LockSHA256:       typeScript.LockSHA256,
		Target:           typeScript.Target,
		ExecutableSHA256: typeScript.ExecutableSHA256,
	}
	wire := receiptWireV2{
		Schema:     applicationlocalhooks.ReceiptSchemaV2,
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

func decodeReceipt(data []byte) (applicationlocalhooks.Receipt, error) {
	var header struct {
		Schema string `json:"schema"`
	}
	if err := json.Unmarshal(data, &header); err != nil {
		return applicationlocalhooks.Receipt{}, applicationlocalhooks.ErrInstallationInvalid
	}
	switch header.Schema {
	case applicationlocalhooks.ReceiptSchemaV1:
		return decodeReceiptV1(data)
	case applicationlocalhooks.ReceiptSchemaV2:
		return decodeReceiptV2(data)
	default:
		return applicationlocalhooks.Receipt{}, applicationlocalhooks.ErrInstallationInvalid
	}
}

func decodeReceiptV1(data []byte) (applicationlocalhooks.Receipt, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var wire receiptWire
	if err := decoder.Decode(&wire); err != nil {
		return applicationlocalhooks.Receipt{}, applicationlocalhooks.ErrInstallationInvalid
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return applicationlocalhooks.Receipt{}, applicationlocalhooks.ErrInstallationInvalid
	}
	if wire.Schema != applicationlocalhooks.ReceiptSchemaV1 || wire.Controls == nil || wire.Context == nil {
		return applicationlocalhooks.Receipt{}, applicationlocalhooks.ErrInstallationInvalid
	}
	return applicationlocalhooks.NewReceipt(
		wire.Executable,
		wire.Base,
		wire.Policy,
		*wire.Controls,
		applicationchangeguard.NewGoExpectedContext(applicationchangeguard.GoContext{
			GoVersion: wire.Context.GoVersion,
			GOOS:      wire.Context.GOOS,
			GOARCH:    wire.Context.GOARCH,
			CGO:       wire.Context.CGO,
		}),
	)
}

func decodeReceiptV2(data []byte) (applicationlocalhooks.Receipt, error) {
	if _, err := jcs.Transform(data); err != nil {
		return applicationlocalhooks.Receipt{}, applicationlocalhooks.ErrInstallationInvalid
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var wire receiptWireV2
	if err := decoder.Decode(&wire); err != nil {
		return applicationlocalhooks.Receipt{}, applicationlocalhooks.ErrInstallationInvalid
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return applicationlocalhooks.Receipt{}, applicationlocalhooks.ErrInstallationInvalid
	}
	if wire.Schema != applicationlocalhooks.ReceiptSchemaV2 || wire.Controls == nil ||
		wire.Context == nil || wire.Context.Projects == nil ||
		wire.Context.Adapter != applicationchangeguard.TypeScriptAdapterIdentity {
		return applicationlocalhooks.Receipt{}, applicationlocalhooks.ErrInstallationInvalid
	}
	context, err := applicationchangeguard.NewTypeScriptExpectedContext(applicationchangeguard.TypeScriptContext{
		Protocol:         wire.Context.Protocol,
		Profile:          wire.Context.Profile,
		Projects:         *wire.Context.Projects,
		BuildID:          wire.Context.BuildID,
		LockSHA256:       wire.Context.LockSHA256,
		Target:           wire.Context.Target,
		ExecutableSHA256: wire.Context.ExecutableSHA256,
	})
	if err != nil {
		return applicationlocalhooks.Receipt{}, applicationlocalhooks.ErrInstallationInvalid
	}
	return applicationlocalhooks.NewReceipt(
		wire.Executable,
		wire.Base,
		wire.Policy,
		*wire.Controls,
		context,
	)
}

func launcher(receipt applicationlocalhooks.Receipt, digest string) []byte {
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
