package backend

import (
	"crypto"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"maps"
	"net"
	"net/http"
	"os"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/WelcomerTeam/Discord/discord"
	"github.com/WelcomerTeam/Welcomer/welcomer-core"
	"github.com/WelcomerTeam/Welcomer/welcomer-core/database"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v4"
	"github.com/plutov/paypal/v4"
	"github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/webhook"
)

// ISO 3166-1 alpha-2 country codes for the Eurozone.
var euroZone = []string{
	"AT",
	"BE",
	"HR",
	"CY",
	"EE",
	"FI",
	"FR",
	"DE",
	"GR",
	"IE",
	"IT",
	"LV",
	"LT",
	"LU",
	"MT",
	"NL",
	"PT",
	"SK",
	"SI",
	"ES",
}

var (
	certificateCache   map[string][]byte = make(map[string][]byte)
	certificateCacheMu sync.RWMutex      = sync.RWMutex{}
)

// stripeWebhookMaxBodySize bounds memory use while preserving the raw body for signature checks.
const stripeWebhookMaxBodySize = 1 << 20

const (
	paymentProviderPaypal = "paypal"
	paymentProviderStripe = "stripe"
)

func getAvailableCurrencies(ipintelResponse welcomer.IPIntelResponse) []welcomer.Currency {
	return welcomer.GlobalCurrencies
}

func getDefaultCurrency(ipIntelResponse welcomer.IPIntelResponse) welcomer.Currency {
	switch {
	case ipIntelResponse.Country == "GB":
		return welcomer.CurrencyGBP
	case slices.Contains(euroZone, ipIntelResponse.Country):
		return welcomer.CurrencyEUR
	default:
		return welcomer.CurrencyUSD
	}
}

type GetSKUsResponse struct {
	AvailableCurrencies []welcomer.Currency   `json:"available_currencies"`
	DefaultCurrency     welcomer.Currency     `json:"default_currency"`
	SKUs                []welcomer.PricingSKU `json:"skus"`
}

func getSKUPricing() map[welcomer.SKUName]welcomer.PricingSKU {
	index, err := strconv.Atoi(os.Getenv("PRICING_TABLE"))
	if err != nil || index < 0 || index >= len(welcomer.SKUPricingTable) {
		welcomer.Logger.Error().Err(err).Msg("Invalid PRICING_TABLE environment variable")

		return nil
	}

	return welcomer.SKUPricingTable[index]
}

// Route GET /api/billing/skus.
func getSKUs(ctx *gin.Context) {
	var response welcomer.IPIntelResponse

	var err error

	if os.Getenv("FT_USE_CLOUDFLARE_IPCOUNTRY") == "true" {
		response = welcomer.IPIntelResponse{
			Result:  0,
			Country: ctx.GetHeader("CF-IPCountry"),
		}
	} else {
		response, err = backend.IPChecker.CheckIP(
			ctx,
			ctx.ClientIP(),
			welcomer.IPIntelFlagDynamicBanListDynamicChecks,
			welcomer.IPIntelOFlagShowCountry,
		)
		if err != nil {
			welcomer.Logger.Warn().
				Err(err).
				IPAddr("ip", net.IP(ctx.ClientIP())).
				Msg("Failed to validate IP via IPIntel")
		}
	}

	currencies := getAvailableCurrencies(response)

	skuPricing := getSKUPricing()

	pricingStructure := GetSKUsResponse{
		AvailableCurrencies: currencies,
		DefaultCurrency:     getDefaultCurrency(response),
		SKUs:                make([]welcomer.PricingSKU, 0, len(skuPricing)),
	}

	for _, sku := range skuPricing {
		if backend.StripeClient != nil {
			sku.StripeCurrencies = stripeCurrenciesForSKU(sku, currencies)
		}
		pricingStructure.SKUs = append(pricingStructure.SKUs, sku)
	}

	ctx.JSON(http.StatusOK, BaseResponse{
		Ok:   true,
		Data: pricingStructure,
	})
}

type CreatePaymentRequest struct {
	SKU      welcomer.SKUName  `json:"sku"`
	Currency welcomer.Currency `json:"currency"`
	GuildID  discord.Snowflake `json:"guild_id"`
	Provider string            `json:"provider"`
}

type CreatePaymentResponse struct {
	OrderID string `json:"order_id"`
	URL     string `json:"url"`
}

// Route POST /api/billing/payments.
func createPayment(ctx *gin.Context) {
	requireOAuthAuthorization(ctx, func(ctx *gin.Context) {
		// Read "request" text from the post json body.
		var request CreatePaymentRequest

		if err := ctx.ShouldBindJSON(&request); err != nil {
			welcomer.Logger.Warn().Err(err).Msg("Failed to bind JSON")

			ctx.JSON(http.StatusBadRequest, NewBaseResponse(ErrInvalidJSON, nil))

			return
		}

		if request.SKU == "" {
			ctx.JSON(http.StatusBadRequest, NewBaseResponse(NewMissingParameterError("sku"), nil))

			return
		}

		skus := getSKUPricing()

		sku, skuExists := skus[request.SKU]
		if !skuExists {
			welcomer.Logger.Warn().Str("sku", string(request.SKU)).Msg("Invalid SKU")

			ctx.JSON(http.StatusBadRequest, NewBaseResponse(ErrInvalidSKU, nil))

			return
		}

		if request.Provider == "" {
			request.Provider = paymentProviderPaypal
		}
		if request.Provider != paymentProviderPaypal && request.Provider != paymentProviderStripe {
			welcomer.Logger.Warn().Str("provider", request.Provider).Msg("Invalid payment provider")
			ctx.JSON(http.StatusBadRequest, NewBaseResponse(ErrInvalidParameter, nil))

			return
		}

		response, err := backend.IPChecker.CheckIP(
			ctx,
			ctx.ClientIP(),
			welcomer.IPIntelFlagDynamicBanListDynamicChecks,
			welcomer.IPIntelOFlagShowCountry,
		)
		if err != nil {
			welcomer.Logger.Warn().
				Err(err).
				IPAddr("ip", net.IP(ctx.ClientIP())).
				Msg("Failed to validate IP via IPIntel")
		}

		if request.Currency == "" {
			request.Currency = getDefaultCurrency(response)
		}

		currencies := getAvailableCurrencies(response)
		if !slices.Contains(currencies, request.Currency) {
			welcomer.Logger.Warn().Str("currency", string(request.Currency)).Msg("Invalid currency")

			ctx.JSON(http.StatusBadRequest, NewBaseResponse(ErrCurrencyNotAvailable, nil))

			return
		}

		// Check if the currency is available for this SKU.
		skuCost, costExists := sku.Costs[request.Currency]
		if !costExists {
			welcomer.Logger.Warn().Str("currency", string(request.Currency)).Msg("Invalid currency")

			ctx.JSON(http.StatusBadRequest, NewBaseResponse(ErrCurrencyNotAvailableForSKU, nil))

			return
		}

		// Check if the cost is valid.
		if welcomer.TryParseFloat(skuCost) <= 0 {
			welcomer.Logger.Warn().
				Str("currency", string(request.Currency)).
				Str("sku", string(request.SKU)).
				Msg("Invalid cost")

			ctx.JSON(http.StatusInternalServerError, NewBaseResponse(ErrInvalidCost, nil))

			return
		}

		if request.Provider == paymentProviderStripe {
			createStripeCheckoutSession(ctx, sku, request.Currency, skuCost, request.GuildID)

			return
		}

		user := tryGetUser(ctx)

		// Create a transaction for the user.
		money := &paypal.Money{
			Currency: string(request.Currency),
			Value:    skuCost,
		}

		var queryParams string

		if request.GuildID != 0 {
			queryParams = "?guild_id=" + welcomer.Itoa(int64(request.GuildID))
		}

		applicationContext := &paypal.ApplicationContext{
			BrandName:          "Welcomer",
			ShippingPreference: paypal.ShippingPreferenceNoShipping,
			UserAction: welcomer.If(
				sku.IsRecurring,
				paypal.UserActionSubscribeNow,
				paypal.UserActionPayNow,
			),
			PaymentMethod: paypal.PaymentMethod{
				PayeePreferred:         paypal.PayeePreferredUnrestricted,
				StandardEntryClassCode: paypal.StandardEntryClassCodeWeb,
			},
			LandingPage: "NO_PREFERENCE",
			ReturnURL:   "https://" + backend.Options.Domain + "/api/billing/callback" + queryParams,
			CancelURL:   "https://" + backend.Options.Domain + "/premium#cancelled",
		}

		if sku.IsRecurring {
			subscriptionID, ok := sku.PaypalSubscriptionID[request.Currency]
			if ok && subscriptionID != "" {
				applicationContext.UserAction = paypal.UserActionSubscribeNow
				applicationContext.ReturnURL = "https://" + backend.Options.Domain + "/api/billing/subscription_callback" + queryParams

				createPaymentSubscription(ctx, sku, applicationContext, user, money, subscriptionID)

				return
			}
		}

		createPaymentOrder(ctx, sku, applicationContext, user, money)
	})
}

func createPaymentSubscription(
	ctx *gin.Context,
	sku welcomer.PricingSKU,
	applicationContext *paypal.ApplicationContext,
	user SessionUser,
	money *paypal.Money,
	paypalSubscriptionID string,
) {
	// Create a user transaction.
	userTransaction, err := welcomer.CreateTransactionForUser(
		ctx,
		user.ID,
		database.PlatformTypePaypalSubscription,
		database.TransactionStatusPending,
		"",
		money.Currency,
		money.Value,
	)
	if err != nil {
		welcomer.Logger.Error().Err(err).Msg("Failed to create user transaction")

		ctx.JSON(
			http.StatusInternalServerError,
			NewBaseResponse(NewGenericErrorWithLineNumber(), nil),
		)

		return
	}

	var name string

	if user.GlobalName != "" {
		name = user.GlobalName
	} else {
		name = user.Username
	}

	subscriptionBase := paypal.SubscriptionBase{
		PlanID:   paypalSubscriptionID,
		Quantity: "1",
		Subscriber: &paypal.Subscriber{
			// PayerID: user.ID.String(),
			Name: paypal.CreateOrderPayerName{
				GivenName: name,
			},
			ShippingAddress: &paypal.ShippingDetail{
				Name: &paypal.Name{
					FullName: name,
				},
				Address: &paypal.ShippingDetailAddressPortable{
					AddressLine1: "Unknown",
					CountryCode:  "US",
				},
			},
		},
		AutoRenewal:        true,
		ApplicationContext: applicationContext,
		CustomID:           userTransaction.TransactionUuid.String(),
	}

	// Send subscription request to paypal.
	subscription, err := backend.PaypalClient.CreateSubscription(ctx, subscriptionBase)
	if err != nil {
		welcomer.Logger.Error().Err(err).Msg("Failed to create subscription")

		ctx.JSON(
			http.StatusInternalServerError,
			NewBaseResponse(NewGenericErrorWithLineNumber(), nil),
		)

		return
	}

	welcomer.Logger.Info().
		Str("subscriptionID", subscription.ID).
		Str("transactionUuid", userTransaction.TransactionUuid.String()).
		Msg("Created subscription")

	// Update the user transaction with the subscription ID.
	userTransaction.TransactionID = subscription.ID

	_, err = welcomer.Queries.UpdateUserTransaction(ctx, database.UpdateUserTransactionParams{
		TransactionUuid:   userTransaction.TransactionUuid,
		UserID:            userTransaction.UserID,
		PlatformType:      userTransaction.PlatformType,
		TransactionID:     userTransaction.TransactionID,
		TransactionStatus: userTransaction.TransactionStatus,
		CurrencyCode:      userTransaction.CurrencyCode,
		Amount:            userTransaction.Amount,
	})
	if err != nil {
		welcomer.Logger.Error().Err(err).Msg("Failed to update user transaction")

		ctx.JSON(
			http.StatusInternalServerError,
			NewBaseResponse(NewGenericErrorWithLineNumber(), nil),
		)

		return
	}

	// Get the payer action link.
	payerActionLink := getLinkNamed(subscription.Links, "approve")
	if payerActionLink == "" {
		welcomer.Logger.Error().Msg("Failed to get payer action link from subscription response")

		ctx.JSON(
			http.StatusInternalServerError,
			NewBaseResponse(NewGenericErrorWithLineNumber(), nil),
		)

		return
	}

	ctx.JSON(http.StatusOK, BaseResponse{
		Ok: true,
		Data: CreatePaymentResponse{
			URL: payerActionLink,
		},
	})
}

func createPaymentOrder(
	ctx *gin.Context,
	sku welcomer.PricingSKU,
	applicationContext *paypal.ApplicationContext,
	user SessionUser,
	money *paypal.Money,
) {
	// Create a user transaction.
	userTransaction, err := welcomer.CreateTransactionForUser(
		ctx,
		user.ID,
		database.PlatformTypePaypal,
		database.TransactionStatusPending,
		"",
		money.Currency,
		money.Value,
	)
	if err != nil {
		welcomer.Logger.Error().Err(err).Msg("Failed to create user transaction")

		ctx.JSON(
			http.StatusInternalServerError,
			NewBaseResponse(NewGenericErrorWithLineNumber(), nil),
		)

		return
	}

	// Create a purchase unit for the user.
	purchaseUnit := paypal.PurchaseUnitRequest{
		Amount: &paypal.PurchaseUnitAmount{
			Currency: money.Currency,
			Value:    money.Value,
			Breakdown: &paypal.PurchaseUnitAmountBreakdown{
				ItemTotal: money,
			},
		},
		Payee:          nil,
		Description:    sku.Description,
		CustomID:       userTransaction.TransactionUuid.String(),
		SoftDescriptor: sku.SoftDescriptor,
		Items: []paypal.Item{
			{
				Name:        sku.Name,
				UnitAmount:  money,
				Tax:         nil,
				Quantity:    "1",
				Description: sku.Description,
				SKU:         string(sku.ID),
				Category:    paypal.ItemCategoryDigitalGood,
			},
		},
		Shipping:           nil,
		PaymentInstruction: nil,
	}

	// Send order request to paypal.
	order, err := backend.PaypalClient.CreateOrder(
		ctx,
		paypal.OrderIntentCapture,
		[]paypal.PurchaseUnitRequest{purchaseUnit},
		nil,
		applicationContext,
	)
	if err != nil {
		welcomer.Logger.Error().Err(err).Msg("Failed to create order")

		ctx.JSON(http.StatusInternalServerError, NewBaseResponse(ErrCreateOrderFailed, nil))

		return
	}

	welcomer.Logger.Info().
		Str("orderID", order.ID).
		Str("transactionUuid", userTransaction.TransactionUuid.String()).
		Msg("Created order")

	// Update the user transaction with the order ID.
	userTransaction.TransactionID = order.ID

	_, err = welcomer.Queries.UpdateUserTransaction(ctx, database.UpdateUserTransactionParams{
		TransactionUuid:   userTransaction.TransactionUuid,
		UserID:            userTransaction.UserID,
		PlatformType:      userTransaction.PlatformType,
		TransactionID:     userTransaction.TransactionID,
		TransactionStatus: userTransaction.TransactionStatus,
		CurrencyCode:      userTransaction.CurrencyCode,
		Amount:            userTransaction.Amount,
	})
	if err != nil {
		welcomer.Logger.Error().Err(err).Msg("Failed to update user transaction")

		ctx.JSON(
			http.StatusInternalServerError,
			NewBaseResponse(NewGenericErrorWithLineNumber(), nil),
		)

		return
	}

	// Get the payer action link.
	payerActionLink := getLinkNamed(order.Links, "approve")
	if payerActionLink == "" {
		welcomer.Logger.Error().Msg("Failed to get payer action link from order response")

		ctx.JSON(
			http.StatusInternalServerError,
			NewBaseResponse(NewGenericErrorWithLineNumber(), nil),
		)

		return
	}

	ctx.JSON(http.StatusOK, BaseResponse{
		Ok: true,
		Data: CreatePaymentResponse{
			OrderID: order.ID,
			URL:     payerActionLink,
		},
	})
}

func getLinkNamed(links []paypal.Link, name string) string {
	for _, link := range links {
		if link.Rel == name {
			return link.Href
		}
	}

	return ""
}

// Route POST /api/billing/cancelled?token=...
func paymentCancelled(ctx *gin.Context) {
	ctx.Header("Location", "https://"+backend.Options.Domain+"/premium#cancelled")
	ctx.Status(http.StatusTemporaryRedirect)
}

// Route POST /api/billing/subscription_callback?
func paymentSubscriptionCallback(ctx *gin.Context) {
	requireOAuthAuthorization(ctx, func(ctx *gin.Context) {
		err := welcomer.Pool.BeginTxFunc(ctx, pgx.TxOptions{}, func(tx pgx.Tx) error {
			// Read "subscription_id" from the query string.
			subscriptionID := ctx.Query("subscription_id")
			guildID := ctx.Query("guild_id")

			if subscriptionID == "" {
				welcomer.Logger.Warn().Msg("Missing subscription_id")

				ctx.JSON(
					http.StatusBadRequest,
					NewBaseResponse(NewMissingParameterError("subscription_id"), nil),
				)

				return ErrMissingParameter
			}

			transactions, err := welcomer.Queries.GetUserTransactionsByTransactionID(
				ctx,
				subscriptionID,
			)
			if err != nil {
				welcomer.Logger.Error().
					Err(err).
					Str("subscription_id", subscriptionID).
					Msg("Failed to get user transactions by transaction ID")

				ctx.JSON(
					http.StatusInternalServerError,
					NewBaseResponse(NewGenericErrorWithLineNumber(), nil),
				)

				return err
			}

			if len(transactions) == 0 {
				welcomer.Logger.Warn().
					Str("subscription_id", subscriptionID).
					Msg("No user transactions found")

				ctx.JSON(
					http.StatusInternalServerError,
					NewBaseResponse(NewGenericErrorWithLineNumber(), nil),
				)

				return err
			}

			user := tryGetUser(ctx)
			transaction := transactions[0]

			if transaction.UserID != int64(user.ID) {
				welcomer.Logger.Warn().
					Str("subscription_id", subscriptionID).
					Int64("userID", transaction.UserID).
					Int64("user.ID", int64(user.ID)).
					Msg("User ID does not match")

				ctx.JSON(
					http.StatusInternalServerError,
					NewBaseResponse(NewGenericErrorWithLineNumber(), nil),
				)

				return err
			}

			// TODO: If we receive the webhook before the user navigates
			// to the success page, it may be completed.
			if transaction.TransactionStatus != int32(database.TransactionStatusPending) {
				welcomer.Logger.Warn().
					Str("subscription_id", subscriptionID).
					Str("transactionStatus", database.TransactionStatus(transaction.TransactionStatus).String()).
					Msg("Transaction is not pending")

				ctx.JSON(
					http.StatusInternalServerError,
					NewBaseResponse(NewGenericErrorWithLineNumber(), nil),
				)

				return err
			}

			// Get subscription
			subscription, err := backend.PaypalClient.GetSubscriptionDetails(ctx, subscriptionID)
			if err != nil {
				welcomer.Logger.Error().
					Err(err).
					Str("subscription_id", subscriptionID).
					Msg("Failed to get subscription")

				ctx.JSON(
					http.StatusInternalServerError,
					NewBaseResponse(ErrGetOrderValidationFailed, nil),
				)

				return err
			}

			// Create a paypal subscription entry.
			_, err = welcomer.Queries.CreateOrUpdatePaypalSubscription(
				ctx,
				database.CreateOrUpdatePaypalSubscriptionParams{
					SubscriptionID:     subscriptionID,
					UserID:             int64(user.ID),
					PayerID:            subscription.Subscriber.PayerID,
					LastBilledAt:       subscription.BillingInfo.LastPayment.Time,
					NextBillingAt:      subscription.BillingInfo.NextBillingTime,
					SubscriptionStatus: string(subscription.SubscriptionStatus),
					PlanID:             subscription.PlanID,
					Quantity:           subscription.Quantity,
				},
			)
			if err != nil {
				welcomer.Logger.Error().Err(err).
					Str("subscription_id", subscription.ID).
					Msg("Failed to create paypal subscription")

				ctx.JSON(
					http.StatusInternalServerError,
					NewBaseResponse(NewGenericErrorWithLineNumber(), nil),
				)

				return err
			}

			// Fetch SKU from the plan ID.
			pricing := getSKUPricing()

			var sku welcomer.PricingSKU

			for _, pricingSKU := range pricing {
				if pricingSKU.IsRecurring {
					for _, plan := range pricingSKU.PaypalSubscriptionID {
						if plan == subscription.PlanID {
							sku = pricingSKU

							break
						}
					}
				}
			}

			if sku.ID == "" {
				welcomer.Logger.Warn().Str("planID", subscription.PlanID).Msg("Invalid plan ID")

				ctx.JSON(http.StatusBadRequest, NewBaseResponse(ErrInvalidSKU, nil))

				return err
			}

			// Create a user transaction.
			userTransaction, err := welcomer.CreateTransactionForUser(
				ctx,
				user.ID,
				database.PlatformTypePaypalSubscription,
				database.TransactionStatusCompleted,
				subscriptionID,
				transaction.CurrencyCode,
				transaction.Amount,
			)
			if err != nil {
				welcomer.Logger.Error().Err(err).Msg("Failed to create user transaction")

				ctx.JSON(
					http.StatusInternalServerError,
					NewBaseResponse(ErrCreateTransactionFailed, nil),
				)

				return err
			}

			startedAt := time.Now()
			expiresAt := startedAt.AddDate(0, 0, 7)

			var guildIDSnowflake discord.Snowflake

			if guildID != "" {
				guildIDInt, _ := welcomer.Atoi(guildID)
				guildIDSnowflake = discord.Snowflake(guildIDInt)
			}

			// Create a temporary membership until we receive
			// a payment confirmation from paypal.
			err = welcomer.CreateMembershipForUser(
				ctx,
				user.ID,
				userTransaction.TransactionUuid,
				sku.MembershipType,
				expiresAt,
				welcomer.If(guildIDSnowflake != 0, &guildIDSnowflake, nil),
			)
			if err != nil {
				welcomer.Logger.Error().Err(err).Msg("Failed to create new membership")

				ctx.JSON(
					http.StatusInternalServerError,
					NewBaseResponse(ErrCreateMembershipFailed, nil),
				)

				return err
			}

			ctx.Header("Location", "https://"+backend.Options.Domain+"/premium#success")
			ctx.Status(http.StatusTemporaryRedirect)

			return nil
		})
		if err != nil && !ctx.Writer.Written() {
			welcomer.Logger.Error().Err(err).Msg("Failed to process payment")

			ctx.JSON(
				http.StatusInternalServerError,
				NewBaseResponse(NewGenericErrorWithLineNumber(), nil),
			)
		}
	})
}

// Route POST /api/billing/callback?token=...&PayerID=...
func paymentCallback(ctx *gin.Context) {
	requireOAuthAuthorization(ctx, func(ctx *gin.Context) {
		err := welcomer.Pool.BeginTxFunc(ctx, pgx.TxOptions{}, func(tx pgx.Tx) error {
			// Read "token" and "PayerID" from the query string.
			token := ctx.Query("token")
			payerID := ctx.Query("PayerID")
			guildID := ctx.Query("guild_id")

			if token == "" {
				welcomer.Logger.Warn().Str("PayerID", payerID).Msg("Missing token")

				ctx.JSON(
					http.StatusBadRequest,
					NewBaseResponse(NewMissingParameterError("token"), nil),
				)

				return ErrMissingParameter
			}

			if payerID == "" {
				welcomer.Logger.Warn().Str("token", token).Msg("Missing PayerID")

				ctx.JSON(
					http.StatusBadRequest,
					NewBaseResponse(NewMissingParameterError("PayerID"), nil),
				)

				return ErrMissingParameter
			}

			transactions, err := welcomer.Queries.GetUserTransactionsByTransactionID(ctx, token)
			if err != nil {
				welcomer.Logger.Error().
					Err(err).
					Str("token", token).
					Msg("Failed to get user transactions by transaction ID")

				ctx.JSON(
					http.StatusInternalServerError,
					NewBaseResponse(NewGenericErrorWithLineNumber(), nil),
				)

				return err
			}

			if len(transactions) == 0 {
				welcomer.Logger.Warn().Str("token", token).Msg("No user transactions found")

				ctx.JSON(
					http.StatusInternalServerError,
					NewBaseResponse(NewGenericErrorWithLineNumber(), nil),
				)

				return err
			}

			user := tryGetUser(ctx)
			transaction := transactions[0]

			if transaction.UserID != int64(user.ID) {
				welcomer.Logger.Warn().
					Str("token", token).
					Int64("userID", transaction.UserID).
					Int64("user.ID", int64(user.ID)).
					Msg("User ID does not match")

				ctx.JSON(
					http.StatusInternalServerError,
					NewBaseResponse(NewGenericErrorWithLineNumber(), nil),
				)

				return err
			}

			if transaction.TransactionStatus != int32(database.TransactionStatusPending) {
				welcomer.Logger.Warn().
					Str("token", token).
					Str("transactionStatus", database.TransactionStatus(transaction.TransactionStatus).String()).
					Msg("Transaction is not pending")

				ctx.JSON(
					http.StatusInternalServerError,
					NewBaseResponse(NewGenericErrorWithLineNumber(), nil),
				)

				return err
			}

			// Get order
			order, err := backend.PaypalClient.GetOrder(ctx, token)
			if err != nil {
				welcomer.Logger.Error().Err(err).Str("token", token).Msg("Failed to get order")

				ctx.JSON(
					http.StatusInternalServerError,
					NewBaseResponse(ErrGetOrderValidationFailed, nil),
				)

				return err
			}

			if len(order.PurchaseUnits) == 0 || len(order.PurchaseUnits[0].Items) == 0 {
				welcomer.Logger.Warn().Str("token", token).Msg("No purchase units or items found")

				ctx.JSON(
					http.StatusInternalServerError,
					NewBaseResponse(ErrGetOrderValidationFailed, nil),
				)

				return err
			}

			// Fetch SKU from the order.
			skuName := order.PurchaseUnits[0].Items[0].SKU

			pricing := getSKUPricing()

			sku, ok := pricing[welcomer.SKUName(skuName)]
			if !ok {
				welcomer.Logger.Warn().Str("sku", skuName).Msg("Invalid SKU")

				ctx.JSON(http.StatusBadRequest, NewBaseResponse(ErrInvalidSKU, nil))

				return err
			}

			// Capture the order
			authorizeResponse, err := backend.PaypalClient.CaptureOrder(
				ctx,
				token,
				paypal.CaptureOrderRequest{},
			)
			if err != nil || authorizeResponse.Status != paypal.OrderStatusCompleted {
				welcomer.Logger.Error().
					Err(err).
					Str("token", token).
					Str("status", authorizeResponse.Status).
					Msg("Failed to authorize order")

				// Create a user transaction.
				_, err = welcomer.CreateTransactionForUser(
					ctx,
					user.ID,
					database.PlatformTypePaypal,
					database.TransactionStatusPending,
					authorizeResponse.ID,
					transaction.CurrencyCode,
					transaction.Amount,
				)
				if err != nil {
					welcomer.Logger.Error().Err(err).Msg("Failed to create user transaction")
				}

				ctx.JSON(
					http.StatusInternalServerError,
					NewBaseResponse(ErrCaptureOrderFailed, nil),
				)

				return err
			}

			// Create a user transaction.
			userTransaction, err := welcomer.CreateTransactionForUser(
				ctx,
				user.ID,
				database.PlatformTypePaypal,
				database.TransactionStatusCompleted,
				authorizeResponse.ID,
				transaction.CurrencyCode,
				transaction.Amount,
			)
			if err != nil {
				welcomer.Logger.Error().Err(err).Msg("Failed to create user transaction")

				ctx.JSON(
					http.StatusInternalServerError,
					NewBaseResponse(ErrCreateTransactionFailed, nil),
				)

				return err
			}

			startedAt := time.Time{}
			expiresAt := startedAt.AddDate(
				0,
				welcomer.If(sku.MonthCount < 0, 120, sku.MonthCount),
				0,
			)

			var guildIDSnowflake discord.Snowflake

			if guildID != "" {
				guildIDInt, _ := welcomer.Atoi(guildID)
				guildIDSnowflake = discord.Snowflake(guildIDInt)
			}

			// Create a new membership for the user.
			err = welcomer.CreateMembershipForUser(
				ctx,
				user.ID,
				userTransaction.TransactionUuid,
				sku.MembershipType,
				expiresAt,
				welcomer.If(guildIDSnowflake != 0, &guildIDSnowflake, nil),
			)
			if err != nil {
				welcomer.Logger.Error().Err(err).Msg("Failed to create new membership")

				ctx.JSON(
					http.StatusInternalServerError,
					NewBaseResponse(ErrCreateMembershipFailed, nil),
				)

				return err
			}

			ctx.Header("Location", "https://"+backend.Options.Domain+"/premium#success")
			ctx.Status(http.StatusTemporaryRedirect)

			return nil
		})
		if err != nil && !ctx.Writer.Written() {
			welcomer.Logger.Error().Err(err).Msg("Failed to process payment")

			ctx.JSON(
				http.StatusInternalServerError,
				NewBaseResponse(NewGenericErrorWithLineNumber(), nil),
			)
		}
	})
}

func downloadAndCache(url string) ([]byte, error) {
	certificateCacheMu.RLock()

	body, ok := certificateCache[url]

	certificateCacheMu.RUnlock()

	if ok {
		return body, nil
	}

	// Download the certificate.
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to download certificate: %s", resp.Status)
	}

	body, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	certificateCacheMu.Lock()
	certificateCache[url] = body
	certificateCacheMu.Unlock()

	return body, nil
}

func validatePaypalWebhook(ctx *gin.Context) ([]byte, bool) {
	headers := ctx.Request.Header

	transmissionID := headers.Get("Paypal-Transmission-Id")
	timeStamp := headers.Get("Paypal-Transmission-Time")
	certURL := headers.Get("Paypal-Cert-Url")

	if transmissionID == "" || timeStamp == "" || certURL == "" {
		welcomer.Logger.Error().Msg("Missing headers")

		return nil, false
	}

	event, err := ctx.GetRawData()
	if err != nil {
		welcomer.Logger.Error().Err(err).Msg("Failed to read event data")

		return nil, false
	}

	webhookID := os.Getenv("PAYPAL_WEBHOOK_ID")

	crc := crc32.ChecksumIEEE(event)
	message := fmt.Sprintf(
		"%s|%s|%s|%d",
		transmissionID,
		timeStamp,
		webhookID,
		crc,
	)

	certPemBytes, err := downloadAndCache(certURL)
	if err != nil {
		welcomer.Logger.Error().Err(err).Msg("Failed to download and cache certificate")

		return event, false
	}

	block, _ := pem.Decode(certPemBytes)
	if block == nil {
		welcomer.Logger.Error().Msg("Failed to decode PEM block containing the certificate")

		return event, false
	}

	certPem, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		welcomer.Logger.Error().Err(err).Msg("Failed to decode certificate")

		return event, false
	}

	signature, err := base64.StdEncoding.DecodeString(headers.Get("Paypal-Transmission-Sig"))
	if err != nil {
		welcomer.Logger.Error().Err(err).Msg("Failed to decode signature")

		return event, false
	}

	hashed := crypto.SHA256.New()
	hashed.Write([]byte(message))

	pub, ok := certPem.PublicKey.(*rsa.PublicKey)
	if !ok {
		welcomer.Logger.Error().Msg("Failed to get public key")

		return event, false
	}

	err = rsa.VerifyPKCS1v15(pub, crypto.SHA256, hashed.Sum(nil), signature)
	if err != nil {
		welcomer.Logger.Error().
			Str("transmissionID", transmissionID).
			Str("timestamp", timeStamp).
			Str("certURL", certURL).
			Str("webhookID", webhookID).
			Str("crc", fmt.Sprintf("%d", crc)).
			Msg("Failed to verify signature")

		return event, false
	}

	welcomer.Logger.Info().
		Str("transmissionID", transmissionID).
		Str("timestamp", timeStamp).
		Str("certURL", certURL).
		Str("webhookID", webhookID).
		Str("crc", fmt.Sprintf("%d", crc)).
		Msg("Successfully verified signature")

	return event, true
}

type PaypalWebhookEvent string

const (
	WebhookEventPaymentSaleCompleted             PaypalWebhookEvent = "PAYMENT.SALE.COMPLETED"
	WebhookEventBillingSubscriptionCreated       PaypalWebhookEvent = "BILLING.SUBSCRIPTION.CREATED"
	WebhookEventBillingSubscriptionActivated     PaypalWebhookEvent = "BILLING.SUBSCRIPTION.ACTIVATED"
	WebhookEventBillingSubscriptionUpdated       PaypalWebhookEvent = "BILLING.SUBSCRIPTION.UPDATED"
	WebhookEventBillingSubscriptionReactivated   PaypalWebhookEvent = "BILLING.SUBSCRIPTION.RE-ACTIVATED"
	WebhookEventBillingSubscriptionExpired       PaypalWebhookEvent = "BILLING.SUBSCRIPTION.EXPIRED"
	WebhookEventBillingSubscriptionCancelled     PaypalWebhookEvent = "BILLING.SUBSCRIPTION.CANCELLED"
	WebhookEventBillingSubscriptionSuspended     PaypalWebhookEvent = "BILLING.SUBSCRIPTION.SUSPENDED"
	WebhookEventBillingSubscriptionPaymentFailed PaypalWebhookEvent = "BILLING.SUBSCRIPTION.PAYMENT.FAILED"
)

// Route POST /api/billing/paypal_webhook
func paypalWebhook(ctx *gin.Context) {
	event, ok := validatePaypalWebhook(ctx)
	if !ok {
		ctx.JSON(http.StatusForbidden, NewBaseResponse(ErrWebhookValidationFailed, nil))

		return
	}

	// Handle different event types
	var webhookEvent paypal.AnyEvent
	if err := json.Unmarshal(event, &webhookEvent); err != nil {
		welcomer.Logger.Error().Err(err).Msg("Failed to unmarshal webhook event")

		ctx.JSON(
			http.StatusInternalServerError,
			NewBaseResponse(NewGenericErrorWithLineNumber(), nil),
		)

		return
	}

	if PaypalWebhookEvent(webhookEvent.EventType) == WebhookEventPaymentSaleCompleted {
		var sale welcomer.PaypalSale

		if err := json.Unmarshal(webhookEvent.Resource, &sale); err != nil {
			welcomer.Logger.Error().Err(err).Msg("Failed to unmarshal resource ID")

			ctx.JSON(
				http.StatusInternalServerError,
				NewBaseResponse(NewGenericErrorWithLineNumber(), nil),
			)

			return
		}

		err := welcomer.HandlePaypalSale(ctx, sale)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, NewBaseResponse(err, nil))

			return
		}

		ctx.JSON(http.StatusOK, NewBaseResponse(nil, nil))
	}

	var subscription paypal.Subscription

	if err := json.Unmarshal(webhookEvent.Resource, &subscription); err != nil {
		welcomer.Logger.Error().Err(err).Msg("Failed to unmarshal subscription")

		ctx.JSON(
			http.StatusInternalServerError,
			NewBaseResponse(NewGenericErrorWithLineNumber(), nil),
		)

		return
	}

	var err error

	switch PaypalWebhookEvent(webhookEvent.EventType) {
	case WebhookEventBillingSubscriptionCreated:
		err = welcomer.OnPaypalSubscriptionCreated(ctx, subscription)
		if err != nil {
			welcomer.Logger.Error().Err(err).Msg("Failed to handle subscription created event")
		}

	case WebhookEventBillingSubscriptionActivated:
		err = welcomer.OnPaypalSubscriptionActivated(ctx, subscription)
		if err != nil {
			welcomer.Logger.Error().Err(err).Msg("Failed to handle subscription activated event")
		}

	case WebhookEventBillingSubscriptionUpdated:
		err = welcomer.OnPaypalSubscriptionUpdated(ctx, subscription)
		if err != nil {
			welcomer.Logger.Error().Err(err).Msg("Failed to handle subscription updated event")
		}

	case WebhookEventBillingSubscriptionReactivated:
		err = welcomer.OnPaypalSubscriptionReactivated(ctx, subscription)
		if err != nil {
			welcomer.Logger.Error().Err(err).Msg("Failed to handle subscription re-activated event")
		}

	case WebhookEventBillingSubscriptionExpired:
		err = welcomer.OnPaypalSubscriptionExpired(ctx, subscription)
		if err != nil {
			welcomer.Logger.Error().Err(err).Msg("Failed to handle subscription expired event")
		}

	case WebhookEventBillingSubscriptionCancelled:
		err = welcomer.OnPaypalSubscriptionCancelled(ctx, subscription)
		if err != nil {
			welcomer.Logger.Error().Err(err).Msg("Failed to handle subscription cancelled event")
		}

	case WebhookEventBillingSubscriptionSuspended:
		err = welcomer.OnPaypalSubscriptionSuspended(ctx, subscription)
		if err != nil {
			welcomer.Logger.Error().Err(err).Msg("Failed to handle subscription suspended event")
		}

	case WebhookEventBillingSubscriptionPaymentFailed:
		err = welcomer.OnPaypalSubscriptionPaymentFailed(ctx, subscription)
		if err != nil {
			welcomer.Logger.Error().
				Err(err).
				Msg("Failed to handle subscription payment failed event")
		}

	default:
		welcomer.Logger.Warn().
			Str("event_type", webhookEvent.EventType).
			RawJSON("data", webhookEvent.Resource).
			Msg("Unhandled event type")
	}

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, NewBaseResponse(err, nil))

		return
	}

	ctx.JSON(http.StatusOK, NewBaseResponse(nil, nil))
}

// These payloads intentionally model only the fields used for membership reconciliation.
type stripeSubscriptionWebhookPayload struct {
	ID               string            `json:"id"`
	Status           string            `json:"status"`
	CurrentPeriodEnd int64             `json:"current_period_end"`
	Metadata         map[string]string `json:"metadata"`
	Items            struct {
		Data []struct {
			Quantity         int64 `json:"quantity"`
			CurrentPeriodEnd int64 `json:"current_period_end"`
		} `json:"data"`
	} `json:"items"`
}

// Stripe has moved the invoice's subscription reference into parent in newer
// API versions, so retain the legacy top-level field as a fallback.
type stripeInvoiceWebhookPayload struct {
	Subscription json.RawMessage   `json:"subscription"`
	Metadata     map[string]string `json:"metadata"`
	Parent       struct {
		SubscriptionDetails struct {
			Subscription json.RawMessage   `json:"subscription"`
			Metadata     map[string]string `json:"metadata"`
		} `json:"subscription_details"`
	} `json:"parent"`
	Lines struct {
		Data []struct {
			Period struct {
				End int64 `json:"end"`
			} `json:"period"`
		} `json:"data"`
	} `json:"lines"`
}

type stripeCheckoutSessionWebhookPayload struct {
	ID            string            `json:"id"`
	Mode          string            `json:"mode"`
	PaymentStatus string            `json:"payment_status"`
	Metadata      map[string]string `json:"metadata"`
}

// stripeWebhook validates the signature before dispatching supported Stripe events.
func stripeWebhook(ctx *gin.Context) {
	secret := os.Getenv("STRIPE_WEBHOOK_SECRET")
	if secret == "" {
		welcomer.Logger.Error().Msg("STRIPE_WEBHOOK_SECRET is not configured")
		ctx.Status(http.StatusInternalServerError)

		return
	}

	body, err := io.ReadAll(io.LimitReader(ctx.Request.Body, stripeWebhookMaxBodySize+1))
	if err != nil {
		welcomer.Logger.Error().Err(err).Msg("Failed to read Stripe webhook")
		ctx.Status(http.StatusBadRequest)

		return
	}
	if len(body) > stripeWebhookMaxBodySize {
		welcomer.Logger.Warn().Msg("Stripe webhook body exceeds size limit")
		ctx.Status(http.StatusRequestEntityTooLarge)

		return
	}

	event, err := webhook.ConstructEventWithOptions(
		body,
		ctx.GetHeader("Stripe-Signature"),
		secret,
		// These minimal payload structs allow the endpoint's API version to
		// differ from the SDK's generated model version.
		webhook.ConstructEventOptions{IgnoreAPIVersionMismatch: true},
	)
	if err != nil {
		welcomer.Logger.Warn().Err(err).Msg("Failed to validate Stripe webhook")
		ctx.Status(http.StatusBadRequest)

		return
	}

	switch event.Type {
	case stripe.EventTypeCheckoutSessionCompleted,
		stripe.EventTypeCheckoutSessionAsyncPaymentSucceeded:
		var payload stripeCheckoutSessionWebhookPayload
		if err := json.Unmarshal(event.Data.Raw, &payload); err != nil {
			welcomer.Logger.Error().Err(err).Msg("Failed to unmarshal Stripe Checkout Session")
			ctx.Status(http.StatusBadRequest)

			return
		}
		if payload.Mode != string(stripe.CheckoutSessionModePayment) {
			break
		}
		if payload.PaymentStatus != "paid" {
			welcomer.Logger.Info().
				Str("event_id", event.ID).
				Str("session_id", payload.ID).
				Str("payment_status", payload.PaymentStatus).
				Msg("Stripe Checkout Session is not paid yet")
			break
		}
		if err := welcomer.HandleStripeOneTimePayment(ctx, welcomer.StripeOneTimePayment{
			ID:       payload.ID,
			Metadata: payload.Metadata,
		}); err != nil {
			welcomer.Logger.Error().Err(err).
				Str("event_id", event.ID).
				Str("session_id", payload.ID).
				Msg("Failed to handle Stripe Checkout payment")
			ctx.Status(http.StatusInternalServerError)

			return
		}

	case stripe.EventTypeCustomerSubscriptionCreated,
		stripe.EventTypeCustomerSubscriptionUpdated,
		stripe.EventTypeCustomerSubscriptionDeleted,
		stripe.EventTypeCustomerSubscriptionPaused,
		stripe.EventTypeCustomerSubscriptionResumed:
		var payload stripeSubscriptionWebhookPayload
		if err := json.Unmarshal(event.Data.Raw, &payload); err != nil {
			welcomer.Logger.Error().Err(err).Msg("Failed to unmarshal Stripe subscription")
			ctx.Status(http.StatusBadRequest)

			return
		}

		subscription, err := toWelcomerStripeSubscription(payload)
		if err == nil {
			err = welcomer.HandleStripeSubscription(ctx, string(event.Type), subscription)
		}
		if err != nil {
			welcomer.Logger.Error().Err(err).
				Str("event_id", event.ID).
				Str("event_type", string(event.Type)).
				Msg("Failed to handle Stripe subscription event")
			ctx.Status(http.StatusInternalServerError)

			return
		}

	case stripe.EventTypeInvoicePaid, stripe.EventTypeInvoicePaymentFailed:
		var payload stripeInvoiceWebhookPayload
		if err := json.Unmarshal(event.Data.Raw, &payload); err != nil {
			welcomer.Logger.Error().Err(err).Msg("Failed to unmarshal Stripe invoice")
			ctx.Status(http.StatusBadRequest)

			return
		}

		subscriptionID, err := stripeObjectID(payload.Parent.SubscriptionDetails.Subscription)
		if err != nil {
			welcomer.Logger.Error().Err(err).Msg("Failed to read Stripe invoice subscription")
			ctx.Status(http.StatusBadRequest)

			return
		}
		if subscriptionID == "" {
			subscriptionID, err = stripeObjectID(payload.Subscription)
			if err != nil {
				welcomer.Logger.Error().Err(err).Msg("Failed to read Stripe invoice subscription")
				ctx.Status(http.StatusBadRequest)

				return
			}
		}
		if subscriptionID == "" {
			welcomer.Logger.Warn().
				Str("event_id", event.ID).
				Msg("Stripe invoice is not associated with a subscription")
			ctx.Status(http.StatusOK)

			return
		}

		metadata := make(map[string]string, len(payload.Parent.SubscriptionDetails.Metadata)+len(payload.Metadata))
		maps.Copy(metadata, payload.Parent.SubscriptionDetails.Metadata)
		maps.Copy(metadata, payload.Metadata)

		var currentPeriodEnd time.Time
		for _, line := range payload.Lines.Data {
			if line.Period.End > 0 &&
				(currentPeriodEnd.IsZero() || line.Period.End > currentPeriodEnd.Unix()) {
				currentPeriodEnd = time.Unix(line.Period.End, 0)
			}
		}

		status := welcomer.StripeSubscriptionStatusActive
		if event.Type == stripe.EventTypeInvoicePaymentFailed {
			status = welcomer.StripeSubscriptionStatusPastDue
		}

		var quantity int64
		if quantityString := metadata[welcomer.StripeMetadataQuantity]; quantityString != "" {
			parsedQuantity, parseErr := strconv.ParseInt(quantityString, 10, 64)
			if parseErr != nil {
				welcomer.Logger.Error().
					Err(parseErr).
					Str("quantity", quantityString).
					Msg("Invalid quantity in Stripe invoice metadata")
				ctx.Status(http.StatusBadRequest)

				return
			}
			if parsedQuantity <= 0 {
				welcomer.Logger.Error().
					Str("quantity", quantityString).
					Msg("Stripe invoice metadata quantity must be positive")
				ctx.Status(http.StatusBadRequest)

				return
			}
			quantity = parsedQuantity
		} else if event.Type == stripe.EventTypeInvoicePaid {
			welcomer.Logger.Error().
				Str("event_id", event.ID).
				Msg("Stripe invoice metadata is missing quantity")
			ctx.Status(http.StatusInternalServerError)

			return
		}

		err = welcomer.HandleStripeSubscription(ctx, string(event.Type), welcomer.StripeSubscription{
			ID:               subscriptionID,
			Status:           status,
			CurrentPeriodEnd: currentPeriodEnd,
			Quantity:         quantity,
			Metadata:         metadata,
		})
		if err != nil {
			welcomer.Logger.Error().Err(err).
				Str("event_id", event.ID).
				Str("event_type", string(event.Type)).
				Msg("Failed to handle Stripe invoice event")
			ctx.Status(http.StatusInternalServerError)

			return
		}

	default:
		// Acknowledge unrelated events so Stripe does not retry them.
		welcomer.Logger.Info().
			Str("event_id", event.ID).
			Str("event_type", string(event.Type)).
			Msg("Ignoring Stripe webhook event")
	}

	ctx.Status(http.StatusOK)
}

// toWelcomerStripeSubscription normalizes period boundaries exposed at the
// subscription or subscription-item level and totals item quantities.
func toWelcomerStripeSubscription(
	payload stripeSubscriptionWebhookPayload,
) (welcomer.StripeSubscription, error) {
	var currentPeriodEnd time.Time
	if payload.CurrentPeriodEnd > 0 {
		currentPeriodEnd = time.Unix(payload.CurrentPeriodEnd, 0)
	}

	var quantity int64
	for _, item := range payload.Items.Data {
		quantity += item.Quantity
		if item.CurrentPeriodEnd > 0 &&
			(currentPeriodEnd.IsZero() || item.CurrentPeriodEnd > currentPeriodEnd.Unix()) {
			currentPeriodEnd = time.Unix(item.CurrentPeriodEnd, 0)
		}
	}
	if payload.ID == "" {
		return welcomer.StripeSubscription{}, errors.New("Stripe subscription is missing an ID")
	}

	return welcomer.StripeSubscription{
		ID:               payload.ID,
		Status:           payload.Status,
		CurrentPeriodEnd: currentPeriodEnd,
		Quantity:         quantity,
		Metadata:         payload.Metadata,
	}, nil
}

// stripeObjectID accepts expandable Stripe fields in either ID or object form.
func stripeObjectID(raw json.RawMessage) (string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return "", nil
	}

	var id string
	if err := json.Unmarshal(raw, &id); err == nil {
		return id, nil
	}

	var object struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &object); err != nil {
		return "", err
	}

	return object.ID, nil
}

func registerBillingRoutes(g *gin.Engine) {
	g.GET("/api/billing/skus", getSKUs)
	g.POST("/api/billing/payments", createPayment)
	g.POST("/api/billing/stripe_portal", createStripePortalSession)
	g.GET("/api/billing/callback", paymentCallback)
	g.GET("/api/billing/subscription_callback", paymentSubscriptionCallback)
	g.Any("/api/billing/cancelled", paymentCancelled)

	g.POST("/api/billing/paypal_webhook", paypalWebhook)
	g.POST("/api/billing/stripe_webhook", stripeWebhook)
}
