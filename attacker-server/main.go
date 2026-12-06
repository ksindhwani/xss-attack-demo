// This is the "attacker server": a second, independent service that has
// nothing to do with the hotel review site. During a demo, a payload we
// inject steals something (a cookie, a localStorage token, a form value)
// and POSTs it here. This file is intentionally simple -- it's a prop, not
// production code.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

type LootItem struct {
	ID        int64             `json:"id"`
	Timestamp time.Time         `json:"timestamp"`
	Attack    string            `json:"attack"`
	RemoteIP  string            `json:"remoteIp"`
	UserAgent string            `json:"userAgent"`
	Data      map[string]string `json:"data"`
}

var (
	mu       sync.Mutex
	loot     []LootItem
	nextID   int64 = 1
	lootPath = "/data/loot.jsonl"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "4000"
	}
	if p := os.Getenv("LOOT_PATH"); p != "" {
		lootPath = p
	}
	loadLoot()

	mux := http.NewServeMux()
	mux.HandleFunc("/capture", withCORS(handleCapture))
	mux.HandleFunc("/loot", withCORS(handleLoot))
	mux.HandleFunc("/loot.json", withCORS(handleLoot))
	mux.HandleFunc("/", withCORS(handleDashboard))

	log.Printf("attacker-server listening on :%s (loot file: %s)", port, lootPath)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func withCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Wide open on purpose: in a real exploit the attacker's server
		// accepts stolen data from ANY origin.
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next(w, r)
	}
}

func handleCapture(w http.ResponseWriter, r *http.Request) {
	data := map[string]string{}

	switch r.Method {
	case http.MethodGet:
		// Many real exfiltration payloads use a plain <img src="...?x=..."> or
		// new Image().src, which can only ever send a GET -- so this endpoint
		// accepts stolen data as query parameters too.
		for k, v := range r.URL.Query() {
			if len(v) > 0 {
				data[k] = v[0]
			}
		}
	case http.MethodPost:
		_ = json.NewDecoder(r.Body).Decode(&data)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	item := LootItem{
		Timestamp: time.Now(),
		Attack:    data["attack"],
		RemoteIP:  r.RemoteAddr,
		UserAgent: r.UserAgent(),
		Data:      data,
	}
	appendLoot(item)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]bool{"received": true})
}

func handleLoot(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(loot)
}

func appendLoot(item LootItem) {
	mu.Lock()
	defer mu.Unlock()
	item.ID = nextID
	nextID++
	loot = append(loot, item)

	f, err := os.OpenFile(lootPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("could not persist loot: %v", err)
		return
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	_ = enc.Encode(item)
}

func loadLoot() {
	f, err := os.Open(lootPath)
	if err != nil {
		return // no file yet, that's fine
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	for scanner.Scan() {
		var item LootItem
		if err := json.Unmarshal(scanner.Bytes(), &item); err == nil {
			if item.ID >= nextID {
				nextID = item.ID + 1
			}
			loot = append(loot, item)
		}
	}
}

func handleDashboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, dashboardHTML)
}
