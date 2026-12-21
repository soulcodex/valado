package orphan

import "testing"

func TestNewThing(t *testing.T) {
	if NewThing() != "orphan" {
		t.Fatal("unexpected value")
	}
}
