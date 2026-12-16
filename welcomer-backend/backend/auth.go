package backend

import (
	"context"
	"encoding/gob"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	discord "github.com/WelcomerTeam/Discord/discord"
	"github.com/WelcomerTeam/Welcomer/welcomer-core"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"golang.org/x/oauth2"
)

const (
	StateStringLength                = 16
	GuildPermissionsRefreshFrequency = 10 * time.Minute
)

var DiscordOAuth2Config = &oauth2.Config{
	ClientID:     "",
	ClientSecret: "",
	Endpoint: oauth2.Endpoint{
		AuthURL:   discord.EndpointDiscord + discord.EndpointOAuth2Authorize + "?prompt=none",
		TokenURL:  discord.EndpointDiscord + "/api/v10" + discord.EndpointOAuth2Token,
		AuthStyle: oauth2.AuthStyleInParams,
	},
	RedirectURL: "",
	Scopes:      []string{"identify", "guilds"},
}

var PatreonOAuth2Config = &oauth2.Config{
	ClientID:     "",
	ClientSecret: "",
	Endpoint: oauth2.Endpoint{
		AuthURL:   "https://www.patreon.com/oauth2/authorize",
		TokenURL:  "https://www.patreon.com/api/oauth2/token",
		AuthStyle: oauth2.AuthStyleInParams,
	},
	RedirectURL: "",
	Scopes:      []string{"identity"},
}

func init() {
	gob.Register(oauth2.Token{})
	gob.Register(SessionUser{})
}

func hasElevation(discordGuild *discord.Guild, user SessionUser) bool {
	return welcomer.MemberHasElevation(discordGuild, &discord.GuildMember{
		User: &discord.User{
			ID:            user.ID,
			Username:      user.Username,
			Discriminator: user.Discriminator,
			GlobalName:    user.GlobalName,
			Avatar:        user.Avatar,
		},
		GuildID:     &discordGuild.ID,
		Permissions: discordGuild.Permissions,
	})
}

func userHasElevation(
	guildID discord.Snowflake,
	user SessionUser,
	guilds map[discord.Snowflake]*SessionGuild,
) bool {
	if slices.Contains(welcomer.ElevatedUsers, user.ID) {
		return true
	}

	guild, ok := guilds[guildID]
	if !ok {
		return false
	}

	return guild.IsOwner || guild.HasElevation
}

func shouldRefreshGuildPermissions(lastRequestedAt, now time.Time) bool {
	return now.Sub(lastRequestedAt) > GuildPermissionsRefreshFrequency
}

func checkToken(
	ctx context.Context,
	config *oauth2.Config,
	token oauth2.Token,
) (*oauth2.Token, bool, error) {
	source := config.TokenSource(ctx, &token)

	newToken, err := source.Token()
	if err != nil {
		welcomer.Logger.Warn().Err(err).Msg("Failed to check token")

		return nil, false, fmt.Errorf("failed to get new token: %w", err)
	}

	return newToken, newToken.AccessToken != token.AccessToken, nil
}

func checkOAuthAuthorization(ctx *gin.Context) error {
	session := sessions.Default(ctx)

	user, ok := GetUserSession(session)
	if !ok {
		welcomer.Logger.Warn().Msg("Failed to get user session")

		return ErrMissingUser
	}

	ctx.Set(UserKey, user)

	token, ok := GetTokenSession(session)
	if !ok {
		welcomer.Logger.Warn().Msg("Failed to get token session")

		return ErrMissingToken
	}

	newToken, changed, err := checkToken(ctx, DiscordOAuth2Config, token)
	if err != nil {
		ClearTokenSession(session)

		err = session.Save()
		if err != nil {
			welcomer.Logger.Warn().Err(err).Msg("Failed to save session")
		}

		return ErrOAuthFailure
	}

	if changed {
		SetTokenSession(session, *newToken)

		err = session.Save()
		if err != nil {
			welcomer.Logger.Warn().Err(err).Msg("Failed to save session")
		}
	}

	trace.SpanFromContext(ctx.Request.Context()).SetAttributes(
		attribute.String("discord.user.id", fmt.Sprint(user.ID)),
	)

	return nil
}

// Returns Unauthorized if user is not logged in, else runs handler.
func requireOAuthAuthorization(ctx *gin.Context, handler gin.HandlerFunc) {
	err := checkOAuthAuthorization(ctx)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, BaseResponse{
			Ok:    false,
			Error: ErrOAuthFailure.Error(),
		})

		return
	}

	handler(ctx)
}

// RequireGuildIDKey returns BadRequest if the request does not supply a guildID. Sets GuildID key.
func requireGuildIDKey(ctx *gin.Context, handler gin.HandlerFunc) {
	rawGuildID := ctx.Param(GuildIDKey)

	guildIDInt, err := welcomer.Atoi(rawGuildID)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, BaseResponse{
			Ok:    false,
			Error: fmt.Sprintf(ErrMissingParameter.Error(), GuildIDKey),
			Data:  nil,
		})

		return
	}

	guildID := discord.Snowflake(guildIDInt)
	ctx.Set(GuildIDKey, guildID)
	trace.SpanFromContext(ctx.Request.Context()).SetAttributes(
		attribute.String("discord.guild.id", fmt.Sprint(guildID)),
	)

	handler(ctx)
}

// RequireMutualGuild returns Unauthorized if the user is not in the guild. Sets GuildID key.
func requireMutualGuild(ctx *gin.Context, handler gin.HandlerFunc) {
	requireGuildIDKey(ctx, func(ctx *gin.Context) {
		guildID := tryGetGuildID(ctx)

		session := sessions.Default(ctx)

		user, ok := GetUserSession(session)
		if !ok {
			welcomer.Logger.Warn().Msg("Failed to get user session")

			ctx.JSON(http.StatusUnauthorized, BaseResponse{
				Ok:    false,
				Error: ErrMissingUser.Error(),
			})

			return
		}

		if slices.Contains(welcomer.ElevatedUsers, user.ID) {
			handler(ctx)

			return
		}

		for _, guild := range user.Guilds {
			if guild.ID == guildID {
				handler(ctx)

				return
			}
		}

		refresh := time.Since(user.GuildsLastRequestedAt) > LazyRefreshFrequency

		// Try get up-to-date user guilds.

		if !refresh {
			ctx.JSON(http.StatusForbidden, BaseResponse{
				Ok:    false,
				Error: ErrWelcomerMissing.Error(),
				Data:  nil,
			})

			return
		}

		guilds, err := backend.GetUserGuilds(ctx, session)
		if err != nil {
			var statusCode int
			if errors.Is(err, discord.ErrUnauthorized) {
				statusCode = http.StatusUnauthorized
			} else {
				statusCode = http.StatusInternalServerError
			}

			ctx.JSON(statusCode, BaseResponse{
				Ok:    false,
				Error: err.Error(),
			})

			return
		}

		user.Guilds = guilds
		user.GuildsLastRequestedAt = time.Now()

		SetUserSession(session, user)

		err = session.Save()
		if err != nil {
			welcomer.Logger.Warn().Err(err).Msg("Failed to save session")
		}

		for _, guild := range user.Guilds {
			if guild.ID == guildID {
				ctx.Set(GuildKey, guild)

				handler(ctx)

				return
			}
		}

		ctx.JSON(http.StatusForbidden, BaseResponse{
			Ok:    false,
			Error: ErrWelcomerMissing.Error(),
			Data:  nil,
		})
	})
}

// RequireGuildElevation checks if a user has privileges on a guild.
func requireGuildElevation(ctx *gin.Context, handler gin.HandlerFunc) {
	requireMutualGuild(ctx, func(ctx *gin.Context) {
		session := sessions.Default(ctx)

		user, ok := GetUserSession(session)
		if !ok {
			welcomer.Logger.Warn().Msg("Failed to get user session")

			ctx.JSON(http.StatusUnauthorized, BaseResponse{
				Ok:    false,
				Error: ErrMissingUser.Error(),
			})

			return
		}

		guilds := user.Guilds
		if !slices.Contains(welcomer.ElevatedUsers, user.ID) &&
			shouldRefreshGuildPermissions(user.GuildsLastRequestedAt, time.Now()) {
			refreshedGuilds, err := backend.GetUserGuilds(ctx, session)
			if err != nil {
				welcomer.Logger.Warn().Err(err).Msg("Failed to refresh guild permissions")

				statusCode := http.StatusInternalServerError
				if errors.Is(err, discord.ErrUnauthorized) {
					statusCode = http.StatusUnauthorized
				}

				ctx.JSON(statusCode, BaseResponse{
					Ok:    false,
					Error: err.Error(),
				})

				return
			}

			guilds = refreshedGuilds
			user.Guilds = guilds
			user.GuildsLastRequestedAt = time.Now()
			SetUserSession(session, user)

			if err := session.Save(); err != nil {
				welcomer.Logger.Warn().Err(err).Msg("Failed to save refreshed guild permissions")
				ctx.JSON(http.StatusInternalServerError, BaseResponse{
					Ok:    false,
					Error: NewGenericErrorWithLineNumber().Error(),
				})

				return
			}
		}

		guildID := tryGetGuildID(ctx)

		if !userHasElevation(guildID, user, guilds) {
			welcomer.Logger.Warn().
				Int64("user_id", int64(user.ID)).
				Int64("guild_id", int64(guildID)).
				Str("endpoint", ctx.FullPath()).
				Msg("User does not have elevation")

			ctx.JSON(http.StatusForbidden, BaseResponse{
				Ok:    false,
				Error: ErrInvalidPermissions.Error(),
			})

			return
		}

		handler(ctx)
	})
}

// tryGetGuildID returns GuildID from context.
func tryGetGuildID(ctx *gin.Context) discord.Snowflake {
	rawGuildID, _ := ctx.Get(GuildIDKey)
	guildID, _ := rawGuildID.(discord.Snowflake)

	return guildID
}

// tryGetUser returns User from context.
func tryGetUser(ctx *gin.Context) SessionUser {
	rawUser, _ := ctx.Get(UserKey)
	user, _ := rawUser.(SessionUser)

	return user
}
