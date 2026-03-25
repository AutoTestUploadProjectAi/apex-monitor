package utils

import (
	"log"
	"os"
)

// Logger represents a custom logging utility.
type Logger struct{}

// NewLogger returns a new instance of the Logger.
func NewLogger() *Logger {
	return &Logger{}
}

// Info logs an informational message.
func (l *Logger) Info(msg string) {
	log.Println("INFO: ", msg)
}

// Warn logs a warning message.
func (l *Logger) Warn(msg string) {
	log.Println("WARN: ", msg)
}

// Error logs an error message.
func (l *Logger) Error(msg string) {
	log.Println("ERROR: ", msg)
}

// Fatal logs a fatal message and exits the program.
func (l *Logger) Fatal(msg string) {
	log.Fatal("FATAL: ", msg)
}

// InitLogger initializes the logger with the given log level.
func InitLogger(logLevel string) *Logger {
	logger := NewLogger()
	switch logLevel {
	case "debug":
		log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	case "info":
		log.SetFlags(log.Ldate | log.Ltime)
	default:
		log.SetFlags(log.Ldate | log.Ltime)
	}
	return logger
}
