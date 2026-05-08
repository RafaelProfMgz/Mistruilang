package ai

import (
	"context"
	"fmt"
	"net/http"
	"os/exec"
	"strings"
	"time"
)

func Check(ctx context.Context, settings Settings) error {
	settings = Normalize(settings)
	if !settings.Enabled {
		return fmt.Errorf("IA desativada")
	}

	switch settings.Provider {
	case ProviderExternalCLI:
		command := strings.Fields(settings.Command)
		if len(command) == 0 {
			return fmt.Errorf("comando do agente externo vazio")
		}
		if _, err := exec.LookPath(command[0]); err != nil {
			return fmt.Errorf("%s nao encontrado no PATH", command[0])
		}
		return nil
	case ProviderOllama:
		return checkHTTP(ctx, strings.TrimRight(settings.BaseURL, "/")+"/api/tags", "", "")
	case ProviderAnthropic:
		if settings.APIKey == "" {
			return fmt.Errorf("informe a API key da Anthropic")
		}
		return checkHTTP(ctx, strings.TrimRight(settings.BaseURL, "/")+"/v1/models", "x-api-key", settings.APIKey)
	case ProviderLMStudio, ProviderOpenAICompatible:
		return checkHTTP(ctx, strings.TrimRight(settings.BaseURL, "/")+"/models", "Authorization", bearer(settings.APIKey))
	default:
		return fmt.Errorf("provedor de IA desconhecido: %s", settings.Provider)
	}
}

func checkHTTP(ctx context.Context, url, headerName, headerValue string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	if headerName != "" && headerValue != "" {
		req.Header.Set(headerName, headerValue)
	}
	if headerName == "x-api-key" {
		req.Header.Set("anthropic-version", "2023-06-01")
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d em %s", resp.StatusCode, url)
	}
	return nil
}

func bearer(apiKey string) string {
	if apiKey == "" {
		return ""
	}
	if strings.HasPrefix(strings.ToLower(apiKey), "bearer ") {
		return apiKey
	}
	return "Bearer " + apiKey
}
