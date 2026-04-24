package simulation

import (
	"archetype-backend/engine/models"
	"fmt"
)

// RippleEffect represents the impact of a protocol change
type RippleEffect struct {
	ChangedObject    models.ProtocolObject
	AffectedObjects  []models.ProtocolObject
	ImpactLevel      string // "critical", "high", "medium", "low"
	ImpactSummary    string
	BreakingChanges  []string
	ValidationErrors []string
	RequiresReview   bool
}

// RippleAnalyzer analyzes the impact of protocol changes
type RippleAnalyzer struct{}

// NewRippleAnalyzer creates a new ripple effect analyzer
func NewRippleAnalyzer() *RippleAnalyzer {
	return &RippleAnalyzer{}
}

// AnalyzeChange evaluates the ripple effects of modifying a protocol object
func (ra *RippleAnalyzer) AnalyzeChange(protocol *models.Protocol, changedObject models.ProtocolObject, oldState interface{}) *RippleEffect {
	effect := &RippleEffect{
		ChangedObject:   changedObject,
		AffectedObjects: []models.ProtocolObject{},
		ImpactLevel:     "low",
		RequiresReview:  false,
	}

	switch obj := changedObject.(type) {
	case *models.Visit:
		ra.analyzeVisitChange(protocol, obj, effect)
	case *models.Assessment:
		ra.analyzeAssessmentChange(protocol, obj, effect)
	case *models.Endpoint:
		ra.analyzeEndpointChange(protocol, obj, effect)
	case *models.Cohort:
		ra.analyzeCohortChange(protocol, obj, effect)
	}

	// Calculate overall impact level
	effect.calculateImpactLevel()
	
	return effect
}

// analyzeVisitChange examines impacts of visit modifications
func (ra *RippleAnalyzer) analyzeVisitChange(protocol *models.Protocol, visit *models.Visit, effect *RippleEffect) {
	// Find all assessments that reference this visit
	for _, assessment := range protocol.Assessments {
		// Check if visit ID is in assessment metadata
		if visitID, ok := assessment.Metadata["visit_id"]; ok && visitID == visit.ID {
			effect.AffectedObjects = append(effect.AffectedObjects, &assessment)
		}
	}
	
	// Check if visit timing affects endpoint measurements
	for _, endpoint := range protocol.Endpoints {
		if ra.endpointDependsOnVisit(endpoint, visit.ID, protocol) {
			effect.AffectedObjects = append(effect.AffectedObjects, &endpoint)
			effect.RequiresReview = true
			effect.BreakingChanges = append(effect.BreakingChanges,
				fmt.Sprintf("Endpoint '%s' measurement timing affected by visit change", endpoint.Name))
		}
	}
}

// analyzeAssessmentChange examines impacts of assessment modifications
func (ra *RippleAnalyzer) analyzeAssessmentChange(protocol *models.Protocol, assessment *models.Assessment, effect *RippleEffect) {
	// Find endpoints that use this assessment
	for _, endpoint := range protocol.Endpoints {
		for _, assessmentID := range endpoint.Assessments {
			if assessmentID == assessment.ID {
				effect.AffectedObjects = append(effect.AffectedObjects, &endpoint)
				effect.RequiresReview = true
				effect.BreakingChanges = append(effect.BreakingChanges,
					fmt.Sprintf("Endpoint '%s' measurement method changed", endpoint.Name))
			}
		}
	}
}

// analyzeEndpointChange examines impacts of endpoint modifications
func (ra *RippleAnalyzer) analyzeEndpointChange(protocol *models.Protocol, endpoint *models.Endpoint, effect *RippleEffect) {
	if endpoint.Type == "primary" {
		effect.ImpactLevel = "critical"
		effect.RequiresReview = true
		effect.BreakingChanges = append(effect.BreakingChanges,
			"Primary endpoint modification requires regulatory notification")
	}
}

// analyzeCohortChange examines impacts of cohort modifications
func (ra *RippleAnalyzer) analyzeCohortChange(protocol *models.Protocol, cohort *models.Cohort, effect *RippleEffect) {
	effect.AffectedObjects = append(effect.AffectedObjects, cohort)
	
	if len(cohort.Inclusions) > 0 || len(cohort.Exclusions) > 0 {
		effect.RequiresReview = true
		effect.BreakingChanges = append(effect.BreakingChanges,
			"Cohort eligibility change may affect currently enrolled subjects")
	}
}

// Helper methods
func (ra *RippleAnalyzer) endpointDependsOnVisit(endpoint models.Endpoint, visitID string, protocol *models.Protocol) bool {
	for _, measurementID := range endpoint.MeasuredBy {
		for _, assessment := range protocol.Assessments {
			if assessment.ID == measurementID {
				for _, scheduledAt := range assessment.ScheduledAt {
					if scheduledAt == visitID {
						return true
					}
				}
			}
		}
	}
	return false
}

func (ra *RippleAnalyzer) cohortDependsOnVisit(cohort models.Cohort, visitID string) bool {
	// Simplified check - in production would parse eligibility criteria
	return false
}

func (ra *RippleAnalyzer) assessmentInEligibility(cohort models.Cohort, assessmentID string) bool {
	// Simplified check - in production would parse eligibility criteria
	return false
}

func (ra *RippleAnalyzer) getVisitByID(protocol *models.Protocol, visitID string) *models.Visit {
	for _, visit := range protocol.Visits {
		if visit.ID == visitID {
			return &visit
		}
	}
	return nil
}

// calculateImpactLevel determines the overall impact severity
func (effect *RippleEffect) calculateImpactLevel() {
	if len(effect.BreakingChanges) > 2 {
		effect.ImpactLevel = "critical"
		effect.RequiresReview = true
	} else if len(effect.BreakingChanges) > 0 {
		effect.ImpactLevel = "high"
		effect.RequiresReview = true
	} else if len(effect.AffectedObjects) > 3 {
		effect.ImpactLevel = "medium"
	} else {
		effect.ImpactLevel = "low"
	}
}

// GetImpactSummary generates a human-readable summary
func (effect *RippleEffect) GetImpactSummary() string {
	summary := fmt.Sprintf("Changing %s '%s' will affect %d object(s). ",
		effect.ChangedObject.GetType(),
		effect.ChangedObject.GetName(),
		len(effect.AffectedObjects))
	
	if effect.RequiresReview {
		summary += "⚠️ Review required before saving."
	}
	
	return summary
}
