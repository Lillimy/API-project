package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

/*
SendWebhook sends a POST request to the specified URL with the given payload.
*/
func SendWebhook(url string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Webhook returned status %d", resp.StatusCode)
	}

	return nil
}
