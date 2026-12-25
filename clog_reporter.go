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
	depth   uint8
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

func (reporter *Reporter) EnterScope() *Reporter {
	reporter.depth++
	return reporter
}

func (reporter *Reporter) LeaveScope() *Reporter {
	if reporter.depth == 0 {
		reporter.Error("(BUG) Called libclog.*Reporter.LeaveScope() when depth is 0")
	} else {
		reporter.depth--
	}
	return reporter
}

func (reporter Reporter) Error(format string, args ...any) {
	reporter.print(ReportError, format, args)
}

func (reporter Reporter) Warn(format string, args ...any) {
	reporter.print(ReportWarning, format, args)
}

func (reporter Reporter) Done(format string, args ...any) {
	reporter.print(ReportDone, format, args)
}

func (reporter Reporter) Info(format string, args ...any) {
	reporter.print(ReportInfo, format, args)
}

func (reporter Reporter) Debug(format string, args ...any) {
	reporter.print(ReportDebug, format, args)
}

func (reporter *Reporter) print(level ReportLevel, format string, args []any) {
	if reporter.shouldPrint(level) {
		reporter.printer.Lock()

		switch reporter.depth {
		case 0:
			reporter.printer.StyledString(FgBrightBlue, "=> ")
		case 1:
			reporter.printer.StyledString(FgBrightGreen, "   -> ")
		default:
			indent := int(reporter.depth)*2 - 1
			reporter.printer.Styledf(FgBrightCyan, "%s>> ", strings.Repeat("  ", indent))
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
