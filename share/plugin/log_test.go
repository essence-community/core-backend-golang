package plugin

import (
	"testing"

	"go.uber.org/zap"
)

func TestDebugRequestNilSafe(t *testing.T) {
	zap.ReplaceGlobals(zap.NewNop())
	DebugInit("essence", false)
	DebugPlugin("essence", "Init")
	DebugRequest(nil, "essence", "InitContext")
	ctx := NewContext()
	DebugRequest(&ctx, "essence", "InitContext")
	ctx.Logger = nil
	DebugRequest(&ctx, "essence", "InitContext")
}
