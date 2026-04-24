package simulation

import (
	"fmt"
	"math/rand"
	"time"

	"archetype-backend/engine/models"
)

// EnrollmentSimulator projects patient enrollment based on EHR criteria matching
type EnrollmentSimulator struct {
	ehrDatabase *SyntheticEHRDatabase
	rng         *rand.Rand
}

// SyntheticEHRDatabase represents a mock EHR system for simulation
type SyntheticEHRDatabase struct {
	Patients []PatientRecord
}

// PatientRecord represents a de-identified patient record from EHR
type PatientRecord struct {
	ID                 string
	Age                int
	Gender             string
	Diagnoses          []string // ICD-10 codes
	Medications        []string // RxNorm codes
	LabValues          map[string]float64
	VitalSigns         map[string]float64
	LastVisitDate      time.Time
	EnrollmentEligible bool
}

// EnrollmentProjection represents the output of simulation
type EnrollmentProjection struct {
	TotalScreened      int               `json:"total_screened"`
	EligibleCount      int               `json:"eligible_count"`
	EnrolledCount      int               `json:"enrolled_count"`
	EligibilityRate    float64           `json:"eligibility_rate"`
	EnrollmentRate     float64           `json:"enrollment_rate"`
	ProjectedDuration  int               `json:"projected_duration_days"`
	DailyScreeningRate float64           `json:"daily_screening_rate"`
	Bottlenecks        []string          `json:"bottlenecks"`
	CohortBreakdown    map[string]int    `json:"cohort_breakdown"`
}

// NewEnrollmentSimulator creates a new simulator with synthetic EHR data
func NewEnrollmentSimulator() *EnrollmentSimulator {
	return &EnrollmentSimulator{
		ehrDatabase: generateSyntheticEHR(10000),
		rng:         rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// ProjectEnrollment simulates enrollment for a given protocol
func (es *EnrollmentSimulator) ProjectEnrollment(protocol *models.Protocol, targetEnrollment int, siteCount int) *EnrollmentProjection {
	totalScreened := 0
	eligibleCount := 0
	enrolledCount := 0
	bottlenecksMap := make(map[string]int)
	cohortBreakdown := make(map[string]int)

	// Simulate daily screening over time
	dailyScreeningPerSite := 2.5 // average patients screened per site per day
	totalDailyScreening := float64(siteCount) * dailyScreeningPerSite

	for enrolledCount < targetEnrollment && totalScreened < int(float64(targetEnrollment)*5) {
		// Screen batch of patients
		batchSize := int(totalDailyScreening)
		for i := 0; i < batchSize && enrolledCount < targetEnrollment; i++ {
			totalScreened++

			// Get random patient from EHR database
			patient := es.getRandomPatient()

			// Check eligibility against each cohort
			for _, cohort := range protocol.Cohorts {
				if es.checkCohortEligibility(patient, cohort) {
					eligibleCount++

					// Simulate enrollment consent (85% consent rate)
					if es.rng.Float64() < 0.85 {
						enrolledCount++
						cohortBreakdown[cohort.ID]++

						if enrolledCount >= targetEnrollment {
							break
						}
					}
					break // Patient can only enroll in one cohort
				}
			}
		}

		// Track bottlenecks if taking too long
		if totalScreened > targetEnrollment*3 && eligibleCount < targetEnrollment/2 {
			bottlenecksMap["Strict eligibility criteria"] = eligibleCount
		}
	}

	projectedDays := 0
	if totalDailyScreening > 0 {
		projectedDays = int(float64(totalScreened) / totalDailyScreening)
	}

	eligibilityRate := 0.0
	enrollmentRate := 0.0
	if totalScreened > 0 {
		eligibilityRate = float64(eligibleCount) / float64(totalScreened) * 100
		enrollmentRate = float64(enrolledCount) / float64(eligibleCount) * 100
	}

	return &EnrollmentProjection{
		TotalScreened:      totalScreened,
		EligibleCount:      eligibleCount,
		EnrolledCount:      enrolledCount,
		EligibilityRate:    eligibilityRate,
		EnrollmentRate:     enrollmentRate,
		ProjectedDuration:  projectedDays,
		DailyScreeningRate: totalDailyScreening,
		Bottlenecks:        es.identifyBottlenecks(bottlenecksMap, protocol),
		CohortBreakdown:    cohortBreakdown,
	}
}

// checkCohortEligibility evaluates if a patient meets cohort criteria
func (es *EnrollmentSimulator) checkCohortEligibility(patient PatientRecord, cohort models.Cohort) bool {
	// Check age range (simplified - assume 18-120 for now)
	if patient.Age < 18 || patient.Age > 120 {
		return false
	}

	// Check diagnosis requirements (simplified)
	hasRequiredDiagnosis := len(patient.Diagnoses) > 0
	if !hasRequiredDiagnosis {
		return false
	}

	return true
}

// identifyBottlenecks analyzes simulation results to find enrollment barriers
func (es *EnrollmentSimulator) identifyBottlenecks(rawBottlenecks map[string]int, protocol *models.Protocol) []string {
	bottlenecks := []string{}

	if len(rawBottlenecks) > 0 {
		bottlenecks = append(bottlenecks, "Strict eligibility criteria limiting pool")
	}

	// Check for complex visit schedules
	totalVisits := len(protocol.Visits)
	if totalVisits > 15 {
		bottlenecks = append(bottlenecks, fmt.Sprintf("High visit burden (%d visits) may impact retention", totalVisits))
	}

	return bottlenecks
}

// getRandomPatient returns a random patient from the synthetic database
func (es *EnrollmentSimulator) getRandomPatient() PatientRecord {
	idx := es.rng.Intn(len(es.ehrDatabase.Patients))
	return es.ehrDatabase.Patients[idx]
}

// generateSyntheticEHR creates realistic synthetic patient data
func generateSyntheticEHR(count int) *SyntheticEHRDatabase {
	patients := make([]PatientRecord, count)
	
	diagnoses := []string{"C50.9", "C61", "C34.1", "E11.9", "I10", "J45.9", "M06.9", "F32.9"}
	medications := []string{"RxNorm-1234", "RxNorm-5678", "RxNorm-9012", "RxNorm-3456"}
	
	for i := 0; i < count; i++ {
		labValues := map[string]float64{
			"Hemoglobin": 12.0 + rand.Float64()*4,
			"WBC":        4.0 + rand.Float64()*8,
			"Platelets":  150 + rand.Float64()*200,
			"Creatinine": 0.6 + rand.Float64()*1.5,
			"ALT":        10 + rand.Float64()*60,
		}
		
		vitalSigns := map[string]float64{
			"BloodPressure_Sys": 110 + rand.Float64()*50,
			"BloodPressure_Dia": 70 + rand.Float64()*30,
			"HeartRate":         60 + rand.Float64()*40,
		}
		
		numDiagnoses := 1 + rand.Intn(3)
		patientDiagnoses := make([]string, numDiagnoses)
		for j := 0; j < numDiagnoses; j++ {
			patientDiagnoses[j] = diagnoses[rand.Intn(len(diagnoses))]
		}
		
		numMeds := rand.Intn(5)
		patientMeds := make([]string, numMeds)
		for j := 0; j < numMeds; j++ {
			patientMeds[j] = medications[rand.Intn(len(medications))]
		}
		
		patients[i] = PatientRecord{
			ID:                fmt.Sprintf("PT-%06d", i),
			Age:               18 + rand.Intn(70),
			Gender:            []string{"M", "F"}[rand.Intn(2)],
			Diagnoses:         patientDiagnoses,
			Medications:       patientMeds,
			LabValues:         labValues,
			VitalSigns:        vitalSigns,
			LastVisitDate:     time.Now().AddDate(0, -rand.Intn(12), -rand.Intn(30)),
			EnrollmentEligible: false,
		}
	}
	
	return &SyntheticEHRDatabase{Patients: patients}
}

// Helper functions
func extractAgeRange(criteria string) (minAge, maxAge int) {
	minAge = 18
	maxAge = 120
	// In production, parse natural language criteria
	// For now, return defaults
	return minAge, maxAge
}

func containsDiagnosis(criteria string, diagnosis string) bool {
	// Simplified check - in production would parse criteria
	return true
}
