package welcomer

import (
	"encoding/json"
	"testing"

	"github.com/WelcomerTeam/Discord/discord"
)

func TestMustConvertToJSONB(t *testing.T) {
	jsonb := MustConvertToJSONB(discord.MessageParams{Content: "hello"})
	var got discord.MessageParams
	if err := json.Unmarshal(jsonb.Bytes, &got); err != nil {
		t.Fatalf("MustConvertToJSONB() produced invalid JSON: %v", err)
	}
	if got.Content != "hello" {
		t.Errorf("serialized content = %q, want hello", got.Content)
	}
}

func TestMustConvertToJSONBPanicsForUnsupportedValue(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("MustConvertToJSONB() did not panic for an unsupported value")
		}
	}()
	MustConvertToJSONB(make(chan int))
}
