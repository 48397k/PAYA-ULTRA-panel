
package main

import (
	"encoding/json"
	"net/http"
)

func SubscriptionHandler(db *Database) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.PathValue("token")

		for _, client := range db.GetClients() {
			if client.SubToken != token || !client.Enabled {
				continue
			}

			result := map[string]any{
				"name":       client.Name,
				"protocol":   client.Protocol,
				"uuid":       client.UUID,
				"enabled":    client.Enabled,
				"created_at": client.CreatedAt,
				"expires_at": client.ExpiresAt,
			}

			w.Header().Set(
				"Content-Type",
				"application/json; charset=utf-8",
			)

			json.NewEncoder(w).Encode(result)
			return
		}

		http.Error(
			w,
			"Subscription not found",
			http.StatusNotFound,
		)
	}
}
