package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

type ConnectionInput struct {
	Endpoint string `json:"endpoint"`
	APIKey   string `json:"apiKey"`
	Model    string `json:"model"`
}

type GenerateRequest struct {
	Input string `json:"input"`
	Tone  string `json:"tone"`
	Mode  string `json:"mode"`
}

type GenerateResult struct {
	OK      bool           `json:"ok"`
	Output  string         `json:"output,omitempty"`
	Meta    map[string]any `json:"meta,omitempty"`
	Message string         `json:"message,omitempty"`
}

type TestResult struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

// VerdyService exposes the app's backend to the frontend. Every bound method
// takes a context as its first parameter: Wails injects the context of the
// frontend call and hides that parameter from the generated bindings, so
// cancelling the returned promise interrupts the request instead of leaving it
// running.
type VerdyService struct{}

func (s *VerdyService) GetSettings() SettingsView {
	settings := readSettings()
	return SettingsView{
		Endpoint:           settings.Endpoint,
		Model:              settings.Model,
		Theme:              normalizeTheme(settings.Theme),
		CustomInstructions: settings.CustomInstructions,
		EmailGreeting:      settings.EmailGreeting,
		EmailSignOff:       settings.EmailSignOff,
		HasAPIKey:          strings.TrimSpace(settings.APIKey) != "",
	}
}

func (s *VerdyService) SaveSettings(settings Settings) error {
	existing := readSettings()
	apiKey := strings.TrimSpace(settings.APIKey)
	if apiKey == "" {
		apiKey = existing.APIKey
	}
	theme := strings.TrimSpace(settings.Theme)
	if theme == "" {
		theme = existing.Theme
	}
	next := Settings{
		Endpoint:           strings.TrimSpace(settings.Endpoint),
		APIKey:             apiKey,
		Model:              strings.TrimSpace(settings.Model),
		Theme:              normalizeTheme(theme),
		CustomInstructions: settings.CustomInstructions,
		EmailGreeting:      settings.EmailGreeting,
		EmailSignOff:       settings.EmailSignOff,
	}
	if err := normalizeWritingFields(&next); err != nil {
		return err
	}
	return writeSettings(next)
}

func (s *VerdyService) ListModels(ctx context.Context, input ConnectionInput) ([]string, error) {
	endpoint, apiKey, err := resolveConnection(input)
	if err != nil {
		return nil, err
	}
	return fetchModelIDs(ctx, endpoint, apiKey)
}

func fetchModelIDs(ctx context.Context, endpoint, apiKey string) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()

	ok, body, err := doJSON(ctx, http.MethodGet, modelsURL(endpoint), apiKey, nil)
	if err != nil {
		return nil, requestError(ctx, err, probeTimeout)
	}
	if !ok {
		return nil, errors.New(apiErrorMessage(body, "The provider rejected the model list request."))
	}

	ids := extractModelIDs(body)
	if len(ids) == 0 {
		return nil, errors.New("The provider returned no models.")
	}
	return ids, nil
}

func (s *VerdyService) TestConnection(ctx context.Context, input ConnectionInput) (TestResult, error) {
	endpoint, apiKey, err := resolveConnection(input)
	if err != nil {
		return TestResult{}, err
	}

	model := strings.TrimSpace(input.Model)
	if model == "" {
		if _, err := fetchModelIDs(ctx, endpoint, apiKey); err != nil {
			return TestResult{OK: false, Message: err.Error()}, nil
		}
		return TestResult{
			OK:      true,
			Message: "Connected successfully. Pick a model from the list.",
		}, nil
	}

	probeCtx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()

	ok, body, err := doJSON(probeCtx, http.MethodPost, chatCompletionsURL(endpoint), apiKey, map[string]any{
		"model":      model,
		"messages":   []map[string]any{{"role": "user", "content": "ping"}},
		"max_tokens": 1,
	})
	if err != nil {
		return TestResult{}, requestError(probeCtx, err, probeTimeout)
	}

	if ok {
		return TestResult{
			OK:      true,
			Message: fmt.Sprintf("Connected successfully. %q responded.", model),
		}, nil
	}
	return TestResult{
		OK:      false,
		Message: apiErrorMessage(body, "The provider rejected this request."),
	}, nil
}

var (
	emailSentinelRe = regexp.MustCompile(`(?i)</?(?:greeting|sign_off)>`)
	blankLinesRe    = regexp.MustCompile(`\n{3,}`)
)

// normalizeEmailOutput removes the <greeting> and <sign_off> sentinel tags the
// prompt shows the model. Providers occasionally echo those tags; the frontend
// sanitizer then drops the tags but keeps their newlines, which rendered as two
// blank lines around the greeting and closing. Collapse the leftover runs so
// the email keeps exactly one blank line in both places.
func normalizeEmailOutput(output string) string {
	output = strings.ReplaceAll(output, "\r\n", "\n")
	output = emailSentinelRe.ReplaceAllString(output, "")
	output = blankLinesRe.ReplaceAllString(output, "\n\n")
	return strings.TrimSpace(output)
}

func (s *VerdyService) Generate(ctx context.Context, request GenerateRequest) (GenerateResult, error) {
	settings := readSettings()
	if strings.TrimSpace(settings.Endpoint) == "" ||
		strings.TrimSpace(settings.Model) == "" {
		return GenerateResult{}, errors.New("API connection is not configured.")
	}

	system, userPrefix := buildPrompt(request.Mode, request.Tone, settings)
	userContent := userPrefix + "\n\n" + request.Input

	ctx, cancel := context.WithTimeout(ctx, generateTimeout)
	defer cancel()

	ok, body, err := doJSON(ctx, http.MethodPost, chatCompletionsURL(settings.Endpoint), strings.TrimSpace(settings.APIKey), map[string]any{
		"model": strings.TrimSpace(settings.Model),
		"messages": []map[string]any{
			{"role": "system", "content": system},
			{"role": "user", "content": userContent},
		},
		"temperature": 0.2,
	})
	if err != nil {
		return GenerateResult{}, requestError(ctx, err, generateTimeout)
	}

	if ok {
		if output, found := asString(valueAt(body, "choices", "0", "message", "content")); found {
			if request.Mode == "email" {
				output = normalizeEmailOutput(output)
			}
			return GenerateResult{
				OK:     true,
				Output: output,
				Meta:   buildMeta(body, settings),
			}, nil
		}
	}

	return GenerateResult{
		OK:      false,
		Message: apiErrorMessage(body, "Something went wrong."),
	}, nil
}

func resolveConnection(input ConnectionInput) (string, string, error) {
	stored := readSettings()

	endpoint := strings.TrimSpace(input.Endpoint)
	if endpoint == "" {
		endpoint = strings.TrimSpace(stored.Endpoint)
	}
	apiKey := strings.TrimSpace(input.APIKey)
	if apiKey == "" {
		apiKey = strings.TrimSpace(stored.APIKey)
	}

	if endpoint == "" {
		return "", "", errors.New("Endpoint URL is not set.")
	}

	return endpoint, apiKey, nil
}
