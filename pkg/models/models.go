package models

import (
	"encoding/json"
	"errors"
	"time"
)

type Drug struct {
	DrugCode       string `json:"drug_code"`
	DrugName       string `json:"drug_name"`
	Dosage         string `json:"dosage"`
	Route          string `json:"route"`
	ATCCode        string `json:"atc_code"`
	Department     string `json:"department"`
	AdmissionDate  string `json:"admission_date"`
	PatientID      string `json:"patient_id"`
}

func (d Drug) Validate() error {
	if d.DrugCode == "" {
		return errors.New("drug_code is required")
	}
	if d.DrugName == "" {
		return errors.New("drug_name is required")
	}
	if d.ATCCode == "" {
		return errors.New("atc_code is required")
	}
	return nil
}

type Department struct {
	DeptCode     string  `json:"dept_code"`
	DeptName     string  `json:"dept_name"`
	DDDThreshold float64 `json:"ddd_threshold"`
}

func (d Department) Validate() error {
	if d.DeptCode == "" {
		return errors.New("dept_code is required")
	}
	if d.DeptName == "" {
		return errors.New("dept_name is required")
	}
	return nil
}

type DDDRecord struct {
	DrugCode    string    `json:"drug_code"`
	DeptCode    string    `json:"dept_code"`
	Consumption float64   `json:"consumption"`
	DDDValue    float64   `json:"ddd_value"`
	RecordDate  time.Time `json:"record_date"`
}

func (d DDDRecord) Validate() error {
	if d.DrugCode == "" {
		return errors.New("drug_code is required")
	}
	if d.DeptCode == "" {
		return errors.New("dept_code is required")
	}
	if d.Consumption < 0 {
		return errors.New("consumption cannot be negative")
	}
	return nil
}

type AlertLevel string

const (
	AlertLevelNormal   AlertLevel = "normal"
	AlertLevelAttention AlertLevel = "attention"
	AlertLevelWarning  AlertLevel = "warning"
	AlertLevelSevere   AlertLevel = "severe"
)

type PossibleCause struct {
	Cause       string  `json:"cause"`
	Probability float64 `json:"probability"`
}

type SimulationResult struct {
	OriginalDDD      float64           `json:"original_ddd"`
	ModifiedDDD     float64           `json:"modified_ddd"`
	ChangePercent   float64           `json:"change_percent"`
	RecommendedAction string          `json:"recommended_action"`
}

type TrendPoint struct {
	Date       time.Time `json:"date"`
	DeptCode   string    `json:"dept_code"`
	DDDValue   float64   `json:"ddd_value"`
	AlertLevel AlertLevel `json:"alert_level"`
}

func (t TrendPoint) MarshalJSON() ([]byte, error) {
	type Alias TrendPoint
	return json.Marshal(&struct {
		*Alias
		Date string `json:"date"`
	}{
		Alias: (*Alias)(&t),
		Date:  t.Date.Format("2006-01-02"),
	})
}

// Alert represents an anomaly alert with acknowledgement tracking
type Alert struct {
	ID              int64      `json:"id"`
	DeptCode        string     `json:"dept_code"`
	AlertLevel      AlertLevel `json:"alert_level"`
	Score           float64    `json:"score"`
	Message         string     `json:"message"`
	DetectedAt      time.Time  `json:"detected_at"`
	Acknowledged    bool       `json:"acknowledged"`
	AcknowledgedBy  string     `json:"acknowledged_by,omitempty"`
	AcknowledgedAt  *time.Time `json:"acknowledged_at,omitempty"`
}

// SimulationLog represents a simulation log entry
type SimulationLog struct {
	ID               int64     `json:"id"`
	SimulationID     string    `json:"simulation_id"`
	DeptCode         string    `json:"dept_code"`
	OriginalDDD      float64   `json:"original_ddd"`
	ModifiedDDD      float64   `json:"modified_ddd"`
	ChangePercent    float64   `json:"change_percent"`
	RecommendedAction string    `json:"recommended_action"`
	CreatedAt        time.Time `json:"created_at"`
}

// Report represents a generated training report
type Report struct {
	ID           int64     `json:"id"`
	SimulationID string    `json:"simulation_id"`
	ReportType   string    `json:"report_type"`
	Content      string    `json:"content,omitempty"`
	FilePath     string    `json:"file_path,omitempty"`
	GeneratedAt  time.Time `json:"generated_at"`
}