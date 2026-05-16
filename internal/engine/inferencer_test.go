package engine

import (
	"testing"
	"time"

	"ddd-sandbox-monitor/internal/alert"
)

func TestNewInferencer(t *testing.T) {
	kb := NewRuleKnowledgeBase()
	kb.LoadDefaultRules()
	inf := NewInferencer(kb)

	if inf == nil {
		t.Fatal("NewInferencer should not return nil")
	}
	if inf.ruleKB == nil {
		t.Error("ruleKB should not be nil")
	}
	if inf.historicalData == nil {
		t.Error("historicalData should be initialized")
	}
	if inf.surgicalData == nil {
		t.Error("surgicalData should be initialized")
	}
}

func TestSetHistoricalBaseline(t *testing.T) {
	kb := NewRuleKnowledgeBase()
	inf := NewInferencer(kb)

	baseline := []float64{80.0, 85.0, 82.0, 88.0, 90.0}
	inf.SetHistoricalBaseline("respiratory", baseline)

	if data, ok := inf.historicalData["respiratory"]; !ok {
		t.Error("historical data should be set for respiratory department")
	} else if len(data) != len(baseline) {
		t.Errorf("expected baseline length %d, got %d", len(baseline), len(data))
	}
}

func TestSetSurgicalSchedule(t *testing.T) {
	kb := NewRuleKnowledgeBase()
	inf := NewInferencer(kb)

	schedule := []SurgicalInfo{
		{Date: time.Now(), Type: "普外科手术", InfectionRisk: 0.7, Department: "respiratory"},
		{Date: time.Now().AddDate(0, 0, 3), Type: "骨科手术", InfectionRisk: 0.3, Department: "respiratory"},
	}
	inf.SetSurgicalSchedule("respiratory", schedule)

	if data, ok := inf.surgicalData["respiratory"]; !ok {
		t.Error("surgical data should be set for respiratory department")
	} else if len(data) != len(schedule) {
		t.Errorf("expected schedule length %d, got %d", len(schedule), len(data))
	}
}

func TestInfer(t *testing.T) {
	kb := NewRuleKnowledgeBase()
	kb.LoadDefaultRules()
	inf := NewInferencer(kb)

	// Set historical baseline
	baseline := []float64{80.0, 82.0, 85.0, 88.0, 142.0}
	inf.SetHistoricalBaseline("respiratory", baseline)

	// Set surgical schedule with high infection risk
	schedule := []SurgicalInfo{
		{Date: time.Now(), Type: "普外科手术", InfectionRisk: 0.8, Department: "respiratory"},
	}
	inf.SetSurgicalSchedule("respiratory", schedule)

	// Perform inference with context that will match rules
	currentDDD := 142.0
	trend := alert.TrendUp
	context := map[string]interface{}{
		"department":      "呼吸内科",
		"event":            "术后感染爆发",
		"infection_report": true,
		"alert_level":      "severe",
	}

	causes, err := inf.Infer("respiratory", currentDDD, trend, context)
	if err != nil {
		t.Fatalf("Infer failed: %v", err)
	}

	if len(causes) == 0 {
		t.Error("expected at least one cause")
	}

	// Verify causes are sorted by probability (descending)
	for i := 1; i < len(causes); i++ {
		if causes[i-1].Probability < causes[i].Probability {
			t.Error("causes should be sorted by probability descending")
		}
	}

	// Verify top cause is likely surgical infection or outbreak
	t.Logf("Top cause: %s with probability %.4f", causes[0].CauseType, causes[0].Probability)
}

func TestInferWithDoctorChange(t *testing.T) {
	kb := NewRuleKnowledgeBase()
	kb.LoadDefaultRules()
	inf := NewInferencer(kb)

	currentDDD := 120.0
	trend := alert.TrendUp
	context := map[string]interface{}{
		"department":    "cardiology",
		"event":          "医生轮转交接",
		"doctor_change": true,
		"alert_level":   "warning",
	}

	causes, err := inf.Infer("cardiology", currentDDD, trend, context)
	if err != nil {
		t.Fatalf("Infer failed: %v", err)
	}

	// Find doctor change cause
	var foundDoctorChange bool
	for _, c := range causes {
		if c.CauseType == CauseDoctorChange {
			foundDoctorChange = true
			t.Logf("Doctor change cause probability: %.4f", c.Probability)
			break
		}
	}

	if !foundDoctorChange {
		t.Error("expected to find doctor change cause")
	}
}

func TestInferValidation(t *testing.T) {
	kb := NewRuleKnowledgeBase()
	kb.LoadDefaultRules()
	inf := NewInferencer(kb)

	// Test empty department code - should work since deptCode is not strictly required
	causes, err := inf.Infer("", 100.0, alert.TrendUp, map[string]interface{}{
		"event": "test event",
	})
	// Empty deptCode with non-matching event is valid but may return empty causes
	if err != nil {
		t.Error("empty deptCode should not cause error")
	}
	// With "test event" (no keyword match), causes may be empty
	_ = causes // causes may be empty if event doesn't match any rule

	// Test negative DDD
	_, err = inf.Infer("test", -10.0, alert.TrendUp, nil)
	if err == nil {
		t.Error("expected error for negative DDD")
	}
}

func TestNormalizeScores(t *testing.T) {
	kb := NewRuleKnowledgeBase()
	inf := NewInferencer(kb)

	causes := []PossibleCause{
		{CauseType: CauseSurgicalInfection, Probability: 0.5},
		{CauseType: CauseDataEntryError, Probability: 0.3},
		{CauseType: CauseNewDrugStart, Probability: 0.2},
	}

	normalized := inf.normalizeScores(causes)

	// Check that probabilities sum to 1.0
	var sum float64
	for _, c := range normalized {
		sum += c.Probability
	}

	if sum < 0.99 || sum > 1.01 {
		t.Errorf("expected sum to be 1.0, got %f", sum)
	}
}

func TestSortByProbability(t *testing.T) {
	kb := NewRuleKnowledgeBase()
	inf := NewInferencer(kb)

	causes := []PossibleCause{
		{CauseType: CauseDataEntryError, Probability: 0.2},
		{CauseType: CauseSurgicalInfection, Probability: 0.6},
		{CauseType: CauseNewDrugStart, Probability: 0.4},
	}

	sorted := inf.sortByProbability(causes)

	if sorted[0].CauseType != CauseSurgicalInfection {
		t.Errorf("expected surgical infection to be first, got %s", sorted[0].CauseType)
	}
	if sorted[1].CauseType != CauseNewDrugStart {
		t.Errorf("expected new drug start to be second, got %s", sorted[1].CauseType)
	}
	if sorted[2].CauseType != CauseDataEntryError {
		t.Errorf("expected data entry error to be last, got %s", sorted[2].CauseType)
	}
}

func TestGetTopCauses(t *testing.T) {
	kb := NewRuleKnowledgeBase()
	inf := NewInferencer(kb)

	causes := []PossibleCause{
		{CauseType: CauseSurgicalInfection, Probability: 0.6},
		{CauseType: CauseDataEntryError, Probability: 0.3},
		{CauseType: CauseNewDrugStart, Probability: 0.1},
	}

	top2 := inf.GetTopCauses(causes, 2)

	if len(top2) != 2 {
		t.Errorf("expected 2 causes, got %d", len(top2))
	}

	top5 := inf.GetTopCauses(causes, 5)
	if len(top5) != 3 {
		t.Errorf("expected 3 causes (all), got %d", len(top5))
	}
}

func TestInferWithSeasonalFactor(t *testing.T) {
	kb := NewRuleKnowledgeBase()
	kb.LoadDefaultRules()
	inf := NewInferencer(kb)

	// January (winter) data
	currentDDD := 130.0
	trend := alert.TrendUp
	januaryDate := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	context := map[string]interface{}{
		"department":  "respiratory",
		"event":        "流感季节高峰",
		"alert_level": "warning",
		"record_date": januaryDate,
	}

	causes, err := inf.Infer("respiratory", currentDDD, trend, context)
	if err != nil {
		t.Fatalf("Infer failed: %v", err)
	}

	// Check seasonal factor is present
	var foundSeasonal bool
	for _, c := range causes {
		if c.CauseType == CauseSeasonalFactor {
			foundSeasonal = true
			t.Logf("Seasonal factor cause probability: %.4f", c.Probability)
			break
		}
	}

	if !foundSeasonal {
		t.Error("expected to find seasonal factor cause")
	}
}

func TestInferWithEmptyContext(t *testing.T) {
	kb := NewRuleKnowledgeBase()
	kb.LoadDefaultRules()
	inf := NewInferencer(kb)

	// Test with minimal context - should still get some causes via keyword matching
	causes, err := inf.Infer("test_dept", 100.0, 1, map[string]interface{}{
		"department": "内科",
		"event":      "手术感染",
	})
	if err != nil {
		t.Fatalf("Infer failed: %v", err)
	}

	// With event containing "手术感染", should match surgical infection rule
	if len(causes) == 0 {
		t.Error("expected at least one cause with matching event")
	}
}