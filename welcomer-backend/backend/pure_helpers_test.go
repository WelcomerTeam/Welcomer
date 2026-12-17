package backend

import (
	"testing"
	"time"

	discord "github.com/WelcomerTeam/Discord/discord"
	"github.com/WelcomerTeam/Welcomer/welcomer-core"
	"github.com/WelcomerTeam/Welcomer/welcomer-core/database"
	"github.com/plutov/paypal/v4"
)

func TestIsSafeLocalRedirect(t *testing.T) {
	tests := []struct {
		target string
		want   bool
	}{
		{target: "/", want: true},
		{target: "/settings?tab=profile", want: true},
		{target: "/a/%2e%2e/b", want: true},
		{target: ""},
		{target: "https://example.com"},
		{target: "//example.com"},
		{target: "/\\example.com"},
		{target: "/line\nbreak"},
		{target: "/%ZZ"},
		{target: "relative/path"},
		{target: "///example.com"},
		{target: "https:opaque"},
	}

	for _, test := range tests {
		t.Run(test.target, func(t *testing.T) {
			if got := isSafeLocalRedirect(test.target); got != test.want {
				t.Errorf("isSafeLocalRedirect(%q) = %t, want %t", test.target, got, test.want)
			}
		})
	}
}

func TestIsRef(t *testing.T) {
	tests := []struct {
		input     string
		wantRef   bool
		wantValue string
	}{
		{input: CustomBuilderReferencePrefix + "artifact-id", wantRef: true, wantValue: "artifact-id"},
		{input: "plain-value"},
		{input: CustomBuilderReferencePrefix, wantRef: true, wantValue: ""},
	}
	for _, test := range tests {
		if got, value := isRef(test.input); got != test.wantRef || value != test.wantValue {
			t.Errorf("isRef(%q) = (%t, %q), want (%t, %q)", test.input, got, value, test.wantRef, test.wantValue)
		}
	}
}

func TestTimeMapToDatasetItems(t *testing.T) {
	first := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
	second := first.Add(time.Hour)

	got := TimeMapToDatasetItems(map[time.Time]int{second: 2, first: 1})
	if len(got) != 2 || got[0].Key != first.Format(time.RFC3339) ||
		got[0].Value != 1 || got[1].Key != second.Format(time.RFC3339) || got[1].Value != 2 {
		t.Errorf("TimeMapToDatasetItems() = %#v, want sorted items", got)
	}
	if got := TimeMapToDatasetItems(nil); len(got) != 0 {
		t.Errorf("TimeMapToDatasetItems(nil) = %#v, want empty", got)
	}
}

func TestGuildResponseConversions(t *testing.T) {
	guild := &discord.Guild{
		ID:              42,
		Name:            "guild",
		Icon:            "icon",
		IconHash:        "hash",
		Splash:          "splash",
		DiscoverySplash: "discovery",
		Description:     "description",
		Banner:          "banner",
	}
	minimal := GuildToMinimal(guild)
	if minimal.ID != 42 || minimal.Name != "guild" || minimal.Icon != "icon" ||
		minimal.IconHash != "hash" || minimal.Splash != "splash" ||
		minimal.DiscoverySplash != "discovery" || minimal.Description != "description" ||
		minimal.Banner != "banner" {
		t.Errorf("GuildToMinimal() = %#v", minimal)
	}

	channels := ChannelsToMinimal([]discord.Channel{{ID: 1, Name: "text", Position: 3}})
	if len(channels) != 1 || channels[0].ID != 1 || channels[0].Name != "text" || channels[0].Position != 3 {
		t.Errorf("ChannelsToMinimal() = %#v", channels)
	}
	roles := RolesToMinimal([]discord.Role{{ID: 2, Name: "role", Position: 4}})
	if len(roles) != 1 || roles[0].ID != 2 || roles[0].Name != "role" || roles[0].IsAssignable || roles[0].IsElevated {
		t.Errorf("RolesToMinimal() = %#v", roles)
	}
	emojis := EmojisToMinimal([]discord.Emoji{{ID: 3, Name: "emoji", Managed: true, Animated: true, Available: true}})
	if len(emojis) != 1 || emojis[0].ID != 3 || emojis[0].Name != "emoji" ||
		!emojis[0].Managed || !emojis[0].Animated || !emojis[0].Available {
		t.Errorf("EmojisToMinimal() = %#v", emojis)
	}

	if got := SessionUserToMinimal(&SessionUser{ID: 8, Username: "user"}); got.ID != 8 ||
		got.Username != "user" || got.GlobalName != "user" {
		t.Errorf("SessionUserToMinimal() = %#v", got)
	}
	if got := SessionUserToMinimal(&SessionUser{Username: "user", GlobalName: "global"}); got.GlobalName != "global" {
		t.Errorf("SessionUserToMinimal() did not preserve global name: %#v", got)
	}
}

func TestCoreFeatureHelpers(t *testing.T) {
	if !welcomer.IsWelcomerProMembership(database.MembershipTypeWelcomerPro) ||
		!welcomer.IsWelcomerProMembership(database.MembershipTypeLegacyWelcomerPro) ||
		welcomer.IsWelcomerProMembership(database.MembershipTypeCustomBackgrounds) {
		t.Error("IsWelcomerProMembership() returned unexpected result")
	}
	if !welcomer.IsCustomBackgroundsMembership(database.MembershipTypeCustomBackgrounds) ||
		!welcomer.IsCustomBackgroundsMembership(database.MembershipTypeLegacyCustomBackgrounds) ||
		welcomer.IsCustomBackgroundsMembership(database.MembershipTypeWelcomerPro) {
		t.Error("IsCustomBackgroundsMembership() returned unexpected result")
	}
}

func TestBillingAndAnalyticsHelpers(t *testing.T) {
	if got := getAvailableCurrencies(welcomer.IPIntelResponse{}); len(got) != len(welcomer.GlobalCurrencies) {
		t.Errorf("getAvailableCurrencies() returned %d currencies, want %d", len(got), len(welcomer.GlobalCurrencies))
	}
	for country, want := range map[string]welcomer.Currency{
		"GB": welcomer.CurrencyGBP,
		"DE": welcomer.CurrencyEUR,
		"US": welcomer.CurrencyUSD,
	} {
		if got := getDefaultCurrency(welcomer.IPIntelResponse{Country: country}); got != want {
			t.Errorf("getDefaultCurrency(%q) = %q, want %q", country, got, want)
		}
	}

	for _, test := range []struct {
		input string
		want  int
	}{
		{input: "12.5", want: 12},
		{input: "invalid"},
		{input: ""},
	} {
		if got := getMajor(test.input); got != test.want {
			t.Errorf("getMajor(%q) = %d, want %d", test.input, got, test.want)
		}
	}

	now := time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC)
	for _, test := range []struct {
		duration time.Duration
		want     datePeriod
	}{
		{duration: 7 * 24 * time.Hour, want: datePeriodHour},
		{duration: 7*24*time.Hour + time.Second, want: datePeriodDay},
		{duration: 180*24*time.Hour + time.Second, want: datePeriodMonth},
	} {
		if got := getGroupingPeriod(now, now.Add(test.duration)); got != test.want {
			t.Errorf("getGroupingPeriod(%s) = %q, want %q", test.duration, got, test.want)
		}
	}

	value := floatPointer(4.5)
	if value == nil || *value != 4.5 {
		t.Errorf("floatPointer() = %v, want pointer to 4.5", value)
	}

	links := []paypal.Link{{Rel: "self", Href: "https://example.com/self"}, {Rel: "approve", Href: "https://example.com/approve"}}
	if got := getLinkNamed(links, "approve"); got != "https://example.com/approve" {
		t.Errorf("getLinkNamed() = %q", got)
	}
	if got := getLinkNamed(links, "missing"); got != "" {
		t.Errorf("getLinkNamed(missing) = %q, want empty", got)
	}
}
