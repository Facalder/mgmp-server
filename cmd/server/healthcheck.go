package main

import (
	"fmt"
	"mgmp-server/utils"
	"net/http"
	"os"
	"time"
)

func RunHealthcheck() {
	port := utils.GetEnv("APP_PORT", "8080")

	url := fmt.Sprintf("http://localhost:%s/health", port)

	client := &http.Client{Timeout: 3 * time.Second}

	resp, err := client.Get(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "healthcheck: request failed: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "healthcheck: unexpected status %d\n", resp.StatusCode)
		os.Exit(1)
	}

	fmt.Println("healthcheck: ok")
	os.Exit(0)
}
