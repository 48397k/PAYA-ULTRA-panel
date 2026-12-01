
package main

import (
	"bytes"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type NodeRequest struct {
	Action string `json:"action"`
}

func NodeAuthorized(
	r *http.Request,
	expectedToken string,
) bool {
	token := r.Header.Get("Authorization")
	expected := "Bearer " + expectedToken

	if expectedToken == "" {
		return false
	}

	return subtle.ConstantTimeCompare(
		[]byte(token),
		[]byte(expected),
	) == 1
}

func SendNodeCommand(
	address string,
	token string,
	action string,
) error {
	payload, err := json.Marshal(NodeRequest{
		Action: action,
	})

	if err != nil {
		return err
	}

	req, err := http.NewRequest(
		http.MethodPost,
		address+"/agent/command",
		bytes.NewReader(payload),
	)

	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	response, err := client.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf(
			"node returned HTTP %d",
			response.StatusCode,
		)
	}

	return nil
}
