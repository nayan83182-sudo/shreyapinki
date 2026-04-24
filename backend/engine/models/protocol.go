package models

import (
	"time"

	"github.com/google/uuid"
)

// ObjectType defines the type of protocol object
type ObjectType string

const (
	ObjectTypeCohort       ObjectType = "cohort"
	ObjectTypeEndpoint     ObjectType = "endpoint"
	ObjectTypeVisit        ObjectType = "visit"
	ObjectTypeAssessment   ObjectType = "assessment"
	ObjectTypeEligibility  ObjectType = "eligibility"
	ObjectTypeDosage       ObjectType = "dosage"
	ObjectTypeConstraint   ObjectType = "constraint"
)

// ProtocolObject is the base interface for all protocol objects
type ProtocolObject interface {
	GetID() string
	GetType() ObjectType
	GetName() string
	GetCreatedAt() time.Time
	GetUpdatedAt() time.Time
}

// Cohort represents a study cohort with inclusion/exclusion criteria
type Cohort struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Inclusions  []string          `json:"inclusions,omitempty"`
	Exclusions  []string          `json:"exclusions,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

func (c Cohort) GetID() string        { return c.ID }
func (c Cohort) GetType() ObjectType  { return ObjectTypeCohort }
func (c Cohort) GetName() string      { return c.Name }
func (c Cohort) GetCreatedAt() time.Time { return c.CreatedAt }
func (c Cohort) GetUpdatedAt() time.Time { return c.UpdatedAt }

// Endpoint represents a study endpoint (primary, secondary, exploratory)
type Endpoint struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Type        string            `json:"endpoint_type"` // primary, secondary, exploratory
	Metric      string            `json:"metric"`
	Timeframe   string            `json:"timeframe"`
	Assessments []string          `json:"assessment_ids,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

func (e Endpoint) GetID() string        { return e.ID }
func (e Endpoint) GetType() ObjectType  { return ObjectTypeEndpoint }
func (e Endpoint) GetName() string      { return e.Name }
func (e Endpoint) GetCreatedAt() time.Time { return e.CreatedAt }
func (e Endpoint) GetUpdatedAt() time.Time { return e.UpdatedAt }

// Visit represents a study visit/timepoint
type Visit struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Day         int               `json:"day"`
	Window      int               `json:"window_days"` // +/- window in days
	Assessments []string          `json:"assessment_ids,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

func (v Visit) GetID() string        { return v.ID }
func (v Visit) GetType() ObjectType  { return ObjectTypeVisit }
func (v Visit) GetName() string      { return v.Name }
func (v Visit) GetCreatedAt() time.Time { return v.CreatedAt }
func (v Visit) GetUpdatedAt() time.Time { return v.UpdatedAt }

// Assessment represents a clinical assessment or procedure
type Assessment struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Category    string            `json:"category"` // lab, vitals, imaging, etc.
	Value       interface{}       `json:"value,omitempty"`
	Unit        string            `json:"unit,omitempty"`
	Constraints []string          `json:"constraint_ids,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

func (a Assessment) GetID() string        { return a.ID }
func (a Assessment) GetType() ObjectType  { return ObjectTypeAssessment }
func (a Assessment) GetName() string      { return a.Name }
func (a Assessment) GetCreatedAt() time.Time { return a.CreatedAt }
func (a Assessment) GetUpdatedAt() time.Time { return a.UpdatedAt }

// Constraint represents a rule or constraint on assessments
type Constraint struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	RuleType    string            `json:"rule_type"` // max_volume, min_interval, required_condition
	Expression  string            `json:"expression"`
	Severity    string            `json:"severity"` // error, warning, info
	Metadata    map[string]string `json:"metadata,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

func (c Constraint) GetID() string        { return c.ID }
func (c Constraint) GetType() ObjectType  { return ObjectTypeConstraint }
func (c Constraint) GetName() string      { return c.Name }
func (c Constraint) GetCreatedAt() time.Time { return c.CreatedAt }
func (c Constraint) GetUpdatedAt() time.Time { return c.UpdatedAt }

// Protocol represents the complete trial protocol
type Protocol struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Version     string                 `json:"version"`
	Status      string                 `json:"status"` // draft, active, archived
	Cohorts     []Cohort               `json:"cohorts,omitempty"`
	Endpoints   []Endpoint             `json:"endpoints,omitempty"`
	Visits      []Visit                `json:"visits,omitempty"`
	Assessments []Assessment           `json:"assessments,omitempty"`
	Constraints []Constraint           `json:"constraints,omitempty"`
	Metadata    map[string]string      `json:"metadata,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

func NewProtocol(name string) *Protocol {
	return &Protocol{
		ID:          uuid.New().String(),
		Name:        name,
		Version:     "1.0.0",
		Status:      "draft",
		Cohorts:     make([]Cohort, 0),
		Endpoints:   make([]Endpoint, 0),
		Visits:      make([]Visit, 0),
		Assessments: make([]Assessment, 0),
		Constraints: make([]Constraint, 0),
		Metadata:    make(map[string]string),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}
