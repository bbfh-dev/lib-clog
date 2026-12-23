package libclog

type AnsiSequence string

const (
	AnsiReset AnsiSequence = "\x1b[0m"

	BgBlack   AnsiSequence = "\x1b[40m"
	BgRed     AnsiSequence = "\x1b[41m"
	BgGreen   AnsiSequence = "\x1b[42m"
	BgYellow  AnsiSequence = "\x1b[43m"
	BgBlue    AnsiSequence = "\x1b[44m"
	BgMagenta AnsiSequence = "\x1b[45m"
	BgCyan    AnsiSequence = "\x1b[46m"
	BgWhite   AnsiSequence = "\x1b[47m"

	BgBrightBlack   AnsiSequence = "\x1b[100m"
	BgBrightRed     AnsiSequence = "\x1b[101m"
	BgBrightGreen   AnsiSequence = "\x1b[102m"
	BgBrightYellow  AnsiSequence = "\x1b[103m"
	BgBrightBlue    AnsiSequence = "\x1b[104m"
	BgBrightMagenta AnsiSequence = "\x1b[105m"
	BgBrightCyan    AnsiSequence = "\x1b[106m"
	BgBrightWhite   AnsiSequence = "\x1b[107m"

	FgBlack   AnsiSequence = "\x1b[30m"
	FgRed     AnsiSequence = "\x1b[31m"
	FgGreen   AnsiSequence = "\x1b[32m"
	FgYellow  AnsiSequence = "\x1b[33m"
	FgBlue    AnsiSequence = "\x1b[34m"
	FgMagenta AnsiSequence = "\x1b[35m"
	FgCyan    AnsiSequence = "\x1b[36m"
	FgWhite   AnsiSequence = "\x1b[37m"

	FgBrightBlack   AnsiSequence = "\x1b[90m"
	FgBrightRed     AnsiSequence = "\x1b[91m"
	FgBrightGreen   AnsiSequence = "\x1b[92m"
	FgBrightYellow  AnsiSequence = "\x1b[93m"
	FgBrightBlue    AnsiSequence = "\x1b[94m"
	FgBrightMagenta AnsiSequence = "\x1b[95m"
	FgBrightCyan    AnsiSequence = "\x1b[96m"
	FgBrightWhite   AnsiSequence = "\x1b[97m"
)

type OutputMode uint8

const (
	// Use ANSI escape sequences if the output is a terminal that supports ANSI
	OutputDetect OutputMode = iota
	// Use ANSI escape sequences for formatted output
	OutputRich
	// Do not insert any ANSI escape sequences
	OutputPlain
)

func httpStatusCodeFg(code int) AnsiSequence {
	if code >= 500 {
		return FgBrightRed
	}
	if code >= 400 {
		return FgBrightYellow
	}
	if code >= 300 {
		return FgBrightBlue
	}
	if code >= 200 {
		return FgBrightGreen
	}
	return FgBrightWhite
}

func Paint(ansi AnsiSequence, text string) string {
	return string(ansi) + text + string(AnsiReset)
}
