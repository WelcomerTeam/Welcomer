package backend

import (
	"database/sql"
	"reflect"
	"testing"

	"github.com/WelcomerTeam/Welcomer/welcomer-core"
	"github.com/WelcomerTeam/Welcomer/welcomer-core/database"
)

func TestGuildSettingsPureConversions(t *testing.T) {
	t.Run("rules", func(t *testing.T) {
		partial := GuildSettingsRulesSettingsToPartial(&database.GetRulesGuildSettingsRow{
			ToggleEnabled:    true,
			ToggleDmsEnabled: true,
			Rules:            []string{"one", "two"},
		})
		if !partial.ToggleEnabled || !partial.ToggleDmsEnabled || !reflect.DeepEqual(partial.Rules, []string{"one", "two"}) {
			t.Fatalf("GuildSettingsRulesSettingsToPartial() = %#v", partial)
		}
		converted := PartialToGuildSettingsRulesSettings(10, partial)
		if converted.GuildID != 10 || !converted.ToggleEnabled || !converted.ToggleDmsEnabled ||
			!reflect.DeepEqual(converted.Rules, partial.Rules) {
			t.Errorf("PartialToGuildSettingsRulesSettings() = %#v", converted)
		}
		if got := GuildSettingsRulesSettingsToPartial(&database.GetRulesGuildSettingsRow{}).Rules; got == nil || len(got) != 0 {
			t.Errorf("empty rules should be a non-nil empty slice, got %#v", got)
		}
	})

	t.Run("leaver", func(t *testing.T) {
		input := database.GuildSettingsLeaver{
			ToggleEnabled:            true,
			Channel:                  42,
			MessageFormat:            welcomer.StringToJSONB(`{"content":"bye"}`),
			AutoDeleteLeaverMessages: true,
			LeaverMessageLifetime:    30,
		}
		partial := GuildSettingsLeaverSettingsToPartial(input)
		if partial.Channel == nil || *partial.Channel != "42" || partial.MessageFormat != `{"content":"bye"}` ||
			!partial.ToggleEnabled || !partial.AutoDeleteLeaverMessages || partial.LeaverMessageLifetime != 30 {
			t.Fatalf("GuildSettingsLeaverSettingsToPartial() = %#v", partial)
		}
		converted := PartialToGuildSettingsLeaverSettings(10, partial)
		if converted.GuildID != 10 || converted.Channel != 42 ||
			string(converted.MessageFormat.Bytes) != string(input.MessageFormat.Bytes) {
			t.Errorf("PartialToGuildSettingsLeaverSettings() = %#v", converted)
		}
	})

	t.Run("autoroles", func(t *testing.T) {
		partial := GuildSettingsAutoRolesSettingsToPartial(&database.GuildSettingsAutoroles{
			ToggleEnabled: true,
			Roles:         []int64{5, 6},
		})
		if !partial.ToggleEnabled || !reflect.DeepEqual(partial.Roles, []string{"5", "6"}) {
			t.Fatalf("GuildSettingsAutoRolesSettingsToPartial() = %#v", partial)
		}
		converted := PartialToGuildSettingsAutoRolesSettings(11, partial)
		if converted.GuildID != 11 || !converted.ToggleEnabled || !reflect.DeepEqual(converted.Roles, []int64{5, 6}) {
			t.Errorf("PartialToGuildSettingsAutoRolesSettings() = %#v", converted)
		}
	})

	t.Run("free roles", func(t *testing.T) {
		partial := GuildSettingsFreeRolesSettingsToPartial(&database.GuildSettingsFreeroles{
			ToggleEnabled: true,
			Roles:         []int64{7, 8},
		})
		if !partial.ToggleEnabled || !reflect.DeepEqual(partial.Roles, []string{"7", "8"}) {
			t.Fatalf("GuildSettingsFreeRolesSettingsToPartial() = %#v", partial)
		}
		converted := PartialToGuildSettingsFreeRolesSettings(18, partial)
		if converted.GuildID != 18 || !converted.ToggleEnabled || !reflect.DeepEqual(converted.Roles, []int64{7, 8}) {
			t.Errorf("PartialToGuildSettingsFreeRolesSettings() = %#v", converted)
		}
	})

	t.Run("temp channels", func(t *testing.T) {
		partial := GuildSettingsTempChannelsSettingsToPartial(&database.GuildSettingsTempchannels{
			ToggleEnabled:    true,
			ToggleAutopurge:  true,
			ChannelLobby:     20,
			ChannelCategory:  30,
			DefaultUserCount: 4,
		})
		if partial.ChannelLobby == nil || *partial.ChannelLobby != "20" ||
			partial.ChannelCategory == nil || *partial.ChannelCategory != "30" ||
			!partial.ToggleEnabled || !partial.ToggleAutopurge || partial.DefaultUserCount != 4 {
			t.Fatalf("GuildSettingsTempChannelsSettingsToPartial() = %#v", partial)
		}
		converted := PartialToGuildSettingsTempChannelsSettings(12, partial)
		if converted.GuildID != 12 || converted.ChannelLobby != 20 || converted.ChannelCategory != 30 ||
			!converted.ToggleEnabled || !converted.ToggleAutopurge || converted.DefaultUserCount != 4 {
			t.Errorf("PartialToGuildSettingsTempChannelsSettings() = %#v", converted)
		}
	})

	t.Run("guild settings", func(t *testing.T) {
		input := &database.Guilds{
			EmbedColour:      123,
			SiteSplashUrl:    "splash",
			SiteStaffVisible: true,
			SiteGuildVisible: true,
			SiteAllowInvites: true,
			MemberCount:      99,
			NumberLocale:     sql.NullInt32{Int32: int32(database.NumberLocaleCommas), Valid: true},
		}
		partial := GuildSettingsToPartial(input)
		if partial.EmbedColour != 123 || partial.SiteSplashUrl != "splash" ||
			!partial.SiteStaffVisible || !partial.SiteGuildVisible || !partial.SiteAllowInvites ||
			partial.MemberCount != 99 || partial.NumberLocale != "commas" {
			t.Fatalf("GuildSettingsToPartial() = %#v", partial)
		}
		converted := PartialToGuildSettings(13, partial)
		if converted.GuildID != 13 || converted.EmbedColour != 123 || converted.SiteSplashUrl != "splash" ||
			!converted.SiteStaffVisible || !converted.SiteGuildVisible || !converted.SiteAllowInvites ||
			!converted.NumberLocale.Valid || converted.NumberLocale.Int32 != int32(database.NumberLocaleCommas) {
			t.Errorf("PartialToGuildSettings() = %#v", converted)
		}
		if err := MustParseGuildSettingsSettings(partial); err != nil {
			t.Errorf("MustParseGuildSettingsSettings(valid) = %v", err)
		}
	})
}

func TestRemainingPureSettingsConversions(t *testing.T) {
	timeRoles := GuildSettingsTimeRolesSettingsToPartial(&database.GuildSettingsTimeroles{ToggleEnabled: true})
	if !timeRoles.ToggleEnabled || timeRoles.Roles == nil {
		t.Fatalf("GuildSettingsTimeRolesSettingsToPartial() = %#v", timeRoles)
	}
	convertedTimeRoles := PartialToGuildSettingsTimeRolesSettings(14, timeRoles)
	if convertedTimeRoles.GuildID != 14 || !convertedTimeRoles.ToggleEnabled {
		t.Errorf("PartialToGuildSettingsTimeRolesSettings() = %#v", convertedTimeRoles)
	}

	borderwall := GuildSettingsBorderwallSettingsToPartial(database.GetBorderwallGuildSettingsRow{})
	if borderwall.RolesOnJoin == nil || borderwall.RolesOnVerify == nil {
		t.Fatalf("empty borderwall role lists should be non-nil: %#v", borderwall)
	}
	convertedBorderwall := PartialToGuildSettingsBorderwallSettings(15, borderwall)
	if convertedBorderwall.GuildID != 15 {
		t.Errorf("PartialToGuildSettingsBorderwallSettings() = %#v", convertedBorderwall)
	}

	reactionRole := GuildSettingsReactionRoleToPartial(&database.GuildSettingsReactionRoles{})
	convertedReactionRole := PartialToGuildSettingsReactionRole(16, &reactionRole)
	if convertedReactionRole.GuildID != 16 {
		t.Errorf("PartialToGuildSettingsReactionRole() = %#v", convertedReactionRole)
	}
	reactionRoles := GuildSettingsReactionRolesSettingsToPartial(nil)
	if reactionRoles.ReactionRoles == nil {
		t.Fatal("GuildSettingsReactionRolesSettingsToPartial(nil) returned nil roles")
	}
	if converted := PartialToGuildSettingsReactionRolesSettings(16, reactionRoles); converted == nil {
		t.Error("PartialToGuildSettingsReactionRolesSettings() returned nil")
	}

	partialWelcomer := GuildSettingsWelcomerSettingsToPartial(
		database.GuildSettingsWelcomer{},
		database.GetWelcomerTextGuildSettingsRow{},
		database.GuildSettingsWelcomerImages{},
		database.GetWelcomerDMsGuildSettingsRow{},
		nil,
	)
	if partialWelcomer.Config == nil || partialWelcomer.Text == nil ||
		partialWelcomer.Images == nil || partialWelcomer.DMs == nil {
		t.Fatalf("GuildSettingsWelcomerSettingsToPartial() returned incomplete settings: %#v", partialWelcomer)
	}
	config, text, images, dms := PartialToGuildSettingsWelcomerSettings(17, partialWelcomer)
	if config.GuildID != 17 || text.GuildID != 17 || images.GuildID != 17 || dms.GuildID != 17 {
		t.Errorf("PartialToGuildSettingsWelcomerSettings() returned wrong guild IDs")
	}
	customBuilder := GuildSettingsWelcomerSettingsToPartialCustomBuilderDataOnly(
		database.GuildSettingsWelcomerImages{UseCustomBuilder: true},
		map[string]string{"ref": "asset"},
	)
	if !customBuilder.UseCustomBuilder || customBuilder.References["ref"] != "asset" {
		t.Errorf("GuildSettingsWelcomerSettingsToPartialCustomBuilderDataOnly() = %#v", customBuilder)
	}
}
