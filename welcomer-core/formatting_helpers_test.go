package welcomer

import (
	"strings"
	"testing"
	"time"

	"github.com/WelcomerTeam/Discord/discord"
)

func TestFormattingAssertions(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{name: "exact length succeeds", err: AssertLength("fn", 1, "x")},
		{name: "exact length rejects mismatch", err: AssertLength("fn", 2, "x"), want: "fn takes 2 argument(s) but 1 was given"},
		{name: "maximum length succeeds", err: AssertMaxLength("fn", 1, "x")},
		{name: "maximum length rejects overflow", err: AssertMaxLength("fn", 1, "x", "y"), want: "fn takes up to 1 argument(s) but 2 was given"},
		{name: "minimum length succeeds", err: AssertMinLength("fn", 1, "x")},
		{name: "minimum length rejects insufficient arguments", err: AssertMinLength("fn", 2, "x"), want: "fn takes at least 2 argument(s) but 1 was given"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.want == "" && test.err != nil {
				t.Fatalf("unexpected error: %v", test.err)
			}
			if test.want != "" && (test.err == nil || test.err.Error() != test.want) {
				t.Errorf("error = %v, want %q", test.err, test.want)
			}
		})
	}
}

func TestDiscordDisplayFormatting(t *testing.T) {
	guild := &discord.Guild{ID: 42, Icon: "static", Splash: "splash", Banner: "banner"}
	if got := getGuildIcon(guild); !strings.Contains(got, "42/static") {
		t.Errorf("getGuildIcon() = %q, want guild and icon IDs", got)
	}
	guild.Icon = "a_animated"
	if got := getGuildIcon(guild); !strings.Contains(got, "42/a_animated") {
		t.Errorf("animated getGuildIcon() = %q, want guild and animated icon IDs", got)
	}
	if got := getGuildIcon(&discord.Guild{}); got != "" {
		t.Errorf("getGuildIcon(empty) = %q, want empty", got)
	}
	if got := getGuildSplash(guild); !strings.Contains(got, "42/splash") {
		t.Errorf("getGuildSplash() = %q, want guild and splash IDs", got)
	}
	if got := getGuildSplash(&discord.Guild{}); got != "" {
		t.Errorf("getGuildSplash(empty) = %q, want empty", got)
	}
	if got := getGuildBanner(guild); !strings.Contains(got, "42/banner") {
		t.Errorf("getGuildBanner() = %q, want guild and banner IDs", got)
	}
	if got := getGuildBanner(&discord.Guild{}); got != "" {
		t.Errorf("getGuildBanner(empty) = %q, want empty", got)
	}

	user := &discord.User{ID: 123, Avatar: "avatar"}
	if got, want := GetUserAvatar(user), discord.EndpointCDN+discord.EndpointUserAvatar(user.ID.String(), user.Avatar); got != want {
		t.Errorf("static avatar = %q, want %q", got, want)
	}
	user.Avatar = "a_animated"
	if got, want := GetUserAvatar(user), discord.EndpointCDN+discord.EndpointCDNIcons+user.ID.String()+"/a_animated.webp?animated=true"; got != want {
		t.Errorf("animated avatar = %q, want %q", got, want)
	}
	user.Avatar = ""
	if got, want := GetUserAvatar(user), discord.EndpointCDN+discord.EndpointDefaultUserAvatar("0"); got != want {
		t.Errorf("new-format default avatar = %q, want %q", got, want)
	}
	user.Discriminator = "7"
	if got, want := GetUserAvatar(user), discord.EndpointCDN+discord.EndpointDefaultUserAvatar("2"); got != want {
		t.Errorf("legacy default avatar = %q, want %q", got, want)
	}
	user.Discriminator = "invalid"
	if got, want := GetUserAvatar(user), discord.EndpointCDN+discord.EndpointDefaultUserAvatar("0"); got != want {
		t.Errorf("invalid legacy discriminator avatar = %q, want %q", got, want)
	}

	if got := GetUserDisplayName(nil); got != "" {
		t.Errorf("GetUserDisplayName(nil) = %q, want empty", got)
	}
	if got := GetUserDisplayName(&discord.User{Username: "name", GlobalName: "global", Discriminator: "1"}); got != "global" {
		t.Errorf("global display name = %q, want global", got)
	}
	if got := GetUserDisplayName(&discord.User{Username: "name", Discriminator: "1234"}); got != "name#1234" {
		t.Errorf("legacy display name = %q, want name#1234", got)
	}
	if got := GetUserDisplayName(&discord.User{Username: "name", Discriminator: "0"}); got != "name" {
		t.Errorf("modern display name = %q, want name", got)
	}
	if got := GetGuildMemberDisplayName(&discord.GuildMember{Nick: "nickname", User: &discord.User{Username: "name"}}); got != "nickname" {
		t.Errorf("nickname display name = %q, want nickname", got)
	}
	if got := GetGuildMemberDisplayName(&discord.GuildMember{User: &discord.User{Username: "name"}}); got != "name" {
		t.Errorf("fallback display name = %q, want name", got)
	}
}

func TestStubDisplayAndRelativeTime(t *testing.T) {
	if got := (StubUser{GlobalName: "global", Username: "user"}).String(); got != "global" {
		t.Errorf("StubUser global name = %q, want global", got)
	}
	if got := (StubUser{Username: "user", Discriminator: "1234"}).String(); got != "user#1234" {
		t.Errorf("StubUser legacy name = %q, want user#1234", got)
	}
	if got := (StubUser{Username: "user", Discriminator: "0"}).String(); got != "user" {
		t.Errorf("StubUser modern name = %q, want user", got)
	}
	if got := (StubGuild{Name: "guild"}).String(); got != "guild" {
		t.Errorf("StubGuild.String() = %q, want guild", got)
	}

	stamp := time.Date(2024, time.January, 2, 3, 4, 5, 0, time.UTC)
	stubTime := NewStubTime(stamp, true)
	if !stubTime.Time.Equal(stamp) || !stubTime.UseDiscordFormat {
		t.Errorf("NewStubTime() = %#v, want supplied time and Discord format", stubTime)
	}
	if got, want := stubTime.Relative(), "<t:1704164645:R>"; got != want {
		t.Errorf("StubTime.Relative() = %q, want %q", got, want)
	}
}
