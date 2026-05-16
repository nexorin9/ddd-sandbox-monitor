package models

import (
	"encoding/json"
	"testing"
	"time"
)

func TestDrugValidate(t *testing.T) {
	tests := []struct {
		name    string
		drug    Drug
		wantErr bool
	}{
		{
			name: "valid drug",
			drug: Drug{
				DrugCode: "J01DH51",
				DrugName: "亚胺培南",
				Dosage:   "1g",
				Route:    "iv",
				ATCCode:  "J01DH51",
				Department: "呼吸内科",
				AdmissionDate: "2026-05-01",
				PatientID: "P001",
			},
			wantErr: false,
		},
		{
			name: "missing drug_code",
			drug: Drug{
				DrugName: "亚胺培南",
				ATCCode:  "J01DH51",
			},
			wantErr: true,
		},
		{
			name: "missing drug_name",
			drug: Drug{
				DrugCode: "J01DH51",
				ATCCode:  "J01DH51",
			},
			wantErr: true,
		},
		{
			name: "missing atc_code",
			drug: Drug{
				DrugCode: "J01DH51",
				DrugName: "亚胺培南",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.drug.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Drug.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDepartmentValidate(t *testing.T) {
	tests := []struct {
		name       string
		department Department
		wantErr    bool
	}{
		{
			name: "valid department",
			department: Department{
				DeptCode:     "RZXNK",
				DeptName:     "呼吸内科",
				DDDThreshold: 80.0,
			},
			wantErr: false,
		},
		{
			name: "missing dept_code",
			department: Department{
				DeptName: "呼吸内科",
			},
			wantErr: true,
		},
		{
			name: "missing dept_name",
			department: Department{
				DeptCode: "RZXNK",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.department.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Department.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDDDRecordValidate(t *testing.T) {
	tests := []struct {
		name    string
		record  DDDRecord
		wantErr bool
	}{
		{
			name: "valid record",
			record: DDDRecord{
				DrugCode:    "J01DH51",
				DeptCode:    "RZXNK",
				Consumption: 100.0,
				DDDValue:    50.0,
				RecordDate:  time.Now(),
			},
			wantErr: false,
		},
		{
			name: "missing drug_code",
			record: DDDRecord{
				DeptCode:    "RZXNK",
				Consumption: 100.0,
			},
			wantErr: true,
		},
		{
			name: "missing dept_code",
			record: DDDRecord{
				DrugCode:    "J01DH51",
				Consumption: 100.0,
			},
			wantErr: true,
		},
		{
			name: "negative consumption",
			record: DDDRecord{
				DrugCode:    "J01DH51",
				DeptCode:    "RZXNK",
				Consumption: -10.0,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.record.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("DDDRecord.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestAlertLevelConstants(t *testing.T) {
	if AlertLevelNormal != "normal" {
		t.Errorf("AlertLevelNormal = %v, want normal", AlertLevelNormal)
	}
	if AlertLevelAttention != "attention" {
		t.Errorf("AlertLevelAttention = %v, want attention", AlertLevelAttention)
	}
	if AlertLevelWarning != "warning" {
		t.Errorf("AlertLevelWarning = %v, want warning", AlertLevelWarning)
	}
	if AlertLevelSevere != "severe" {
		t.Errorf("AlertLevelSevere = %v, want severe", AlertLevelSevere)
	}
}

func TestTrendPointMarshalJSON(t *testing.T) {
	point := TrendPoint{
		Date:      time.Date(2026, 5, 15, 0, 0, 0, 0, time.UTC),
		DDDValue:  75.5,
		AlertLevel: AlertLevelWarning,
	}

	data, err := json.Marshal(point)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	if result["ddd_value"] != 75.5 {
		t.Errorf("ddd_value = %v, want 75.5", result["ddd_value"])
	}
	if result["alert_level"] != "warning" {
		t.Errorf("alert_level = %v, want warning", result["alert_level"])
	}
	if result["date"] != "2026-05-15" {
		t.Errorf("date = %v, want 2026-05-15", result["date"])
	}
}

func TestSimulationResult(t *testing.T) {
	result := SimulationResult{
		OriginalDDD:      142.0,
		ModifiedDDD:     68.0,
		ChangePercent:   -52.1,
		RecommendedAction: "减少亚胺培南20%",
	}

	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	var parsed SimulationResult
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	if parsed.OriginalDDD != 142.0 {
		t.Errorf("OriginalDDD = %v, want 142.0", parsed.OriginalDDD)
	}
	if parsed.ModifiedDDD != 68.0 {
		t.Errorf("ModifiedDDD = %v, want 68.0", parsed.ModifiedDDD)
	}
	if parsed.ChangePercent != -52.1 {
		t.Errorf("ChangePercent = %v, want -52.1", parsed.ChangePercent)
	}
}

func TestPossibleCause(t *testing.T) {
	cause := PossibleCause{
		Cause:       "手术感染",
		Probability: 0.6,
	}

	data, err := json.Marshal(cause)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	var parsed PossibleCause
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	if parsed.Cause != "手术感染" {
		t.Errorf("Cause = %v, want 手术感染", parsed.Cause)
	}
	if parsed.Probability != 0.6 {
		t.Errorf("Probability = %v, want 0.6", parsed.Probability)
	}
}