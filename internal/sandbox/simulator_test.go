package sandbox

import (
	"testing"
	"time"

	"ddd-sandbox-monitor/internal/ddd"
	"ddd-sandbox-monitor/pkg/models"
)

func createTestCalculator() *ddd.Calculator {
	atcMapper := ddd.NewATCCodeToDDD()
	atcMapper.LoadFromEmbeddedData()
	return ddd.NewCalculator(atcMapper)
}

func createTestRecords() []models.DDDRecord {
	return []models.DDDRecord{
		{DrugCode: "J01DH02", DeptCode: "D001", Consumption: 100, RecordDate: time.Now()},
		{DrugCode: "J01CR02", DeptCode: "D001", Consumption: 50, RecordDate: time.Now()},
		{DrugCode: "J01AA03", DeptCode: "D001", Consumption: 30, RecordDate: time.Now()},
	}
}

func TestSimulator_NewSimulator(t *testing.T) {
	calc := createTestCalculator()
	sim := NewSimulator(calc)

	if sim == nil {
		t.Fatal("NewSimulator returned nil")
	}

	if sim.calculator != calc {
		t.Error("calculator not set correctly")
	}
}

func TestSimulator_SetBaseline(t *testing.T) {
	calc := createTestCalculator()
	sim := NewSimulator(calc)

	records := createTestRecords()
	sim.SetBaseline("D001", records)

	baseline, err := sim.restoreBaseline("D001")
	if err != nil {
		t.Fatalf("restoreBaseline failed: %v", err)
	}

	if len(baseline) != len(records) {
		t.Errorf("baseline length mismatch: got %d, want %d", len(baseline), len(records))
	}
}

func TestSimulator_Simulate(t *testing.T) {
	calc := createTestCalculator()
	sim := NewSimulator(calc)

	records := createTestRecords()
	sim.SetBaseline("D001", records)

	reduction := ReductionPlan{
		DrugCode:          "J01DH02",
		CurrentConsumption: 100,
		ReducePercent:     20,
	}

	result, err := sim.Simulate("D001", reduction)
	if err != nil {
		t.Fatalf("Simulate failed: %v", err)
	}

	if result == nil {
		t.Fatal("Simulate returned nil result")
	}

	if result.OriginalDDD <= 0 {
		t.Error("OriginalDDD should be positive")
	}

	if result.ModifiedDDD >= result.OriginalDDD {
		t.Error("ModifiedDDD should be less than OriginalDDD after reduction")
	}

	if result.ChangePercent >= 0 {
		t.Error("ChangePercent should be negative after reduction")
	}

	// Verify change percent calculation
	expectedChange := ((result.ModifiedDDD - result.OriginalDDD) / result.OriginalDDD) * 100
	if abs(result.ChangePercent-expectedChange) > 0.01 {
		t.Errorf("ChangePercent mismatch: got %.2f, want %.2f", result.ChangePercent, expectedChange)
	}
}

func TestSimulator_Simulate_ZeroReduction(t *testing.T) {
	calc := createTestCalculator()
	sim := NewSimulator(calc)

	records := createTestRecords()
	sim.SetBaseline("D001", records)

	reduction := ReductionPlan{
		DrugCode:          "J01DH02",
		CurrentConsumption: 100,
		ReducePercent:     0,
	}

	result, err := sim.Simulate("D001", reduction)
	if err != nil {
		t.Fatalf("Simulate failed: %v", err)
	}

	// With 0% reduction, values should be identical
	if abs(result.OriginalDDD-result.ModifiedDDD) > 0.001 {
		t.Error("ModifiedDDD should equal OriginalDDD with 0% reduction")
	}

	if result.ChangePercent != 0 {
		t.Errorf("ChangePercent should be 0 with 0%% reduction, got %.2f", result.ChangePercent)
	}
}

func TestSimulator_Simulate_FullReduction(t *testing.T) {
	calc := createTestCalculator()
	sim := NewSimulator(calc)

	records := createTestRecords()
	sim.SetBaseline("D001", records)

	reduction := ReductionPlan{
		DrugCode:          "J01DH02",
		CurrentConsumption: 100,
		ReducePercent:     100,
	}

	result, err := sim.Simulate("D001", reduction)
	if err != nil {
		t.Fatalf("Simulate failed: %v", err)
	}

	// Verify reduction was applied
	if result.ModifiedDDD == result.OriginalDDD {
		t.Error("ModifiedDDD should be different from OriginalDDD with 100% reduction")
	}
}

func TestSimulator_Simulate_InvalidPercent(t *testing.T) {
	calc := createTestCalculator()
	sim := NewSimulator(calc)

	records := createTestRecords()
	sim.SetBaseline("D001", records)

	// Test negative percent
	reduction := ReductionPlan{
		DrugCode:          "J01DH02",
		CurrentConsumption: 100,
		ReducePercent:     -10,
	}

	_, err := sim.Simulate("D001", reduction)
	if err == nil {
		t.Error("Simulate should fail with negative percent")
	}

	// Test percent over 100
	reduction.ReducePercent = 150
	_, err = sim.Simulate("D001", reduction)
	if err == nil {
		t.Error("Simulate should fail with percent over 100")
	}
}

func TestSimulator_Simulate_NoBaseline(t *testing.T) {
	calc := createTestCalculator()
	sim := NewSimulator(calc)

	reduction := ReductionPlan{
		DrugCode:          "J01DH02",
		CurrentConsumption: 100,
		ReducePercent:     20,
	}

	_, err := sim.Simulate("UNKNOWN_DEPT", reduction)
	if err == nil {
		t.Error("Simulate should fail without baseline")
	}
}

func TestSimulator_SimulateMultipleDrugs(t *testing.T) {
	calc := createTestCalculator()
	sim := NewSimulator(calc)

	records := createTestRecords()
	sim.SetBaseline("D001", records)

	reductions := []ReductionPlan{
		{DrugCode: "J01DH02", CurrentConsumption: 100, ReducePercent: 20},
		{DrugCode: "J01CR02", CurrentConsumption: 50, ReducePercent: 30},
	}

	result, err := sim.SimulateMultipleDrugs("D001", reductions)
	if err != nil {
		t.Fatalf("SimulateMultipleDrugs failed: %v", err)
	}

	if result == nil {
		t.Fatal("SimulateMultipleDrugs returned nil result")
	}

	if result.ModifiedDDD >= result.OriginalDDD {
		t.Error("ModifiedDDD should be less than OriginalDDD after reductions")
	}
}

func TestSimulator_SimulateMultipleDrugs_EmptyList(t *testing.T) {
	calc := createTestCalculator()
	sim := NewSimulator(calc)

	records := createTestRecords()
	sim.SetBaseline("D001", records)

	_, err := sim.SimulateMultipleDrugs("D001", []ReductionPlan{})
	if err == nil {
		t.Error("SimulateMultipleDrugs should fail with empty reductions")
	}
}

func TestSimulator_ComputeSimulatedRecords(t *testing.T) {
	calc := createTestCalculator()
	sim := NewSimulator(calc)

	records := createTestRecords()
	sim.SetBaseline("D001", records)

	reduction := ReductionPlan{
		DrugCode:      "J01DH02",
		ReducePercent: 50,
	}

	simulated := sim.computeSimulatedRecords(records, reduction)

	// Check that J01DH02 was reduced
	found := false
	for i, r := range simulated {
		if r.DrugCode == "J01DH02" {
			found = true
			expected := records[i].Consumption * 0.5
			if abs(simulated[i].Consumption-expected) > 0.001 {
				t.Errorf("J01DH02 consumption mismatch: got %.2f, want %.2f",
					simulated[i].Consumption, expected)
			}
		} else {
			// Other drugs should be unchanged
			if simulated[i].Consumption != records[i].Consumption {
				t.Error("Non-target drug consumption was modified")
			}
		}
	}

	if !found {
		t.Error("Target drug not found in simulated records")
	}
}

func TestSimulator_GenerateBreakdown(t *testing.T) {
	calc := createTestCalculator()
	sim := NewSimulator(calc)

	records := createTestRecords()
	sim.SetBaseline("D001", records)

	reduction := ReductionPlan{
		DrugCode:      "J01DH02",
		ReducePercent: 20,
	}

	breakdown := sim.generateBreakdown(records, reduction)

	if len(breakdown) == 0 {
		t.Error("generateBreakdown returned empty breakdown")
	}

	for _, bc := range breakdown {
		if bc.DrugCode == "" {
			t.Error("DrugCode should not be empty in breakdown")
		}
	}
}

func TestSimulator_RestoreBaseline_Empty(t *testing.T) {
	calc := createTestCalculator()
	sim := NewSimulator(calc)

	// Without setting baseline, should get error
	_, err := sim.restoreBaseline("UNKNOWN")
	if err == nil {
		t.Error("restoreBaseline should fail for unknown department")
	}
}

func TestSimulator_GenerateRecommendation(t *testing.T) {
	calc := createTestCalculator()
	sim := NewSimulator(calc)

	recommendation := sim.generateRecommendation(
		ReductionPlan{DrugCode: "J01DH02", ReducePercent: 20},
		100, 80,
	)

	if recommendation == "" {
		t.Error("generateRecommendation returned empty string")
	}

	// Should mention the drug code and percent
	if !contains(recommendation, "J01DH02") {
		t.Error("recommendation should mention drug code")
	}

	if !contains(recommendation, "20") {
		t.Error("recommendation should mention reduce percent")
	}
}

// Helper functions

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		(len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr ||
			findSubstring(s, substr))))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
	}
	}
	return false
}