-- DDD-Sandbox-Monitor Database Schema
-- Initial migration: Create all tables

-- Departments table
CREATE TABLE IF NOT EXISTS departments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    dept_code VARCHAR(50) NOT NULL UNIQUE,
    dept_name VARCHAR(100) NOT NULL,
    ddd_threshold FLOAT DEFAULT 80.0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Drugs table (ATC/DDD mapping)
CREATE TABLE IF NOT EXISTS drugs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    drug_code VARCHAR(50) NOT NULL UNIQUE,
    drug_name VARCHAR(100) NOT NULL,
    atc_code VARCHAR(20) NOT NULL,
    ddd_value FLOAT NOT NULL,
    ddd_unit VARCHAR(10) DEFAULT 'g',
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- DDD Records table (daily DDD data)
CREATE TABLE IF NOT EXISTS ddd_records (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    drug_code VARCHAR(50) NOT NULL,
    dept_code VARCHAR(50) NOT NULL,
    consumption FLOAT NOT NULL,
    ddd_value FLOAT NOT NULL,
    record_date DATE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (dept_code) REFERENCES departments(dept_code),
    FOREIGN KEY (drug_code) REFERENCES drugs(drug_code)
);

-- Alerts table (anomaly alerts)
CREATE TABLE IF NOT EXISTS alerts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    dept_code VARCHAR(50) NOT NULL,
    alert_level VARCHAR(20) NOT NULL,
    score FLOAT NOT NULL,
    message TEXT,
    detected_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    acknowledged BOOLEAN DEFAULT FALSE,
    acknowledged_by VARCHAR(100),
    acknowledged_at TIMESTAMP,
    FOREIGN KEY (dept_code) REFERENCES departments(dept_code)
);

-- Simulation logs table
CREATE TABLE IF NOT EXISTS simulation_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    simulation_id VARCHAR(100) NOT NULL UNIQUE,
    dept_code VARCHAR(50) NOT NULL,
    original_ddd FLOAT NOT NULL,
    modified_ddd FLOAT NOT NULL,
    change_percent FLOAT NOT NULL,
    recommended_action TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (dept_code) REFERENCES departments(dept_code)
);

-- Reports table
CREATE TABLE IF NOT EXISTS reports (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    simulation_id VARCHAR(100) NOT NULL,
    report_type VARCHAR(50) DEFAULT 'training',
    content TEXT,
    file_path VARCHAR(255),
    generated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (simulation_id) REFERENCES simulation_logs(simulation_id)
);

-- Indexes for performance
CREATE INDEX IF NOT EXISTS idx_ddd_records_dept_code ON ddd_records(dept_code);
CREATE INDEX IF NOT EXISTS idx_ddd_records_record_date ON ddd_records(record_date);
CREATE INDEX IF NOT EXISTS idx_ddd_records_dept_date ON ddd_records(dept_code, record_date);
CREATE INDEX IF NOT EXISTS idx_alerts_dept_code ON alerts(dept_code);
CREATE INDEX IF NOT EXISTS idx_alerts_detected_at ON alerts(detected_at);
CREATE INDEX IF NOT EXISTS idx_simulation_logs_simulation_id ON simulation_logs(simulation_id);
CREATE INDEX IF NOT EXISTS idx_simulation_logs_dept_code ON simulation_logs(dept_code);

-- Insert default departments
INSERT INTO departments (dept_code, dept_name, ddd_threshold) VALUES
    ('呼吸内科', '呼吸内科', 80.0),
    ('普外科', '普外科', 80.0),
    ('ICU', 'ICU', 100.0),
    ('心内科', '心内科', 60.0),
    ('神经内科', '神经内科', 70.0);

-- Insert default drugs (ATC/DDD mapping)
INSERT INTO drugs (drug_code, drug_name, atc_code, ddd_value, ddd_unit, description) VALUES
    ('IMP', '亚胺培南', 'J01DH01', 2.0, 'g', 'Imipenem'),
    ('MEM', '美罗培南', 'J01DH02', 2.0, 'g', 'Meropenem'),
    ('ERT', '厄他培南', 'J01DH03', 1.0, 'g', 'Ertapenem'),
    ('CAX', '头孢曲松', 'J01DD01', 2.0, 'g', 'Ceftriaxone'),
    ('CIP', '环丙沙星', 'J01MA02', 1.0, 'g', 'Ciprofloxacin'),
    ('LVX', '左氧氟沙星', 'J01MA06', 0.5, 'g', 'Levofloxacin'),
    ('VAN', '万古霉素', 'J01XA01', 2.0, 'g', 'Vancomycin'),
    ('LNZ', '利奈唑胺', 'J01XX08', 1.2, 'g', 'Linezolid'),
    ('GEN', '庆大霉素', 'J01GB03', 0.24, 'g', 'Gentamicin'),
    ('AMK', '阿米卡星', 'J01GB06', 1.0, 'g', 'Amikacin');