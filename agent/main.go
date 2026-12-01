
package main

import (
	"crypto/subtle"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

func authorized(r *http.Request) bool {
	expected := os.Getenv("PAYA_NODE_TOKEN")
	provided := strings.TrimPrefix(
		r.Header.Get("Authorization"),
		"Bearer ",
	)

	if expected == "" || provided == "" {
		return false
	}

	return subtle.ConstantTimeCompare(
		[]byte(expected),
		[]byte(provided),
	) == 1
}

func command(w http.ResponseWriter, r *http.Request) {
	if !authorized(r) {
		http.Error(w, "Unauthorized", 401)
		return
	}

	var input struct {
		Action string `json:"action"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid JSON", 400)
		return
	}

	switch input.Action {
	case "status":
		out, err := exec.Command(
			"systemctl",
			"is-active",
			"sing-box",
		).CombinedOutput()

		if err != nil {
			http.Error(w, string(out), 500)
			return
		}

		w.WriteHeader(200)
		w.Write(out)

	case "restart":
		out, err := exec.Command(
			"systemctl",
			"restart",
			"sing-box",
		).CombinedOutput()

		if err != nil {
			http.Error(w, string(out), 500)
			return
		}

		w.WriteHeader(200)
		w.Write([]byte("Restarted"))

	default:
		http.Error(w, "Unsupported action", 400)
	}
}

func main() {
	listen := os.Getenv("PAYA_AGENT_LISTEN")

	if listen == "" {
		listen = "127.0.0.1:9090"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /agent/command", command)

	server := &http.Server{
		Addr:              listen,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("PAYA Node Agent listening:", listen)
	log.Fatal(server.ListenAndServe())
}
