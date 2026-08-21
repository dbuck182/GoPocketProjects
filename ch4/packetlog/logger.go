package packetlog

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// Schema for JSON Debug Message
type DebugMessage struct {
	Level   string
	Message string
}

// OutputType represents and available logging mode
type OutputType int

const (
	OutputNormal OutputType = iota
	OutputJson
)

// Logger is used to log information
type Logger struct {
	threshold  Level
	output     io.Writer
	outputType OutputType
}

// New returns you a logger, ready to log at the required threshold.
// Give it a list of confuiguration functions to tune it at yuor will
// The default should be stdout.
func New(threshold Level, opts ...Option) *Logger {
	lgr := &Logger{threshold: threshold, output: os.Stdout, outputType: OutputNormal}

	for _, configFunc := range opts {
		configFunc(lgr)
	}

	return lgr
}

// Dbebugf formats and prints a message if the log level is debug or higher

func (l *Logger) Debugf(format string, args ...any) {
	if l.output == nil {
		l.output = os.Stdout
	}
	format = "Debug: " + format
	l.Logf(LevelInfo, format, "Debug", args...)

}

// Infof formats and prints a message if the log level is info
func (l *Logger) Infof(format string, args ...any) {
	if l.output == nil {
		l.output = os.Stdout
	}
	format = "Info: " + format
	l.Logf(LevelInfo, format, "Info", args...)

}

// Errorf formats and prints a message if the log level is error
func (l *Logger) Errorf(format string, args ...any) {
	if l.output == nil {
		l.output = os.Stdout
	}
	format = "Error: " + format
	l.Logf(LevelError, format, "Error", args...)
}

func (l *Logger) logf(format string, level string, args ...any) {
	switch l.outputType {
	case OutputJson:
		message := fmt.Sprintf(format+"\n", args...)
		jsonOutput := DebugMessage{Level: level, Message: message}
		b, err := json.Marshal(jsonOutput)
		if err != nil {
			fmt.Fprintf(l.output, "Error Marshalling Log Message")
		}
		os.Stdout.Write(b)
	case OutputNormal:
		_, _ = fmt.Fprintf(l.output, format+"\n", args...)
	}

}

// Logf formats and prints a message if the log level is high enough
func (l *Logger) Logf(lvl Level, format string, level string, args ...any) {
	if l.threshold > lvl {
		return
	}

	if len(format) > 1000 {
		format = format[0:1000]
	}

	l.logf(format, level, args...)
}
