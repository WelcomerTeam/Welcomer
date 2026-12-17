package service

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/WelcomerTeam/Welcomer/welcomer-core"
)

func TestMakeFlagOrientation(t *testing.T) {
	colours := []color.Color{
		color.RGBA{R: 255, A: 255},
		color.RGBA{B: 255, A: 255},
	}
	size := image.Rect(0, 0, 4, 2)

	vertical := makeFlag(colours, size, true)
	if got := color.RGBAModel.Convert(vertical.At(0, 0)).(color.RGBA); got != (color.RGBA{R: 255, A: 255}) {
		t.Errorf("vertical flag top = %#v, want red", got)
	}
	if got := color.RGBAModel.Convert(vertical.At(0, 1)).(color.RGBA); got != (color.RGBA{B: 255, A: 255}) {
		t.Errorf("vertical flag bottom = %#v, want blue", got)
	}

	horizontal := makeFlag(colours, size, false)
	if got := color.RGBAModel.Convert(horizontal.At(0, 0)).(color.RGBA); got != (color.RGBA{R: 255, A: 255}) {
		t.Errorf("horizontal flag left = %#v, want red", got)
	}
	if got := color.RGBAModel.Convert(horizontal.At(3, 0)).(color.RGBA); got != (color.RGBA{B: 255, A: 255}) {
		t.Errorf("horizontal flag right = %#v, want blue", got)
	}
}

func TestFetchBackgroundPureVariants(t *testing.T) {
	service := &ImageService{}

	solid, err := service.FetchBackgroundSolid("#123456")
	if err != nil || len(solid.Frames) != 1 || solid.Format != welcomer.ImageFileTypeImagePng {
		t.Fatalf("FetchBackgroundSolid() = (%#v, %v)", solid, err)
	}
	if got := color.RGBAModel.Convert(solid.Frames[0].At(0, 0)).(color.RGBA); got != (color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 255}) {
		t.Errorf("solid pixel = %#v", got)
	}
	if _, err := service.FetchBackgroundSolid("invalid"); err == nil {
		t.Error("FetchBackgroundSolid accepted an invalid color")
	}

	transparent, err := service.FetchBackgroundSolidProfile(nil)
	if err != nil || len(transparent.Frames) != 1 {
		t.Fatalf("FetchBackgroundSolidProfile(nil) = (%#v, %v)", transparent, err)
	}
	if got := color.RGBAModel.Convert(transparent.Frames[0].At(0, 0)).(color.RGBA); got.A != 0 {
		t.Errorf("nil avatar background alpha = %d, want transparent", got.A)
	}

	stripes, err := service.FetchBackgroundStripes("v:ff0000,0000ff", image.Rect(0, 0, 2, 2))
	if err != nil || stripes.Config.Width != 2 || stripes.Config.Height != 2 {
		t.Fatalf("FetchBackgroundStripes() = (%#v, %v)", stripes, err)
	}
	if got := color.RGBAModel.Convert(stripes.Frames[0].At(0, 0)).(color.RGBA); got != (color.RGBA{R: 255, A: 255}) {
		t.Errorf("vertical stripe top = %#v, want red", got)
	}
	if got := color.RGBAModel.Convert(stripes.Frames[0].At(0, 1)).(color.RGBA); got != (color.RGBA{B: 255, A: 255}) {
		t.Errorf("vertical stripe bottom = %#v, want blue", got)
	}
}

func TestOpenImageAndPNGEncoding(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 2, 3))
	source.Set(1, 2, color.RGBA{R: 1, G: 2, B: 3, A: 255})
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, source); err != nil {
		t.Fatal(err)
	}

	opened, err := openImage(encoded.Bytes(), welcomer.ImageFileTypeImagePng.String())
	if err != nil || opened.Format != welcomer.ImageFileTypeImagePng ||
		opened.Config.Width != 2 || opened.Config.Height != 3 || len(opened.Frames) != 1 {
		t.Fatalf("openImage() = (%#v, %v)", opened, err)
	}
	fallback, err := openImage(encoded.Bytes(), "bogus")
	if err != nil || fallback.Format != welcomer.ImageFileTypeImagePng {
		t.Errorf("openImage(unknown format) = (%#v, %v), want PNG fallback", fallback, err)
	}
	if _, err := openImage([]byte("not an image"), welcomer.ImageFileTypeImagePng.String()); err == nil {
		t.Error("openImage accepted invalid image data")
	}

	output, format, err := encodeFramesAsPng(source)
	if err != nil || format != welcomer.ImageFileTypeImagePng {
		t.Fatalf("encodeFramesAsPng() = (%d bytes, %v, %v)", len(output), format, err)
	}
	decoded, _, err := image.Decode(bytes.NewReader(output))
	if err != nil || decoded.Bounds().Dx() != 2 || decoded.Bounds().Dy() != 3 {
		t.Errorf("encoded PNG decode = (%v, %v)", decoded, err)
	}

	if _, format, err := encodeFrames(nil, FullImage{}); err != ErrMissingFrames || format != welcomer.ImageFileTypeUnknown {
		t.Errorf("encodeFrames(empty) = (%v, %v), want missing-frames error and unknown format", format, err)
	}
}

func TestAvatarImageHelpers(t *testing.T) {
	transparentImage := image.NewRGBA(image.Rect(0, 0, 24, 24))
	if got, padding := hasImageTransparentBorder(transparentImage, 24, 24); !got || padding != 3 {
		t.Errorf("transparent border = (%t, %d), want (true, 3)", got, padding)
	}
	opaqueImage := image.NewRGBA(image.Rect(0, 0, 24, 24))
	for y := 0; y < 24; y++ {
		for x := 0; x < 24; x++ {
			opaqueImage.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
		}
	}
	if got, _ := hasImageTransparentBorder(opaqueImage, 24, 24); got {
		t.Error("opaque image was considered to have a transparent border")
	}

	for _, curve := range []welcomer.ImageProfileBorderType{
		welcomer.ImageProfileBorderTypeCircular,
		welcomer.ImageProfileBorderTypeRounded,
		welcomer.ImageProfileBorderTypeSquared,
	} {
		got, err := applyAvatarEffects(opaqueImage, GenerateImageOptions{
			ProfileBorderWidth: 2,
			ProfileBorderColor: color.RGBA{B: 255, A: 255},
			ProfileBorderCurve: curve,
		})
		if err != nil || got.Bounds().Dx() != 28 || got.Bounds().Dy() != 28 {
			t.Errorf("applyAvatarEffects(%v) = (%v, %v), want 28x28 image", curve, got, err)
		}
	}
	if got, err := applyAvatarEffects(opaqueImage, GenerateImageOptions{ProfileBorderCurve: welcomer.ImageProfileBorderType(99)}); err != ErrUnknownProfileBorderType || got != opaqueImage {
		t.Errorf("applyAvatarEffects(unknown) = (%v, %v), want original image and error", got, err)
	}

	rounded := roundImage(opaqueImage, 100)
	if rounded.Bounds() != opaqueImage.Bounds() {
		t.Errorf("roundImage() bounds = %v, want %v", rounded.Bounds(), opaqueImage.Bounds())
	}
}

func TestGenerateImageRequestToOptions(t *testing.T) {
	request := welcomer.GenerateImageOptionsRaw{
		ShowAvatar:         true,
		AvatarURL:          "https://example.test/avatar",
		Background:         "solid:ffffff",
		Text:               "hello",
		TextFont:           "font",
		TextColor:          0x11223344,
		UserID:             10,
		ProfileBorderColor: 0x55667788,
		GuildID:            20,
		ImageBorderColor:   0x99aabbcc,
		TextStrokeColor:    0xddeeff00,
		Theme:              int32(welcomer.ImageThemeCard),
		TextAlign:          int32(welcomer.ImageAlignmentRight),
		ImageBorderWidth:   2,
		ProfileFloat:       int32(welcomer.ImageAlignmentLeft),
		ProfileBorderWidth: 3,
		ProfileBorderCurve: int32(welcomer.ImageProfileBorderTypeRounded),
		TextStroke:         true,
		AllowAnimated:      true,
	}
	got := generateImageRequestToOptions(request)
	if !got.ShowAvatar || !got.AllowAnimated || got.AvatarURL != request.AvatarURL ||
		got.GuildID != 20 || got.UserID != 10 || got.Theme != welcomer.ImageThemeCard ||
		got.Text != "hello" || got.TextFont != "font" || got.TextStroke != 4 ||
		got.ImageBorderWidth != 2 || got.ProfileBorderWidth != 3 ||
		got.ProfileBorderCurve != welcomer.ImageProfileBorderTypeRounded {
		t.Errorf("generateImageRequestToOptions() = %#v", got)
	}
	if got.TextColor != (color.RGBA{R: 0x22, G: 0x33, B: 0x44, A: 0x11}) {
		t.Errorf("converted text color = %#v", got.TextColor)
	}
}
