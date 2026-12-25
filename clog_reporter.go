package libclog

import (
	"io"
	"os"
	"strings"
)

type ReportLevel uint8

const (
	ReportNothing ReportLevel = iota * 4
	ReportError
	ReportWarning
	ReportDone
	ReportInfo
	ReportDebug
)

func (level ReportLevel) String() string {
	switch level {
	case ReportError:
		return "ERROR"
	case ReportWarning:
		return "WARN"
	case ReportDone:
		return "DONE"
	default:
		return ""
	}
}

func (level ReportLevel) FgAnsi() AnsiSequence {
	switch level {
	case ReportError:
		return FgBrightRed
	case ReportWarning:
		return FgBrightYellow
	case ReportDone:
		return FgBrightGreen
	case ReportInfo:
		return FgBrightCyan
	default:
		return FgWhite
	}
}

// ————————————————————————————————

type Reporter struct {
	level   ReportLevel
	printer *Printer
}

func NewReporter(writer io.Writer, level ReportLevel) *Reporter {
	return &Reporter{
		level:   level,
		printer: NewPrinter(writer),
	}
}

func NewReporterDetect(output *os.File, level ReportLevel) *Reporter {
	return NewReporter(output, level).UseAnsiDetect(output)
}

func (reporter *Reporter) UseAnsi(value bool) *Reporter {
	reporter.printer.UseAnsi(value)
	return reporter
}

func (reporter *Reporter) UseAnsiDetect(file *os.File) *Reporter {
	reporter.printer.UseAnsiDetect(file)
	return reporter
}

func (reporter *Reporter) UseLevel(level ReportLevel) *Reporter {
	reporter.level = level
	return reporter
}

func (reporter Reporter) Error(nesting uint8, format string, args ...any) {
	reporter.print(nesting, ReportError, format, args)
}

func (reporter Reporter) Warn(nesting uint8, format string, args ...any) {
	reporter.print(nesting, ReportWarning, format, args)
}

func (reporter Reporter) Done(nesting uint8, format string, args ...any) {
	reporter.print(nesting, ReportDone, format, args)
}

func (reporter Reporter) Info(nesting uint8, format string, args ...any) {
	reporter.print(nesting, ReportInfo, format, args)
}

func (reporter Reporter) Debug(nesting uint8, format string, args ...any) {
	reporter.print(nesting, ReportDebug, format, args)
}

func (reporter *Reporter) print(nesting uint8, level ReportLevel, format string, args []any) {
	if reporter.shouldPrint(level) {
		reporter.printer.Lock()

		switch nesting {
		case 0:
			reporter.printer.StyledString(FgBrightBlue, "=> ")
		case 1:
			reporter.printer.StyledString(FgBrightGreen, "   -> ")
		default:
			reporter.printer.Styledf(FgBrightCyan, "%s>> ", strings.Repeat("  ", int(nesting)*2-1))
		}

		if lvl := level.String(); lvl != "" {
			reporter.printer.
				StyledString(FgBrightBlack, "[").
				Styledf(level.FgAnsi(), "% 5s", level.String()).
				StyledString(FgBrightBlack, "] ")
		}

		if level == ReportDebug {
			format = string(FgBrightBlack) + format + string(AnsiReset)
		}
		reporter.printer.
			Writef(format, args...).
			Write([]byte("\n")).
			Unlock()
	}
}

func (reporter *Reporter) shouldPrint(level ReportLevel) bool {
	return reporter.level >= level
}
