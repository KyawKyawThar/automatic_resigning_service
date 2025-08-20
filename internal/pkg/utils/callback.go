package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"buildSignature/internal/config"
	"buildSignature/internal/domain"
)

// SendCallback sends a callback to the specified URL with the given data
func SendCallback(callback *domain.CallBackVo, callbackURL string) error {
	if callbackURL == "" {
		return fmt.Errorf("callback URL is not configured")
	}

	jsonPayload, err := json.Marshal(callback)
	if err != nil {
		return fmt.Errorf("failed to marshal callback payload: %w", err)
	}

	cfg := config.GetConfig()
	// If in a non-development environment, send a real HTTP request
	if cfg.App.Env != "dev" {
		req, err := http.NewRequest("POST", callbackURL, bytes.NewBuffer(jsonPayload))
		if err != nil {
			return fmt.Errorf("failed to create callback request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("failed to send callback: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("callback request failed with status code: %d", resp.StatusCode)
		}
	} else {
		// If in development, log the callback payload instead of sending it
		fmt.Printf("Simulating callback to %s with payload: %s\n", callbackURL, string(jsonPayload))
	}

	return nil
}

func GetCallbackURL(profile, unique string, resource bool) string {
	s := config.GetConfig()

	// Default to APP_MODE if profile is not set
	if profile == "" {
		profile = os.Getenv("APP_MODE")
		if profile == "" {
			profile = "dev" // default
		}
	}

	var resignURL, resourceURL string

	switch profile {
	case "test", "testResign":
		resignURL = s.Callback.TestResign
		resourceURL = s.Callback.TestResource
	case "pre":
		resignURL = s.Callback.PreResign
		resourceURL = s.Callback.PreResource
	case "prod":
		resignURL = s.Callback.ProdResign
		resourceURL = s.Callback.ProdResource
	default: // Default to test
		resignURL = s.Callback.TestResign
		resourceURL = s.Callback.TestResource
	}

	// SKG override - matches Java logic
	if unique == "skg" {
		resignURL = s.Callback.SkgProdResign
		resourceURL = s.Callback.SkgProdResource
	}

	if resource {
		return resourceURL
	}
	return resignURL
}
