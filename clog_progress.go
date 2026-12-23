package libclog

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
)

type ProgressBar struct {
	Label          string
	Width          uint8
	writer         io.Writer
	expectedLength uint64
	currentLength  uint64
	startTime      time.Time
	mutex          sync.Mutex
}

func NewProgress(label string, width uint8, writer io.Writer, expectedLength uint64) *ProgressBar {
	if label != "" {
		label += " "
	}
	return &ProgressBar{
		Label:          label,
		Width:          width,
		writer:         writer,
		expectedLength: expectedLength,
		startTime:      time.Now(),
	}
}

// ————————————————————————————————

func (progress *ProgressBar) Write(data []byte) (int, error) {
	progress.Add(uint64(len(data)))
	return len(data), nil
}

func (progress *ProgressBar) Add(length uint64) {
	progress.mutex.Lock()
	defer progress.mutex.Unlock()

	progress.currentLength += length
	progress.render()
}

func (progress *ProgressBar) Finish() {
	progress.mutex.Lock()
	defer progress.mutex.Unlock()

	progress.render()
	fmt.Fprintln(progress.writer, AnsiReset)
}

func (progress *ProgressBar) CurrentLength() uint64 {
	return progress.currentLength
}

// ————————————————————————————————

func (progress *ProgressBar) render() {
	elapsed := time.Since(progress.startTime).Seconds()
	speed := float64(progress.currentLength) / elapsed

	var color AnsiSequence
	if speed >= 1024*1024 {
		color = FgBrightGreen
	} else if speed >= 1024 {
		color = FgBrightYellow
	} else {
		color = FgBrightRed
	}

	if progress.expectedLength > 0 {
		percentage := float64(progress.currentLength) / float64(progress.expectedLength) * 100
		filledLength := min(int(percentage/2), int(progress.Width))

		fmt.Fprintf(progress.writer, "\r=> %s%s%s[%s%s%s%s] %.1f%%%s (%s/s)",
			FgBrightWhite,
			progress.Label,
			FgBrightBlack,
			color,
			strings.Repeat("#", filledLength),
			FgBrightBlack,
			strings.Repeat("-", int(progress.Width)-filledLength),
			percentage,
			FgBrightBlack,
			formatBytes(speed),
		)
	} else {
		bytes := formatBytes(float64(progress.currentLength))
		fmt.Fprintf(progress.writer, "\r=> %s%s%s[%s%s%s%s] ?%% (%s/s)",
			FgBrightWhite,
			progress.Label,
			FgBrightBlack,
			strings.Repeat(".", int(progress.Width)-len(bytes)),
			color,
			bytes,
			FgBrightBlack,
			formatBytes(speed),
		)
	}
}

func formatBytes(bytes float64) string {
	units := []string{"B", "KiB", "MiB", "GiB", "TiB"}

	for _, unit := range units {
		if bytes < 1024 {
			return fmt.Sprintf("%.1f %s", bytes, unit)
		}
		bytes /= 1024
	}

	return fmt.Sprintf("%.1f PB", bytes)
}
