package service

import (
	"context"
	"image"
	"image/color"
	"strings"
	"testing"

	welcomer "github.com/WelcomerTeam/Welcomer/welcomer-core"
)

func TestStylingBuildAndObjectStyleBase(t *testing.T) {
	styling := Styling{"color": "red", "ignored": "", "": "ignored"}
	var builder strings.Builder
	styling.Build(&builder)
	if !strings.Contains(builder.String(), "color:red;") || strings.Contains(builder.String(), "ignored") {
		t.Errorf("Styling.Build() = %q", builder.String())
	}

	layer := welcomer.CustomWelcomerImageLayer{
		Dimensions: [2]int{200, 100},
		Position:   [2]int{10, 20},
		Rotation:   30,
		InvertedX:  true,
	}
	got := getObjectStyleBase(layer, 5, 2)
	want := map[string]string{
		"position":  "absolute",
		"z-index":   "3",
		"width":     "200px",
		"height":    "100px",
		"left":      "10px",
		"top":       "20px",
		"transform": "rotate(30deg)scale(-1,1)",
	}
	for key, value := range want {
		if got[key] != value {
			t.Errorf("style[%q] = %q, want %q", key, got[key], value)
		}
	}

	defaults := getObjectStyleBase(welcomer.CustomWelcomerImageLayer{}, 1, 0)
	if defaults["width"] != "0px" || defaults["height"] != "0px" ||
		defaults["left"] != "0px" || defaults["top"] != "0px" ||
		defaults["transform"] != "scale(1,1)" {
		t.Errorf("default object style = %#v", defaults)
	}
}

func TestCanvasAndObjectStyle(t *testing.T) {
	ctx := &ImageGenerationContext{Context: context.Background()}
	service := &ImageService{}
	canvas := service.getCanvasStyle(ctx, welcomer.CustomWelcomerImage{
		Fill:       "#abc",
		Dimensions: [2]int{},
		Stroke:     &welcomer.CustomWelcomerImageStroke{Width: 2, Color: "#123"},
	})
	if canvas["width"] != "1000px" || canvas["height"] != "300px" ||
		canvas["background"] != "#abc center / cover no-repeat" ||
		canvas["border"] != "2px solid #123" {
		t.Errorf("canvas style = %#v", canvas)
	}

	object := service.getObjectStyle(ctx, welcomer.CustomWelcomerImageLayer{
		Type:         welcomer.CustomWelcomerImageLayerTypeShapeCircle,
		BorderRadius: [4]string{"5", "10%", "15", "20%"},
		Stroke:       &welcomer.CustomWelcomerImageStroke{Width: 1, Color: "#123"},
	}, 2, 0, "")
	if object["border-radius"] != "100%" || object["border"] != "1px solid #123" ||
		object["z-index"] != "0" || object["transform"] != "" {
		t.Errorf("circle object style = %#v", object)
	}
}

func TestImageLuminanceHelpers(t *testing.T) {
	if !isLightColorLuminance(65535, 65535, 65535, 0.7) ||
		isLightColorLuminance(0, 0, 0, 0.7) {
		t.Error("isLightColorLuminance() did not distinguish light and dark colors")
	}

	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.SetRGBA(0, 0, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	src.SetRGBA(1, 0, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	got, ok := getCommonLuminance(src, 0.7)
	if !ok || got.R != 255 || got.G != 255 || got.B != 255 {
		t.Errorf("getCommonLuminance() = (%#v, %t), want white, true", got, ok)
	}
	if got := getImageLumainceAsHex(src); got != "#ffffff" {
		t.Errorf("getImageLumainceAsHex() = %q, want #ffffff", got)
	}

	dark := image.NewRGBA(image.Rect(0, 0, 1, 1))
	dark.SetRGBA(0, 0, color.RGBA{A: 255})
	if _, ok := getCommonLuminance(dark, 0.7); ok {
		t.Error("getCommonLuminance() found a light color in a dark image")
	}
}

func TestNormalizeBorderRadiusAndTextShadow(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "", want: "0px"},
		{input: "5", want: "5px"},
		{input: "25%", want: "25%"},
	}
	for _, test := range tests {
		if got := normalizeBorderRadius(test.input); got != test.want {
			t.Errorf("normalizeBorderRadius(%q) = %q, want %q", test.input, got, test.want)
		}
	}

	if got, want := generateTextShadow(0, "red"), "-0px -0px 0 red"; got != want {
		t.Errorf("generateTextShadow(0) = %q, want %q", got, want)
	}
	if got := generateTextShadow(1, "red"); !strings.Contains(got, "0px 0px 0 red") || !strings.Contains(got, "1px 0px 0 red") {
		t.Errorf("generateTextShadow(1) did not include expected shadow offsets: %q", got)
	}
}
