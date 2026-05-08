package ai

import "strings"

const (
	ProviderAnthropic        = "anthropic"
	ProviderOllama           = "ollama"
	ProviderLMStudio         = "lmstudio"
	ProviderOpenAICompatible = "openai-compatible"
	ProviderExternalCLI      = "external-cli"
)

type Settings struct {
	Enabled  bool   `json:"enabled,omitempty"`
	Provider string `json:"provider,omitempty"`
	Model    string `json:"model,omitempty"`
	BaseURL  string `json:"baseUrl,omitempty"`
	APIKey   string `json:"apiKey,omitempty"`
	Command  string `json:"command,omitempty"`
}

type Preset struct {
	Provider    string
	Name        string
	Description string
	Model       string
	BaseURL     string
	Command     string
	NeedsAPIKey bool
}

func Presets() []Preset {
	return []Preset{
		{
			Provider: ProviderAnthropic, Name: "Claude (Anthropic)",
			Description: "Claude via chave da Anthropic. Bom para refatoração, revisão e tarefas agentic.",
			Model:       "claude-sonnet-4-5", BaseURL: "https://api.anthropic.com",
			NeedsAPIKey: true,
		},
		{
			Provider: ProviderOllama, Name: "Ollama local",
			Description: "Modelos locais pelo Ollama. Use para privacidade e trabalho offline.",
			Model:       "qwen2.5-coder:7b", BaseURL: "http://localhost:11434",
		},
		{
			Provider: ProviderLMStudio, Name: "LM Studio local",
			Description: "Servidor local OpenAI-compatible do LM Studio.",
			Model:       "local-model", BaseURL: "http://localhost:1234/v1",
		},
		{
			Provider: ProviderOpenAICompatible, Name: "OpenAI-compatible",
			Description: "Qualquer endpoint compatível com OpenAI, local ou remoto.",
			Model:       "gpt-4o-mini", BaseURL: "https://api.openai.com/v1",
			NeedsAPIKey: true,
		},
		{
			Provider: ProviderExternalCLI, Name: "Agente CLI externo",
			Description: "Integra agentes externos como claude, codex ou aider pelo terminal.",
			Command:     "claude",
		},
	}
}

func DefaultSettings() Settings {
	preset := Presets()[0]
	return Settings{
		Enabled:  true,
		Provider: preset.Provider,
		Model:    preset.Model,
		BaseURL:  preset.BaseURL,
		Command:  preset.Command,
	}
}

func PresetByName(name string) (Preset, bool) {
	for _, preset := range Presets() {
		if preset.Name == name {
			return preset, true
		}
	}
	return Preset{}, false
}

func PresetByProvider(provider string) (Preset, bool) {
	for _, preset := range Presets() {
		if preset.Provider == provider {
			return preset, true
		}
	}
	return Preset{}, false
}

func PresetNames() []string {
	presets := Presets()
	names := make([]string, 0, len(presets))
	for _, preset := range presets {
		names = append(names, preset.Name)
	}
	return names
}

func Normalize(settings Settings) Settings {
	if strings.TrimSpace(settings.Provider) == "" {
		return DefaultSettings()
	}
	if preset, ok := PresetByProvider(settings.Provider); ok {
		if settings.Model == "" {
			settings.Model = preset.Model
		}
		if settings.BaseURL == "" {
			settings.BaseURL = preset.BaseURL
		}
		if settings.Command == "" {
			settings.Command = preset.Command
		}
	}
	return settings
}
