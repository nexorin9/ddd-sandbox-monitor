package logging

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLogLevel(t *testing.T) {
	tests := []struct {
		level    LogLevel
		expected string
	}{
		{DEBUG, "DEBUG"},
		{INFO, "INFO"},
		{WARN, "WARN"},
		{ERROR, "ERROR"},
	}

	for _, tt := range tests {
		if got := tt.level.String(); got != tt.expected {
			t.Errorf("LogLevel.String() = %v, want %v", got, tt.expected)
		}
	}
}

func TestParseLogLevel(t *testing.T) {
	tests := []struct {
		input    string
		expected LogLevel
	}{
		{"DEBUG", DEBUG},
		{"debug", DEBUG},
		{"INFO", INFO},
		{"info", INFO},
		{"WARN", WARN},
		{"warn", WARN},
		{"WARNING", WARN},
		{"warning", WARN},
		{"ERROR", ERROR},
		{"error", ERROR},
		{"unknown", INFO},
	}

	for _, tt := range tests {
		if got := ParseLogLevel(tt.input); got != tt.expected {
			t.Errorf("ParseLogLevel(%q) = %v, want %v", tt.input, got, tt.expected)
		}
	}
}

func TestNewLogger(t *testing.T) {
	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "test.log")

	config := LoggerConfig{
		Level:      "INFO",
		OutputPath: logPath,
		MaxSize:    1,
		MaxBackups: 3,
		JSONFormat: false,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("NewLogger() error = %v", err)
	}
	defer logger.Close()

	if _, err := os.Stat(logPath); os.IsNotExist(err) {
		t.Error("log file was not created")
	}
}

func TestLoggerLevels(t *testing.T) {
	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "test.log")

	config := LoggerConfig{
		Level:      "INFO",
		OutputPath: logPath,
		JSONFormat: false,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("NewLogger() error = %v", err)
	}
	defer logger.Close()

	logger.Info("test message")

	content, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("failed to read log file: %v", err)
	}

	if len(content) == 0 {
		t.Error("log file is empty")
	}
}

func TestLoggerWithRequestID(t *testing.T) {
	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "test.log")

	config := LoggerConfig{
		Level:      "INFO",
		OutputPath: logPath,
		JSONFormat: false,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("NewLogger() error = %v", err)
	}
	defer logger.Close()

	logger.WithRequestID("req-123")
	logger.Info("test message")

	content, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("failed to read log file: %v", err)
	}

	if len(content) == 0 {
		t.Error("log file is empty")
	}
}

func TestLoggerOutputToStdout(t *testing.T) {
	config := LoggerConfig{
		Level:      "INFO",
		OutputPath: "",
		JSONFormat: false,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("NewLogger() error = %v", err)
	}
	defer logger.Close()

	logger.Info("test message to stdout")
}

func TestLoggerJSONFormat(t *testing.T) {
	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "test.json.log")

	config := LoggerConfig{
		Level:      "INFO",
		OutputPath: logPath,
		JSONFormat: true,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("NewLogger() error = %v", err)
	}
	defer logger.Close()

	logger.Info("json format test")

	content, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("failed to read log file: %v", err)
	}

	if len(content) == 0 {
		t.Error("log file is empty")
	}

	var entry LogEntry
	if err := json.Unmarshal(content, &entry); err != nil {
		t.Errorf("failed to parse JSON log entry: %v", err)
	}
}

func TestLoggerSetLevel(t *testing.T) {
	config := LoggerConfig{
		Level:      "INFO",
		OutputPath: "",
	}

	logger := &Logger{config: config}
	logger.SetLevel("DEBUG")
	if logger.config.Level != "DEBUG" {
		t.Errorf("SetLevel() did not update level")
	}
}

func TestLogWriterInterface(t *testing.T) {
	config := LoggerConfig{
		Level:      "INFO",
		OutputPath: "",
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("NewLogger() error = %v", err)
	}
	defer logger.Close()

	writer := logger.Writer()
	if writer == nil {
		t.Error("Writer() returned nil")
	}
}

func TestLoggerConcurrentAccess(t *testing.T) {
	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "test_concurrent.log")

	config := LoggerConfig{
		Level:      "INFO",
		OutputPath: logPath,
		JSONFormat: false,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("NewLogger() error = %v", err)
	}
	defer logger.Close()

	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func(id int) {
			for j := 0; j < 100; j++ {
				logger.Info("message from goroutine %d iteration %d", id, j)
				time.Sleep(time.Microsecond)
			}
			done <- true
		}(i)
	}

	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestShouldLog(t *testing.T) {
	tests := []struct {
		level    string
		logLevel LogLevel
		expected bool
	}{
		{"DEBUG", DEBUG, true},
		{"DEBUG", INFO, false},
		{"INFO", INFO, true},
		{"INFO", WARN, false},
		{"WARN", WARN, true},
		{"WARN", ERROR, false},
		{"ERROR", ERROR, true},
	}

	for _, tt := range tests {
		config := LoggerConfig{Level: tt.level}
		logger := &Logger{config: config}
		if got := logger.shouldLog(tt.logLevel); got != tt.expected {
			t.Errorf("shouldLog(%v) with level %q = %v, want %v", tt.logLevel, tt.level, got, tt.expected)
		}
	}
}