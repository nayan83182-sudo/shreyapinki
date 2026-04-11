package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

// Cohort represents a study cohort
type Cohort struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// SystemState represents the overall state
type SystemState struct {
	Status  string   `json:"status"`
	Message string   `json:"message"`
	Cohorts []Cohort `json:"cohorts"`
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "archetype-backend"})
	})

	http.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		state := SystemState{
			Status:  "operational",
			Message: "Archetype Compute-Centric Design Engine initialized.",
			Cohorts: []Cohort{
				{ID: "c1", Name: "Adult Phase II", Description: "Standard treatment arm"},
				{ID: "c2", Name: "Pediatric", Description: "Exploratory arm requiring strict volume limits"},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(state)
	})

	log.Printf("Starting backend service on port %s...", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
