package logger

import (
	"encoding/json"
	"testing"
	"time"

	"go.uber.org/zap/zapcore"
)

func TestProductionEncoderTimestamp(t *testing.T) {
	entryTime := time.Date(2022, time.May, 19, 18, 41, 25, 166340800, time.UTC)
	buf, err := newProductionEncoder().EncodeEntry(zapcore.Entry{
		Level:   zapcore.InfoLevel,
		Time:    entryTime,
		Message: "timestamp format test",
	}, nil)
	if err != nil {
		t.Fatalf("encode entry: %v", err)
	}
	defer buf.Free()

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("unmarshal log entry: %v", err)
	}

	ts, ok := entry["ts"].(string)
	if !ok {
		t.Fatalf("ts = %v (%T), want RFC3339 string", entry["ts"], entry["ts"])
	}
	parsed, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil {
		t.Fatalf("ts %q is not RFC3339: %v", ts, err)
	}
	if !parsed.Equal(entryTime) {
		t.Fatalf("ts %q does not match entry time %v", ts, entryTime)
	}
}
