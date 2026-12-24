package libclog

import (
	"fmt"
	"io"
	"os"
	"sync"

	"github.com/mattn/go-isatty"
)

type Printer struct {
	writer  io.Writer
	mode    OutputMode
	mutex   sync.Mutex
	useAnsi bool
}

func NewPrinterDetect(output *os.File) *Printer {
	return NewPrinter(output).UseAnsiDetect(output)
}

func NewPrinter(writer io.Writer) *Printer {
	return &Printer{
		writer:  writer,
		mode:    OutputPlain,
		mutex:   sync.Mutex{},
		useAnsi: false,
	}
}

// ————————————————————————————————

func (printer *Printer) UseAnsi(value bool) *Printer {
	if value {
		printer.mode = OutputRich
	} else {
		printer.mode = OutputPlain
	}
	printer.useAnsi = true
	return printer
}

func (printer *Printer) UseAnsiDetect(file *os.File) *Printer {
	printer.mode = OutputDetect
	printer.useAnsi = os.Getenv("TERM") != "dumb" &&
		(isatty.IsTerminal(file.Fd()) || isatty.IsCygwinTerminal(file.Fd()))
	return printer
}

// ————————————————————————————————

func (printer *Printer) Lock() *Printer {
	printer.mutex.Lock()
	return printer
}

func (printer *Printer) Unlock() *Printer {
	printer.mutex.Unlock()
	return printer
}

// ————————————————————————————————

func (printer *Printer) Writeln(text string) *Printer {
	return printer.Write(append([]byte(text), '\n'))
}

func (printer *Printer) WriteString(text string) *Printer {
	return printer.Write([]byte(text))
}

func (printer *Printer) WriteAnsi(ansi AnsiSequence) *Printer {
	if printer.useAnsi {
		printer.writer.Write([]byte(ansi))
	}
	return printer
}

func (printer *Printer) Writef(format string, args ...any) *Printer {
	fmt.Fprintf(printer.writer, format, args...)
	return printer
}

func (printer *Printer) Write(data []byte) *Printer {
	printer.writer.Write(data)
	return printer
}

// ————————————————————————————————

func (printer *Printer) Styledln(ansi AnsiSequence, text string) *Printer {
	return printer.Styled(ansi, append([]byte(text), '\n'))
}

func (printer *Printer) StyledString(ansi AnsiSequence, text string) *Printer {
	return printer.Styled(ansi, []byte(text))
}

func (printer *Printer) Styledf(ansi AnsiSequence, format string, args ...any) *Printer {
	return printer.
		WriteAnsi(ansi).
		Writef(format, args...).
		WriteAnsi(AnsiReset)
}

func (printer *Printer) Styled(ansi AnsiSequence, data []byte) *Printer {
	return printer.
		WriteAnsi(ansi).
		Write(data).
		WriteAnsi(AnsiReset)
}
