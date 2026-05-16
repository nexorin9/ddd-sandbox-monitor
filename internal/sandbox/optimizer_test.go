package sandbox

import (
	"testing"
	"time"

	"ddd-sandbox-monitor/internal/ddd"
	"ddd-sandbox-monitor/pkg/models"
)

func TestOptimizer(t *testing.T) {
	// Create ATC mapper and calculator
	atcMapper := ddd.NewATCCodeToDDD()
	err := atcMapper.LoadFromEmbeddedData()
	if err != nil {
		t.Fatalf("Failed to load embedded ATC data: %v", err)
	}
	calc := ddd.NewCalculator(atcMapper)

	// Set up sample baseline data - using drug codes that exist in ATC mapper
	records := []models.DDDRecord{
		{DrugCode: "IMP", DeptCode: "resp_med", Consumption: 100, RecordDate: time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)},
		{DrugCode: "IMP", DeptCode: "resp_med", Consumption: 100, RecordDate: time.Date(2026, 5, 2, 0, 0, 0, 0, time.UTC)},
		{DrugCode: "MEM", DeptCode: "resp_med", Consumption: 50, RecordDate: time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)},
		{DrugCode: "MEM", DeptCode: "resp_med", Consumption: 50, RecordDate: time.Date(2026, 5, 2, 0, 0, 0, 0, time.UTC)},
		{DrugCode: "VAN", DeptCode: "resp_med", Consumption: 80, RecordDate: time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)},
		{DrugCode: "VAN", DeptCode: "resp_med", Consumption: 80, RecordDate: time.Date(2026, 5, 2, 0, 0, 0, 0, time.UTC)},
	}

	optimizer := NewOptimizer(calc, atcMapper)
	optimizer.SetBaseline("resp_med", records)

	t.Run("Optimize positive target", func(t *testing.T) {
		actions, err := optimizer.Optimize("resp_med", 200)
		if err != nil {
			t.Fatalf("Optimize() error = %v", err)
		}
		if len(actions) == 0 {
			t.Fatal("Expected some optimization actions, got none")
		}
		// Verify actions are prioritized
		for i := 0; i < len(actions)-1; i++ {
			if actions[i].CurrentDDDContribution < actions[i+1].CurrentDDDContribution {
				t.Errorf("Actions not properly prioritized: action[%d] DDD contrib %f < action[%d] DDD contrib %f",
					i, actions[i].CurrentDDDContribution, i+1, actions[i+1].CurrentDDDContribution)
			}
		}
	})

	t.Run("Optimize target already met", func(t *testing.T) {
		actions, err := optimizer.Optimize("resp_med", 500)
		if err != nil {
			t.Fatalf("Optimize() error = %v", err)
		}
		// Should return empty actions since target is already met
		if len(actions) != 0 {
			t.Errorf("Expected 0 actions for target already met, got %d", len(actions))
		}
	})

	t.Run("Optimize unknown department", func(t *testing.T) {
		_, err := optimizer.Optimize("unknown_dept", 200)
		if err == nil {
			t.Fatal("Expected error for unknown department")
		}
	})

	t.Run("Optimize invalid target", func(t *testing.T) {
		_, err := optimizer.Optimize("resp_med", 0)
		if err == nil {
			t.Fatal("Expected error for zero target")
		}
		_, err = optimizer.Optimize("resp_med", -100)
		if err == nil {
			t.Fatal("Expected error for negative target")
		}
	})

	t.Run("computeGap", func(t *testing.T) {
		gap := optimizer.computeGap(300, 200)
		if gap != 100 {
			t.Errorf("computeGap(300, 200) = %v, want 100", gap)
		}
		gap = optimizer.computeGap(200, 300)
		if gap != 0 {
			t.Errorf("computeGap(200, 300) = %v, want 0", gap)
		}
	})

	t.Run("prioritizeActions", func(t *testing.T) {
		actions := []OptimizationAction{
			{DrugCode: "drug1", CurrentDDDContribution: 50},
			{DrugCode: "drug2", CurrentDDDContribution: 100},
			{DrugCode: "drug3", CurrentDDDContribution: 75},
		}
		prioritized := optimizer.prioritizeActions(actions)
		if prioritized[0].DrugCode != "drug2" {
			t.Errorf("Expected drug2 first, got %s", prioritized[0].DrugCode)
		}
		if prioritized[1].DrugCode != "drug3" {
			t.Errorf("Expected drug3 second, got %s", prioritized[1].DrugCode)
		}
		if prioritized[2].DrugCode != "drug1" {
			t.Errorf("Expected drug1 third, got %s", prioritized[2].DrugCode)
		}
	})
}