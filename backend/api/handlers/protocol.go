package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"archetype-backend/engine/models"
	"archetype-backend/engine/rules"
	"archetype-backend/engine/versioning"
)

// GetState returns the current system state with all protocols
func GetState(protocols map[string]*models.Protocol) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		
		protocolList := make([]models.Protocol, 0, len(protocols))
		for _, p := range protocols {
			protocolList = append(protocolList, *p)
		}
		
		state := map[string]interface{}{
			"status":   "operational",
			"message":  "Archetype Compute-Centric Design Engine initialized.",
			"version":  "1.0.0-alpha",
			"engines": map[string]interface{}{
				"dependency_engine": "active",
				"versioning":        "bi-temporal",
			},
			"protocols": protocolList,
		}
		
		json.NewEncoder(w).Encode(state)
	}
}

// ValidateProtocol validates a protocol against all rules
func ValidateProtocol(engine *rules.DependencyEngine, protocols map[string]*models.Protocol) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		
		// Get protocol ID from query param or validate all
		protocolID := r.URL.Query().Get("protocol_id")
		
		var results map[string]rules.ValidationResult
		
		if protocolID != "" {
			if protocol, exists := protocols[protocolID]; exists {
				result := engine.Validate(protocol)
				results = map[string]rules.ValidationResult{
					protocolID: result,
				}
			} else {
				http.Error(w, `{"error": "Protocol not found"}`, http.StatusNotFound)
				return
			}
		} else {
			// Validate all protocols
			results = make(map[string]rules.ValidationResult)
			for id, protocol := range protocols {
				results[id] = engine.Validate(protocol)
			}
		}
		
		json.NewEncoder(w).Encode(results)
	}
}

// GetProtocol retrieves a specific protocol by ID
func GetProtocol(protocols map[string]*models.Protocol) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		
		// Extract ID from URL path
		path := strings.TrimPrefix(r.URL.Path, "/api/protocol/")
		parts := strings.Split(path, "/")
		
		if len(parts) == 0 || parts[0] == "" {
			http.Error(w, `{"error": "Protocol ID required"}`, http.StatusBadRequest)
			return
		}
		
		protocolID := parts[0]
		
		protocol, exists := protocols[protocolID]
		if !exists {
			http.Error(w, `{"error": "Protocol not found"}`, http.StatusNotFound)
			return
		}
		
		json.NewEncoder(w).Encode(protocol)
	}
}

// GetVersionHistory returns the version history for a protocol
func GetVersionHistory(store *versioning.BiTemporalStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		
		// Extract ID from URL path
		path := strings.TrimPrefix(r.URL.Path, "/api/protocol/")
		parts := strings.Split(path, "/")
		
		if len(parts) < 2 || parts[1] != "history" {
			http.Error(w, `{"error": "Invalid path"}`, http.StatusBadRequest)
			return
		}
		
		protocolID := parts[0]
		timeline := store.GetTimeline(protocolID)
		
		response := map[string]interface{}{
			"protocol_id": protocolID,
			"timeline":    timeline,
			"record_count": len(timeline),
		}
		
		json.NewEncoder(w).Encode(response)
	}
}

// TimeTravel retrieves protocol state at a specific point in time
func TimeTravel(store *versioning.BiTemporalStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		
		// Extract ID from URL path
		path := strings.TrimPrefix(r.URL.Path, "/api/protocol/")
		parts := strings.Split(path, "/")
		
		if len(parts) < 2 || parts[1] != "time-travel" {
			http.Error(w, `{"error": "Invalid path"}`, http.StatusBadRequest)
			return
		}
		
		protocolID := parts[0]
		
		// Get timestamp from query param
		timestampStr := r.URL.Query().Get("at")
		if timestampStr == "" {
			http.Error(w, `{"error": "Timestamp parameter 'at' required"}`, http.StatusBadRequest)
			return
		}
		
		// Parse timestamp (expecting RFC3339 format)
		queryTime, err := parseTime(timestampStr)
		if err != nil {
			http.Error(w, `{"error": "Invalid timestamp format. Use RFC3339 (e.g., 2024-01-15T10:30:00Z)"}`, http.StatusBadRequest)
			return
		}
		
		protocol, err := store.GetProtocolAtTime(protocolID, queryTime)
		if err != nil {
			http.Error(w, `{"error": "Failed to retrieve protocol state"}`, http.StatusInternalServerError)
			return
		}
		
		if protocol == nil {
			http.Error(w, `{"error": "No protocol state found at specified time"}`, http.StatusNotFound)
			return
		}
		
		response := map[string]interface{}{
			"protocol_id":  protocolID,
			"query_time":   queryTime,
			"protocol":     protocol,
			"time_travel":  "success",
		}
		
		json.NewEncoder(w).Encode(response)
	}
}

func parseTime(timestamp string) (time.Time, error) {
	return time.Parse(time.RFC3339, timestamp)
}
