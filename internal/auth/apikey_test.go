package auth

import "testing"

func TestGenerateAPIKey(t *testing.T) {
	first, err := GenerateAPIKey()
	if err != nil {
		t.Fatal(err)
	}
	second, err := GenerateAPIKey()
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 64 {
		t.Errorf("got key length %d, want 64", len(first))
	}
	if first == second {
		t.Error("two generated keys were identical")
	}
}
