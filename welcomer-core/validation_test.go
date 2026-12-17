package welcomer

import (
	"strings"
	"testing"
)

func TestIsValidPublicKey(t *testing.T) {
	tests := []struct {
		name string
		key  string
		want bool
	}{
		{name: "lowercase hexadecimal", key: strings.Repeat("a", 64), want: true},
		{name: "uppercase hexadecimal", key: strings.Repeat("F", 64), want: true},
		{name: "mixed hexadecimal", key: strings.Repeat("aB09", 16), want: true},
		{name: "too short", key: strings.Repeat("a", 63)},
		{name: "too long", key: strings.Repeat("a", 65)},
		{name: "invalid hexadecimal character", key: strings.Repeat("g", 64)},
		{name: "whitespace", key: strings.Repeat("a", 63) + " "},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := IsValidPublicKey(test.key); got != test.want {
				t.Errorf("IsValidPublicKey() = %t, want %t", got, test.want)
			}
		})
	}
}

func TestIsValidDiscordToken(t *testing.T) {
	validToken := strings.Repeat("A", 24) + "." + strings.Repeat("b", 6) + "." + strings.Repeat("C", 27)

	tests := []struct {
		name  string
		token string
		want  bool
	}{
		{name: "valid token", token: validToken, want: true},
		{name: "empty token"},
		{name: "missing segment", token: strings.Repeat("A", 24) + "." + strings.Repeat("b", 6)},
		{name: "invalid character", token: strings.Repeat("A", 24) + "." + strings.Repeat("b", 6) + "." + strings.Repeat("C", 26) + "!"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := IsValidDiscordToken(test.token); got != test.want {
				t.Errorf("IsValidDiscordToken() = %t, want %t", got, test.want)
			}
		})
	}
}
