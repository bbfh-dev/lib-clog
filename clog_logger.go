package libclog

import (
	"fmt"
	"io"
	"log/syslog"
	"net/http"
	"os"
	"strconv"
	"time"
)

type LogLevel uint8

const (
	LogSilent  LogLevel = iota * 4 // Highest priority
	LogFatal                       // Critical conditions (e.g. crash)
	LogError                       // Error conditions (e.g. failed request)
	LogWarning                     // Nothing has necessarily failed yet, but action may be needed to prevent failure
	LogDone                        // Something noteworthy finished executing
	LogNotice                      // A normal but significant event that may be worth recording
	LogInfo                        // Routine status information with no problem indicated
	LogDebug                       // Detailed diagnostic information intended for troubleshooting
	LogTrace                       // Detailed execution flow with diagnostic information. NEVER PRINTS TO SYSLOG (may expose secret information)
)

func (level LogLevel) String() string {
	switch level {
	case LogFatal:
		return "FATAL"
	case LogError:
		return "ERROR"
	case LogWarning:
		return "WARN"
	case LogDone:
		return "* DONE"
	case LogNotice:
		return "NOTICE"
	case LogInfo:
		return "INFO"
	case LogDebug:
		return "DEBUG"
	case LogTrace:
		return "TRACE"
	default:
		return strconv.Itoa(int(level))
	}
}

func (level LogLevel) FgAnsi() AnsiSequence {
	switch level {
	case LogFatal:
		return FgRed
	case LogError:
		return FgBrightBlack
	case LogWarning:
		return FgBrightYellow
	case LogDone:
		return FgBrightGreen
	case LogNotice:
		return FgBrightBlue
	case LogInfo:
		return FgBrightCyan
	default:
		return FgWhite
	}
}

// ————————————————————————————————

type Logger struct {
	syslogWriter *syslog.Writer
	level        LogLevel
	name         string
	printer      *Printer
}

// NewLogger creates a new logger with default settings.
func NewLogger(name string, writer io.Writer) Logger {
	return Logger{
		syslogWriter: nil,
		level:        LogWarning,
		name:         name,
		printer:      NewPrinter(writer),
	}
}

// Duplicate messages into [syslog.Writer].
func (logger *Logger) UseSyslog() error {
	syslogWriter, err := syslog.New(syslog.LOG_WARNING, logger.name)
	logger.syslogWriter = syslogWriter
	return err
}

// UseLevel changes the desired level of printed messages.
func (logger *Logger) UseLevel(level LogLevel) *Logger {
	logger.level = level
	return logger
}

// UseAnsi changes the output color mode.
func (logger *Logger) UseAnsi(value bool) *Logger {
	logger.printer.UseAnsi(value)
	return logger
}

// UseAnsi changes the output color mode.
func (logger *Logger) UseAnsiDetect(file *os.File) *Logger {
	logger.printer.UseAnsiDetect(file)
	return logger
}

// SetOutputFile changes the output file (could be [os.Stdout] or similar).
func (logger *Logger) WithOutput(writer io.Writer) *Logger {
	logger.printer.writer = writer
	return logger
}

// Fatal logs a message at the [LogFatal] level.
func (logger *Logger) Fatal(format string, args ...any) error {
	return logger.genericLog(LogFatal, format, args)
}

// Error logs a message at the [LogError] level.
func (logger *Logger) Error(format string, args ...any) error {
	return logger.genericLog(LogError, format, args)
}

// Warn logs a message at the [LogWarning] level.
func (logger *Logger) Warn(format string, args ...any) error {
	return logger.genericLog(LogWarning, format, args)
}

// Done logs a message at the [LogDone] level.
func (logger *Logger) Done(format string, args ...any) error {
	return logger.genericLog(LogDone, format, args)
}

// Notice logs a message at the [LogNotice] level.
func (logger *Logger) Notice(format string, args ...any) error {
	return logger.genericLog(LogNotice, format, args)
}

// Info logs a message at the [LogInfo] level.
func (logger *Logger) Info(format string, args ...any) error {
	return logger.genericLog(LogInfo, format, args)
}

// Debug logs a message at the [LogDebug] level.
func (logger *Logger) Debug(format string, args ...any) error {
	return logger.genericLog(LogDebug, format, args)
}

// Trace logs a message at the [LogTrace] level.
// Never prints to syslog.
func (logger *Logger) Trace(format string, args ...any) error {
	return logger.genericLog(LogTrace, format, args)
}

func (logger *Logger) genericLog(level LogLevel, format string, args []any) (err error) {
	if logger.shouldPrint(level) {
		message := fmt.Sprintf(format, args...)
		if logger.syslogWriter != nil {
			switch level {
			case LogFatal:
				err = logger.syslogWriter.Crit(message)
			case LogError:
				err = logger.syslogWriter.Err(message)
			case LogWarning:
				err = logger.syslogWriter.Warning(message)
			case LogDone, LogNotice:
				err = logger.syslogWriter.Notice(message)
			case LogInfo:
				err = logger.syslogWriter.Info(message)
			case LogDebug:
				err = logger.syslogWriter.Debug(message)
			}
		}
		if level == LogDebug && logger.printer.useAnsi {
			message = string(FgBrightBlack) + message
		}
		logger.write(level, message)
	}
	return err
}

// Logs an HTTP request regardless of log level.
// Never prints to syslog.
func (logger *Logger) HttpRequest(
	request *http.Request,
	requestStart time.Time,
	responseCode int,
) {
	logger.printer.Lock()
	if logger.name != "" {
		logger.printer.Styledf(FgBrightWhite, "%s ", logger.name)
	}
	logger.printer.StyledString(FgBrightBlack, time.Now().Format("2006/01/02 15:04:05 ")).
		Styledf(httpStatusCodeFg(responseCode), "%6d ", responseCode).
		Styledf(FgBrightBlack, "| %-6s | ", time.Since(requestStart).Round(100*time.Millisecond)).
		Writef("%s %q\n", request.Method, request.URL).
		Unlock()
}

func (logger *Logger) write(level LogLevel, message string) {
	logger.printer.Lock()
	if logger.name != "" {
		logger.printer.Styledf(FgBrightWhite, "%s ", logger.name)
	}
	logger.printer.StyledString(FgBrightBlack, time.Now().Format("2006/01/02 15:04:05 ")).
		Styledf(level.FgAnsi(), "% 6s", level.String()).
		StyledString(FgBrightBlack, " | ").
		Writeln(message).
		Unlock()
}

func (logger *Logger) shouldPrint(level LogLevel) bool {
	return logger.level >= level
}
