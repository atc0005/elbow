// Copyright 2020 Adam Chalkley
//
// https://github.com/atc0005/elbow
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package logging is intended mostly as a set of helper functions around
// configuring and using a common logger to provide structured, leveled
// logging.
package logging

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/sirupsen/logrus"
)

// Buffer is a package global instance of LogBuffer intended to ease log
// message collection for later emission when all required logger settings
// have been applied.
//
// FIXME: Moved here from Config package What is the best approach to handling
// this instead of using a package global?
var Buffer LogBuffer

// LogRecord holds logrus.Field values along with additional metadata that can be
// used later to complete the log message submission process.
type LogRecord struct {
	Level   logrus.Level
	Message string
	Fields  logrus.Fields
}

// LogBuffer represents a slice of LogRecord objects
type LogBuffer []LogRecord

// Add passed LogRecord type to slice of LogRecord objects
func (lb *LogBuffer) Add(r LogRecord) {
	*lb = append(*lb, r)
}

// Flush LogRecord entries after applying user-provided logging settings
func (lb *LogBuffer) Flush(logger *logrus.Logger) error {

	// Check for nil *logrus.Logger before attempting to use it.
	if logger == nil {
		return fmt.Errorf("nil logger received by LogBuffer.Flush()")
	}

	for _, entry := range *lb {

		switch {

		case entry.Level == logrus.PanicLevel:
			logger.WithFields(entry.Fields).Panic(entry.Message)

		case entry.Level == logrus.FatalLevel:
			logger.WithFields(entry.Fields).Fatal(entry.Message)

		case entry.Level == logrus.ErrorLevel:
			logger.WithFields(entry.Fields).Error(entry.Message)

		case entry.Level == logrus.WarnLevel:
			logger.WithFields(entry.Fields).Warn(entry.Message)

		case entry.Level == logrus.InfoLevel:
			logger.WithFields(entry.Fields).Info(entry.Message)

		case entry.Level == logrus.DebugLevel:
			logger.WithFields(entry.Fields).Debug(entry.Message)

		case entry.Level == logrus.TraceLevel:
			logger.WithFields(entry.Fields).Trace(entry.Message)

		default:
			return fmt.Errorf("unhandled codepath; invalid option provided for entry.Level: %v", entry.Level)

		}

	}

	// Empty slice now that we're done processing all items
	// https://yourbasic.org/golang/clear-slice/
	*lb = nil

	// indicate no errors were encountered
	return nil
}

// SetLoggerFormatter sets a user-specified logging format for the provided
// logger object.
func SetLoggerFormatter(logger *logrus.Logger, format string) error {
	switch format {
	case LogFormatText:
		logger.SetFormatter(&logrus.TextFormatter{})
	case LogFormatJSON:
		// Log as JSON instead of the default ASCII formatter.
		logger.SetFormatter(&logrus.JSONFormatter{})
	default:
		return fmt.Errorf("invalid option provided: %v", format)
	}

	return nil
}

// SetLoggerConsoleOutput configures the chosen console output to one of
// stdout or stderr.
func SetLoggerConsoleOutput(logger *logrus.Logger, consoleOutput string) error {

	switch consoleOutput {
	case ConsoleOutputStdout, ConsoleOutputTeeStdout:
		logger.SetOutput(os.Stdout)
	case ConsoleOutputStderr, ConsoleOutputTeeStderr:
		logger.SetOutput(os.Stderr)
	default:
		return fmt.Errorf("invalid option provided: %v", consoleOutput)
	}

	return nil

}

// SetLoggerLogFile opens a log file for appending. If keepConsole is true,
// log entries also go to the previously configured console stream.
func SetLoggerLogFile(logger *logrus.Logger, logFilePath string, keepConsole bool) (*os.File, error) {

	var file *os.File
	var err error

	if strings.TrimSpace(logFilePath) != "" {
		file, err = os.OpenFile(
			filepath.Clean(logFilePath),
			os.O_CREATE|os.O_WRONLY|os.O_APPEND,
			0600,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to log to %s, will leave configuration as is",
				logFilePath)
		}
		if keepConsole {
			// Write the file first so a broken console pipe cannot skip it.
			logger.SetOutput(io.MultiWriter(file, logger.Out))
		} else {
			logger.SetOutput(file)
		}
	}

	return file, nil
}

// SetLoggerLevel applies the requested logger level to filter out messages
// with a lower level than the one configured.
func SetLoggerLevel(logger *logrus.Logger, logLevel string) error {

	// https://godoc.org/github.com/sirupsen/logrus#Level
	// https://golang.org/pkg/log/syslog/#Priority
	// https://en.wikipedia.org/wiki/Syslog#Severity_level
	switch logLevel {
	case LogLevelEmergency, LogLevelPanic:
		logger.SetLevel(logrus.PanicLevel)
	case LogLevelAlert, LogLevelCritical, LogLevelFatal:
		logger.SetLevel(logrus.FatalLevel)
	case LogLevelError:
		logger.SetLevel(logrus.ErrorLevel)
	case LogLevelWarn, LogLevelNotice:
		logger.SetLevel(logrus.WarnLevel)
	case LogLevelInfo:
		logger.SetLevel(logrus.InfoLevel)
	case LogLevelDebug:
		logger.SetLevel(logrus.DebugLevel)
	case LogLevelTrace:
		logger.SetLevel(logrus.TraceLevel)
	default:
		return fmt.Errorf("invalid option provided: %v", logLevel)
	}

	// signal that a case was triggered as expected
	return nil

}

// GetLineNumber is a wrapper around runtime.Caller to return only the current
// line number from the point this function was called.
// TODO: Find a better location for this utility function
func GetLineNumber() int {
	// TODO: How else to retrieve only the one value that I need? See GH-237.
	_, _, line, _ := runtime.Caller(1) // nolint:dogsled
	return line
}
