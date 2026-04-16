package ascii

import "testing"

func TestNormalizeInput(t *testing.T) {
	got := NormalizeInput("HELLO\r\nWORLD")
	want := "HELLO\nWORLD"

	if got != want {
		t.Fatalf("NormalizeInput() = %q, want %q", got, want)
	}
}

func TestCreateASCII(t *testing.T) {
	result, err := CreateASCII("A", "standard")
	if err != nil {
		t.Fatalf("CreateASCII() returned error: %v", err)
	}

	if result == "" {
		t.Fatal("CreateASCII() returned empty output")
	}
}

func TestCreateASCIIRejectsUnsupportedCharacters(t *testing.T) {
	_, err := CreateASCII("Hello\tWorld", "standard")
	if err == nil {
		t.Fatal("CreateASCII() expected an error for unsupported input")
	}

	if err != ErrUnsupportedInput {
		t.Fatalf("CreateASCII() error = %v, want %v", err, ErrUnsupportedInput)
	}
}

func TestIsValidBanner(t *testing.T) {
	if !IsValidBanner("shadow") {
		t.Fatal("IsValidBanner() should accept shadow")
	}

	if IsValidBanner("unknown") {
		t.Fatal("IsValidBanner() should reject unknown")
	}
}
