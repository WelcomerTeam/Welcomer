package welcomer

import (
	"testing"
)

func TestParseBackground(t *testing.T) {
	tests := []struct {
		input string
		want  Background
		ok    bool
	}{
		{input: "solid:FFAAAA", want: Background{Value: "FFAAAA", Type: BackgroundTypeSolid}, ok: true},
		{input: "solid:profile", want: Background{Type: BackgroundTypeSolidProfile}, ok: true},
		{input: "unsplash:Bnr_ZSmqbDY", want: Background{Value: "Bnr_ZSmqbDY", Type: BackgroundTypeUnsplash}, ok: true},
		{input: "stripes:red,blue", want: Background{Value: "red,blue", Type: BackgroundTypeStripes}, ok: true},
		{input: "custom:asset-id", want: Background{Value: "asset-id", Type: BackgroundTypeWelcomer}, ok: true},
		{input: "unknown", want: Background{Value: "unknown", Type: BackgroundTypeDefault}, ok: true},
		{input: "solid:invalid", ok: false},
		{input: "unsplash:bad id", ok: false},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			got, ok := ParseBackground(test.input)
			if ok != test.ok || got != test.want {
				t.Errorf("ParseBackground(%q) = (%#v, %t), want (%#v, %t)", test.input, got, ok, test.want, test.ok)
			}
		})
	}
}

func TestImageFileTypeGetExtension(t *testing.T) {
	tests := []struct {
		fileType ImageFileType
		want     string
	}{
		{fileType: ImageFileTypeUnknown, want: "png"},
		{fileType: ImageFileTypeImagePng, want: "png"},
		{fileType: ImageFileTypeImageJpeg, want: "jpeg"},
		{fileType: ImageFileTypeImageGif, want: "gif"},
		{fileType: ImageFileTypeImageWebp, want: "webp"},
		{fileType: ImageFileType(99), want: "png"},
	}
	for _, test := range tests {
		if got := test.fileType.GetExtension(); got != test.want {
			t.Errorf("GetExtension(%v) = %q, want %q", test.fileType, got, test.want)
		}
	}
}
