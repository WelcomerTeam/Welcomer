package backend

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/WelcomerTeam/Welcomer/welcomer-core"
)

func TestPureSettingsValidators(t *testing.T) {
	if err := doValidateRules(&GuildSettingsRules{Rules: []string{"valid"}}); err != nil {
		t.Fatalf("doValidateRules(valid) = %v", err)
	}
	if err := doValidateRules(&GuildSettingsRules{Rules: make([]string, welcomer.MaxRuleCount+1)}); !errors.Is(err, ErrListTooLong) {
		t.Errorf("doValidateRules(too many) = %v, want ErrListTooLong", err)
	}
	if err := doValidateRules(&GuildSettingsRules{Rules: []string{string(bytes.Repeat([]byte("x"), welcomer.MaxRuleLength+1))}}); !errors.Is(err, ErrStringTooLong) {
		t.Errorf("doValidateRules(long rule) = %v, want ErrStringTooLong", err)
	}

	bio := string(bytes.Repeat([]byte("b"), 191))
	if err := doValidateCustomisation(&GuildSettingsCustomisation{Bio: &bio}); err == nil {
		t.Error("doValidateCustomisation() accepted a bio longer than 190 characters")
	}
	nickname := string(bytes.Repeat([]byte("n"), 33))
	if err := doValidateCustomisation(&GuildSettingsCustomisation{Nickname: &nickname}); err == nil {
		t.Error("doValidateCustomisation() accepted a nickname longer than 32 characters")
	}
	if err := doValidateCustomisation(nil); err != nil {
		t.Errorf("doValidateCustomisation(nil) = %v", err)
	}

	if err := doValidateSettings(&GuildSettingsSettings{NumberLocale: "commas"}); err != nil {
		t.Errorf("doValidateSettings(valid locale) = %v", err)
	}
	if err := doValidateSettings(&GuildSettingsSettings{NumberLocale: "invalid"}); err == nil {
		t.Error("doValidateSettings() accepted an invalid number locale")
	}
	if err := doValidateLeaver(&GuildSettingsLeaver{MessageFormat: "invalid"}); err == nil {
		t.Error("doValidateLeaver() accepted invalid embed JSON")
	}
	if err := doValidateBorderwall(&GuildSettingsBorderwall{MessageVerified: "invalid"}); err == nil {
		t.Error("doValidateBorderwall() accepted invalid embed JSON")
	}
}

func TestCustomImageValidators(t *testing.T) {
	var encoded bytes.Buffer
	source := image.NewRGBA(image.Rect(0, 0, 4, 3))
	source.Set(0, 0, color.RGBA{R: 255, A: 255})
	if err := png.Encode(&encoded, source); err != nil {
		t.Fatal(err)
	}
	if err := doValidateImageForCustomisation(encoded.Bytes(), 4, 3); err != nil {
		t.Errorf("valid PNG = %v", err)
	}
	if err := doValidateImageForCustomisation(encoded.Bytes(), 3, 3); !errors.Is(err, ErrResolutionTooHigh) {
		t.Errorf("oversized PNG = %v, want ErrResolutionTooHigh", err)
	}
	if err := doValidateImageForCustomisation([]byte("not an image"), 100, 100); !errors.Is(err, ErrFileNotSupported) {
		t.Errorf("unsupported image = %v, want ErrFileNotSupported", err)
	}
	if err := doValidateImageForCustomisation([]byte("\x89PNG\r\n\x1a\nnot-an-image"), 100, 100); err == nil {
		t.Error("malformed PNG was accepted")
	}

	if err := doValidateCustomImageBuilder(&welcomer.CustomWelcomerImage{Dimensions: [2]int{100, 100}}); err != nil {
		t.Errorf("valid custom image dimensions = %v", err)
	}
	if err := doValidateCustomImageBuilder(&welcomer.CustomWelcomerImage{}); !errors.Is(err, ErrDimensionTooSmall) {
		t.Errorf("zero dimensions = %v, want ErrDimensionTooSmall", err)
	}
	if err := doValidateCustomImageBuilder(&welcomer.CustomWelcomerImage{Dimensions: [2]int{2000, 100}}); !errors.Is(err, ErrDimensionTooLarge) {
		t.Errorf("oversized dimensions = %v, want ErrDimensionTooLarge", err)
	}
	tooManyLayers := &welcomer.CustomWelcomerImage{
		Dimensions: [2]int{100, 100},
		Layers:     make([]welcomer.CustomWelcomerImageLayer, MaxCustomBuilderLayers+1),
	}
	if err := doValidateCustomImageBuilder(tooManyLayers); !errors.Is(err, ErrTooManyLayers) {
		t.Errorf("too many layers = %v, want ErrTooManyLayers", err)
	}
}

func TestWelcomerSettingsValidator(t *testing.T) {
	settings := &GuildSettingsWelcomer{
		Text:   &GuildSettingsWelcomerText{},
		Images: &GuildSettingsWelcomerImages{},
		DMs:    &GuildSettingsWelcomerDms{},
	}
	if err := doValidateWelcomer(settings); err != nil {
		t.Fatalf("empty disabled settings = %v", err)
	}
	settings.Text.ToggleEnabled = true
	if err := doValidateWelcomer(settings); !errors.Is(err, ErrRequired) {
		t.Errorf("enabled text without message/channel = %v, want ErrRequired", err)
	}
}
