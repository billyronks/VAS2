package logging

import (
	"log"
	"os"
)

type Logger struct {
	*log.Logger
}

func MustNewLogger() *Logger {
	return &Logger{Logger: log.New(os.Stdout, "smsc ", log.LstdFlags|log.Lmicroseconds)}
}

func (l *Logger) Sync() error {
	return nil
}

func Err(err error) error {
	return err
}

func (l *Logger) Fatal(msg string, err error) {
	l.Logger.Fatalf("%s: %v", msg, err)
}

func (l *Logger) Error(msg string, args ...any) {
	l.Logger.Println(append([]any{"ERROR", msg}, args...)...)
}

func (l *Logger) Warn(msg string, args ...any) {
	l.Logger.Println(append([]any{"WARN", msg}, args...)...)
}

func (l *Logger) Info(msg string, args ...any) {
	l.Logger.Println(append([]any{"INFO", msg}, args...)...)
}

func (l *Logger) Debug(msg string, args ...any) {
	l.Logger.Println(append([]any{"DEBUG", msg}, args...)...)
}
