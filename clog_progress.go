package libclog

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type ProgressBar struct {
	writer         io.Writer
	expectedLength uint64
	currentLength  uint64
	startTime      time.Time
	mutex          sync.Mutex
}

func NewDownloadProgress(resp *http.Response) *ProgressBar {
	return NewProgress(os.Stdout, uint64(resp.ContentLength))
}

func NewProgress(writer io.Writer, expectedLength uint64) *ProgressBar {
	return &ProgressBar{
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
	fmt.Fprintln(progress.writer)
}

func (progress *ProgressBar) CurrentLength() uint64 {
	return progress.currentLength
}

// ————————————————————————————————

func (progress *ProgressBar) render() {
	elapsed := time.Since(progress.startTime).Seconds()
	speed := float64(progress.currentLength) / elapsed

	if progress.expectedLength > 0 {
		percentage := float64(progress.currentLength) / float64(progress.expectedLength) * 100
		filledLength := min(int(percentage/2), 50)

		fmt.Fprintf(progress.writer, "\r[%s%s] %.1f%% | %s/s",
			strings.Repeat("#", filledLength),
			strings.Repeat("-", 50-filledLength),
			percentage,
			formatBytes(speed),
		)
	} else {
		fmt.Fprintf(progress.writer, "\r[?%16s] | %s/s",
			formatBytes(float64(progress.currentLength)),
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
