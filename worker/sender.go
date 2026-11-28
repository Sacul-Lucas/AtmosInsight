package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

func sendToAPI(msg WeatherMessage) error {
	payload := map[string]interface{}{
		"locationId":  msg.LocationID,
		"collectedAt": msg.CollectedAt,
		"metrics":     msg.Metrics,
		"type":        msg.Type,
		"condition":   msg.WeatherCode,
		"source":      msg.Source,
	}

	body, _ := json.Marshal(payload)

	api := os.Getenv("API_URL")

	if os.Getenv("API_URL") == "" {
		log.Fatal("API_URL not found")
	}

	req, err := http.NewRequest(
		"POST",
		api,
		bytes.NewBuffer(body),
	)

	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+os.Getenv("WORKER_TOKEN"))
	req.Header.Set("X-Worker-Source", "weather-worker")
	req.Header.Set("X-Request-Origin", "rabbitmq")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		responseBody, _ := io.ReadAll(resp.Body)

		return fmt.Errorf(
			"API returned HTTP %d: %s",
			resp.StatusCode,
			string(responseBody),
		)
	}

	return nil
}
