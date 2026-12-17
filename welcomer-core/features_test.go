package welcomer

import "testing"

func TestGuildHasFeature(t *testing.T) {
	features := []GuildFeature{GuildFeatureCustomWelcomerImageBuilder}
	if !GuildHasFeature(features, GuildFeatureCustomWelcomerImageBuilder) {
		t.Error("GuildHasFeature() did not find a present feature")
	}
	if GuildHasFeature(features, GuildFeature("not_a_feature")) {
		t.Error("GuildHasFeature() found a feature that was not present")
	}
	if GuildHasFeature(nil, GuildFeatureCustomWelcomerImageBuilder) {
		t.Error("GuildHasFeature() returned true for an empty feature list")
	}
}
