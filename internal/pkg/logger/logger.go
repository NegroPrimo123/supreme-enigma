package logger

import (
	"log"
	"os"
)

type Logger struct {
	infoLog  *log.Logger
	errorLog *log.Logger
	debugLog *log.Logger
	env      string
}

func NewLogger(env string) *Logger {
	return &Logger{
		infoLog:  log.New(os.Stdout, "[INFO] ", log.LstdFlags),
		errorLog: log.New(os.Stderr, "[ERROR] ", log.LstdFlags|log.Lshortfile),
		debugLog: log.New(os.Stdout, "[DEBUG] ", log.LstdFlags),
		env:      env,
	}
}

func (l *Logger) Info(v ...interface{}) {
	l.infoLog.Println(v...)
}

func (l *Logger) Infof(format string, v ...interface{}) {
	l.infoLog.Printf(format, v...)
}

func (l *Logger) Error(v ...interface{}) {
	l.errorLog.Println(v...)
}

func (l *Logger) Errorf(format string, v ...interface{}) {
	l.errorLog.Printf(format, v...)
}

func (l *Logger) Debug(v ...interface{}) {
	if l.env == "development" {
		l.debugLog.Println(v...)
	}
}

func (l *Logger) Debugf(format string, v ...interface{}) {
	if l.env == "development" {
		l.debugLog.Printf(format, v...)
	}
}

func (l *Logger) Fatal(v ...interface{}) {
	l.errorLog.Fatal(v...)
}

func (l *Logger) Fatalf(format string, v ...interface{}) {
	l.errorLog.Fatalf(format, v...)
}
