package backend

import (
	"net/http"
	"strings"

	"github.com/WelcomerTeam/Discord/discord"
	"github.com/WelcomerTeam/Welcomer/welcomer-core"
	"github.com/WelcomerTeam/Welcomer/welcomer-core/database"
	"github.com/gin-gonic/gin"
	"github.com/gofrs/uuid"
	"github.com/stripe/stripe-go/v82"
)

func createStripeCheckoutSession(
	ctx *gin.Context,
	sku welcomer.PricingSKU,
	currency welcomer.Currency,
	amount string,
	guildID discord.Snowflake,
) {
	if backend.StripeClient == nil || sku.StripePriceID == "" {
		ctx.JSON(http.StatusBadRequest, NewBaseResponse(ErrInvalidParameter, nil))

		return
	}
	if _, ok := sku.Costs[currency]; !ok {
		ctx.JSON(http.StatusBadRequest, NewBaseResponse(ErrCurrencyNotAvailableForSKU, nil))

		return
	}

	user := tryGetUser(ctx)
	userTransaction, err := welcomer.CreateTransactionForUser(
		ctx,
		user.ID,
		database.PlatformTypeStripe,
		database.TransactionStatusPending,
		"",
		string(currency),
		amount,
	)
	if err != nil {
		welcomer.Logger.Error().Err(err).Msg("Failed to create Stripe user transaction")
		ctx.JSON(http.StatusInternalServerError, NewBaseResponse(NewGenericErrorWithLineNumber(), nil))

		return
	}

	metadata := newStripeCheckoutMetadata(
		user.ID,
		userTransaction.TransactionUuid.String(),
		sku,
		guildID,
	)
	sessionParams := newStripeCheckoutSessionParams(
		sku.StripePriceID,
		backend.Options.Domain,
		userTransaction.TransactionUuid.String(),
		currency,
		sku.MonthCount > 0,
		metadata,
	)
	session, err := backend.StripeClient.V1CheckoutSessions.Create(ctx, sessionParams)
	if err != nil {
		welcomer.Logger.Error().Err(err).
			Str("sku", string(sku.ID)).
			Str("transaction_uuid", userTransaction.TransactionUuid.String()).
			Msg("Failed to create Stripe Checkout Session")
		ctx.JSON(http.StatusInternalServerError, NewBaseResponse(NewGenericErrorWithLineNumber(), nil))

		return
	}
	if session.ID == "" || session.URL == "" {
		welcomer.Logger.Error().
			Str("transaction_uuid", userTransaction.TransactionUuid.String()).
			Msg("Stripe Checkout Session response is missing its ID or URL")
		ctx.JSON(http.StatusInternalServerError, NewBaseResponse(NewGenericErrorWithLineNumber(), nil))

		return
	}

	ctx.JSON(http.StatusOK, BaseResponse{
		Ok: true,
		Data: CreatePaymentResponse{
			OrderID: session.ID,
			URL:     session.URL,
		},
	})
}

type createStripePortalSessionRequest struct {
	MembershipUUID string `json:"membership_uuid"`
}

func createStripePortalSession(ctx *gin.Context) {
	requireOAuthAuthorization(ctx, func(ctx *gin.Context) {
		var request createStripePortalSessionRequest
		if err := ctx.ShouldBindJSON(&request); err != nil {
			ctx.JSON(http.StatusBadRequest, NewBaseResponse(ErrInvalidJSON, nil))
			return
		}

		membershipUUID, err := uuid.FromString(request.MembershipUUID)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, NewBaseResponse(ErrInvalidParameter, nil))
			return
		}
		if backend.StripeClient == nil {
			ctx.JSON(http.StatusServiceUnavailable, NewBaseResponse(ErrInvalidParameter, nil))
			return
		}

		user := tryGetUser(ctx)
		memberships, err := welcomer.Queries.GetUserMembershipsByUserID(ctx, int64(user.ID))
		if err != nil {
			welcomer.Logger.Error().Err(err).
				Int64("user_id", int64(user.ID)).
				Msg("Failed to get memberships for Stripe portal session")
			ctx.JSON(http.StatusInternalServerError, NewBaseResponse(NewGenericErrorWithLineNumber(), nil))
			return
		}

		var subscriptionID string
		for _, membership := range memberships {
			if membership.MembershipUuid != membershipUUID {
				continue
			}
			if !membership.PlatformType.Valid ||
				database.PlatformType(membership.PlatformType.Int32) != database.PlatformTypeStripe ||
				!membership.TransactionID.Valid ||
				!strings.HasPrefix(membership.TransactionID.String, "sub_") {
				ctx.JSON(http.StatusBadRequest, NewBaseResponse(ErrInvalidParameter, nil))
				return
			}

			subscriptionID = membership.TransactionID.String
			break
		}
		if subscriptionID == "" {
			ctx.JSON(http.StatusNotFound, NewBaseResponse(ErrInvalidParameter, nil))
			return
		}

		subscription, err := backend.StripeClient.V1Subscriptions.Retrieve(
			ctx,
			subscriptionID,
			&stripe.SubscriptionRetrieveParams{},
		)
		if err != nil {
			welcomer.Logger.Error().Err(err).
				Str("subscription_id", subscriptionID).
				Msg("Failed to retrieve Stripe subscription for portal session")
			ctx.JSON(http.StatusInternalServerError, NewBaseResponse(NewGenericErrorWithLineNumber(), nil))
			return
		}
		if subscription.Customer == nil || subscription.Customer.ID == "" {
			welcomer.Logger.Error().
				Str("subscription_id", subscriptionID).
				Msg("Stripe subscription has no customer")
			ctx.JSON(http.StatusInternalServerError, NewBaseResponse(NewGenericErrorWithLineNumber(), nil))
			return
		}

		portalSession, err := backend.StripeClient.V1BillingPortalSessions.Create(
			ctx,
			&stripe.BillingPortalSessionCreateParams{
				Customer:  stripe.String(subscription.Customer.ID),
				ReturnURL: stripe.String("https://" + backend.Options.Domain + "/dashboard/memberships"),
			},
		)
		if err != nil {
			welcomer.Logger.Error().Err(err).
				Str("subscription_id", subscriptionID).
				Msg("Failed to create Stripe billing portal session")
			ctx.JSON(http.StatusInternalServerError, NewBaseResponse(NewGenericErrorWithLineNumber(), nil))
			return
		}

		ctx.JSON(http.StatusOK, BaseResponse{
			Ok: true,
			Data: CreatePaymentResponse{
				URL: portalSession.URL,
			},
		})
	})
}

func stripeCurrenciesForSKU(
	sku welcomer.PricingSKU,
	currencies []welcomer.Currency,
) []welcomer.Currency {
	if sku.StripePriceID == "" {
		return nil
	}

	supportedCurrencies := make([]welcomer.Currency, 0, len(currencies))
	for _, currency := range currencies {
		if _, ok := sku.Costs[currency]; ok {
			supportedCurrencies = append(supportedCurrencies, currency)
		}
	}

	return supportedCurrencies
}

func newStripeCheckoutMetadata(
	userID discord.Snowflake,
	transactionUUID string,
	sku welcomer.PricingSKU,
	guildID discord.Snowflake,
) map[string]string {
	return map[string]string{
		welcomer.StripeMetadataUserID:          welcomer.Itoa(int64(userID)),
		welcomer.StripeMetadataTransactionUUID: transactionUUID,
		welcomer.StripeMetadataMembershipType:  sku.MembershipType.String(),
		welcomer.StripeMetadataMonthCount:      welcomer.Itoa(int64(sku.MonthCount)),
		welcomer.StripeMetadataGuildID:         welcomer.Itoa(int64(guildID)),
		welcomer.StripeMetadataQuantity:        "1",
	}
}

func newStripeCheckoutSessionParams(
	priceID string,
	domain string,
	transactionUUID string,
	currency welcomer.Currency,
	recurring bool,
	metadata map[string]string,
) *stripe.CheckoutSessionCreateParams {
	params := &stripe.CheckoutSessionCreateParams{
		Mode:              stripe.String(stripe.CheckoutSessionModePayment),
		Currency:          stripe.String(strings.ToLower(string(currency))),
		SuccessURL:        stripe.String("https://" + domain + "/premium#success"),
		CancelURL:         stripe.String("https://" + domain + "/premium#cancelled"),
		ClientReferenceID: stripe.String(transactionUUID),
		LineItems: []*stripe.CheckoutSessionCreateLineItemParams{
			{
				Price:    stripe.String(priceID),
				Quantity: stripe.Int64(1),
			},
		},
		Metadata: metadata,
	}
	if recurring {
		params.Mode = stripe.String(stripe.CheckoutSessionModeSubscription)
		params.SubscriptionData = &stripe.CheckoutSessionCreateSubscriptionDataParams{
			Metadata: metadata,
		}
	}

	return params
}
