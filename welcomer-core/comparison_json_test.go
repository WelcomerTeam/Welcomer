package welcomer

import (
	"encoding/json"
	"testing"
)

func TestCompareStructsAsJSON(t *testing.T) {
	type sample struct {
		Name string `json:"name"`
	}

	changed, hasChanges, err := CompareStructsAsJSON(sample{Name: "before"}, sample{Name: "after"})
	if err != nil || !hasChanges {
		t.Fatalf("CompareStructsAsJSON(changed) = (%s, %t, %v), want changes and no error", changed, hasChanges, err)
	}
	var diff map[string][2]any
	if err := json.Unmarshal(changed, &diff); err != nil {
		t.Fatalf("result is not valid JSON: %v", err)
	}
	if _, ok := diff["name"]; !ok {
		t.Errorf("JSON result has no name change: %s", changed)
	}

	unchanged, hasChanges, err := CompareStructsAsJSON(sample{Name: "same"}, sample{Name: "same"})
	if err != nil || hasChanges || string(unchanged) != "{}" {
		t.Errorf("CompareStructsAsJSON(unchanged) = (%s, %t, %v), want {}, false, nil", unchanged, hasChanges, err)
	}
}

func TestCompareStructsAsJSONMarshalError(t *testing.T) {
	type sample struct {
		Channel chan int
	}
	if _, _, err := CompareStructsAsJSON(sample{Channel: make(chan int)}, sample{Channel: make(chan int)}); err == nil {
		t.Error("CompareStructsAsJSON() expected a marshal error for channel values")
	}
}
