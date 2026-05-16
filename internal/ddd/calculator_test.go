package ddd

import (
	"testing"
	"time"

	"ddd-sandbox-monitor/pkg/models"
)

func TestCalculator_CalculateSingle(t *testing.T) {
	mapper := NewATCCodeToDDD()
	if err := mapper.LoadFromEmbeddedData(); err != nil {
		t.Fatalf("Failed to load embedded data: %v", err)
	}

	calc := NewCalculator(mapper)

	tests := []struct {
		name       string
		drugCode   string
		consumption float64
		wantDDD    float64
		wantErr    bool
	}{
		{
			name:       "Imipenem standard dose",
			drugCode:   "IMP",
			consumption: 4.0, // 4g consumed, DDD=2.0g, so DDD=2.0
			wantDDD:    2.0,
			wantErr:    false,
		},
		{
			name:       "Meropenem standard dose",
			drugCode:   "MEM",
			consumption: 6.0, // 6g consumed, DDD=2.0g, so DDD=3.0
			wantDDD:    3.0,
			wantErr:    false,
		},
		{
			name:       "Ceftriaxone standard dose",
			drugCode:   "CAX",
			consumption: 4.0, // 4g consumed, DDD=2.0g, so DDD=2.0
			wantDDD:    2.0,
			wantErr:    false,
		},
		{
			name:       "Vancomycin standard dose",
			drugCode:   "VAN",
			consumption: 2.0, // 2g consumed, DDD=2.0g, so DDD=1.0
			wantDDD:    1.0,
			wantErr:    false,
		},
		{
			name:       "Unknown drug code",
			drugCode:   "UNKNOWN",
			consumption: 10.0,
			wantDDD:    0,
			wantErr:    true,
		},
		{
			name:       "Negative consumption",
			drugCode:   "IMP",
			consumption: -1.0,
			wantDDD:    0,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := calc.CalculateSingle(tt.drugCode, tt.consumption)
			if (err != nil) != tt.wantErr {
				t.Errorf("CalculateSingle() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.wantDDD {
				t.Errorf("CalculateSingle() = %v, want %v", got, tt.wantDDD)
			}
		})
	}
}

func TestCalculator_CalculateDepartment(t *testing.T) {
	mapper := NewATCCodeToDDD()
	if err := mapper.LoadFromEmbeddedData(); err != nil {
		t.Fatalf("Failed to load embedded data: %v", err)
	}

	calc := NewCalculator(mapper)

	records := []models.DDDRecord{
		{DrugCode: "IMP", DeptCode: "RESPIRATORY", Consumption: 4.0, RecordDate: time.Now()},
		{DrugCode: "MEM", DeptCode: "RESPIRATORY", Consumption: 6.0, RecordDate: time.Now()},
		{DrugCode: "CAX", DeptCode: "RESPIRATORY", Consumption: 4.0, RecordDate: time.Now()},
	}

	totalDDD := calc.CalculateDepartment(records)
	// IMP: 4.0/2.0 = 2.0, MEM: 6.0/2.0 = 3.0, CAX: 4.0/2.0 = 2.0
	// Total = 2.0 + 3.0 + 2.0 = 7.0
	expectedDDD := 7.0

	if totalDDD != expectedDDD {
		t.Errorf("CalculateDepartment() = %v, want %v", totalDDD, expectedDDD)
	}
}

func TestCalculator_CalculateAllDepartments(t *testing.T) {
	mapper := NewATCCodeToDDD()
	if err := mapper.LoadFromEmbeddedData(); err != nil {
		t.Fatalf("Failed to load embedded data: %v", err)
	}

	calc := NewCalculator(mapper)

	recordsByDept := map[string][]models.DDDRecord{
		"RESPIRATORY": {
			{DrugCode: "IMP", DeptCode: "RESPIRATORY", Consumption: 4.0, RecordDate: time.Now()},
			{DrugCode: "MEM", DeptCode: "RESPIRATORY", Consumption: 2.0, RecordDate: time.Now()},
		},
		"SURGERY": {
			{DrugCode: "CAX", DeptCode: "SURGERY", Consumption: 4.0, RecordDate: time.Now()},
			{DrugCode: "VAN", DeptCode: "SURGERY", Consumption: 2.0, RecordDate: time.Now()},
		},
	}

	totals := calc.CalculateAllDepartments(recordsByDept)

	// RESPIRATORY: IMP 4.0/2.0=2.0, MEM 2.0/2.0=1.0 => 3.0
	// SURGERY: CAX 4.0/2.0=2.0, VAN 2.0/2.0=1.0 => 3.0

	if totals["RESPIRATORY"] != 3.0 {
		t.Errorf("RESPIRATORY total DDD = %v, want 3.0", totals["RESPIRATORY"])
	}
	if totals["SURGERY"] != 3.0 {
		t.Errorf("SURGERY total DDD = %v, want 3.0", totals["SURGERY"])
	}
}

func TestCalculator_CalculateByRecords(t *testing.T) {
	mapper := NewATCCodeToDDD()
	if err := mapper.LoadFromEmbeddedData(); err != nil {
		t.Fatalf("Failed to load embedded data: %v", err)
	}

	calc := NewCalculator(mapper)

	records := []models.DDDRecord{
		{DrugCode: "IMP", DeptCode: "RESPIRATORY", Consumption: 4.0, RecordDate: time.Now()},
		{DrugCode: "MEM", DeptCode: "RESPIRATORY", Consumption: 2.0, RecordDate: time.Now()},
		{DrugCode: "UNKNOWN", DeptCode: "RESPIRATORY", Consumption: 10.0, RecordDate: time.Now()},
	}

	results, err := calc.CalculateByRecords(records)
	if err != nil {
		t.Fatalf("CalculateByRecords() error = %v", err)
	}

	// Should have 2 results (skipping UNKNOWN drug code)
	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}

	// Check first result
	if results[0].DrugCode != "IMP" {
		t.Errorf("First result drug code = %v, want IMP", results[0].DrugCode)
	}
	if results[0].DDDValue != 2.0 {
		t.Errorf("First result DDD value = %v, want 2.0", results[0].DDDValue)
	}
}

func TestCalculator_UnitConversion(t *testing.T) {
	mapper := NewATCCodeToDDD()
	if err := mapper.LoadFromEmbeddedData(); err != nil {
		t.Fatalf("Failed to load embedded data: %v", err)
	}

	calc := NewCalculator(mapper)

	// Test mg to g conversion
	ddd, err := calc.CalculateWithUnitConversion("IMP", 4000, "mg")
	if err != nil {
		t.Fatalf("CalculateWithUnitConversion() error = %v", err)
	}
	// 4000mg = 4g, DDD = 4g / 2 = 2.0
	if ddd != 2.0 {
		t.Errorf("CalculateWithUnitConversion() = %v, want 2.0", ddd)
	}

	// Test g unit (already in grams)
	ddd, err = calc.CalculateWithUnitConversion("IMP", 4.0, "g")
	if err != nil {
		t.Fatalf("CalculateWithUnitConversion() error = %v", err)
	}
	if ddd != 2.0 {
		t.Errorf("CalculateWithUnitConversion() = %v, want 2.0", ddd)
	}
}