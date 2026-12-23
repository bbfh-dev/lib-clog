package libclog_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	libclog "codeberg.org/bbfh/lib-clog"
)

func TestProgressDownload(t *testing.T) {
	content := strings.Repeat("download test data ", 1024)

	server := httptest.NewServer(
		http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			data := []byte(content)

			for len(data) > 0 {
				chunkLength := min(len(data), 1024)

				_, err := writer.Write(data[:chunkLength])
				if err != nil {
					return
				}

				data = data[chunkLength:]

				if os.Getenv("THROTTLE") == "1" {
					writer.(http.Flusher).Flush()
					time.Sleep(100 * time.Millisecond)
				}
			}
		}),
	)
	defer server.Close()

	response, err := http.Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()

	var output bytes.Buffer
	progress := libclog.NewProgress(
		libclog.Paint(libclog.FgBrightBlue, server.URL),
		50,
		io.MultiWriter(&output, os.Stdout),
		uint64(len(content)),
	)

	file, err := os.Create(filepath.Join(t.TempDir(), "download.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	_, err = io.Copy(io.MultiWriter(file, progress), response.Body)
	if err != nil {
		t.Fatal(err)
	}

	progress.Finish()

	if !strings.Contains(output.String(), "100.0%") {
		t.Errorf("expected 100%% progress, got: %s", output.String())
	}

	fileContent, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatal(err)
	}

	if string(fileContent) != content {
		t.Error("downloaded file content does not match")
	}
}

func TestProgressCopyFile(t *testing.T) {
	content := strings.Repeat("copy test data ", 1024)
	directory := t.TempDir()

	sourcePath := filepath.Join(directory, "source.txt")
	destinationPath := filepath.Join(directory, "destination.txt")

	if err := os.WriteFile(sourcePath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	source, err := os.Open(sourcePath)
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()

	destination, err := os.Create(destinationPath)
	if err != nil {
		t.Fatal(err)
	}
	defer destination.Close()

	var output bytes.Buffer
	progress := libclog.NewProgress("Downloading", 50, &output, uint64(len(content)))

	_, err = io.Copy(io.MultiWriter(destination, progress), source)
	if err != nil {
		t.Fatal(err)
	}

	progress.Finish()

	if !strings.Contains(output.String(), "100.0%") {
		t.Errorf("expected 100%% progress, got: %s", output.String())
	}

	copiedContent, err := os.ReadFile(destinationPath)
	if err != nil {
		t.Fatal(err)
	}

	if string(copiedContent) != content {
		t.Error("copied file content does not match")
	}
}

func TestProgressUnknownLength(t *testing.T) {
	content := strings.Repeat("unknown length ", 1024)

	var output bytes.Buffer
	progress := libclog.NewProgress("Unknown length", 50, io.MultiWriter(&output, os.Stdout), 0)

	_, err := io.Copy(progress, strings.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}

	progress.Finish()

	if !strings.Contains(output.String(), "KiB") {
		t.Errorf("expected byte count in output, got: %s", output.String())
	}

	if strings.Contains(output.String(), "%") {
		t.Errorf("unexpected percentage for unknown length: %s", output.String())
	}
}

func TestProgressWrite(t *testing.T) {
	var output bytes.Buffer
	progress := libclog.NewProgress("", 50, io.MultiWriter(&output, os.Stdout), 5)
	defer progress.Finish()

	written, err := progress.Write([]byte("hello"))
	if err != nil {
		t.Fatal(err)
	}

	if written != 5 {
		t.Errorf("expected 5 bytes written, got %d", written)
	}

	if progress.CurrentLength() != 5 {
		t.Errorf("expected current length 5, got %d", progress.CurrentLength())
	}
}
