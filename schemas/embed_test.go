package schemas

import (
	"bytes"
	"os"
	"testing"
)

func TestPolicyJSONMatchesPublishedAsset(t *testing.T) {
	published, err := os.ReadFile("valado.schema.json")
	if err != nil {
		t.Fatalf("read published schema: %v", err)
	}
	if !bytes.Equal(published, PolicyJSON()) {
		t.Fatal("embedded policy schema differs from schemas/valado.schema.json")
	}
}
