package welcomer

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/WelcomerTeam/Discord/discord"
	"github.com/WelcomerTeam/Welcomer/welcomer-core/database"
	"github.com/gofrs/uuid"
)

// ErrMissingStripeTransaction is returned when a Stripe subscription has no matching user transaction.
var ErrMissingStripeTransaction = errors.New("missing stripe transaction")

// These metadata keys form the contract with Stripe Checkout: user_id and
// transaction_uuid must be set together, and membership_type is required.
// One-time sessions also carry month_count and guild_id; paid invoice events need quantity.
const (
	StripeMetadataUserID          = "user_id"
	StripeMetadataTransactionUUID = "transaction_uuid"
	StripeMetadataMembershipType  = "membership_type"
	StripeMetadataQuantity        = "quantity"
	StripeMetadataMonthCount      = "month_count"
	StripeMetadataGuildID         = "guild_id"

	StripeSubscriptionStatusActive            = "active"
	StripeSubscriptionStatusTrialing          = "trialing"
	StripeSubscriptionStatusPastDue           = "past_due"
	StripeSubscriptionStatusCanceled          = "canceled"
	StripeSubscriptionStatusUnpaid            = "unpaid"
	StripeSubscriptionStatusIncomplete        = "incomplete"
	StripeSubscriptionStatusIncompleteExpired = "incomplete_expired"
	StripeSubscriptionStatusPaused            = "paused"
)

// StripeSubscription is the normalized subset of a Stripe subscription used for
// membership reconciliation. CurrentPeriodEnd is the paid-through boundary.
type StripeSubscription struct {
	ID               string
	Status           string
	CurrentPeriodEnd time.Time
	Quantity         int64
	Metadata         map[string]string
}

// StripeOneTimePayment contains the Checkout data needed to grant a one-time membership.
type StripeOneTimePayment struct {
	ID       string
	Metadata map[string]string
}

// HandleStripeOneTimePayment grants a paid one-time Checkout purchase idempotently.
func HandleStripeOneTimePayment(ctx context.Context, payment StripeOneTimePayment) error {
	if payment.ID == "" {
		return errors.New("Stripe Checkout Session is missing an ID")
	}
	transaction, err := getStripeTransaction(ctx, StripeSubscription{
		ID:       payment.ID,
		Metadata: payment.Metadata,
	})
	if err != nil {
		return err
	}

	membershipTypeName := payment.Metadata[StripeMetadataMembershipType]
	if membershipTypeName == "" {
		return errors.New("Stripe Checkout metadata is missing membership_type")
	}
	membershipType, err := database.ParseMembershipType(membershipTypeName)
	if err != nil {
		return fmt.Errorf("invalid Stripe membership_type %q: %w", membershipTypeName, err)
	}
	if membershipType == database.MembershipTypeUnknown {
		return fmt.Errorf("invalid Stripe membership_type %q", membershipTypeName)
	}

	monthCount, err := strconv.Atoi(payment.Metadata[StripeMetadataMonthCount])
	if err != nil || monthCount == 0 || monthCount < -1 {
		return fmt.Errorf("invalid Stripe month_count %q", payment.Metadata[StripeMetadataMonthCount])
	}
	guildID, err := strconv.ParseInt(payment.Metadata[StripeMetadataGuildID], 10, 64)
	if err != nil || guildID < 0 {
		return fmt.Errorf("invalid Stripe guild_id %q", payment.Metadata[StripeMetadataGuildID])
	}

	if transaction.TransactionID != "" && transaction.TransactionID != payment.ID {
		return fmt.Errorf(
			"Stripe transaction %s is already linked to session %s",
			transaction.TransactionUuid,
			transaction.TransactionID,
		)
	}
	switch database.TransactionStatus(transaction.TransactionStatus) {
	case database.TransactionStatusPending, database.TransactionStatusCompleted:
	default:
		return fmt.Errorf("Stripe transaction %s is not pending", transaction.TransactionUuid)
	}

	transaction.TransactionID = payment.ID
	transaction.TransactionStatus = int32(database.TransactionStatusCompleted)
	if err := updateStripeTransaction(ctx, transaction); err != nil {
		return err
	}

	memberships, err := Queries.GetUserMembershipsByUserID(ctx, transaction.UserID)
	if err != nil {
		Logger.Error().Err(err).
			Int64("user_id", transaction.UserID).
			Msg("Failed to get user memberships for Stripe Checkout payment")

		return err
	}
	for _, membership := range memberships {
		if membership.TransactionUuid == transaction.TransactionUuid &&
			membership.PlatformType.Valid &&
			database.PlatformType(membership.PlatformType.Int32) == database.PlatformTypeStripe {
			return nil
		}
	}

	if monthCount < 0 {
		monthCount = 120
	}
	expiresAt := time.Time{}.AddDate(0, monthCount, 0)
	var membershipGuildID *discord.Snowflake
	if guildID > 0 {
		snowflake := discord.Snowflake(guildID)
		membershipGuildID = &snowflake
	}

	if err := CreateMembershipForUser(
		ctx,
		discord.Snowflake(transaction.UserID),
		transaction.TransactionUuid,
		membershipType,
		expiresAt,
		membershipGuildID,
	); err != nil {
		return err
	}
	sendStripePaymentsWebhook(ctx, "Stripe Checkout Payment", []discord.EmbedField{
		{Name: "Session ID", Value: payment.ID, Inline: true},
		{Name: "Transaction", Value: transaction.TransactionUuid.String(), Inline: true},
		stripeWebhookUserField(transaction.UserID),
		{Name: "Membership", Value: membershipTypeName, Inline: true},
		{Name: "Amount", Value: stripeTransactionAmount(transaction), Inline: true},
		{Name: "Duration", Value: stripeMonthCountLabel(payment.Metadata[StripeMetadataMonthCount]), Inline: true},
	})

	Logger.Info().
		Str("session_id", payment.ID).
		Int64("user_id", transaction.UserID).
		Str("transaction_uuid", transaction.TransactionUuid.String()).
		Msg("Handled Stripe one-time Checkout payment")

	return nil
}

// HandleStripeSubscription reconciles a user's memberships with the subscription.
// Active and trialing subscriptions grant memberships through CurrentPeriodEnd;
// past-due and terminal states retain access only through that boundary.
func HandleStripeSubscription(
	ctx context.Context,
	action string,
	subscription StripeSubscription,
) error {
	if subscription.ID == "" {
		return errors.New("stripe subscription is missing an ID")
	}

	membershipTypeName := subscription.Metadata[StripeMetadataMembershipType]
	if membershipTypeName == "" {
		return errors.New("Stripe subscription metadata is missing membership_type")
	}
	membershipType, err := database.ParseMembershipType(membershipTypeName)
	if err != nil {
		return fmt.Errorf("invalid Stripe membership_type %q: %w", membershipTypeName, err)
	}
	if membershipType == database.MembershipTypeUnknown {
		return fmt.Errorf("invalid Stripe membership_type %q", membershipTypeName)
	}

	transaction, err := getStripeTransaction(ctx, subscription)
	if err != nil {
		return err
	}

	if transaction.TransactionID != "" && transaction.TransactionID != subscription.ID {
		return fmt.Errorf(
			"Stripe transaction %s is already linked to subscription %s",
			transaction.TransactionUuid,
			transaction.TransactionID,
		)
	}

	now := time.Now()
	var membershipExpiration time.Time
	var eligibleMemberships int64
	transactionChanged := false

	switch subscription.Status {
	case StripeSubscriptionStatusActive, StripeSubscriptionStatusTrialing:
		if subscription.CurrentPeriodEnd.IsZero() {
			return fmt.Errorf("stripe subscription %s is missing current period end", subscription.ID)
		}
		if subscription.Quantity <= 0 {
			return fmt.Errorf("invalid Stripe subscription quantity %d", subscription.Quantity)
		}

		membershipExpiration = subscription.CurrentPeriodEnd
		eligibleMemberships = subscription.Quantity

		if database.TransactionStatus(transaction.TransactionStatus) != database.TransactionStatusCompleted {
			transaction.TransactionStatus = int32(database.TransactionStatusCompleted)
			transactionChanged = true
		}

	case StripeSubscriptionStatusPastDue:
		if subscription.CurrentPeriodEnd.IsZero() {
			return fmt.Errorf("stripe subscription %s is missing current period end", subscription.ID)
		}
		membershipExpiration = subscription.CurrentPeriodEnd

	case StripeSubscriptionStatusCanceled,
		StripeSubscriptionStatusUnpaid,
		StripeSubscriptionStatusIncomplete,
		StripeSubscriptionStatusIncompleteExpired,
		StripeSubscriptionStatusPaused:
		if subscription.CurrentPeriodEnd.IsZero() || subscription.CurrentPeriodEnd.Before(now) {
			membershipExpiration = now
		} else {
			membershipExpiration = subscription.CurrentPeriodEnd
		}

	default:
		return fmt.Errorf("unsupported stripe subscription status %q", subscription.Status)
	}

	if transaction.TransactionID == "" {
		transaction.TransactionID = subscription.ID
		transactionChanged = true
	}
	if transactionChanged {
		if err := updateStripeTransaction(ctx, transaction); err != nil {
			return err
		}
	}

	memberships, err := Queries.GetUserMembershipsByUserID(ctx, transaction.UserID)
	if err != nil {
		Logger.Error().Err(err).
			Int64("user_id", transaction.UserID).
			Msg("Failed to get user memberships for Stripe subscription")

		return err
	}

	stripeMemberships := make([]*database.GetUserMembershipsByUserIDRow, 0)
	for _, membership := range memberships {
		if membership.PlatformType.Valid &&
			database.PlatformType(membership.PlatformType.Int32) == database.PlatformTypeStripe &&
			membership.TransactionUuid == transaction.TransactionUuid &&
			database.MembershipStatus(membership.Status) != database.MembershipStatusRefunded &&
			database.MembershipStatus(membership.Status) != database.MembershipStatusRemoved {
			stripeMemberships = append(stripeMemberships, membership)
		}
	}

	for _, membership := range stripeMemberships {
		if membership.ExpiresAt.After(membershipExpiration) {
			membershipExpiration = membership.ExpiresAt
		}
	}

	var membershipGuildID *discord.Snowflake
	guildIDString := subscription.Metadata[StripeMetadataGuildID]
	if guildIDString != "" {
		guildID, err := strconv.ParseInt(guildIDString, 10, 64)
		if err != nil || guildID < 0 {
			return fmt.Errorf("invalid Stripe guild_id %q", guildIDString)
		}
		if guildID > 0 {
			snowflake := discord.Snowflake(guildID)
			membershipGuildID = &snowflake
		}
	}

	membershipStartedAt := now
	if membershipGuildID == nil {
		membershipStartedAt = time.Time{}
	}

	if eligibleMemberships > int64(len(stripeMemberships)) {
		for i := int64(len(stripeMemberships)); i < eligibleMemberships; i++ {
			if err := CreateMembershipForUserWithStartTime(
				ctx,
				discord.Snowflake(transaction.UserID),
				transaction.TransactionUuid,
				membershipType,
				membershipStartedAt,
				membershipExpiration,
				membershipGuildID,
			); err != nil {
				Logger.Error().Err(err).
					Int64("user_id", transaction.UserID).
					Msg("Failed to create Stripe membership")

				return err
			}
		}
	}

	for _, membership := range stripeMemberships {
		status := membership.Status
		if eligibleMemberships > 0 && database.MembershipStatus(status) == database.MembershipStatusExpired {
			status = int32(database.MembershipStatusIdle)
			if membership.GuildID != 0 {
				status = int32(database.MembershipStatusActive)
			}
		}

		startedAt := membership.StartedAt
		if eligibleMemberships > 0 && membership.GuildID == 0 && membershipGuildID == nil {
			// An unassigned membership has not started yet. Keep the start time
			// unset until it is assigned to a server.
			startedAt = time.Time{}
		} else if startedAt.IsZero() {
			startedAt = now
		}

		if eligibleMemberships > 0 && membershipGuildID != nil && membership.GuildID == 0 {
			membership.StartedAt = startedAt
			membership.ExpiresAt = membershipExpiration
			membership.Status = status
			if _, err := AddMembershipToServer(ctx, *membership, *membershipGuildID); err != nil {
				Logger.Error().Err(err).
					Str("membership_uuid", membership.MembershipUuid.String()).
					Msg("Failed to assign Stripe membership to server")

				return err
			}

			continue
		}

		_, err := Queries.UpdateUserMembership(ctx, database.UpdateUserMembershipParams{
			MembershipUuid:  membership.MembershipUuid,
			StartedAt:       startedAt,
			ExpiresAt:       membershipExpiration,
			Status:          status,
			TransactionUuid: membership.TransactionUuid,
			UserID:          membership.UserID,
			GuildID:         membership.GuildID,
		})
		if err != nil {
			Logger.Error().Err(err).
				Str("membership_uuid", membership.MembershipUuid.String()).
				Msg("Failed to update Stripe membership")

			return err
		}
	}

	Logger.Info().
		Str("action", action).
		Str("subscription_id", subscription.ID).
		Str("status", subscription.Status).
		Int64("user_id", transaction.UserID).
		Int64("eligible_memberships", eligibleMemberships).
		Time("expires_at", membershipExpiration).
		Msg("Handled Stripe subscription event")

	sendStripePaymentsWebhook(ctx, "Stripe Subscription Event", []discord.EmbedField{
		{Name: "Event", Value: action, Inline: true},
		{Name: "Subscription ID", Value: subscription.ID, Inline: true},
		{Name: "Status", Value: subscription.Status, Inline: true},
		stripeWebhookUserField(transaction.UserID),
		{Name: "Membership", Value: membershipTypeName, Inline: true},
		{Name: "Quantity", Value: strconv.FormatInt(subscription.Quantity, 10), Inline: true},
		{Name: "Amount", Value: stripeTransactionAmount(transaction), Inline: true},
		{Name: "Access Until", Value: stripeWebhookTimestamp(membershipExpiration), Inline: true},
		{Name: "Transaction", Value: transaction.TransactionUuid.String(), Inline: true},
	})

	return nil
}

func sendStripePaymentsWebhook(ctx context.Context, title string, fields []discord.EmbedField) {
	if DiscordPaymentsWebhookURL == "" {
		return
	}

	err := SendWebhookMessage(ctx, DiscordPaymentsWebhookURL, discord.WebhookMessageParams{
		Embeds: []discord.Embed{{
			Title:     title,
			Color:     0x635BFF,
			Timestamp: new(time.Now()),
			Fields:    fields,
		}},
	})
	if err != nil {
		Logger.Warn().Err(err).Str("title", title).Msg("Failed to send Stripe payment webhook message")
	}
}

func stripeWebhookUserField(userID int64) discord.EmbedField {
	user := discord.Snowflake(userID).String()
	return discord.EmbedField{
		Name:   "User",
		Value:  "<@" + user + "> " + user,
		Inline: true,
	}
}

func stripeTransactionAmount(transaction *database.UserTransactions) string {
	if transaction.Amount == "" {
		return "Unknown"
	}
	if transaction.CurrencyCode == "" {
		return transaction.Amount
	}
	return transaction.Amount + " " + transaction.CurrencyCode
}

func stripeMonthCountLabel(monthCount string) string {
	if monthCount == "-1" {
		return "Lifetime"
	}
	if monthCount == "" {
		return "Unknown"
	}
	return monthCount + " month(s)"
}

func stripeWebhookTimestamp(timestamp time.Time) string {
	if timestamp.IsZero() {
		return "Unknown"
	}
	return "<t:" + strconv.FormatInt(timestamp.Unix(), 10) + ":R>"
}

func getStripeTransaction(
	ctx context.Context,
	subscription StripeSubscription,
) (*database.UserTransactions, error) {
	userIDString := subscription.Metadata[StripeMetadataUserID]
	transactionUUIDString := subscription.Metadata[StripeMetadataTransactionUUID]

	// Prefer checkout metadata; fall back to the stored Stripe subscription ID
	// for older or otherwise metadata-free subscriptions.
	if userIDString != "" || transactionUUIDString != "" {
		if userIDString == "" || transactionUUIDString == "" {
			return nil, errors.New("Stripe subscription metadata requires user_id and transaction_uuid")
		}

		userID, err := strconv.ParseInt(userIDString, 10, 64)
		if err != nil || userID <= 0 {
			return nil, fmt.Errorf("invalid Stripe subscription user_id %q", userIDString)
		}

		transactionUUID, err := uuid.FromString(transactionUUIDString)
		if err != nil {
			return nil, fmt.Errorf("invalid Stripe transaction_uuid %q: %w", transactionUUIDString, err)
		}

		transactions, err := Queries.GetUserTransactionsByUserID(ctx, userID)
		if err != nil {
			Logger.Error().Err(err).
				Int64("user_id", userID).
				Msg("Failed to get Stripe user transactions")

			return nil, err
		}

		for _, transaction := range transactions {
			if transaction.PlatformType == int32(database.PlatformTypeStripe) &&
				transaction.TransactionUuid == transactionUUID {
				return transaction, nil
			}
		}

		return nil, ErrMissingStripeTransaction
	}

	transactions, err := Queries.GetUserTransactionsByTransactionID(ctx, subscription.ID)
	if err != nil {
		Logger.Error().Err(err).
			Str("subscription_id", subscription.ID).
			Msg("Failed to get Stripe transaction")

		return nil, err
	}

	for _, transaction := range transactions {
		if transaction.PlatformType == int32(database.PlatformTypeStripe) {
			return transaction, nil
		}
	}

	Logger.Error().
		Str("subscription_id", subscription.ID).
		Msg("No Stripe transaction found")

	return nil, ErrMissingStripeTransaction
}

func updateStripeTransaction(ctx context.Context, transaction *database.UserTransactions) error {
	rowsAffected, err := Queries.UpdateUserTransaction(ctx, database.UpdateUserTransactionParams{
		TransactionUuid:   transaction.TransactionUuid,
		UserID:            transaction.UserID,
		PlatformType:      transaction.PlatformType,
		TransactionID:     transaction.TransactionID,
		TransactionStatus: transaction.TransactionStatus,
		CurrencyCode:      transaction.CurrencyCode,
		Amount:            transaction.Amount,
	})
	if err != nil {
		Logger.Error().Err(err).
			Str("transaction_uuid", transaction.TransactionUuid.String()).
			Msg("Failed to update Stripe transaction")

		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("Stripe transaction %s was not updated", transaction.TransactionUuid)
	}

	return nil
}
