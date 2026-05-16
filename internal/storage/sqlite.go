package storage

import (
	"database/sql"
	"fmt"
	"time"

	"ddd-sandbox-monitor/pkg/models"

	_ "github.com/mattn/go-sqlite3"
)

// SQLiteRepository implements Repository for SQLite
type SQLiteRepository struct {
	db *sql.DB
}

// NewSQLiteRepository creates a new SQLite repository
func NewSQLiteRepository(dbPath string) (*SQLiteRepository, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Enable foreign keys
	_, err = db.Exec("PRAGMA foreign_keys = ON")
	if err != nil {
		return nil, fmt.Errorf("failed to enable foreign keys: %w", err)
	}

	repo := &SQLiteRepository{db: db}
	if err := repo.initSchema(); err != nil {
		return nil, fmt.Errorf("failed to init schema: %w", err)
	}

	return repo, nil
}

// initSchema creates the database schema
func (r *SQLiteRepository) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS departments (
		dept_code TEXT PRIMARY KEY,
		dept_name TEXT NOT NULL,
		ddd_threshold REAL NOT NULL DEFAULT 80
	);

	CREATE TABLE IF NOT EXISTS drugs (
		drug_code TEXT PRIMARY KEY,
		drug_name TEXT NOT NULL,
		dosage TEXT,
		route TEXT,
		atc_code TEXT NOT NULL,
		department TEXT,
		admission_date TEXT,
		patient_id TEXT
	);

	CREATE TABLE IF NOT EXISTS ddd_records (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		drug_code TEXT NOT NULL,
		dept_code TEXT NOT NULL,
		consumption REAL NOT NULL,
		ddd_value REAL NOT NULL,
		record_date TEXT NOT NULL,
		FOREIGN KEY (drug_code) REFERENCES drugs(drug_code),
		FOREIGN KEY (dept_code) REFERENCES departments(dept_code)
	);

	CREATE INDEX IF NOT EXISTS idx_ddd_records_dept_date ON ddd_records(dept_code, record_date);
	CREATE INDEX IF NOT EXISTS idx_ddd_records_drug ON ddd_records(drug_code);

	CREATE TABLE IF NOT EXISTS alerts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		dept_code TEXT NOT NULL,
		alert_level TEXT NOT NULL,
		score REAL NOT NULL,
		message TEXT,
		detected_at TEXT NOT NULL,
		acknowledged INTEGER DEFAULT 0,
		acknowledged_by TEXT,
		acknowledged_at TEXT,
		FOREIGN KEY (dept_code) REFERENCES departments(dept_code)
	);

	CREATE INDEX IF NOT EXISTS idx_alerts_dept ON alerts(dept_code);

	CREATE TABLE IF NOT EXISTS simulation_logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		simulation_id TEXT UNIQUE NOT NULL,
		dept_code TEXT NOT NULL,
		original_ddd REAL NOT NULL,
		modified_ddd REAL NOT NULL,
		change_percent REAL NOT NULL,
		recommended_action TEXT,
		created_at TEXT NOT NULL,
		FOREIGN KEY (dept_code) REFERENCES departments(dept_code)
	);

	CREATE TABLE IF NOT EXISTS reports (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		simulation_id TEXT NOT NULL,
		report_type TEXT NOT NULL,
		content TEXT,
		file_path TEXT,
		generated_at TEXT NOT NULL,
		FOREIGN KEY (simulation_id) REFERENCES simulation_logs(simulation_id)
	);
	`

	_, err := r.db.Exec(schema)
	return err
}

// Close closes the database connection
func (r *SQLiteRepository) Close() error {
	return r.db.Close()
}

// Department operations

func (r *SQLiteRepository) GetAllDepartments() ([]models.Department, error) {
	rows, err := r.db.Query("SELECT dept_code, dept_name, ddd_threshold FROM departments ORDER BY dept_code")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var depts []models.Department
	for rows.Next() {
		var d models.Department
		if err := rows.Scan(&d.DeptCode, &d.DeptName, &d.DDDThreshold); err != nil {
			return nil, err
		}
		depts = append(depts, d)
	}
	return depts, rows.Err()
}

func (r *SQLiteRepository) GetDepartment(deptCode string) (*models.Department, error) {
	var d models.Department
	err := r.db.QueryRow(
		"SELECT dept_code, dept_name, ddd_threshold FROM departments WHERE dept_code = ?",
		deptCode,
	).Scan(&d.DeptCode, &d.DeptName, &d.DDDThreshold)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *SQLiteRepository) CreateDepartment(dept *models.Department) error {
	_, err := r.db.Exec(
		"INSERT INTO departments (dept_code, dept_name, ddd_threshold) VALUES (?, ?, ?)",
		dept.DeptCode, dept.DeptName, dept.DDDThreshold,
	)
	return err
}

func (r *SQLiteRepository) UpdateDepartment(dept *models.Department) error {
	_, err := r.db.Exec(
		"UPDATE departments SET dept_name = ?, ddd_threshold = ? WHERE dept_code = ?",
		dept.DeptName, dept.DDDThreshold, dept.DeptCode,
	)
	return err
}

// Drug operations

func (r *SQLiteRepository) GetAllDrugs() ([]models.Drug, error) {
	rows, err := r.db.Query("SELECT drug_code, drug_name, dosage, route, atc_code, department, admission_date, patient_id FROM drugs ORDER BY drug_code")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var drugs []models.Drug
	for rows.Next() {
		var d models.Drug
		if err := rows.Scan(&d.DrugCode, &d.DrugName, &d.Dosage, &d.Route, &d.ATCCode, &d.Department, &d.AdmissionDate, &d.PatientID); err != nil {
			return nil, err
		}
		drugs = append(drugs, d)
	}
	return drugs, rows.Err()
}

func (r *SQLiteRepository) GetDrug(drugCode string) (*models.Drug, error) {
	var d models.Drug
	err := r.db.QueryRow(
		"SELECT drug_code, drug_name, dosage, route, atc_code, department, admission_date, patient_id FROM drugs WHERE drug_code = ?",
		drugCode,
	).Scan(&d.DrugCode, &d.DrugName, &d.Dosage, &d.Route, &d.ATCCode, &d.Department, &d.AdmissionDate, &d.PatientID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *SQLiteRepository) CreateDrug(drug *models.Drug) error {
	_, err := r.db.Exec(
		"INSERT INTO drugs (drug_code, drug_name, dosage, route, atc_code, department, admission_date, patient_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		drug.DrugCode, drug.DrugName, drug.Dosage, drug.Route, drug.ATCCode, drug.Department, drug.AdmissionDate, drug.PatientID,
	)
	return err
}

// DDD Record operations

func (r *SQLiteRepository) GetDDDRecords(deptCode string, startDate, endDate time.Time) ([]models.DDDRecord, error) {
	rows, err := r.db.Query(
		`SELECT drug_code, dept_code, consumption, ddd_value, record_date
		 FROM ddd_records
		 WHERE dept_code = ? AND record_date >= ? AND record_date <= ?
		 ORDER BY record_date`,
		deptCode, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []models.DDDRecord
	for rows.Next() {
		var rec models.DDDRecord
		var dateStr string
		if err := rows.Scan(&rec.DrugCode, &rec.DeptCode, &rec.Consumption, &rec.DDDValue, &dateStr); err != nil {
			return nil, err
		}
		rec.RecordDate, err = time.Parse("2006-01-02", dateStr)
		if err != nil {
			return nil, err
		}
		records = append(records, rec)
	}
	return records, rows.Err()
}

func (r *SQLiteRepository) GetDDDRecordsByDrug(drugCode string, startDate, endDate time.Time) ([]models.DDDRecord, error) {
	rows, err := r.db.Query(
		`SELECT drug_code, dept_code, consumption, ddd_value, record_date
		 FROM ddd_records
		 WHERE drug_code = ? AND record_date >= ? AND record_date <= ?
		 ORDER BY record_date`,
		drugCode, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []models.DDDRecord
	for rows.Next() {
		var rec models.DDDRecord
		var dateStr string
		if err := rows.Scan(&rec.DrugCode, &rec.DeptCode, &rec.Consumption, &rec.DDDValue, &dateStr); err != nil {
			return nil, err
		}
		rec.RecordDate, err = time.Parse("2006-01-02", dateStr)
		if err != nil {
			return nil, err
		}
		records = append(records, rec)
	}
	return records, rows.Err()
}

func (r *SQLiteRepository) CreateDDDRecord(record *models.DDDRecord) error {
	_, err := r.db.Exec(
		"INSERT INTO ddd_records (drug_code, dept_code, consumption, ddd_value, record_date) VALUES (?, ?, ?, ?, ?)",
		record.DrugCode, record.DeptCode, record.Consumption, record.DDDValue, record.RecordDate.Format("2006-01-02"),
	)
	return err
}

func (r *SQLiteRepository) BulkCreateDDDRecords(records []models.DDDRecord) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare("INSERT INTO ddd_records (drug_code, dept_code, consumption, ddd_value, record_date) VALUES (?, ?, ?, ?, ?)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, rec := range records {
		_, err := stmt.Exec(rec.DrugCode, rec.DeptCode, rec.Consumption, rec.DDDValue, rec.RecordDate.Format("2006-01-02"))
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// Alert operations

func (r *SQLiteRepository) GetAlerts(deptCode string, startDate, endDate time.Time) ([]models.Alert, error) {
	rows, err := r.db.Query(
		`SELECT id, dept_code, alert_level, score, message, detected_at, acknowledged, acknowledged_by, acknowledged_at
		 FROM alerts
		 WHERE dept_code = ? AND detected_at >= ? AND detected_at <= ?
		 ORDER BY detected_at DESC`,
		deptCode, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []models.Alert
	for rows.Next() {
		var a Alert
		var detectedAt, ackAt string
		var ackBy sql.NullString
		if err := rows.Scan(&a.ID, &a.DeptCode, &a.AlertLevel, &a.Score, &a.Message, &detectedAt, &a.Acknowledged, &ackBy, &ackAt); err != nil {
			return nil, err
		}
		a.DetectedAt, _ = time.Parse("2006-01-02", detectedAt)
		a.AcknowledgedBy = ackBy.String
		var ackAtPtr *time.Time
		if ackAt != "" {
			t, _ := time.Parse("2006-01-02", ackAt)
			ackAtPtr = &t
		}
		a.AcknowledgedAt = ackAtPtr
		alerts = append(alerts, a.toModel())
	}
	return alerts, rows.Err()
}

func (r *SQLiteRepository) GetUnacknowledgedAlerts(deptCode string) ([]models.Alert, error) {
	rows, err := r.db.Query(
		`SELECT id, dept_code, alert_level, score, message, detected_at, acknowledged, acknowledged_by, acknowledged_at
		 FROM alerts
		 WHERE dept_code = ? AND acknowledged = 0
		 ORDER BY detected_at DESC`,
		deptCode,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []models.Alert
	for rows.Next() {
		var a Alert
		var detectedAt string
		var ackBy sql.NullString
		var ackAt sql.NullString
		if err := rows.Scan(&a.ID, &a.DeptCode, &a.AlertLevel, &a.Score, &a.Message, &detectedAt, &a.Acknowledged, &ackBy, &ackAt); err != nil {
			return nil, err
		}
		a.DetectedAt, _ = time.Parse("2006-01-02", detectedAt)
		a.AcknowledgedBy = ackBy.String
		var ackAtPtr2 *time.Time
		if ackAt.Valid {
			t, _ := time.Parse("2006-01-02", ackAt.String)
			ackAtPtr2 = &t
		}
		a.AcknowledgedAt = ackAtPtr2
		alerts = append(alerts, a.toModel())
	}
	return alerts, rows.Err()
}

func (r *SQLiteRepository) CreateAlert(alert *models.Alert) error {
	result, err := r.db.Exec(
		"INSERT INTO alerts (dept_code, alert_level, score, message, detected_at) VALUES (?, ?, ?, ?, ?)",
		alert.DeptCode, string(alert.AlertLevel), alert.Score, alert.Message, alert.DetectedAt.Format("2006-01-02"),
	)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	alert.ID = id
	return nil
}

func (r *SQLiteRepository) AcknowledgeAlert(alertID int64, acknowledgedBy string) error {
	now := time.Now().Format("2006-01-02")
	_, err := r.db.Exec(
		"UPDATE alerts SET acknowledged = 1, acknowledged_by = ?, acknowledged_at = ? WHERE id = ?",
		acknowledgedBy, now, alertID,
	)
	return err
}

// SimulationLog operations

func (r *SQLiteRepository) CreateSimulationLog(log *models.SimulationLog) error {
	result, err := r.db.Exec(
		`INSERT INTO simulation_logs (simulation_id, dept_code, original_ddd, modified_ddd, change_percent, recommended_action, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		log.SimulationID, log.DeptCode, log.OriginalDDD, log.ModifiedDDD, log.ChangePercent, log.RecommendedAction, log.CreatedAt.Format("2006-01-02"),
	)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	log.ID = id
	return nil
}

func (r *SQLiteRepository) GetSimulationLog(simulationID string) (*models.SimulationLog, error) {
	var log models.SimulationLog
	var createdAt string
	err := r.db.QueryRow(
		`SELECT simulation_id, dept_code, original_ddd, modified_ddd, change_percent, recommended_action, created_at
		 FROM simulation_logs WHERE simulation_id = ?`,
		simulationID,
	).Scan(&log.SimulationID, &log.DeptCode, &log.OriginalDDD, &log.ModifiedDDD, &log.ChangePercent, &log.RecommendedAction, &createdAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	log.CreatedAt, _ = time.Parse("2006-01-02", createdAt)
	return &log, nil
}

// Report operations

func (r *SQLiteRepository) CreateReport(report *models.Report) error {
	result, err := r.db.Exec(
		"INSERT INTO reports (simulation_id, report_type, content, file_path, generated_at) VALUES (?, ?, ?, ?, ?)",
		report.SimulationID, report.ReportType, report.Content, report.FilePath, report.GeneratedAt.Format("2006-01-02"),
	)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	report.ID = id
	return nil
}

func (r *SQLiteRepository) GetReport(simulationID string) (*models.Report, error) {
	var rep Report
	var generatedAt string
	err := r.db.QueryRow(
		"SELECT id, simulation_id, report_type, content, file_path, generated_at FROM reports WHERE simulation_id = ?",
		simulationID,
	).Scan(&rep.ID, &rep.SimulationID, &rep.ReportType, &rep.Content, &rep.FilePath, &generatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rep.GeneratedAt, _ = time.Parse("2006-01-02", generatedAt)
	return rep.toModel(), nil
}

// toModel converts internal Alert to models.Alert
func (a Alert) toModel() models.Alert {
	var ackAt *time.Time
	if a.AcknowledgedAt != nil {
		ackAt = a.AcknowledgedAt
	}
	return models.Alert{
		ID:              a.ID,
		DeptCode:        a.DeptCode,
		AlertLevel:      a.AlertLevel,
		Score:           a.Score,
		Message:         a.Message,
		DetectedAt:      a.DetectedAt,
		Acknowledged:    a.Acknowledged,
		AcknowledgedBy: a.AcknowledgedBy,
		AcknowledgedAt: ackAt,
	}
}

// toModel converts internal Report to models.Report
func (r Report) toModel() *models.Report {
	return &models.Report{
		ID:           r.ID,
		SimulationID: r.SimulationID,
		ReportType:   r.ReportType,
		Content:      r.Content,
		FilePath:     r.FilePath,
		GeneratedAt:  r.GeneratedAt,
	}
}