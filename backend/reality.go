
package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os/exec"
	"strings"
)

func GenerateUUID() (string, error) {
	b := make([]byte, 16)

	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80

	return fmt.Sprintf(
		"%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16],
	), nil
}

func GenerateShortID() (string, error) {
	b := make([]byte, 8)

	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return hex.EncodeToString(b), nil
}

func GenerateRealityKeys(binary string) (string, string, error) {
	out, err := exec.Command(
		binary,
		"generate",
		"reality-keypair",
	).CombinedOutput()

	if err != nil {
		return "", "", fmt.Errorf(
			"REALITY generation failed: %s",
			strings.TrimSpace(string(out)),
		)
	}

	privateKey := ""
	publicKey := ""

	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, "PrivateKey:") {
			privateKey = strings.TrimSpace(
				strings.TrimPrefix(line, "PrivateKey:"),
			)
		}

		if strings.HasPrefix(line, "PublicKey:") {
			publicKey = strings.TrimSpace(
				strings.TrimPrefix(line, "PublicKey:"),
			)
		}
	}

	if privateKey == "" || publicKey == "" {
		return "", "", fmt.Errorf(
			"could not parse REALITY keypair output",
		)
	}

	return privateKey, publicKey, nil
}
