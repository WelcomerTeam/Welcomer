package backend

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/WelcomerTeam/Welcomer/welcomer-core"
	"github.com/WelcomerTeam/Welcomer/welcomer-core/database"
	"github.com/stripe/stripe-go/v82"
)

func TestToWelcomerStripeSubscription(t *testing.T) {
	payload := stripeSubscriptionWebhookPayload{
		ID:     "sub_123",
		Status: "active",
		Metadata: map[string]string{
			"user_id": "123",
		},
	}
	payload.CurrentPeriodEnd = 1_800_000_000
	payload.Items.Data = []struct {
		Quantity         int64 `json:"quantity"`
		CurrentPeriodEnd int64 `json:"current_period_end"`
	}{
		{Quantity: 2, CurrentPeriodEnd: 1_900_000_000},
		{Quantity: 1, CurrentPeriodEnd: 1_850_000_000},
	}

	got, err := toWelcomerStripeSubscription(payload)
	if err != nil {
		t.Fatalf("toWelcomerStripeSubscription returned error: %v", err)
	}
	if got.ID != payload.ID || got.Status != payload.Status {
		t.Fatalf("unexpected subscription identity/status: %+v", got)
	}
	if got.Quantity != 3 {
		t.Fatalf("quantity = %d, want 3", got.Quantity)
	}
	if want := time.Unix(1_900_000_000, 0); !got.CurrentPeriodEnd.Equal(want) {
		t.Fatalf("current period end = %s, want %s", got.CurrentPeriodEnd, want)
	}
	if got.Metadata["user_id"] != "123" {
		t.Fatalf("metadata was not preserved: %#v", got.Metadata)
	}
}

func TestToWelcomerStripeSubscriptionLeavesMissingPeriodEndZero(t *testing.T) {
	payload := stripeSubscriptionWebhookPayload{
		ID:     "sub_123",
		Status: "active",
	}
	payload.Items.Data = []struct {
		Quantity         int64 `json:"quantity"`
		CurrentPeriodEnd int64 `json:"current_period_end"`
	}{
		{Quantity: 1},
	}

	got, err := toWelcomerStripeSubscription(payload)
	if err != nil {
		t.Fatalf("toWelcomerStripeSubscription returned error: %v", err)
	}
	if !got.CurrentPeriodEnd.IsZero() {
		t.Fatalf("current period end = %s, want zero time", got.CurrentPeriodEnd)
	}
}

func TestToWelcomerStripeSubscriptionDoesNotInventQuantity(t *testing.T) {
	got, err := toWelcomerStripeSubscription(stripeSubscriptionWebhookPayload{
		ID:     "sub_123",
		Status: "active",
	})
	if err != nil {
		t.Fatalf("toWelcomerStripeSubscription returned error: %v", err)
	}
	if got.Quantity != 0 {
		t.Fatalf("quantity = %d, want 0 when Stripe omits subscription items", got.Quantity)
	}
}

func TestStripeObjectID(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "string ID", raw: `"sub_123"`, want: "sub_123"},
		{name: "expanded object", raw: `{"id":"sub_456"}`, want: "sub_456"},
		{name: "null", raw: "null", want: ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := stripeObjectID(json.RawMessage(test.raw))
			if err != nil {
				t.Fatalf("stripeObjectID returned error: %v", err)
			}
			if got != test.want {
				t.Fatalf("stripeObjectID = %q, want %q", got, test.want)
			}
		})
	}
}

func TestNewStripeCheckoutSessionParamsUsesPriceRecurrence(t *testing.T) {
	metadata := map[string]string{"membership_type": "welcomerPro"}
	tests := []struct {
		name                 string
		recurring            bool
		wantMode             stripe.CheckoutSessionMode
		wantSubscriptionData bool
	}{
		{
			name:     "one-time SKU",
			wantMode: stripe.CheckoutSessionModePayment,
		},
		{
			name:                 "recurring price",
			recurring:            true,
			wantMode:             stripe.CheckoutSessionModeSubscription,
			wantSubscriptionData: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			params := newStripeCheckoutSessionParams(
				"price_123",
				"example.com",
				"txn_123",
				welcomer.CurrencyGBP,
				test.recurring,
				metadata,
			)

			if params.Mode == nil || *params.Mode != string(test.wantMode) {
				t.Fatalf("mode = %v, want %q", params.Mode, test.wantMode)
			}
			if params.Currency == nil || *params.Currency != "gbp" {
				t.Fatalf("currency = %v, want gbp", params.Currency)
			}
			if (params.SubscriptionData != nil) != test.wantSubscriptionData {
				t.Fatalf(
					"subscription data present = %t, want %t",
					params.SubscriptionData != nil,
					test.wantSubscriptionData,
				)
			}
			if params.Metadata["membership_type"] != metadata["membership_type"] {
				t.Fatalf("session metadata = %#v, want %#v", params.Metadata, metadata)
			}
			if test.wantSubscriptionData &&
				params.SubscriptionData.Metadata["membership_type"] != metadata["membership_type"] {
				t.Fatalf(
					"subscription metadata = %#v, want %#v",
					params.SubscriptionData.Metadata,
					metadata,
				)
			}
		})
	}
}

func TestNewStripeCheckoutMetadataIncludesInvoiceQuantity(t *testing.T) {
	metadata := newStripeCheckoutMetadata(
		123,
		"txn_123",
		welcomer.PricingSKU{
			MembershipType: database.MembershipTypeWelcomerPro,
			MonthCount:     1,
		},
		456,
	)

	if metadata[welcomer.StripeMetadataQuantity] != "1" {
		t.Fatalf("quantity metadata = %q, want 1", metadata[welcomer.StripeMetadataQuantity])
	}
	if metadata[welcomer.StripeMetadataGuildID] != "456" {
		t.Fatalf("guild metadata = %q, want 456", metadata[welcomer.StripeMetadataGuildID])
	}
}

func TestStripeCurrenciesForSKUUsesConfiguredCosts(t *testing.T) {
	currencies := []welcomer.Currency{
		welcomer.CurrencyEUR,
		welcomer.CurrencyGBP,
		welcomer.CurrencyUSD,
	}
	sku := welcomer.PricingSKU{
		StripePriceID: "price_123",
		Costs: map[welcomer.Currency]string{
			welcomer.CurrencyEUR: "12.00",
			welcomer.CurrencyUSD: "12.00",
		},
	}

	got := stripeCurrenciesForSKU(sku, currencies)
	if len(got) != 2 || got[0] != welcomer.CurrencyEUR || got[1] != welcomer.CurrencyUSD {
		t.Fatalf("supported currencies = %v, want [EUR USD]", got)
	}

	sku.StripePriceID = ""
	if got := stripeCurrenciesForSKU(sku, currencies); len(got) != 0 {
		t.Fatalf("supported currencies without a Stripe Price ID = %v, want none", got)
	}
}
