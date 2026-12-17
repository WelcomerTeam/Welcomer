package welcomer

import "testing"

func TestNewEmbed(t *testing.T) {
	got := NewEmbed("hello", EmbedColourSuccess)
	if len(got) != 1 || got[0].Description != "hello" || got[0].Color != EmbedColourSuccess {
		t.Errorf("NewEmbed() = %#v, want one embed with supplied description and color", got)
	}
}
