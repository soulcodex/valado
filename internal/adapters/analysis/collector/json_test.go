package collector

import "testing"

type exactObjectFixture struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

func TestDecodeExactObjectAdmitsOnlyStrictExactObjects(t *testing.T) {
	fixture := exactObjectFixture{}
	allowed := []string{"label", "value", "optional"}
	required := []string{"label", "value"}
	if err := DecodeExactObject([]byte(`{"label":"a","value":"b"}`), allowed, required, &fixture); err != nil {
		t.Fatalf("DecodeExactObject valid object: %v", err)
	}
	if fixture.Label != "a" || fixture.Value != "b" {
		t.Fatalf("decoded fixture = %+v", fixture)
	}

	cases := []struct {
		name string
		data []byte
	}{
		{"duplicate-key", []byte(`{"label":"a","label":"b","value":"c"}`)},
		{"invalid-utf8", []byte("{\"label\":\"\xff\",\"value\":\"b\"}")},
		{"trailing-data", []byte(`{"label":"a","value":"b"}{}`)},
		{"unknown-field", []byte(`{"label":"a","value":"b","extra":"c"}`)},
		{"missing-field", []byte(`{"label":"a"}`)},
		{"null-required", []byte(`{"label":null,"value":"b"}`)},
		{"wrong-type", []byte(`{"label":"a","value":2}`)},
		{"non-object", []byte(`["a","b"]`)},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			value := exactObjectFixture{}
			if err := DecodeExactObject(test.data, allowed, required, &value); err == nil {
				t.Fatal("DecodeExactObject accepted an invalid object")
			}
		})
	}
}
