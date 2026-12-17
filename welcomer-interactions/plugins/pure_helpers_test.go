package plugins

import (
	"strings"
	"testing"

	"github.com/WelcomerTeam/Discord/discord"
	"github.com/WelcomerTeam/Welcomer/welcomer-core"
	"github.com/WelcomerTeam/Welcomer/welcomer-core/database"
)

func TestGiveawayPureHelpers(t *testing.T) {
	if hasAnyRoles([]discord.Snowflake{1, 2}, []discord.Snowflake{2, 3}) != true {
		t.Error("hasAnyRoles() failed to find an intersection")
	}
	if hasAnyRoles([]discord.Snowflake{1}, []discord.Snowflake{2}) {
		t.Error("hasAnyRoles() found an absent role")
	}
	if got, want := joinRolesList([]discord.Snowflake{1, 2}), "<@&1>, <@&2>"; got != want {
		t.Errorf("joinRolesList() = %q, want %q", got, want)
	}
	if got := joinRolesList(nil); got != "" {
		t.Errorf("joinRolesList(nil) = %q, want empty", got)
	}

	prizes := []welcomer.GiveawayPrize{{Count: 2, Title: "One"}, {Count: 1, Title: "Two"}}
	if got, want := getGiveawayPrizesAsString(prizes), "**2** x **One**\n**1** x **Two**\n"; got != want {
		t.Errorf("getGiveawayPrizesAsString() = %q, want %q", got, want)
	}
	if got := getGiveawayPrizesAsString(nil); got != "No Prizes Configured" {
		t.Errorf("getGiveawayPrizesAsString(nil) = %q", got)
	}
	if got, want := formatGiveawayPrizesAsString(prizes), "2x One\n1x Two"; got != want {
		t.Errorf("formatGiveawayPrizesAsString() = %q, want %q", got, want)
	}
	if got := formatGiveawayPrizesAsString(nil); got != "" {
		t.Errorf("formatGiveawayPrizesAsString(nil) = %q, want empty", got)
	}
}

func TestPollPureHelpers(t *testing.T) {
	oldIDs := sectionEmojiIDs
	sectionEmojiIDs = [][]string{{"one", "two", "three", "four"}, {"group", "first"}, {"end-one", "end-two", "end-three", "end-four"}}
	t.Cleanup(func() { sectionEmojiIDs = oldIDs })

	if got := formatDecimal(100); got != "100" {
		t.Errorf("formatDecimal(100) = %q, want 100", got)
	}
	if got := formatDecimal(12.34); got != "12.3" {
		t.Errorf("formatDecimal(12.34) = %q, want 12.3", got)
	}
	if got := formatDecimal(0); got != "0" {
		t.Errorf("formatDecimal(0) = %q, want 0", got)
	}

	if got, want := getPollAnswersAsString([]string{"yes", "no"}), "- yes\n- no\n"; got != want {
		t.Errorf("getPollAnswersAsString() = %q, want %q", got, want)
	}
	if got := getPollAnswersAsString(nil); got != "No Answers Configured" {
		t.Errorf("getPollAnswersAsString(nil) = %q", got)
	}
	if got, want := getPollResultsMinimal(&database.GuildPolls{}, []string{"yes", "no"}, []int{1, 0}), "**Votes:**\n- yes\n- no\n"; got != want {
		t.Errorf("getPollResultsMinimal() = %q, want %q", got, want)
	}
	if got, want := getEmojiCombination(10, 10), "<:_:four>"; got != want {
		t.Errorf("getEmojiCombination() = %q, want %q", got, want)
	}
	if got := getEmojiCombination(0, 10); got != "" {
		t.Errorf("getEmojiCombination(zero) = %q, want empty", got)
	}

	results := getPollResultString(&database.GuildPolls{}, []string{"yes", "no"}, []int{3, 1}, true)
	for _, expected := range []string{"**yes**", "75%", "no", "25%", "vote"} {
		if !strings.Contains(results, expected) {
			t.Errorf("getPollResultString() = %q, missing %q", results, expected)
		}
	}
	if strings.Contains(results, "**no**") {
		t.Errorf("non-winning answer should not be bold: %q", results)
	}
}

func TestEasterAndPridePureHelpers(t *testing.T) {
	if len(EasterEggs) == 0 {
		t.Fatal("expected built-in Easter egg data")
	}
	first := EasterEggs[0]
	if got, ok := getEggByID(first.ID); !ok || got.ID != first.ID {
		t.Errorf("getEggByID(%q) = (%#v, %t)", first.ID, got, ok)
	}
	if _, ok := getEggByID("missing"); ok {
		t.Error("getEggByID found a missing ID")
	}

	for _, test := range []struct {
		rarity int
		want   string
		isEpic bool
	}{
		{rarity: RarityCommon, want: "Common"},
		{rarity: RarityRare, want: "Rare"},
		{rarity: RarityEpic, want: "Epic", isEpic: true},
		{rarity: RarityLegendary, want: "Legendary"},
		{rarity: RarityMythic, want: "Mythic"},
		{rarity: -1, want: "Unknown Rarity"},
	} {
		got, isEpic := getRarityString(test.rarity)
		if got != test.want || isEpic != test.isEpic {
			t.Errorf("getRarityString(%d) = (%q, %t), want (%q, %t)", test.rarity, got, isEpic, test.want, test.isEpic)
		}
	}

	if got, want := toTitleCase("rainbow-inclusive  BI"), "Rainbow Inclusive Bi"; got != want {
		t.Errorf("toTitleCase() = %q, want %q", got, want)
	}
	if got, want := toTitleCase("  gender-fluid  "), "Gender Fluid"; got != want {
		t.Errorf("toTitleCase() = %q, want %q", got, want)
	}
}
