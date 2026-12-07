package recovery

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestBackoff(t *testing.T) {
	t.Parallel()
	base := 5 * time.Second
	for _, c := range []struct {
		n    int
		want time.Duration
	}{
		{1, 5 * time.Second}, {2, 10 * time.Second}, {3, 20 * time.Second}, {5, 60 * time.Second},
	} {
		if got := Backoff(c.n, base); got != c.want {
			t.Errorf("Backoff(%d) = %s, want %s", c.n, got, c.want)
		}
	}
}

// fakeCtrl reports a new handshake after N resolve or reconnect calls.
type fakeCtrl struct {
	hs                     time.Time
	resolveN, reconnectN   int
	resolveAt, reconnectAt int
	resolveErr             error
	reconnectErr           error
}

func (f *fakeCtrl) NewestHandshake() time.Time { return f.hs }
func (f *fakeCtrl) Resolve() error {
	f.resolveN++
	if f.resolveErr != nil {
		return f.resolveErr
	}
	if f.resolveAt > 0 && f.resolveN >= f.resolveAt {
		f.hs = time.Now()
	}
	return nil
}
func (f *fakeCtrl) Reconnect() error {
	f.reconnectN++
	if f.reconnectErr != nil {
		return f.reconnectErr
	}
	if f.reconnectAt > 0 && f.reconnectN >= f.reconnectAt {
		f.hs = time.Now()
	}
	return nil
}

func opts() Options {
	return Options{
		Resolve: true, ResolveRetries: 3, ResolveBackoff: time.Second,
		Reconnect: true, ReconnectRetries: 3, ReconnectBackoff: time.Second,
		Sleep: func(context.Context, time.Duration) {}, // no real waiting
	}
}

func TestRecoverViaResolve(t *testing.T) {
	t.Parallel()
	f := &fakeCtrl{resolveAt: 2}
	if !Recover(context.Background(), f, opts()) {
		t.Fatal("expected recovery via resolve")
	}
	if f.reconnectN != 0 {
		t.Errorf("reconnect ran %d times, expected 0", f.reconnectN)
	}
}

func TestRecoverViaReconnect(t *testing.T) {
	t.Parallel()
	f := &fakeCtrl{reconnectAt: 2}
	if !Recover(context.Background(), f, opts()) {
		t.Fatal("expected recovery via reconnect")
	}
	if f.resolveN != 3 {
		t.Errorf("resolve ran %d times, expected 3 (exhausted first)", f.resolveN)
	}
}

func TestRecoverExhausted(t *testing.T) {
	t.Parallel()
	f := &fakeCtrl{} // never recovers
	if Recover(context.Background(), f, opts()) {
		t.Fatal("expected failure")
	}
}

func TestRecoverCallbacks(t *testing.T) {
	t.Parallel()
	var resolveCount, reconnectCount int
	f := &fakeCtrl{reconnectAt: 1}
	o := opts()
	o.OnResolve = func() { resolveCount++ }
	o.OnReconnect = func() { reconnectCount++ }
	if !Recover(context.Background(), f, o) {
		t.Fatal("expected recovery")
	}
	if resolveCount != o.ResolveRetries {
		t.Errorf("OnResolve called %d times, want %d", resolveCount, o.ResolveRetries)
	}
	if reconnectCount != 1 {
		t.Errorf("OnReconnect called %d times, want 1", reconnectCount)
	}
}

func TestRecoverContextCancelled(t *testing.T) {
	t.Parallel()
	f := &fakeCtrl{} // never recovers
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if Recover(ctx, f, opts()) {
		t.Fatal("expected failure")
	}
	if f.resolveN+f.reconnectN > 1 {
		t.Errorf("attempts = %d, want <= 1 (abort almost immediately)", f.resolveN+f.reconnectN)
	}
}

func TestRecoverWithResolveErrors(t *testing.T) {
	t.Parallel()
	f := &fakeCtrl{
		resolveErr:  errors.New("dns fail"),
		reconnectAt: 1,
	}
	var attemptErrors []error
	o := opts()
	o.OnAttempt = func(_ string, _ int, err error) {
		attemptErrors = append(attemptErrors, err)
	}
	if !Recover(context.Background(), f, o) {
		t.Fatal("expected recovery via reconnect after resolve errors")
	}
	if f.resolveN != o.ResolveRetries {
		t.Errorf("resolveN = %d, want %d (all retries exhausted)", f.resolveN, o.ResolveRetries)
	}
	if f.reconnectN == 0 {
		t.Error("reconnectN = 0, want > 0 (escalation)")
	}
	var hasError bool
	for _, err := range attemptErrors {
		if err != nil {
			hasError = true
			break
		}
	}
	if !hasError {
		t.Error("OnAttempt never received a non-nil error")
	}
}

func TestRecoverAllErrors(t *testing.T) {
	t.Parallel()
	f := &fakeCtrl{
		resolveErr:   errors.New("dns fail"),
		reconnectErr: errors.New("interface down"),
	}
	if Recover(context.Background(), f, opts()) {
		t.Fatal("expected failure when all actions error")
	}
	if f.resolveN != opts().ResolveRetries {
		t.Errorf("resolveN = %d, want %d", f.resolveN, opts().ResolveRetries)
	}
	if f.reconnectN != opts().ReconnectRetries {
		t.Errorf("reconnectN = %d, want %d", f.reconnectN, opts().ReconnectRetries)
	}
}
