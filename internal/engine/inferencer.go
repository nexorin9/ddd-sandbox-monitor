package engine

import (
	"fmt"
	"sort"
	"time"

	"ddd-sandbox-monitor/internal/alert"
	"ddd-sandbox-monitor/pkg/models"
)

// InferenceContext contains all context information for cause inference
type InferenceContext struct {
	HistoricalBaseline []float64            // Historical DDD baseline for the department
	SurgicalSchedule   []SurgicalInfo        // Upcoming surgical schedule
	InfectionReport    bool                  // Whether there's an infection report
	DoctorChange       bool                  // Whether there's a recent doctor change
	AlertLevel         models.AlertLevel     // Current alert level
	DrugName           string                // Drug name context
	Department         string                // Department code
	TrendDirection     alert.TrendDirection   // Current trend direction
	RecordDate         time.Time             // Record date for seasonal adjustment
	Event              string                // Event description for keyword matching
}

// SurgicalInfo represents surgical scheduling information
type SurgicalInfo struct {
	Date         time.Time // Surgery date
	Type         string    // Surgery type (e.g., "普外科手术", "骨科手术")
	InfectionRisk float64   // Infection risk level (0-1)
	Department   string    // Target department
}

// PossibleCause represents a potential cause with probability
type PossibleCause struct {
	CauseType   CauseType `json:"cause_type"`
	Probability float64   `json:"probability"`
	MatchedBy   string    `json:"matched_by"`
	Weight      float64   `json:"weight"`
}

// Inferencer is the weighted cause inference engine
type Inferencer struct {
	ruleKB          *RuleKnowledgeBase
	historicalData  map[string][]float64      // deptCode -> historical DDD values
	surgicalData    map[string][]SurgicalInfo  // deptCode -> surgical schedule
}

// NewInferencer creates a new inference engine with a rule knowledge base
func NewInferencer(ruleKB *RuleKnowledgeBase) *Inferencer {
	return &Inferencer{
		ruleKB:         ruleKB,
		historicalData: make(map[string][]float64),
		surgicalData:   make(map[string][]SurgicalInfo),
	}
}

// SetHistoricalBaseline sets the historical DDD baseline for a department
func (inf *Inferencer) SetHistoricalBaseline(deptCode string, baseline []float64) {
	inf.historicalData[deptCode] = make([]float64, len(baseline))
	copy(inf.historicalData[deptCode], baseline)
}

// SetSurgicalSchedule sets the surgical schedule for a department
func (inf *Inferencer) SetSurgicalSchedule(deptCode string, schedule []SurgicalInfo) {
	inf.surgicalData[deptCode] = make([]SurgicalInfo, len(schedule))
	copy(inf.surgicalData[deptCode], schedule)
}

// Infer performs weighted cause inference for DDD anomalies
// Returns a sorted list of possible causes with probabilities
func (inf *Inferencer) Infer(deptCode string, currentDDD float64, trend alert.TrendDirection, externalContext map[string]interface{}) ([]PossibleCause, error) {
	// Validate input
	if err := inf.ValidateInferenceInput(deptCode, currentDDD, trend); err != nil {
		return nil, err
	}

	// Build inference context
	ctx := inf.buildContext(deptCode, currentDDD, trend, externalContext)

	// Get matching rules from knowledge base
	scoredCauses := inf.ruleKB.MatchRules(inf.contextToMap(ctx))

	// Convert scored causes to possible causes with enhanced scoring
	causes := inf.convertAndEnhance(scoredCauses, ctx)

	// Apply temporal adjustment based on historical baseline
	causes = inf.applyTemporalAdjustment(causes, ctx)

	// Normalize scores to probabilities
	causes = inf.normalizeScores(causes)

	// Sort by probability (descending)
	causes = inf.sortByProbability(causes)

	return causes, nil
}

// buildContext constructs the inference context from parameters
func (inf *Inferencer) buildContext(deptCode string, currentDDD float64, trend alert.TrendDirection, externalContext map[string]interface{}) InferenceContext {
	ctx := InferenceContext{
		Department:     deptCode,
		TrendDirection: trend,
	}

	// Load historical data if available
	if baseline, ok := inf.historicalData[deptCode]; ok {
		ctx.HistoricalBaseline = baseline
	}

	// Load surgical data if available
	if schedule, ok := inf.surgicalData[deptCode]; ok {
		ctx.SurgicalSchedule = schedule
	}

	// Set external context fields
	if infectionReport, ok := externalContext["infection_report"].(bool); ok {
		ctx.InfectionReport = infectionReport
	}
	if doctorChange, ok := externalContext["doctor_change"].(bool); ok {
		ctx.DoctorChange = doctorChange
	}
	if drugName, ok := externalContext["drug_name"].(string); ok {
		ctx.DrugName = drugName
	}
	if levelStr, ok := externalContext["alert_level"].(string); ok {
		ctx.AlertLevel = models.AlertLevel(levelStr)
	}
	if recordDate, ok := externalContext["record_date"].(time.Time); ok {
		ctx.RecordDate = recordDate
	}
	if event, ok := externalContext["event"].(string); ok {
		ctx.Event = event
	}

	return ctx
}

// contextToMap converts InferenceContext to map[string]interface{} for rule matching
func (inf *Inferencer) contextToMap(ctx InferenceContext) map[string]interface{} {
	m := make(map[string]interface{})

	if ctx.Department != "" {
		m["department"] = ctx.Department
	}
	if ctx.DrugName != "" {
		m["drug_name"] = ctx.DrugName
	}
	if ctx.AlertLevel != "" {
		m["alert_level"] = string(ctx.AlertLevel)
	}

	m["surgical_schedule"] = len(ctx.SurgicalSchedule) > 0
	m["infection_report"] = ctx.InfectionReport
	m["doctor_change"] = ctx.DoctorChange

	switch ctx.TrendDirection {
	case alert.TrendUp:
		m["trend"] = "up"
	case alert.TrendDown:
		m["trend"] = "down"
	default:
		m["trend"] = "stable"
	}

	if !ctx.RecordDate.IsZero() {
		m["record_date"] = ctx.RecordDate
		// Add seasonal context
		month := ctx.RecordDate.Month()
		if month >= 11 || month <= 2 {
			m["season"] = "winter"
		}
	}

	if ctx.Event != "" {
		m["event"] = ctx.Event
	}

	return m
}

// convertAndEnhance converts ScoredCause to PossibleCause with enhanced scoring
func (inf *Inferencer) convertAndEnhance(scoredCauses []ScoredCause, ctx InferenceContext) []PossibleCause {
	causes := make([]PossibleCause, 0, len(scoredCauses))

	for _, sc := range scoredCauses {
		cause := PossibleCause{
			CauseType:   sc.CauseType,
			Probability: sc.Probability,
			MatchedBy:   sc.MatchedBy,
			Weight:      sc.Weight,
		}

		// Apply alert level boost
		switch ctx.AlertLevel {
		case models.AlertLevelSevere:
			cause.Probability *= 1.3
		case models.AlertLevelWarning:
			cause.Probability *= 1.15
		case models.AlertLevelAttention:
			cause.Probability *= 1.05
		}

		// Apply surgical schedule boost for infection-related causes
		if len(ctx.SurgicalSchedule) > 0 && ctx.TrendDirection == alert.TrendUp {
			for _, surgery := range ctx.SurgicalSchedule {
				if surgery.InfectionRisk > 0.5 {
					if cause.CauseType == CauseSurgicalInfection {
						cause.Probability *= 1.4
					}
				}
			}
		}

		// Apply doctor change boost
		if ctx.DoctorChange && cause.CauseType == CauseDoctorChange {
			cause.Probability *= 1.3
		}

		// Apply seasonal adjustment
		if !ctx.RecordDate.IsZero() {
			month := ctx.RecordDate.Month()
			if (month >= 11 || month <= 2) && cause.CauseType == CauseSeasonalFactor {
				cause.Probability *= 1.4
			}
		}

		// Apply regional outbreak boost
		if cause.CauseType == CauseRegionalOutbreak && ctx.AlertLevel == models.AlertLevelSevere {
			cause.Probability *= 1.5
		}

		causes = append(causes, cause)
	}

	return causes
}

// applyTemporalAdjustment adjusts scores based on historical baseline comparison
func (inf *Inferencer) applyTemporalAdjustment(causes []PossibleCause, ctx InferenceContext) []PossibleCause {
	if len(ctx.HistoricalBaseline) == 0 {
		return causes
	}

	// Calculate historical average
	var sum float64
	for _, v := range ctx.HistoricalBaseline {
		sum += v
	}
	historicalAvg := sum / float64(len(ctx.HistoricalBaseline))

	// Calculate current deviation
	currentDDD := ctx.HistoricalBaseline[len(ctx.HistoricalBaseline)-1] // Most recent
	if currentDDD <= 0 {
		return causes
	}

	deviationRatio := historicalAvg / currentDDD
	if deviationRatio < 0.8 {
		// Significantly lower than historical - data entry error likely
		for i := range causes {
			if causes[i].CauseType == CauseDataEntryError {
				causes[i].Probability *= 1.5
			}
		}
	} else if deviationRatio > 1.3 {
		// Significantly higher than historical - check for outbreak/surgical infection
		for i := range causes {
			if causes[i].CauseType == CauseOutbreakEvent || causes[i].CauseType == CauseSurgicalInfection {
				causes[i].Probability *= 1.3
			}
		}
	}

	return causes
}

// normalizeScores normalizes scores to sum to 1.0 (probabilities)
func (inf *Inferencer) normalizeScores(causes []PossibleCause) []PossibleCause {
	if len(causes) == 0 {
		return causes
	}

	// Calculate sum of all probabilities
	var sum float64
	for _, c := range causes {
		sum += c.Probability
	}

	// Avoid division by zero
	if sum <= 0 {
		// Equal distribution if all scores are zero or negative
		for i := range causes {
			causes[i].Probability = 1.0 / float64(len(causes))
		}
		return causes
	}

	// Normalize each probability
	for i := range causes {
		causes[i].Probability = causes[i].Probability / sum
	}

	return causes
}

// sortByProbability sorts causes by probability in descending order
func (inf *Inferencer) sortByProbability(causes []PossibleCause) []PossibleCause {
	sort.Slice(causes, func(i, j int) bool {
		return causes[i].Probability > causes[j].Probability
	})
	return causes
}

// GetTopCauses returns the top N causes
func (inf *Inferencer) GetTopCauses(causes []PossibleCause, n int) []PossibleCause {
	if n >= len(causes) {
		return causes
	}
	return causes[:n]
}

// ValidateInferenceInput validates the input parameters for inference
func (inf *Inferencer) ValidateInferenceInput(deptCode string, currentDDD float64, trend alert.TrendDirection) error {
	if currentDDD < 0 {
		return fmt.Errorf("current DDD cannot be negative")
	}
	return nil
}