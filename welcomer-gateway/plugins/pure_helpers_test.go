package plugins

import (
	"image/color"
	"testing"

	discord "github.com/WelcomerTeam/Discord/discord"
	"github.com/WelcomerTeam/Welcomer/welcomer-core"
	"github.com/WelcomerTeam/Welcomer/welcomer-core/database"
	"github.com/jackc/pgtype"
)

func TestHasInviteVariable(t *testing.T) {
	textSettings := &database.GetWelcomerTextGuildSettingsRow{
		ToggleEnabled: true,
		MessageFormat: pgtype.JSONB{Bytes: []byte("hello {{Invite.Code}}")},
	}
	imageSettings := &database.GuildSettingsWelcomerImages{}
	dmSettings := &database.GetWelcomerDMsGuildSettingsRow{}
	if !HasInviteVariable(textSettings, imageSettings, dmSettings) {
		t.Error("enabled text invite variable was not detected")
	}

	textSettings.ToggleEnabled = false
	dmSettings.ToggleEnabled = true
	dmSettings.ToggleUseTextFormat = false
	dmSettings.MessageFormat = pgtype.JSONB{Bytes: []byte("{{Invite.URL}}")}
	if !HasInviteVariable(textSettings, imageSettings, dmSettings) {
		t.Error("enabled custom DM invite variable was not detected")
	}

	dmSettings.ToggleEnabled = false
	imageSettings.ToggleEnabled = true
	imageSettings.ImageMessage = "Join {{Invite.Code}}"
	if !HasInviteVariable(textSettings, imageSettings, dmSettings) {
		t.Error("enabled image invite variable was not detected")
	}

	imageSettings.ToggleEnabled = false
	if HasInviteVariable(textSettings, imageSettings, dmSettings) {
		t.Error("disabled invite settings should not be detected")
	}
}

func TestTryParseColourAsInt64(t *testing.T) {
	if got, want := tryParseColourAsInt64("#11223344", nil), int64(0x44112233); got != want {
		t.Errorf("tryParseColourAsInt64(valid) = %#x, want %#x", got, want)
	}
	fallback := &color.RGBA{R: 1, G: 2, B: 3, A: 4}
	if got, want := tryParseColourAsInt64("invalid", fallback), int64(0x04010203); got != want {
		t.Errorf("tryParseColourAsInt64(invalid) = %#x, want %#x", got, want)
	}
}

func TestTimeRoleDedupeKeys(t *testing.T) {
	if got, want := buildDedupeKey("join", discord.Snowflake(42)), "join:42"; got != want {
		t.Errorf("buildDedupeKey() = %q, want %q", got, want)
	}
	if got, want := buildDedupeKey2("role", discord.Snowflake(10), discord.Snowflake(20)), "role:10:20"; got != want {
		t.Errorf("buildDedupeKey2() = %q, want %q", got, want)
	}
}

func TestFormatDecimal(t *testing.T) {
	tests := []struct {
		value float64
		want  string
	}{
		{value: 10, want: "10"},
		{value: 12.34, want: "12.3"},
		{value: 0.06, want: "0.1"},
		{value: 0, want: "0"},
	}
	for _, test := range tests {
		if got := formatDecimal(test.value); got != test.want {
			t.Errorf("formatDecimal(%v) = %q, want %q", test.value, got, test.want)
		}
	}
}

func TestMembershipClassification(t *testing.T) {
	if !welcomer.IsWelcomerProMembership(database.MembershipTypeWelcomerPro) ||
		welcomer.IsWelcomerProMembership(database.MembershipTypeCustomBackgrounds) {
		t.Error("IsWelcomerProMembership() returned unexpected result")
	}
}

func TestTempChannelNameHelpers(t *testing.T) {
	cog := &TempChannelsCog{}
	member := &discord.GuildMember{User: &discord.User{ID: 42, Username: "user"}}
	name := cog.formatChannelName(member)
	if !cog.isTempChannel(name) || cog.isTempChannel("general") {
		t.Errorf("temp channel name helper rejected %q or accepted a regular channel", name)
	}
}

func TestSecureRandomInt(t *testing.T) {
	got, err := secureRandomInt(1)
	if err != nil || got != 0 {
		t.Errorf("secureRandomInt(1) = (%d, %v), want (0, nil)", got, err)
	}
	got, err = secureRandomInt(7)
	if err != nil || got < 0 || got >= 7 {
		t.Errorf("secureRandomInt(7) = (%d, %v), want value in [0, 7)", got, err)
	}
	if _, err := secureRandomInt(0); err == nil {
		t.Error("secureRandomInt(0) succeeded")
	}
}
