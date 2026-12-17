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
}
