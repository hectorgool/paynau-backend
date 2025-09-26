package logger

import (
	"log"
	"os"
)

// Logger representa un logger simple
type Logger struct {
	infoLogger  *log.Logger
	errorLogger *log.Logger
	debugLogger *log.Logger
}

// NewLogger crea una nueva instancia del logger
func NewLogger() *Logger {
	return &Logger{
		infoLogger:  log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile),
		errorLogger: log.New(os.Stderr, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile),
		debugLogger: log.New(os.Stdout, "DEBUG: ", log.Ldate|log.Ltime|log.Lshortfile),
	}
}

// Info registra un mensaje informativo
func (l *Logger) Info(message string) {
	l.infoLogger.Println(message)
}

// Infof registra un mensaje informativo con formato
func (l *Logger) Infof(format string, args ...interface{}) {
	l.infoLogger.Printf(format, args...)
}

// Error registra un mensaje de error
func (l *Logger) Error(message string) {
	l.errorLogger.Println(message)
}

// Errorf registra un mensaje de error con formato
func (l *Logger) Errorf(format string, args ...interface{}) {
	l.errorLogger.Printf(format, args...)
}

// Debug registra un mensaje de debug
func (l *Logger) Debug(message string) {
	l.debugLogger.Println(message)
}

// Debugf registra un mensaje de debug con formato
func (l *Logger) Debugf(format string, args ...interface{}) {
	l.debugLogger.Printf(format, args...)
}

// LogError registra un error con contexto
func (l *Logger) LogError(operation string, err error) {
	l.errorLogger.Printf("Error en %s: %v", operation, err)
}

// LogRequest registra información de una petición HTTP
func (l *Logger) LogRequest(method, path string, statusCode int) {
	l.infoLogger.Printf("%s %s - Status: %d", method, path, statusCode)
}

// Global logger instance
var globalLogger = NewLogger()

// Info registra un mensaje informativo usando el logger global
func Info(message string) {
	globalLogger.Info(message)
}

// Infof registra un mensaje informativo con formato usando el logger global
func Infof(format string, args ...interface{}) {
	globalLogger.Infof(format, args...)
}

// Error registra un mensaje de error usando el logger global
func Error(message string) {
	globalLogger.Error(message)
}

// Errorf registra un mensaje de error con formato usando el logger global
func Errorf(format string, args ...interface{}) {
	globalLogger.Errorf(format, args...)
}

// Debug registra un mensaje de debug usando el logger global
func Debug(message string) {
	globalLogger.Debug(message)
}

// Debugf registra un mensaje de debug con formato usando el logger global
func Debugf(format string, args ...interface{}) {
	globalLogger.Debugf(format, args...)
}

// LogError registra un error con contexto usando el logger global
func LogError(operation string, err error) {
	globalLogger.LogError(operation, err)
}

// LogRequest registra información de una petición HTTP usando el logger global
func LogRequest(method, path string, statusCode int) {
	globalLogger.LogRequest(method, path, statusCode)
}
