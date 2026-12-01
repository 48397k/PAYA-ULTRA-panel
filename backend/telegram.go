
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

func TelegramSend(
	token string,
	chatID string,
	message string,
) error {
	if token == "" || chatID == "" {
		return fmt.Errorf("telegram credentials are missing")
	}

	payload := url.Values{}
	payload.Set("chat_id", chatID)
	payload.Set("text", message)

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	req, err := http.NewRequest(
		http.MethodPost,
		"https://api.telegram.org/bot"+token+"/sendMessage",
		bytes.NewBufferString(payload.Encode()),
	)

	if err != nil {
		return err
	}

	req.Header.Set(
		"Content-Type",
		"application/x-www-form-urlencoded",
	)

	response, err := client.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	var result struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
	}

	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return err
	}

	if !result.OK {
		return fmt.Errorf("Telegram error: %s", result.Description)
	}

	return nil
}

func NotifyExpiry(cfg Config, name string) {
	message := "PAYA 3X-UI: Client expired: " + name

	_ = TelegramSend(
		cfg.TelegramToken,
		cfg.TelegramChatID,
		message,
	)
}
