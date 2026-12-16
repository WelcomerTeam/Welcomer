package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"runtime/debug"
	"time"

	"github.com/WelcomerTeam/Discord/discord"
	"github.com/WelcomerTeam/Welcomer/welcomer-core"
	"github.com/WelcomerTeam/Welcomer/welcomer-core/database"
	_ "github.com/joho/godotenv/autoload"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var (
	from = time.Now().AddDate(-2, 0, 0) // 2 years ago
	to   = time.Now().AddDate(0, -2, 7) // 2 month, 7 days ago

	removableForAllTypes []database.ScienceGuildEventType = []database.ScienceGuildEventType{
		database.ScienceGuildEventTypeUserLeftMessage,
	}

	removableForNonDonatorsType []database.ScienceGuildEventType = []database.ScienceGuildEventType{
		database.ScienceGuildEventTypeUserJoin,
		database.ScienceGuildEventTypeUserLeave,
		database.ScienceGuildEventTypeUserWelcomed,
		database.ScienceGuildEventTypeTimeRoleGiven,
		database.ScienceGuildEventTypeBorderwallChallenge,
		database.ScienceGuildEventTypeBorderwallCompleted,
		database.ScienceGuildEventTypeTempChannelCreated,
		database.ScienceGuildEventTypeMembershipReceived,
		database.ScienceGuildEventTypeMembershipRemoved,
		database.ScienceGuildEventTypeWelcomeMessageRemoved,
		database.ScienceGuildEventTypeLeaverMessageRemoved,
		database.ScienceGuildEventTypeReactionRoleGiven,
		database.ScienceGuildEventTypeReactionRoleRemoved,
		database.ScienceGuildEventTypeGiveawayCreated,
		database.ScienceGuildEventTypeGiveawayStarted,
		database.ScienceGuildEventTypeGiveawayEnded,
		database.ScienceGuildEventTypePollCreated,
		database.ScienceGuildEventTypePollStarted,
		database.ScienceGuildEventTypePollEnded,
		database.ScienceGuildEventTypeAutoRoleGiven,
		database.ScienceGuildEventTypeFreeRoleGiven,
	}
)

func main() {
	var err error

	loggingLevel := flag.String("level", os.Getenv("LOGGING_LEVEL"), "Logging level")

	postgresURL := flag.String("postgresURL", os.Getenv("POSTGRES_URL"), "Postgres connection URL")
	sandwichGRPCHost := flag.String(
		"sandwichGRPCHost",
		os.Getenv("SANDWICH_GRPC_HOST"),
		"GRPC Address for the Sandwich Daemon service",
	)

	webhookUrl := flag.String(
		"webhookUrl",
		os.Getenv("JOB_WEBHOOK_URL"),
		"Webhook URL for logging",
	)

	flag.Parse()

	ctx, cancel := context.WithCancel(context.Background())

	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic:", r)
			println(string(debug.Stack()))

			err = welcomer.SendWebhookMessage(ctx, *webhookUrl, discord.WebhookMessageParams{
				Content: "<@143090142360371200>",
				Embeds: []discord.Embed{
					{
						Title:       "Cleanup Database Job",
						Description: fmt.Sprintf("Recovered from panic: %v", r),
						Color:       int32(16760839),
						Timestamp:   new(time.Now()),
					},
				},
			})
			if err != nil {
				welcomer.Logger.Warn().Err(err).Msg("Failed to send webhook message")
			}
		}
	}()

	welcomer.SetupLogger(*loggingLevel)
	welcomer.SetupGRPCConnection(
		*sandwichGRPCHost,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(1024*1024*1024),
		), // Set max message size to 1GB
	)
	welcomer.SetupSandwichClient()
	welcomer.SetupDatabase(ctx, *postgresURL)

	entrypoint(ctx, *webhookUrl)

	if err := welcomer.Queries.UpsertJobCheckpoint(ctx, database.UpsertJobCheckpointParams{
		JobName:         "cleanup-database",
		LastProcessedTs: time.Now().UTC(),
	}); err != nil {
		welcomer.Logger.Error().Err(err).Msg("Failed to upsert job checkpoint")
	}

	cancel()
}

func analyze_tables(ctx context.Context) {
	fullVacuum := true

	welcomer.Logger.Info().
		Msg("Analyzing tables")

	start := time.Now()

	rows, err := welcomer.Pool.Query(
		ctx,
		`SELECT table_name
		FROM information_schema.tables
		WHERE table_schema = 'public'`,
	)
	if err != nil {
		welcomer.Logger.Error().Err(err).Msg("Failed to query tables")
		return
	}
	defer rows.Close()

	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err != nil {
			welcomer.Logger.Error().
				Err(err).
				Msg("Failed to scan table name")
			continue
		}

		welcomer.Logger.Info().Str("table_name", tableName).Msg("Found table")

		start := time.Now()

		_, err := welcomer.Pool.Exec(
			ctx,
			fmt.Sprintf("VACUUM %s %s", welcomer.If(fullVacuum, "FULL ANALYZE", "ANALYZE"), tableName),
		)
		if err != nil {
			welcomer.Logger.Error().
				Err(err).
				Str("table_name", tableName).
				Msg("Failed to analyze table")
		}

		welcomer.Logger.Info().
			Str("table_name", tableName).
			Dur("duration", time.Since(start)).
			Msg("Analyzed table")
	}

	welcomer.Logger.Info().
		Dur("duration", time.Since(start)).
		Msg("Finished analyzing tables")
}

func entrypoint(ctx context.Context, webhookUrl string) {
	// Remove guild_message_counts_hour entries for guilds with no active memberships in the last 30-60 days.

	welcomer.Logger.Info().
		Time("from", from).
		Time("to", to).
		Msg("Starting cleanup")

	start := time.Now()

	command, err := welcomer.Pool.Exec(
		ctx,
		`WITH temp_active_guilds AS (
SELECT DISTINCT guild_id
FROM user_memberships
WHERE status IN (2, 3)
)

DELETE FROM guild_message_counts_hour AS g
WHERE g.hour_ts > $1 AND g.hour_ts < $2
AND NOT EXISTS (
    SELECT 1
    FROM temp_active_guilds AS u
    WHERE u.guild_id = g.guild_id
	);`,
		from,
		to,
	)
	if err != nil {
		welcomer.Logger.Error().Err(err).
			Msg("Failed to query database")
	}

	welcomer.Logger.Info().
		Int64("rows_affected", command.RowsAffected()).
		Dur("duration", time.Since(start)).
		Msg("Deleted guild_message_counts_hour entries")

	start = time.Now()

	// Remove guild_voice_channel_stats entries for guilds with no active memberships in the last 30-60 days.
	command, err = welcomer.Pool.Exec(
		ctx,
		`WITH temp_active_guilds AS (
SELECT DISTINCT guild_id
FROM user_memberships
WHERE status IN (2, 3)
)

DELETE FROM guild_voice_channel_stats AS g
WHERE g.end_ts > $1 AND g.end_ts < $2
AND NOT EXISTS (
    SELECT 1
    FROM temp_active_guilds AS u
    WHERE u.guild_id = g.guild_id
);`,
		from,
		to,
	)
	if err != nil {
		welcomer.Logger.Error().Err(err).
			Msg("Failed to delete guild_voice_channel_stats entries")
	}

	welcomer.Logger.Info().
		Int64("rows_affected", command.RowsAffected()).
		Dur("duration", time.Since(start)).
		Msg("Deleted guild_voice_channel_stats entries")

	for _, removableType := range removableForAllTypes {
		start := time.Now()

		command, err = welcomer.Pool.Exec(
			ctx,
			`DELETE FROM science_guild_events
WHERE event_type = $1
AND created_at > $2 AND created_at < $3`,
			removableType,
			from,
			to,
		)
		if err != nil {
			welcomer.Logger.Error().Err(err).
				Msg("Failed to delete science_guild_events entries")
		}

		welcomer.Logger.Info().
			Int64("rows_affected", command.RowsAffected()).
			Int64("type", int64(removableType)).
			Dur("duration", time.Since(start)).
			Msg("Deleted science_guild_events entries")
	}

	for _, removableType := range removableForNonDonatorsType {
		start := time.Now()

		command, err = welcomer.Pool.Exec(
			ctx,
			`WITH temp_active_guilds AS (
SELECT DISTINCT guild_id
FROM user_memberships
WHERE status IN (2, 3)
)

DELETE FROM science_guild_events
WHERE event_type = $1
AND created_at > $2 AND created_at < $3
AND NOT EXISTS (
    SELECT 1
    FROM temp_active_guilds AS u
    WHERE u.guild_id = science_guild_events.guild_id
);`,
			removableType,
			from,
			to,
		)
		if err != nil {
			welcomer.Logger.Error().Err(err).
				Msg("Failed to delete science_guild_events entries")
		}

		welcomer.Logger.Info().
			Int64("rows_affected", command.RowsAffected()).
			Int64("type", int64(removableType)).
			Dur("duration", time.Since(start)).
			Msg("Deleted science_guild_events entries")
	}

	analyze_tables(ctx)
}
