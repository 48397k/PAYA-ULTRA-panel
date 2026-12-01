
package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

type API struct {
	DB     *Database
	Auth   *Auth
	Engine *Engine
	Config Config
}

func jsonResponse(
	w http.ResponseWriter,
	status int,
	data any,
) {
	w.Header().Set(
		"Content-Type",
		"application/json; charset=utf-8",
	)

	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func (a *API) requireAuth(
	next http.HandlerFunc,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !a.Auth.Authorized(r) {
			jsonResponse(w, 401, map[string]string{
				"error": "Unauthorized",
			})
			return
		}

		next(w, r)
	}
}

func (a *API) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonResponse(w, 405, nil)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		jsonResponse(w, 400, map[string]string{
			"error": "Invalid JSON",
		})
		return
	}

	r.Form = nil
	r.PostForm = nil

	// Authenticate JSON credentials through a temporary form.
	r.Form = map[string][]string{
		"username": {input.Username},
		"password": {input.Password},
	}

	if !a.Auth.Login(w, r) {
		jsonResponse(w, 401, map[string]string{
			"error": "Invalid username or password",
		})
		return
	}

	jsonResponse(w, 200, map[string]bool{
		"success": true,
	})
}

func (a *API) Clients(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		jsonResponse(w, 200, map[string]any{
			"clients": a.DB.GetClients(),
		})

	case http.MethodPost:
		r.Body = http.MaxBytesReader(w, r.Body, 8192)

		var input struct {
			Name    string `json:"name"`
			LimitGB int64  `json:"limit_gb"`
			Expiry  string `json:"expires_at"`
		}

		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			jsonResponse(w, 400, map[string]string{
				"error": "Invalid JSON",
			})
			return
		}

		input.Name = strings.TrimSpace(input.Name)

		if input.Name == "" || len(input.Name) > 80 ||
			input.LimitGB < 0 || input.LimitGB > 1000000 {
			jsonResponse(w, 400, map[string]string{
				"error": "Invalid client details",
			})
			return
		}

		var expiry time.Time

		if input.Expiry != "" {
			var err error

			expiry, err = time.Parse("2006-01-02", input.Expiry)

			if err != nil {
				jsonResponse(w, 400, map[string]string{
					"error": "Invalid expiry date",
				})
				return
			}
		}

		id, err := randomToken()
		if err != nil {
			jsonResponse(w, 500, nil)
			return
		}

		uuid, err := GenerateUUID()
		if err != nil {
			jsonResponse(w, 500, nil)
			return
		}

		sub, err := randomToken()
		if err != nil {
			jsonResponse(w, 500, nil)
			return
		}

		client := Client{
			ID:         id[:16],
			Name:       input.Name,
			UUID:       uuid,
			Protocol:   "vless-reality",
			Enabled:    true,
			LimitBytes: input.LimitGB * 1024 * 1024 * 1024,
			UsedBytes:  0,
			ExpiresAt:  expiry,
			SubToken:   sub,
			CreatedAt: time.Now().UTC(),
		}

		if err := a.DB.AddClient(client); err != nil {
			jsonResponse(w, 500, map[string]string{
				"error": "Database save failed",
			})
			return
		}

		if a.Config.EngineApply {
			if err := a.Engine.Apply(); err != nil {
				jsonResponse(w, 500, map[string]string{
					"error": "Client saved but engine apply failed: " + err.Error(),
				})
				return
			}
		}

		jsonResponse(w, 201, client)

	default:
		jsonResponse(w, 405, nil)
	}
}

func (a *API) DeleteClient(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		jsonResponse(w, 405, nil)
		return
	}

	id := r.PathValue("id")

	if err := a.DB.DeleteClient(id); err != nil {
		jsonResponse(w, 404, map[string]string{
			"error": "Client not found",
		})
		return
	}

	if a.Config.EngineApply {
		if err := a.Engine.Apply(); err != nil {
			jsonResponse(w, 500, map[string]string{
				"error": "Client deleted but engine apply failed",
			})
			return
		}
	}

	jsonResponse(w, 200, map[string]bool{
		"success": true,
	})
}

func (a *API) Stats(w http.ResponseWriter, r *http.Request) {
	clients := a.DB.GetClients()

	var totalBytes int64
	active := 0

	for _, c := range clients {
		totalBytes += c.UsedBytes

		if c.Enabled {
			active++
		}
	}

	jsonResponse(w, 200, map[string]any{
		"total_clients": len(clients),
		"active_clients": active,
		"used_bytes": totalBytes,
		"traffic_source": "accounting integration required",
	})
}

func (a *API) EngineStatus(w http.ResponseWriter, r *http.Request) {
	version, err := a.Engine.Version()

	if err != nil {
		jsonResponse(w, 200, map[string]any{
			"installed": false,
			"error": err.Error(),
		})
		return
	}

	jsonResponse(w, 200, map[string]any{
		"installed": true,
		"engine": a.Config.Engine,
		"version": version,
	})
}

func (a *API) ApplyEngine(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonResponse(w, 405, nil)
		return
	}

	if err := a.Engine.Apply(); err != nil {
		jsonResponse(w, 400, map[string]string{
			"error": err.Error(),
		})
		return
	}

	jsonResponse(w, 200, map[string]bool{
		"success": true,
	})
}

func (a *API) Logout(w http.ResponseWriter, r *http.Request) {
	a.Auth.Logout(w, r)

	jsonResponse(w, 200, map[string]bool{
		"success": true,
	})
}
