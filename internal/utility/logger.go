package utils

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Logger is a custom logger that writes to a file
type Logger struct {
	file       *os.File
	logger     *log.Logger
	mu         sync.Mutex
	logDir     string
	filePrefix string
}

var (
	defaultLogger *Logger
	once          sync.Once
)

// LogLevel represents the severity of a log message
type LogLevel string

const (
	LogLevelInfo    LogLevel = "INFO"
	LogLevelWarning LogLevel = "WARNING"
	LogLevelError   LogLevel = "ERROR"
	LogLevelDebug   LogLevel = "DEBUG"
)

// InitLogger initializes the default logger with the given log directory and file prefix
// Example: InitLogger("./logs", "app")
func InitLogger(logDir, filePrefix string) error {
	var initErr error
	once.Do(func() {
		logger, err := NewLogger(logDir, filePrefix)
		if err != nil {
			initErr = err
			return
		}
		defaultLogger = logger
	})
	return initErr
}

// NewLogger creates a new Logger instance
func NewLogger(logDir, filePrefix string) (*Logger, error) {
	// Create log directory if it doesn't exist
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log directory: %w", err)
	}

	l := &Logger{
		logDir:     logDir,
		filePrefix: filePrefix,
	}

	if err := l.openLogFile(); err != nil {
		return nil, err
	}

	return l, nil
}

// openLogFile opens or creates the log file for the current day
func (l *Logger) openLogFile() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	// Close existing file if open
	if l.file != nil {
		l.file.Close()
	}

	// Create log file with date in name
	date := time.Now().Format("2006-01-02")
	fileName := fmt.Sprintf("%s_%s.log", l.filePrefix, date)
	filePath := filepath.Join(l.logDir, fileName)

	// Check if file exists
	_, err := os.Stat(filePath)
	fileExists := !os.IsNotExist(err)

	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open log file: %w", err)
	}

	l.file = file
	// Use MultiWriter to log to both file and stdout
	multiWriter := io.MultiWriter(os.Stdout, file)
	l.logger = log.New(multiWriter, "", 0) // No prefix, we'll format manually

	if fileExists {
		timestamp := time.Now().Format("2006-01-02 15:04:05")
		logLine := fmt.Sprintf("%s | %-7s | %s", timestamp, "INFO", "Server Restart")
		l.logger.Println(logLine)
	}

	return nil
}

// GetWriter returns an io.Writer for use with Fiber logger middleware
func (l *Logger) GetWriter() io.Writer {
	return l.file
}

// GetMultiWriter returns an io.Writer that writes to both stdout and log file
func (l *Logger) GetMultiWriter() io.Writer {
	return io.MultiWriter(os.Stdout, l.file)
}

// log writes a log message with the specified level
func (l *Logger) log(level LogLevel, format string, args ...interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf(format, args...)
	logLine := fmt.Sprintf("%s | %-7s | %s", timestamp, level, message)

	l.logger.Println(logLine)
}

// Info logs an info level message
func (l *Logger) Info(format string, args ...interface{}) {
	l.log(LogLevelInfo, format, args...)
}

// Warning logs a warning level message
func (l *Logger) Warning(format string, args ...interface{}) {
	l.log(LogLevelWarning, format, args...)
}

// Error logs an error level message
func (l *Logger) Error(format string, args ...interface{}) {
	l.log(LogLevelError, format, args...)
}

// Debug logs a debug level message
func (l *Logger) Debug(format string, args ...interface{}) {
	l.log(LogLevelDebug, format, args...)
}

// Close closes the log file
func (l *Logger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

// ============ Package-level functions for default logger ============

// GetDefaultLogger returns the default logger instance
func GetDefaultLogger() *Logger {
	return defaultLogger
}

// GetLogWriter returns the file writer for the default logger (for Fiber middleware)
func GetLogWriter() io.Writer {
	if defaultLogger == nil {
		return os.Stdout
	}
	return defaultLogger.GetWriter()
}

// GetLogMultiWriter returns a multi-writer (stdout + file) for the default logger
func GetLogMultiWriter() io.Writer {
	if defaultLogger == nil {
		return os.Stdout
	}
	return defaultLogger.GetMultiWriter()
}

// LogInfo logs an info message using the default logger
func LogInfo(format string, args ...interface{}) {
	if defaultLogger != nil {
		defaultLogger.Info(format, args...)
	}
}

// LogWarning logs a warning message using the default logger
func LogWarning(format string, args ...interface{}) {
	if defaultLogger != nil {
		defaultLogger.Warning(format, args...)
	}
}

// LogError logs an error message using the default logger
func LogError(format string, args ...interface{}) {
	if defaultLogger != nil {
		defaultLogger.Error(format, args...)
	}
}

// LogDebug logs a debug message using the default logger
func LogDebug(format string, args ...interface{}) {
	if defaultLogger != nil {
		defaultLogger.Debug(format, args...)
	}
}

// CloseLogger closes the default logger
func CloseLogger() error {
	if defaultLogger != nil {
		return defaultLogger.Close()
	}
	return nil
}
