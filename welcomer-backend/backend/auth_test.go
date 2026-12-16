package backend

import (
	"testing"
	"time"

	discord "github.com/WelcomerTeam/Discord/discord"
)

func TestShouldRefreshGuildPermissions(t *testing.T) {
	now := time.Date(2026, time.December, 16, 21, 0, 0, 0, time.UTC)

	tests := []struct {
		name          string
		lastRequested time.Time
		wantToRefresh bool
	}{
		{
			name:          "exactly five minutes uses cache",
			lastRequested: now.Add(-GuildPermissionsRefreshFrequency),
			wantToRefresh: false,
		},
		{
			name:          "older than five minutes refreshes",
			lastRequested: now.Add(-GuildPermissionsRefreshFrequency - time.Nanosecond),
			wantToRefresh: true,
		},
		{
			name:          "missing timestamp refreshes",
			lastRequested: time.Time{},
			wantToRefresh: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := shouldRefreshGuildPermissions(test.lastRequested, now); got != test.wantToRefresh {
				t.Errorf("shouldRefreshGuildPermissions() = %t, want %t", got, test.wantToRefresh)
			}
		})
	}
}

func TestUserHasElevationUsesProvidedGuildSnapshot(t *testing.T) {
	guildID := discord.Snowflake(123456789012345678)
	user := SessionUser{
		ID: discord.Snowflake(123456789012345679),
		Guilds: map[discord.Snowflake]*SessionGuild{
			guildID: {ID: guildID, HasElevation: true},
		},
	}

	tests := []struct {
		name   string
		guilds map[discord.Snowflake]*SessionGuild
		want   bool
	}{
		{
			name: "revoked elevation in refreshed snapshot",
			guilds: map[discord.Snowflake]*SessionGuild{
				guildID: {ID: guildID},
			},
			want: false,
		},
		{
			name: "elevation retained in refreshed snapshot",
			guilds: map[discord.Snowflake]*SessionGuild{
				guildID: {ID: guildID, HasElevation: true},
			},
			want: true,
		},
		{
			name:   "guild removed from refreshed snapshot",
			guilds: map[discord.Snowflake]*SessionGuild{},
			want:   false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := userHasElevation(guildID, user, test.guilds); got != test.want {
				t.Errorf("userHasElevation() = %t, want %t", got, test.want)
			}
		})
	}
}
