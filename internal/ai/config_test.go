package ai

import "testing"

func TestNormalizeUsesDefaultWhenProviderEmpty(t *testing.T) {
	settings := Normalize(Settings{})
	if settings.Provider != ProviderAnthropic {
		t.Fatalf("provider = %q, want %q", settings.Provider, ProviderAnthropic)
	}
	if settings.Model == "" || settings.BaseURL == "" {
		t.Fatalf("expected default model and base URL, got %#v", settings)
	}
}

func TestPresetNames(t *testing.T) {
	names := PresetNames()
	if len(names) < 4 {
		t.Fatalf("expected AI presets, got %d", len(names))
	}
}
