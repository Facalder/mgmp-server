package main

import (
	"context"
	"fmt"
	"mgmp-server/utils"
	"net/http"
	"os"
	"time"
)

func RunHealthcheck() {
	if err := check(); err != nil {
		fmt.Fprintf(os.Stderr, "healthcheck: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("healthcheck: ok")
	os.Exit(0)
}

func check() error {
	port := utils.GetEnv("APP_PORT", "8080")
	url := fmt.Sprintf("http://localhost:%s/health", port)

	client := &http.Client{Timeout: 3 * time.Second}

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %d", resp.StatusCode)
	}

	return nil
}
