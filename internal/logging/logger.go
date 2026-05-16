package logging

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// LogLevel represents the severity of a log message
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
)

func (l LogLevel) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// ParseLogLevel parses a string into LogLevel
func ParseLogLevel(s string) LogLevel {
	switch s {
	case "DEBUG", "debug":
		return DEBUG
	case "INFO", "info":
		return INFO
	case "WARN", "warn", "WARNING", "warning":
		return WARN
	case "ERROR", "error":
		return ERROR
	default:
		return INFO
	}
}

// LoggerConfig holds the configuration for a Logger
type LoggerConfig struct {
	Level      string `yaml:"level"`       // debug, info, warn, error
	OutputPath string `yaml:"output_path"` // e.g., logs/app.log
	MaxSize    int64  `yaml:"max_size"`    // max file size in MB before rotation
	MaxBackups int    `yaml:"max_backups"` // number of backup files to keep
	MaxAge     int    `yaml:"max_age"`     // max age in days
	JSONFormat bool   `yaml:"json_format"`// whether to output JSON format
}

// LogEntry represents a single log entry
type LogEntry struct {
	Timestamp string `json:"timestamp"`
	Level     string `json:"level"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
	Caller    string `json:"caller,omitempty"`
	Fields    map[string]interface{} `json:"fields,omitempty"`
}

// Logger is a thread-safe structured logger
type Logger struct {
	config     LoggerConfig
	mu         sync.Mutex
	file       *os.File
	requestID  string
}

// NewLogger creates a new Logger instance
func NewLogger(config LoggerConfig) (*Logger, error) {
	logger := &Logger{
		config: config,
	}

	// Ensure output directory exists
	if config.OutputPath != "" {
		dir := filepath.Dir(config.OutputPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create log directory: %w", err)
		}

		// Open log file for appending
		f, err := os.OpenFile(config.OutputPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return nil, fmt.Errorf("failed to open log file: %w", err)
		}
		logger.file = f
	}

	return logger, nil
}

// Close closes the logger file handle
func (l *Logger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

// WithRequestID sets the request ID for subsequent log entries
func (l *Logger) WithRequestID(requestID string) *Logger {
	l.requestID = requestID
	return l
}

// SetLevel updates the log level
func (l *Logger) SetLevel(level string) {
	l.config.Level = level
}

// shouldLog checks if the given level should be logged
func (l *Logger) shouldLog(level LogLevel) bool {
	return level <= ParseLogLevel(l.config.Level)
}

// log writes a log entry
func (l *Logger) log(level LogLevel, format string, args ...interface{}) {
	if !l.shouldLog(level) {
		return
	}

	entry := LogEntry{
		Timestamp: time.Now().Format(time.RFC3339),
		Level:     level.String(),
		Message:   fmt.Sprintf(format, args...),
		RequestID: l.requestID,
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	// Check for rotation
	if l.file != nil {
		l.rotateIfNeeded()
	}

	// Write to output
	if l.config.JSONFormat {
		data, _ := json.Marshal(entry)
		l.writeLine(string(data))
	} else {
		line := fmt.Sprintf("[%s] %s %s", entry.Timestamp, entry.Level, entry.Message)
		if entry.RequestID != "" {
			line += fmt.Sprintf(" [request_id=%s]", entry.RequestID)
		}
		l.writeLine(line)
	}
}

// writeLine writes a line to both file and stdout
func (l *Logger) writeLine(line string) {
	if l.file != nil {
		fmt.Fprintln(l.file, line)
	}
	fmt.Fprintln(os.Stdout, line)
}

// rotateIfNeeded checks and performs log rotation if needed
func (l *Logger) rotateIfNeeded() {
	if l.file == nil || l.config.MaxSize <= 0 {
		return
	}

	stat, err := l.file.Stat()
	if err != nil {
		return
	}

	if stat.Size() >= l.config.MaxSize*1024*1024 {
		l.rotate()
	}
}

// rotate performs log rotation
func (l *Logger) rotate() {
	if l.file == nil {
		return
	}

	// Close current file
	l.file.Close()

	// Get base path without extension
	ext := filepath.Ext(l.config.OutputPath)
	base := l.config.OutputPath[:len(l.config.OutputPath)-len(ext)]

	// Rename current log file with timestamp
	backupPath := fmt.Sprintf("%s.%s%s", base, time.Now().Format("20060102-150405"), ext)
	os.Rename(l.config.OutputPath, backupPath)

	// Remove old backups if needed
	l.cleanOldBackups()

	// Open new file
	f, err := os.OpenFile(l.config.OutputPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return
	}
	l.file = f
}

// cleanOldBackups removes old backup files beyond MaxBackups
func (l *Logger) cleanOldBackups() {
	if l.config.MaxBackups <= 0 {
		return
	}

	dir := filepath.Dir(l.config.OutputPath)
	ext := filepath.Ext(l.config.OutputPath)
	base := l.config.OutputPath[:len(l.config.OutputPath)-len(ext)]
	pattern := dir + "/" + filepath.Base(base) + ".*" + ext

	matches, _ := filepath.Glob(pattern)
	if len(matches) <= l.config.MaxBackups {
		return
	}

	// Sort by modification time (oldest first)
	type fileInfo struct {
		path  string
		time  time.Time
	}
	var files []fileInfo
	for _, m := range matches {
		stat, err := os.Stat(m)
		if err == nil {
			files = append(files, fileInfo{m, stat.ModTime()})
		}
	}

	// Remove oldest files
	deleteCount := len(files) - l.config.MaxBackups
	for i := 0; i < deleteCount; i++ {
		os.Remove(files[i].path)
	}
}

// Debug logs a debug message
func (l *Logger) Debug(format string, args ...interface{}) {
	l.log(DEBUG, format, args...)
}

// Info logs an info message
func (l *Logger) Info(format string, args ...interface{}) {
	l.log(INFO, format, args...)
}

// Warn logs a warning message
func (l *Logger) Warn(format string, args ...interface{}) {
	l.log(WARN, format, args...)
}

// Error logs an error message
func (l *Logger) Error(format string, args ...interface{}) {
	l.log(ERROR, format, args...)
}

// Debugf logs a formatted debug message with fields
func (l *Logger) Debugf(format string, args ...interface{}) {
	l.log(DEBUG, format, args...)
}

// Infof logs a formatted info message with fields
func (l *Logger) Infof(format string, args ...interface{}) {
	l.log(INFO, format, args...)
}

// Warnf logs a formatted warning message with fields
func (l *Logger) Warnf(format string, args ...interface{}) {
	l.log(WARN, format, args...)
}

// Errorf logs a formatted error message with fields
func (l *Logger) Errorf(format string, args ...interface{}) {
	l.log(ERROR, format, args...)
}

// Writer returns an io.Writer that logs at INFO level
func (l *Logger) Writer() io.Writer {
	return &logWriter{l: l}
}

// logWriter wraps Logger for io.Writer interface
type logWriter struct {
	l *Logger
}

func (lw *logWriter) Write(p []byte) (n int, err error) {
	lw.l.Info("%s", string(p))
	return len(p), nil
}