package readline

import "testing"

func TestNormalizeBracketedPastePayload(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		want    string
	}{
		{name: "empty", payload: "", want: ""},
		{name: "lf unchanged", payload: "a\nb\n", want: "a\nb\n"},
		{name: "crlf normalized", payload: "a\r\nb\r\n", want: "a\nb\n"},
		{name: "cr normalized", payload: "a\rb\r", want: "a\nb\n"},
		{name: "mixed normalized", payload: "a\r\nb\rc\n", want: "a\nb\nc\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := string(normalizeBracketedPastePayload([]byte(tt.payload))); got != tt.want {
				t.Fatalf("normalizeBracketedPastePayload(%q) = %q, want %q", tt.payload, got, tt.want)
			}
		})
	}
}
