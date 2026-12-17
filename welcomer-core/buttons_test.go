package welcomer

import (
	"strings"
	"testing"

	"github.com/WelcomerTeam/Discord/discord"
)

func TestIncludeSentByButton(t *testing.T) {
	got := IncludeSentByButton(discord.MessageParams{Content: "original"}, 42, "Example")
	if !strings.HasPrefix(got.Content, "-# Sent by Example (42)\n\noriginal") {
		t.Errorf("content = %q, want sender attribution before original content", got.Content)
	}
	if len(got.Components) != 1 || len(got.Components[0].Components) != 1 {
		t.Fatalf("components = %#v, want one row with one button", got.Components)
	}
	button := got.Components[0].Components[0]
	if button.CustomID != "server" || button.Disabled != true || button.Label != "Sent by Example" {
		t.Errorf("sender button = %#v", button)
	}

	longName := strings.Repeat("x", 100)
	got = IncludeSentByButton(discord.MessageParams{}, 42, longName)
	if len(got.Components[0].Components[0].Label) > 80 {
		t.Errorf("sender button label has length %d, want at most 80", len(got.Components[0].Components[0].Label))
	}
}

func TestIncludeScamsAndBorderwallButtons(t *testing.T) {
	got := IncludeScamsButton(discord.MessageParams{})
	if len(got.Components) != 1 || len(got.Components[0].Components) != 1 {
		t.Fatalf("scam button components = %#v, want one row with one button", got.Components)
	}
	if got.Components[0].Components[0].Label != "Watch out for scams" ||
		got.Components[0].Components[0].URL != WebsiteURL+"/phishing" {
		t.Errorf("scam button = %#v", got.Components[0].Components[0])
	}

	got = IncludeBorderwallVerifyButton(got, "https://example.test/verify")
	if len(got.Components[0].Components) != 2 {
		t.Fatalf("button count = %d, want 2", len(got.Components[0].Components))
	}
	verifyButton := got.Components[0].Components[1]
	if verifyButton.Label != "Verify" || verifyButton.URL != "https://example.test/verify" {
		t.Errorf("verification button = %#v", verifyButton)
	}
}
