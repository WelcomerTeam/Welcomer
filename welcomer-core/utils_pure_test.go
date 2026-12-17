package welcomer

import (
	"encoding/json"
	"errors"
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/WelcomerTeam/Discord/discord"
	"github.com/WelcomerTeam/Welcomer/welcomer-core/database"
	"github.com/jackc/pgtype"
)

func TestStringUtilities(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{name: "overflow truncates and appends ellipsis", got: Overflow("abcdef", 5), want: "ab..."},
		{name: "overflow preserves short input", got: Overflow("short", 5), want: "short"},
		{name: "truncate at UTF-8 boundary", got: TruncateUTF8("éx", 2), want: "é"},
		{name: "coalesce selects first non-empty", got: Coalesce("", "first", "second"), want: "first"},
		{name: "coalesce all empty", got: Coalesce("", ""), want: ""},
		{name: "format float", got: Ftoa(1.25), want: "1.25"},
		{name: "format integer", got: Itoa(-42), want: "-42"},
		{name: "convert integer slice", got: strings.Join(Int64SliceToString([]int64{1, -2}), ","), want: "1,-2"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.got != test.want {
				t.Errorf("got %q, want %q", test.got, test.want)
			}
		})
	}

	if !CompareStrings("cafe\u0301-au-lait", "café") {
		t.Error("CompareStrings should match canonically equivalent Unicode")
	}
	if CompareStrings("coffee", "tea") {
		t.Error("CompareStrings unexpectedly matched unrelated strings")
	}
	if values := StringSliceToInt64([]string{"12", "bad", "-3"}); len(values) != 2 || values[0] != 12 || values[1] != -3 {
		t.Errorf("StringSliceToInt64() = %v, want [12 -3]", values)
	}
}

func TestNumericAndTimeParsingHelpers(t *testing.T) {
	if got, err := Atoi("-12"); err != nil || got != -12 {
		t.Errorf("Atoi(-12) = (%d, %v), want (-12, nil)", got, err)
	}
	if _, err := Atoi("12x"); err == nil {
		t.Error("Atoi accepted malformed input")
	}
	if !TryParseBool("true") || TryParseBool("not-a-bool") {
		t.Error("TryParseBool did not handle valid and invalid input")
	}
	if got := TryParseInt("42"); got != 42 || TryParseInt("invalid") != 0 {
		t.Errorf("TryParseInt results = %d and %d, want 42 and 0", got, TryParseInt("invalid"))
	}
	if got := TryParseFloat("1.5"); got != 1.5 || TryParseFloat("invalid") != 0 {
		t.Errorf("TryParseFloat results = %v and %v, want 1.5 and 0", got, TryParseFloat("invalid"))
	}

	wantTime := time.Date(2024, time.January, 2, 3, 4, 5, 0, time.UTC)
	if got := TryParseTime("2024-01-02T03:04:05Z"); !got.Equal(wantTime) {
		t.Errorf("TryParseTime() = %v, want %v", got, wantTime)
	}
	if got := TryParseTime("invalid"); !got.IsZero() {
		t.Errorf("TryParseTime(invalid) = %v, want zero time", got)
	}
	if got := Int64ToStringPointer(0); got != nil {
		t.Errorf("Int64ToStringPointer(0) = %v, want nil", *got)
	}
	if got := Int64ToStringPointer(7); got == nil || *got != "7" {
		t.Errorf("Int64ToStringPointer(7) = %v, want pointer to 7", got)
	}
	if StringPointerToInt64(nil) != 0 {
		t.Error("StringPointerToInt64(nil) should be zero")
	}
	value := "18"
	if got := StringPointerToInt64(&value); got != 18 {
		t.Errorf("StringPointerToInt64() = %d, want 18", got)
	}
}

func TestRetryWithFallback(t *testing.T) {
	t.Run("success skips fallback", func(t *testing.T) {
		calls := 0
		err := RetryWithFallback(
			func() error { calls++; return nil },
			func() error { t.Fatal("fallback called after success"); return nil },
			nil,
		)
		if err != nil || calls != 1 {
			t.Errorf("RetryWithFallback() = (%v, %d calls), want (nil, 1 call)", err, calls)
		}
	})

	t.Run("non-retryable error skips fallback", func(t *testing.T) {
		originalErr := errors.New("original")
		fallbackCalls := 0
		err := RetryWithFallback(
			func() error { return originalErr },
			func() error { fallbackCalls++; return nil },
			func(error) bool { return false },
		)
		if !errors.Is(err, originalErr) || fallbackCalls != 0 {
			t.Errorf("RetryWithFallback() = (%v, %d fallback calls), want original error and no fallback", err, fallbackCalls)
		}
	})

	t.Run("successful fallback retries original", func(t *testing.T) {
		originalCalls := 0
		fallbackCalls := 0
		err := RetryWithFallback(
			func() error {
				originalCalls++
				if originalCalls == 1 {
					return errors.New("retryable")
				}
				return nil
			},
			func() error { fallbackCalls++; return nil },
			nil,
		)
		if err != nil || originalCalls != 2 || fallbackCalls != 1 {
			t.Errorf("RetryWithFallback() = (%v, %d original, %d fallback calls)", err, originalCalls, fallbackCalls)
		}
	})

	t.Run("fallback error is returned", func(t *testing.T) {
		fallbackErr := errors.New("fallback")
		err := RetryWithFallback(
			func() error { return errors.New("original") },
			func() error { return fallbackErr },
			nil,
		)
		if !errors.Is(err, fallbackErr) {
			t.Errorf("RetryWithFallback() error = %v, want fallback error", err)
		}
	})
}

func TestJSONAndColourHelpers(t *testing.T) {
	if got := StringToJsonLiteral("quote: \" slash: \\"); !json.Valid(got) {
		t.Errorf("StringToJsonLiteral() produced invalid JSON: %s", got)
	}
	if got := FormatTextStroke(true); got != 4 {
		t.Errorf("FormatTextStroke(true) = %d, want 4", got)
	}
	if got := FormatTextStroke(false); got != 0 {
		t.Errorf("FormatTextStroke(false) = %d, want 0", got)
	}

	for _, test := range []struct {
		name  string
		value int64
		want  color.RGBA
	}{
		{name: "ARGB channels", value: 0x11223344, want: color.RGBA{R: 0x22, G: 0x33, B: 0x44, A: 0x11}},
		{name: "zero", value: 0, want: color.RGBA{}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := ConvertToRGBA(test.value); got != test.want {
				t.Errorf("ConvertToRGBA(%#x) = %#v, want %#v", test.value, got, test.want)
			}
		})
	}

	for _, test := range []struct {
		input string
		want  color.RGBA
	}{
		{input: "#FFAAAA", want: color.RGBA{R: 255, G: 170, B: 170, A: 255}},
		{input: "#01020304", want: color.RGBA{R: 1, G: 2, B: 3, A: 4}},
		{input: "rgb(1, 2, 3)", want: color.RGBA{R: 1, G: 2, B: 3, A: 255}},
		{input: "rgba(1, 2, 3, 0.5)", want: color.RGBA{R: 1, G: 2, B: 3, A: 127}},
	} {
		got, err := ParseColour(test.input, "")
		if err != nil || *got != test.want {
			t.Errorf("ParseColour(%q) = (%v, %v), want (%v, nil)", test.input, got, err, test.want)
		}
	}
	if got, err := ParseColour("", ""); err != nil || *got != (color.RGBA{R: 255, G: 255, B: 255, A: 255}) {
		t.Errorf("ParseColour(empty) = (%v, %v), want opaque white", got, err)
	}
	if got, err := ParseColour("#xyz", ""); err == nil || got != nil {
		t.Errorf("ParseColour(invalid) = (%v, %v), want error", got, err)
	}
}

func TestValidationHelpersWithoutNetwork(t *testing.T) {
	if !IsValidUnsplashID("Bnr_ZSmqbDY") || IsValidUnsplashID("not an id") {
		t.Error("IsValidUnsplashID() did not accept/reject expected IDs")
	}
	if !IsValidColour("#ffaa00") || IsValidColour("#xyz") {
		t.Error("IsValidColour() did not accept/reject expected values")
	}
	if !IsValidInteger("-5") || IsValidInteger("5.1") {
		t.Error("IsValidInteger() did not accept/reject expected values")
	}
	if !IsValidHex("a1B2c3", false) || !IsValidHex("a1B2c3d4", true) ||
		IsValidHex("a1B2c3d4", false) || IsValidHex("xyzxyz", true) {
		t.Error("IsValidHex() did not enforce length and hexadecimal characters")
	}
	if !IsValidBackground("solid:FFAAAA") || !IsValidBackground("unsplash:Bnr_ZSmqbDY") ||
		IsValidBackground("solid:invalid") {
		t.Error("IsValidBackground() did not accept/reject expected values")
	}
	if !IsValidImageAlignment("center") || IsValidImageAlignment("invalid") ||
		!IsValidImageTheme("default") || IsValidImageTheme("invalid") ||
		!IsValidImageProfileBorderType("circular") || IsValidImageProfileBorderType("invalid") {
		t.Error("image enum validation did not accept/reject expected values")
	}
	if _, ok := IsValidURLWithFormatting("https://cdn.example/{{User.Avatar}}"); !ok {
		// This call intentionally has no network access because the template is accepted directly.
		t.Fatal("placeholder URL should be accepted without DNS resolution")
	}
	if !IsValidUUID("018c186a-4ce5-74c7-b2d1-b0639c2f4686") ||
		IsValidUUID("not-a-uuid") {
		t.Error("IsValidUUID() did not accept/reject expected values")
	}
	if err := IsValidEmbed(`{"embeds":[{"color":16777215}]}`); err != nil {
		t.Errorf("IsValidEmbed(valid) error = %v", err)
	}
	if err := IsValidEmbed(`{"embeds":[{"color":16777216}]}`); err == nil {
		t.Error("IsValidEmbed accepted out-of-range color")
	}
	if err := IsValidEmbed(`not JSON`); err == nil {
		t.Error("IsValidEmbed accepted malformed JSON")
	}
}

func TestJSONBAndMessageEmptinessHelpers(t *testing.T) {
	if !IsJSONBEmpty(nil) || !IsJSONBEmpty([]byte("{}")) || IsJSONBEmpty([]byte(`{"x":1}`)) {
		t.Error("IsJSONBEmpty() returned an unexpected result")
	}
	for _, test := range []struct {
		name string
		json pgtype.JSONB
		want string
	}{
		{name: "undefined defaults to object", json: pgtype.JSONB{}, want: "{}"},
		{name: "existing JSON is retained", json: pgtype.JSONB{Bytes: []byte(`{"a":1}`), Status: pgtype.Present}, want: `{"a":1}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := SetupJSONB(test.json)
			if string(got.Bytes) != test.want {
				t.Errorf("SetupJSONB() = %q, want %q", got.Bytes, test.want)
			}
		})
	}
	if got := string(BytesToJSONB(nil).Bytes); got != "{}" {
		t.Errorf("BytesToJSONB(nil) = %q, want {}", got)
	}
	jsonb := StringToJSONB(`{"x":2}`)
	if got := JSONBToString(jsonb); got != `{"x":2}` {
		t.Errorf("JSONB string round trip = %q", got)
	}
	if got := string(JSONBToBytes(jsonb)); got != `{"x":2}` {
		t.Errorf("JSONB byte round trip = %q", got)
	}
	if got := StringToJSONB("").Bytes; string(got) != "{}" {
		t.Errorf("StringToJSONB(empty) = %q, want {}", got)
	}

	if !IsMessageParamsEmpty(discord.MessageParams{}) {
		t.Error("empty message parameters should be empty")
	}
	if IsMessageParamsEmpty(discord.MessageParams{Content: "hello"}) {
		t.Error("non-empty content should make message parameters non-empty")
	}
	if IsMessageParamsEmpty(discord.MessageParams{Embeds: []discord.Embed{{Description: "details"}}}) {
		t.Error("embed description should make message parameters non-empty")
	}
}

func TestHumanizeDuration(t *testing.T) {
	tests := []struct {
		seconds int
		want    string
	}{
		{seconds: 0, want: ""},
		{seconds: 30, want: "30 seconds"},
		{seconds: 60, want: "1 minute"},
		{seconds: 3661, want: "1 hour and 1 minute and 1 second"},
		{seconds: 31536000 + 86400, want: "1 year, 1 day"},
	}
	for _, test := range tests {
		if got := HumanizeDuration(test.seconds, true); got != test.want {
			t.Errorf("HumanizeDuration(%d, true) = %q, want %q", test.seconds, got, test.want)
		}
	}

	if got := FormatNumber(1234567, database.NumberLocaleIndian); got != "12,34,567" {
		t.Errorf("FormatNumber(Indian) = %q, want %q", got, "12,34,567")
	}
}
