package main

import (
	"archetype-backend/api/handlers"
	"archetype-backend/engine/export"
	"archetype-backend/engine/simulation"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 Archetype CACD Platform v1.0.0-beta starting on port %s", port)
	log.Printf("📊 Phase 2 Features: Enrollment Simulation | Ripple Analysis | EDC Export")

	router := mux.NewRouter()

	// Initialize Phase 2 engines
	enrollmentSim := simulation.NewEnrollmentSimulator()
	rippleAnalyzer := simulation.NewRippleAnalyzer()
	edcCompiler := export.NewEDCCompiler()

	// Health check
	router.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "ok",
			"version": "1.0.0-beta",
			"phase":   2,
			"features": []string{
				"Dependency Engine",
				"Bi-Temporal Versioning",
				"Enrollment Simulation",
				"Ripple Effect Analysis",
				"EDC Auto-Compiler",
			},
		})
	}).Methods("GET")

	// Protocol endpoints
	router.HandleFunc("/api/state", handlers.GetState).Methods("GET")
	router.HandleFunc("/api/protocol/validate", handlers.ValidateProtocol).Methods("GET")
	router.HandleFunc("/api/protocol/{id}", handlers.GetProtocol).Methods("GET")
	router.HandleFunc("/api/protocol/{id}/history", handlers.GetProtocolHistory).Methods("GET")
	router.HandleFunc("/api/protocol/{id}/time-travel", handlers.TimeTravelQuery).Methods("GET")

	// Phase 2: Enrollment Simulation
	router.HandleFunc("/api/simulation/enrollment", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ProtocolID       string `json:"protocol_id"`
			TargetEnrollment int    `json:"target_enrollment"`
			SiteCount        int    `json:"site_count"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		if req.TargetEnrollment == 0 {
			req.TargetEnrollment = 100
		}
		if req.SiteCount == 0 {
			req.SiteCount = 5
		}

		protocol := handlers.GetProtocolByID(req.ProtocolID)
		if protocol == nil {
			http.Error(w, "Protocol not found", http.StatusNotFound)
			return
		}

		projection := enrollmentSim.ProjectEnrollment(protocol, req.TargetEnrollment, req.SiteCount)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(projection)
	}).Methods("POST")

	// Phase 2: Ripple Effect Analysis
	router.HandleFunc("/api/analysis/ripple", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ProtocolID string `json:"protocol_id"`
			ObjectID   string `json:"object_id"`
			ObjectType string `json:"object_type"` // visit, assessment, endpoint, cohort
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		protocol := handlers.GetProtocolByID(req.ProtocolID)
		if protocol == nil {
			http.Error(w, "Protocol not found", http.StatusNotFound)
			return
		}

		// Find the object to analyze
		var targetObj handlers.ProtocolObject
		switch req.ObjectType {
		case "visit":
			for i := range protocol.Visits {
				if protocol.Visits[i].ID == req.ObjectID {
					targetObj = &protocol.Visits[i]
					break
				}
			}
		case "assessment":
			for i := range protocol.Assessments {
				if protocol.Assessments[i].ID == req.ObjectID {
					targetObj = &protocol.Assessments[i]
					break
				}
			}
		case "endpoint":
			for i := range protocol.Endpoints {
				if protocol.Endpoints[i].ID == req.ObjectID {
					targetObj = &protocol.Endpoints[i]
					break
				}
			}
		case "cohort":
			for i := range protocol.Cohorts {
				if protocol.Cohorts[i].ID == req.ObjectID {
					targetObj = &protocol.Cohorts[i]
					break
				}
			}
		}

		if targetObj == nil {
			http.Error(w, "Object not found", http.StatusNotFound)
			return
		}

		effect := rippleAnalyzer.AnalyzeChange(protocol, targetObj, nil)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(effect)
	}).Methods("POST")

	// Phase 2: EDC Export
	router.HandleFunc("/api/export/edc", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ProtocolID string `json:"protocol_id"`
			Format     string `json:"format"` // CDISC-ODM, Medidata-RAVE, OpenClinica, REDCap, Infer
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		protocol := handlers.GetProtocolByID(req.ProtocolID)
		if protocol == nil {
			http.Error(w, "Protocol not found", http.StatusNotFound)
			return
		}

		result, err := edcCompiler.CompileToEDC(protocol, export.ExportFormat(req.Format))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"file_name":    result.FileName,
			"format":       result.Format,
			"generated_at": result.GeneratedAt,
			"content":      result.Content,
			"validation":   result.ValidationMsg,
			"warnings":     result.Warnings,
		})
	}).Methods("POST")

	// Start server
	log.Printf("✅ Server ready at http://localhost:%s", port)
	log.Printf("📡 API Endpoints:")
	log.Printf("   GET  /api/health - System health check")
	log.Printf("   GET  /api/state - Full system state")
	log.Printf("   GET  /api/protocol/validate - Run validation rules")
	log.Printf("   GET  /api/protocol/{id} - Get protocol")
	log.Printf("   GET  /api/protocol/{id}/history - Version history")
	log.Printf("   GET  /api/protocol/{id}/time-travel - Time travel query")
	log.Printf("   POST /api/simulation/enrollment - Enrollment projection")
	log.Printf("   POST /api/analysis/ripple - Ripple effect analysis")
	log.Printf("   POST /api/export/edc - EDC export")

	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatal(err)
	}
}
