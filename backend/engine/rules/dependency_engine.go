package rules

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"archetype-backend/engine/models"
)

// ValidationSeverity defines the severity of a validation error
type ValidationSeverity string

const (
	SeverityError   ValidationSeverity = "error"
	SeverityWarning ValidationSeverity = "warning"
	SeverityInfo    ValidationSeverity = "info"
)

// ValidationError represents a single validation error
type ValidationError struct {
	ObjectID   string             `json:"object_id"`
	ObjectType models.ObjectType  `json:"object_type"`
	Rule       string             `json:"rule"`
	Message    string             `json:"message"`
	Severity   ValidationSeverity `json:"severity"`
}

// ValidationResult contains all validation errors for a protocol
type ValidationResult struct {
	Valid      bool              `json:"valid"`
	Errors     []ValidationError `json:"errors,omitempty"`
	Warnings   []ValidationError `json:"warnings,omitempty"`
	Info       []ValidationError `json:"info,omitempty"`
}

// DependencyEngine is the core rules engine for protocol validation
type DependencyEngine struct {
	rules map[string]Rule
}

// Rule defines a validation rule
type Rule interface {
	Name() string
	Validate(protocol *models.Protocol) []ValidationError
}

// NewDependencyEngine creates a new dependency engine with all registered rules
func NewDependencyEngine() *DependencyEngine {
	engine := &DependencyEngine{
		rules: make(map[string]Rule),
	}
	
	// Register all built-in rules
	engine.RegisterRule(&EndpointAssessmentRule{})
	engine.RegisterRule(&VisitAssessmentRule{})
	engine.RegisterRule(&CohortEligibilityRule{})
	engine.RegisterRule(&AssessmentConstraintRule{})
	engine.RegisterRule(&BloodVolumeLimitRule{})
	engine.RegisterRule(&VisitTimingRule{})
	
	return engine
}

// RegisterRule adds a rule to the engine
func (e *DependencyEngine) RegisterRule(rule Rule) {
	e.rules[rule.Name()] = rule
}

// Rules returns the map of registered rules
func (e *DependencyEngine) Rules() map[string]Rule {
	return e.rules
}

// Validate runs all rules against a protocol
func (e *DependencyEngine) Validate(protocol *models.Protocol) ValidationResult {
	result := ValidationResult{
		Valid:    true,
		Errors:   make([]ValidationError, 0),
		Warnings: make([]ValidationError, 0),
		Info:     make([]ValidationError, 0),
	}
	
	for _, rule := range e.rules {
		violations := rule.Validate(protocol)
		for _, v := range violations {
			switch v.Severity {
			case SeverityError:
				result.Errors = append(result.Errors, v)
				result.Valid = false
			case SeverityWarning:
				result.Warnings = append(result.Warnings, v)
			case SeverityInfo:
				result.Info = append(result.Info, v)
			}
		}
	}
	
	return result
}

// EndpointAssessmentRule ensures every endpoint has corresponding assessments
type EndpointAssessmentRule struct{}

func (r *EndpointAssessmentRule) Name() string {
	return "endpoint_assessment_mapping"
}

func (r *EndpointAssessmentRule) Validate(protocol *models.Protocol) []ValidationError {
	var errors []ValidationError
	
	assessmentMap := make(map[string]bool)
	for _, a := range protocol.Assessments {
		assessmentMap[a.ID] = true
	}
	
	for _, endpoint := range protocol.Endpoints {
		if len(endpoint.Assessments) == 0 {
			errors = append(errors, ValidationError{
				ObjectID:   endpoint.ID,
				ObjectType: models.ObjectTypeEndpoint,
				Rule:       r.Name(),
				Message:    fmt.Sprintf("Endpoint '%s' has no assessments mapped", endpoint.Name),
				Severity:   SeverityError,
			})
		}
		
		for _, assessmentID := range endpoint.Assessments {
			if !assessmentMap[assessmentID] {
				errors = append(errors, ValidationError{
					ObjectID:   endpoint.ID,
					ObjectType: models.ObjectTypeEndpoint,
					Rule:       r.Name(),
					Message:    fmt.Sprintf("Endpoint '%s' references non-existent assessment '%s'", endpoint.Name, assessmentID),
					Severity:   SeverityError,
				})
			}
		}
	}
	
	return errors
}

// VisitAssessmentRule ensures visit assessments exist and are properly constrained
type VisitAssessmentRule struct{}

func (r *VisitAssessmentRule) Name() string {
	return "visit_assessment_mapping"
}

func (r *VisitAssessmentRule) Validate(protocol *models.Protocol) []ValidationError {
	var errors []ValidationError
	
	assessmentMap := make(map[string]bool)
	for _, a := range protocol.Assessments {
		assessmentMap[a.ID] = true
	}
	
	for _, visit := range protocol.Visits {
		if len(visit.Assessments) == 0 {
			errors = append(errors, ValidationError{
				ObjectID:   visit.ID,
				ObjectType: models.ObjectTypeVisit,
				Rule:       r.Name(),
				Message:    fmt.Sprintf("Visit '%s' has no assessments scheduled", visit.Name),
				Severity:   SeverityWarning,
			})
		}
		
		for _, assessmentID := range visit.Assessments {
			if !assessmentMap[assessmentID] {
				errors = append(errors, ValidationError{
					ObjectID:   visit.ID,
					ObjectType: models.ObjectTypeVisit,
					Rule:       r.Name(),
					Message:    fmt.Sprintf("Visit '%s' references non-existent assessment '%s'", visit.Name, assessmentID),
					Severity:   SeverityError,
				})
			}
		}
	}
	
	return errors
}

// CohortEligibilityRule validates cohort eligibility criteria
type CohortEligibilityRule struct{}

func (r *CohortEligibilityRule) Name() string {
	return "cohort_eligibility_consistency"
}

func (r *CohortEligibilityRule) Validate(protocol *models.Protocol) []ValidationError {
	var errors []ValidationError
	
	for _, cohort := range protocol.Cohorts {
		// Check for contradictory inclusions/exclusions
		inclusionSet := make(map[string]bool)
		for _, inc := range cohort.Inclusions {
			inclusionSet[strings.ToLower(inc)] = true
		}
		
		for _, exc := range cohort.Exclusions {
			if inclusionSet[strings.ToLower(exc)] {
				errors = append(errors, ValidationError{
					ObjectID:   cohort.ID,
					ObjectType: models.ObjectTypeCohort,
					Rule:       r.Name(),
					Message:    fmt.Sprintf("Cohort '%s' has contradictory criteria: '%s' appears in both inclusions and exclusions", cohort.Name, exc),
					Severity:   SeverityError,
				})
			}
		}
	}
	
	return errors
}

// AssessmentConstraintRule ensures assessment constraints are valid
type AssessmentConstraintRule struct{}

func (r *AssessmentConstraintRule) Name() string {
	return "assessment_constraint_validation"
}

func (r *AssessmentConstraintRule) Validate(protocol *models.Protocol) []ValidationError {
	var errors []ValidationError
	
	constraintMap := make(map[string]bool)
	for _, c := range protocol.Constraints {
		constraintMap[c.ID] = true
	}
	
	for _, assessment := range protocol.Assessments {
		for _, constraintID := range assessment.Constraints {
			if !constraintMap[constraintID] {
				errors = append(errors, ValidationError{
					ObjectID:   assessment.ID,
					ObjectType: models.ObjectTypeAssessment,
					Rule:       r.Name(),
					Message:    fmt.Sprintf("Assessment '%s' references non-existent constraint '%s'", assessment.Name, constraintID),
					Severity:   SeverityError,
				})
			}
		}
	}
	
	return errors
}

// BloodVolumeLimitRule checks pediatric blood volume limits
type BloodVolumeLimitRule struct{}

func (r *BloodVolumeLimitRule) Name() string {
	return "pediatric_blood_volume_limit"
}

func (r *BloodVolumeLimitRule) Validate(protocol *models.Protocol) []ValidationError {
	var errors []ValidationError
	
	// Find pediatric cohorts
	pediatricCohorts := make(map[string]bool)
	for _, cohort := range protocol.Cohorts {
		name := strings.ToLower(cohort.Name)
		if strings.Contains(name, "pediatric") || strings.Contains(name, "child") || strings.Contains(name, "infant") {
			pediatricCohorts[cohort.ID] = true
		}
	}
	
	if len(pediatricCohorts) == 0 {
		return errors
	}
	
	// Calculate total blood draw volume per visit
	for _, visit := range protocol.Visits {
		totalVolume := 0.0
		
		for _, assessmentID := range visit.Assessments {
			for _, assessment := range protocol.Assessments {
				if assessment.ID == assessmentID {
					// Check if this is a blood draw assessment
					if strings.Contains(strings.ToLower(assessment.Name), "blood") || 
					   strings.Contains(strings.ToLower(assessment.Name), "pharmacokinetic") ||
					   strings.Contains(strings.ToLower(assessment.Category), "lab") {
						// Extract volume from metadata or name
						volume := r.extractVolume(assessment)
						totalVolume += volume
					}
				}
			}
		}
		
		// Pediatric limit is typically 3-5 mL/kg per draw, max 99 mL total
		// We use a conservative 45mL limit for this example
		if totalVolume > 45.0 {
			errors = append(errors, ValidationError{
				ObjectID:   visit.ID,
				ObjectType: models.ObjectTypeVisit,
				Rule:       r.Name(),
				Message:    fmt.Sprintf("Total blood draw volume for %s (%.1fmL) exceeds pediatric safety limits (45mL)", visit.Name, totalVolume),
				Severity:   SeverityError,
			})
		} else if totalVolume > 30.0 {
			errors = append(errors, ValidationError{
				ObjectID:   visit.ID,
				ObjectType: models.ObjectTypeVisit,
				Rule:       r.Name(),
				Message:    fmt.Sprintf("Total blood draw volume for %s (%.1fmL) approaching pediatric safety limits", visit.Name, totalVolume),
				Severity:   SeverityWarning,
			})
		}
	}
	
	return errors
}

func (r *BloodVolumeLimitRule) extractVolume(assessment models.Assessment) float64 {
	// Try to extract volume from metadata
	if volStr, ok := assessment.Metadata["volume_ml"]; ok {
		if vol, err := strconv.ParseFloat(volStr, 64); err == nil {
			return vol
		}
	}
	
	// Try to extract from description using regex
	re := regexp.MustCompile(`(\d+(?:\.\d+)?)\s*(?:ml|mL|ML)`)
	matches := re.FindStringSubmatch(assessment.Description)
	if len(matches) > 1 {
		if vol, err := strconv.ParseFloat(matches[1], 64); err == nil {
			return vol
		}
	}
	
	// Default estimate for blood draws
	return 5.0
}

// VisitTimingRule validates visit timing consistency
type VisitTimingRule struct{}

func (r *VisitTimingRule) Name() string {
	return "visit_timing_consistency"
}

func (r *VisitTimingRule) Validate(protocol *models.Protocol) []ValidationError {
	var errors []ValidationError
	
	visitDays := make(map[int]string)
	for _, visit := range protocol.Visits {
		if existing, exists := visitDays[visit.Day]; exists {
			errors = append(errors, ValidationError{
				ObjectID:   visit.ID,
				ObjectType: models.ObjectTypeVisit,
				Rule:       r.Name(),
				Message:    fmt.Sprintf("Visit '%s' conflicts with '%s' on day %d", visit.Name, existing, visit.Day),
				Severity:   SeverityWarning,
			})
		}
		visitDays[visit.Day] = visit.Name
		
		if visit.Day < 0 {
			errors = append(errors, ValidationError{
				ObjectID:   visit.ID,
				ObjectType: models.ObjectTypeVisit,
				Rule:       r.Name(),
				Message:    fmt.Sprintf("Visit '%s' has negative day value: %d", visit.Name, visit.Day),
				Severity:   SeverityError,
			})
		}
		
		if visit.Window < 0 {
			errors = append(errors, ValidationError{
				ObjectID:   visit.ID,
				ObjectType: models.ObjectTypeVisit,
				Rule:       r.Name(),
				Message:    fmt.Sprintf("Visit '%s' has negative window: %d days", visit.Name, visit.Window),
				Severity:   SeverityError,
			})
		}
	}
	
	return errors
}
