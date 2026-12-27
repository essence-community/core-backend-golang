package db

import (
	"context"
	"share"
	"testing"
	"time"
)

func TestQueryTimeoutFrom(t *testing.T) {
	if got := queryTimeoutFrom(nil); got != 0 {
		t.Fatalf("nil: %v", got)
	}

	missing := share.NewConfig()
	if got := queryTimeoutFrom(missing); got != 0 {
		t.Fatalf("missing: %v", got)
	}

	blank := share.NewConfig()
	blank.Set("queryTimeout", "")
	if got := queryTimeoutFrom(blank); got != 0 {
		t.Fatalf("empty: %v", got)
	}

	zero := share.NewConfig()
	zero.Set("queryTimeout", 0)
	if got := queryTimeoutFrom(zero); got != 0 {
		t.Fatalf("zero: %v", got)
	}

	neg := share.NewConfig()
	neg.Set("queryTimeout", -1)
	if got := queryTimeoutFrom(neg); got != 0 {
		t.Fatalf("negative: %v", got)
	}

	set := share.NewConfig()
	set.Set("queryTimeout", 3)
	if got := queryTimeoutFrom(set); got != 3*time.Second {
		t.Fatalf("set: %v", got)
	}

	numStr := share.NewConfig()
	numStr.Set("queryTimeout", "5")
	if got := queryTimeoutFrom(numStr); got != 5*time.Second {
		t.Fatalf("numeric string: %v", got)
	}

	hour := share.NewConfig()
	hour.Set("queryTimeout", "1h")
	if got := queryTimeoutFrom(hour); got != time.Hour {
		t.Fatalf("1h: %v", got)
	}

	ms := share.NewConfig()
	ms.Set("queryTimeout", " 500ms ")
	if got := queryTimeoutFrom(ms); got != 500*time.Millisecond {
		t.Fatalf("500ms: %v", got)
	}

	bad := share.NewConfig()
	bad.Set("queryTimeout", "later")
	if got := queryTimeoutFrom(bad); got != 0 {
		t.Fatalf("invalid: %v", got)
	}
}

func TestWithQueryTimeout(t *testing.T) {
	base := context.Background()

	ctx, cancel := withQueryTimeout(base, 0)
	defer cancel()
	if ctx != base {
		t.Fatal("zero wrapped")
	}
	if _, ok := ctx.Deadline(); ok {
		t.Fatal("zero deadline")
	}

	ctx, cancel = withQueryTimeout(base, 2*time.Second)
	defer cancel()
	deadline, ok := ctx.Deadline()
	if !ok {
		t.Fatal("no deadline")
	}
	remain := time.Until(deadline)
	if remain <= 0 || remain > 2*time.Second {
		t.Fatalf("deadline %v", remain)
	}
}
