package storage

import (
	"time"

	"ddd-sandbox-monitor/pkg/models"
)

// Repository defines the interface for data persistence
type Repository interface {
	// Department operations
	GetAllDepartments() ([]models.Department, error)
	GetDepartment(deptCode string) (*models.Department, error)
	CreateDepartment(dept *models.Department) error
	UpdateDepartment(dept *models.Department) error

	// Drug operations
	GetAllDrugs() ([]models.Drug, error)
	GetDrug(drugCode string) (*models.Drug, error)
	CreateDrug(drug *models.Drug) error

	// DDD Record operations
	GetDDDRecords(deptCode string, startDate, endDate time.Time) ([]models.DDDRecord, error)
	GetDDDRecordsByDrug(drugCode string, startDate, endDate time.Time) ([]models.DDDRecord, error)
	CreateDDDRecord(record *models.DDDRecord) error
	BulkCreateDDDRecords(records []models.DDDRecord) error

	// Alert operations
	GetAlerts(deptCode string, startDate, endDate time.Time) ([]models.Alert, error)
	GetUnacknowledgedAlerts(deptCode string) ([]models.Alert, error)
	CreateAlert(alert *models.Alert) error
	AcknowledgeAlert(alertID int64, acknowledgedBy string) error

	// Simulation log operations
	CreateSimulationLog(log *models.SimulationLog) error
	GetSimulationLog(simulationID string) (*models.SimulationLog, error)

	// Report operations
	CreateReport(report *models.Report) error
	GetReport(simulationID string) (*models.Report, error)

	// Utility
	Close() error
}

// Alert represents an anomaly alert (simplified from earlier internal alert types)
type Alert struct {
	ID             int64
	DeptCode       string
	AlertLevel     models.AlertLevel
	Score          float64
	Message        string
	DetectedAt     time.Time
	Acknowledged   bool
	AcknowledgedBy string
	AcknowledgedAt *time.Time
}

// SimulationLog represents a simulation log entry
type SimulationLog struct {
	ID              int64
	SimulationID    string
	DeptCode        string
	OriginalDDD     float64
	ModifiedDDD     float64
	ChangePercent   float64
	RecommendedAction string
	CreatedAt       time.Time
}

// Report represents a generated report
type Report struct {
	ID           int64
	SimulationID string
	ReportType   string
	Content      string
	FilePath     string
	GeneratedAt  time.Time
}