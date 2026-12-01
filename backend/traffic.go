
package main

import (
	"time"
)

func EnforceExpiry(db *Database) error {
	now := time.Now()
	changed := false

	db.mu.Lock()

	for i := range db.Clients {
		client := &db.Clients[i]

		if !client.Enabled || client.ExpiresAt.IsZero() {
			continue
		}

		if now.After(client.ExpiresAt) {
			client.Enabled = false
			changed = true
		}

		if client.LimitBytes > 0 &&
			client.UsedBytes >= client.LimitBytes {
			client.Enabled = false
			changed = true
		}
	}

	db.mu.Unlock()

	if changed {
		return db.Save()
	}

	return nil
}

func AddTraffic(
	db *Database,
	clientID string,
	download int64,
	upload int64,
) error {
	if download < 0 || upload < 0 {
		return nil
	}

	return db.UpdateClient(clientID, func(c *Client) {
		c.UsedBytes += download + upload
		if c.LimitBytes > 0 && c.UsedBytes >= c.LimitBytes {
			c.Enabled = false
		}
	})
}

func StartExpiryWorker(db *Database, engine *Engine) {
	ticker := time.NewTicker(time.Minute)

	go func() {
		defer ticker.Stop()

		for range ticker.C {
			if err := EnforceExpiry(db); err != nil {
				continue
			}

			_ = engine
		}
	}()
}
