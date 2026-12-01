
package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Client struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	UUID       string    `json:"uuid"`
	Protocol   string    `json:"protocol"`
	Enabled    bool      `json:"enabled"`
	LimitBytes int64     `json:"limit_bytes"`
	UsedBytes  int64     `json:"used_bytes"`
	ExpiresAt  time.Time `json:"expires_at,omitempty"`
	SubToken   string    `json:"subscription_token"`
	CreatedAt  time.Time `json:"created_at"`
}

type Node struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Address   string    `json:"address"`
	Enabled   bool      `json:"enabled"`
	LastSeen  time.Time `json:"last_seen"`
	CreatedAt time.Time `json:"created_at"`
}

type Database struct {
	mu      sync.RWMutex
	Path    string   `json:"-"`
	Clients []Client `json:"clients"`
	Nodes   []Node   `json:"nodes"`
}

func OpenDatabase(dir string) (*Database, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}

	db := &Database{
		Path:    filepath.Join(dir, "database.json"),
		Clients: []Client{},
		Nodes:   []Node{},
	}

	data, err := os.ReadFile(db.Path)
	if err == nil {
		if err := json.Unmarshal(data, db); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	} else if err := db.Save(); err != nil {
		return nil, err
	}

	return db, nil
}

func (db *Database) Save() error {
	db.mu.RLock()
	defer db.mu.RUnlock()

	data, err := json.MarshalIndent(db, "", "  ")
	if err != nil {
		return err
	}

	tmp := db.Path + ".tmp"

	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}

	return os.Rename(tmp, db.Path)
}

func (db *Database) AddClient(client Client) error {
	db.mu.Lock()
	db.Clients = append(db.Clients, client)
	db.mu.Unlock()

	return db.Save()
}

func (db *Database) GetClients() []Client {
	db.mu.RLock()
	defer db.mu.RUnlock()

	result := make([]Client, len(db.Clients))
	copy(result, db.Clients)

	return result
}

func (db *Database) DeleteClient(id string) error {
	db.mu.Lock()

	result := make([]Client, 0, len(db.Clients))
	found := false

	for _, client := range db.Clients {
		if client.ID == id {
			found = true
			continue
		}
		result = append(result, client)
	}

	if !found {
		db.mu.Unlock()
		return os.ErrNotExist
	}

	db.Clients = result
	db.mu.Unlock()

	return db.Save()
}

func (db *Database) UpdateClient(id string, update func(*Client)) error {
	db.mu.Lock()

	found := false
	for i := range db.Clients {
		if db.Clients[i].ID == id {
			update(&db.Clients[i])
			found = true
			break
		}
	}

	db.mu.Unlock()

	if !found {
		return os.ErrNotExist
	}

	return db.Save()
}
