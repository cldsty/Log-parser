package logging

import (
	"bytes"
	"strings"
	"testing"
)

func TestNewLoggerWithWriterUsesJSON(t *testing.T) {
	var buffer bytes.Buffer
	logger := NewLoggerWithWriter("debug", &buffer)

	logger.Info("test event", "answer", 42)

	output := buffer.String()
	if !strings.Contains(output, `"msg":"test event"`) {
		t.Fatalf("expected JSON log message, got %s", output)
	}
	if !strings.Contains(output, `"answer":42`) {
		t.Fatalf("expected structured field answer, got %s", output)
	}
}

func TestNewLoggerWithWriterRespectsLevel(t *testing.T) {
	var buffer bytes.Buffer
	logger := NewLoggerWithWriter("info", &buffer)

	logger.Debug("debug event")
	logger.Info("info event")

	output := buffer.String()
	if strings.Contains(output, "debug event") {
		t.Fatalf("did not expect debug event at info level, got %s", output)
	}
	if !strings.Contains(output, "info event") {
		t.Fatalf("expected info event, got %s", output)
	}
}
