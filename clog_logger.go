package libclog

import (
	"fmt"
	"log/syslog"
	"net/http"
	"os"
	"strconv"
	"time"
)

type LevelEnum uint8

const (
	LogSilent  LevelEnum = iota * 4 // Highest priority
	LogFatal                        // Critical conditions (e.g. crash)
	LogError                        // Error conditions (e.g. failed request)
	LogWarning                      // Nothing has necessarily failed yet, but action may be needed to prevent failure
	LogDone                         // Something noteworthy finished executing
	LogNotice                       // A normal but significant event that may be worth recording
	LogInfo                         // Routine status information with no problem indicated
	LogDebug                        // Detailed diagnostic information intended for troubleshooting
	LogTrace                        // Detailed execution flow with diagnostic information. NEVER PRINTS TO SYSLOG (may expose secret information)
)

func (level LevelEnum) String() string {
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

// [AnsiColor] sequence associated with the level.
func (level LevelEnum) AnsiColor() string {
	switch level {
	case LogFatal:
		return AnsiColor(ColorRed)
	case LogError:
		return AnsiColor(ColorBrightRed)
	case LogWarning:
		return AnsiColor(ColorBrightYellow)
	case LogDone:
		return AnsiColor(ColorBrightGreen)
	case LogNotice:
		return AnsiColor(ColorBrightBlue)
	case LogInfo:
		return AnsiColor(ColorBrightCyan)
	default:
		return AnsiColor(ColorWhite)
	}
}

type OutputModeEnum uint8

const (
	// Do not insert any ANSI escape sequences
	OutputPlain OutputModeEnum = iota
	// Use ANSI escape sequences for colored output
	OutputColored
	// Use ANSI escape sequences if the output is a terminal that supports ANSI
	OutputAuto
)

// Refer to [NewLogger]
type Logger struct {
	syslogWriter   *syslog.Writer
	level          LevelEnum
	name           string
	printer        *Printer
	printTimestamp bool
}

// NewLogger creates a new logger with default settings.
func NewLogger(name string, out *os.File) *Logger {
	return &Logger{
		syslogWriter:   nil,
		level:          LogError,
		name:           name,
		printer:        NewPrinter(out, OutputAuto),
		printTimestamp: true,
	}
}

// Duplicate messages into [syslog.Writer].
func (logger *Logger) UseSyslog() error {
	syslogWriter, err := syslog.New(syslog.LOG_INFO, logger.name)
	logger.syslogWriter = syslogWriter
	return err
}

// SetLevel changes the desired level of printed messages.
func (logger *Logger) SetLevel(level LevelEnum) *Logger {
	logger.level = level
	return logger
}

// SetOutputMode changes the output color mode.
func (logger *Logger) SetOutputMode(mode OutputModeEnum) *Logger {
	logger.printer.SetOutputMode(mode)
	return logger
}

// SetOutputFile changes the output file (could be [os.Stdout] or similar).
func (logger *Logger) SetOutputFile(file *os.File) *Logger {
	logger.printer.file = file
	return logger
}

func (logger *Logger) WithoutTimestamp() *Logger {
	logger.printTimestamp = false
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

func (logger *Logger) genericLog(level LevelEnum, format string, args []any) (err error) {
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
			if err != nil {
				return err
			}
		}
		if level == LogDebug && logger.printer.supportsColoredOutput() {
			message = AnsiColor(ColorBrightBlack) + message + AnsiReset
		}
		err = logger.write(level, message)
	}
	return err
}

// Logs an HTTP request regardless of log level.
// Never prints to syslog.
func (logger *Logger) HttpRequest(
	request *http.Request,
	requestStart time.Time,
	responseCode int,
) error {
	return logger.printer.
		Lock().
		Colored(ColorBrightWhite, logger.name).
		Colored(ColorBrightBlack, time.Now().Format(" 2006/01/02 15:04:05 ")).
		Coloredf(httpStatusCodeColor(responseCode), "%6d ", responseCode).
		Coloredf(ColorBrightBlack, "| %-6s | ", time.Since(requestStart).Round(100*time.Millisecond)).
		Writef("%s %q\n", request.Method, request.URL).
		Unlock().
		ErrorsJoined()
}

func (logger *Logger) write(level LevelEnum, message string) error {
	logger.printer.Lock()
	if logger.name != "" {
		logger.printer.Coloredf(ColorBrightWhite, "%s ", logger.name)
	}
	if logger.printTimestamp {
		logger.printer.Colored(ColorBrightBlack, time.Now().Format("2006/01/02 15:04:05 "))
	}
	return logger.printer.Styledf(level.AnsiColor(), "% 6s", level.String()).
		Colored(ColorBrightBlack, " | ").
		Writeln(message).
		Unlock().
		ErrorsJoined()
}

func (logger *Logger) shouldPrint(level LevelEnum) bool {
	return logger.level >= level
}
