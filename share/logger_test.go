package share

import (
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func TestParseLogLevel(t *testing.T) {
	if parseLogLevel("TRACE") != TraceLevel {
		t.Fatal("trace")
	}
	if parseLogLevel("debug") != zap.DebugLevel {
		t.Fatal("debug")
	}
	if parseLogLevel("bogus") != zapcore.InfoLevel {
		t.Fatal("bogus")
	}
	if parseLogLevel("WARNING") != zap.WarnLevel {
		t.Fatal("warning")
	}
	logger := LoggerWithLevel(zap.NewNop(), "DEBUG")
	if logger.Level() != zap.DebugLevel {
		t.Fatalf("level %s", logger.Level())
	}
	if LoggerWithLevel(zap.NewNop(), "NOTSET").Level() != zap.NewNop().Level() {
		t.Fatal("notset")
	}
}
