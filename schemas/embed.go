package schemas

import _ "embed"

//go:embed valado.schema.json
var policySchema []byte

// PolicyJSON returns the embedded Draft 2020-12 Valado policy schema.
func PolicyJSON() []byte {
	return append([]byte(nil), policySchema...)
}
