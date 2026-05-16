package ddd

import (
	"os"
	"testing"
)

func TestATCCodeToDDD_Lookup(t *testing.T) {
	mapper := NewATCCodeToDDD()
	if err := mapper.LoadFromEmbeddedData(); err != nil {
		t.Fatalf("Failed to load embedded data: %v", err)
	}

	tests := []struct {
		name     string
		drugCode string
		wantVal  float64
		wantOK   bool
	}{
		{"Imipenem lookup", "IMP", 2.0, true},
		{"Meropenem lookup", "MEM", 2.0, true},
		{"Case insensitive", "imp", 2.0, true},
		{"Not found", "XYZ", 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := mapper.Lookup(tt.drugCode)
			if ok != tt.wantOK {
				t.Errorf("Lookup() ok = %v, want %v", ok, tt.wantOK)
				return
			}
			if ok && got != tt.wantVal {
				t.Errorf("Lookup() = %v, want %v", got, tt.wantVal)
			}
		})
	}
}

func TestATCCodeToDDD_GetDDDUnit(t *testing.T) {
	mapper := NewATCCodeToDDD()
	if err := mapper.LoadFromEmbeddedData(); err != nil {
		t.Fatalf("Failed to load embedded data: %v", err)
	}

	tests := []struct {
		name     string
		drugCode string
		wantUnit string
	}{
		{"Imipenem unit", "IMP", "g"},
		{"Meropenem unit", "MEM", "g"},
		{"Not found", "XYZ", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mapper.GetDDDUnit(tt.drugCode)
			if got != tt.wantUnit {
				t.Errorf("GetDDDUnit() = %v, want %v", got, tt.wantUnit)
			}
		})
	}
}

func TestATCCodeToDDD_GetATCCode(t *testing.T) {
	mapper := NewATCCodeToDDD()
	if err := mapper.LoadFromEmbeddedData(); err != nil {
		t.Fatalf("Failed to load embedded data: %v", err)
	}

	atc, ok := mapper.GetATCCode("IMP")
	if !ok {
		t.Errorf("GetATCCode() failed to find IMP")
		return
	}
	if atc != "J01DH01" {
		t.Errorf("GetATCCode() = %v, want J01DH01", atc)
	}
}

func TestATCCodeToDDD_GetDrugName(t *testing.T) {
	mapper := NewATCCodeToDDD()
	if err := mapper.LoadFromEmbeddedData(); err != nil {
		t.Fatalf("Failed to load embedded data: %v", err)
	}

	name, ok := mapper.GetDrugName("IMP")
	if !ok {
		t.Errorf("GetDrugName() failed to find IMP")
		return
	}
	if name != "亚胺培南" {
		t.Errorf("GetDrugName() = %v, want 亚胺培南", name)
	}
}

func TestATCCodeToDDD_LoadFromCSV(t *testing.T) {
	// Create a temporary CSV file
	content := `drug_code,atc_code,drug_name,ddd_value,ddd_unit
TEST1,J01DH01,测试药品1,1.5,g
TEST2,J01DH02,测试药品2,2.0,g
`
	tmpFile, err := os.CreateTemp("", "atc_test_*.csv")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatalf("Failed to write temp file: %v", err)
	}
	tmpFile.Close()

	mapper := NewATCCodeToDDD()
	if err := mapper.LoadFromCSV(tmpFile.Name()); err != nil {
		t.Fatalf("LoadFromCSV() failed: %v", err)
	}

	val, ok := mapper.Lookup("TEST1")
	if !ok {
		t.Error("Lookup() failed to find TEST1 from CSV")
		return
	}
	if val != 1.5 {
		t.Errorf("Lookup() = %v, want 1.5", val)
	}
}

func TestATCCodeToDDD_Count(t *testing.T) {
	mapper := NewATCCodeToDDD()
	if err := mapper.LoadFromEmbeddedData(); err != nil {
		t.Fatalf("Failed to load embedded data: %v", err)
	}

	count := mapper.Count()
	if count == 0 {
		t.Error("Count() returned 0, expected > 0")
	}
}

func TestATCCodeToDDD_AllMappings(t *testing.T) {
	mapper := NewATCCodeToDDD()
	if err := mapper.LoadFromEmbeddedData(); err != nil {
		t.Fatalf("Failed to load embedded data: %v", err)
	}

	mappings := mapper.AllMappings()
	if len(mappings) == 0 {
		t.Error("AllMappings() returned empty slice")
	}
}