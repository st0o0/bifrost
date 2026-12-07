## Why

The supervisor's `timedCtrl` wrapper and `recoverNow` function use `time.Now()` directly instead of the injected clock (`d.Now`), making duration measurements non-deterministic in tests. Combined with every supervisor test passing `Stats: nil`, the entire metrics-instrumented code path is untested (supervisor coverage sits at 68.2%). Both `fakeCtrl` implementations also never return errors, leaving recovery error-path behavior unverified.

## What Changes

- **Fix clock injection inconsistency** in `timedCtrl.Resolve` and `recoverNow` to use the injected `d.Now` clock, matching the rest of `supervisor.Run`.
- **Add supervisor metrics tests** that inject a real `*metrics.Stats` and a fake clock to exercise the `timedCtrl`, `OnResolve` callback, `SetRecoveryStart`/`SetLastRecoveryDuration`, `SetTunnelUpSince`, and probe RTT recording paths.
- **Add error-path tests** for recovery and supervisor by extending `fakeCtrl` to support configurable `resolveErr`/`reconnectErr`, then verifying recovery succeeds despite transient errors and fails correctly when recovery is impossible.

## Non-goals

- Increasing `cmd/bifrost` coverage — `healthy()` is already tested; the remaining code is Linux-only Netlink glue that belongs in e2e tests.
- Changing any recovery or supervisor runtime behavior — all production code changes are limited to the clock injection fix, which is a behavioral no-op.

## Capabilities

### New Capabilities

_None — this change adds no new user-facing capabilities._

### Modified Capabilities

- `recovery-observability`: The clock injection fix ensures duration metrics (`LastRecoveryDuration`, `LastResolveDuration`) are measured consistently via the injected clock rather than a mix of injected and real clocks.

## Impact

- **Code:** `internal/supervisor/supervisor.go` (~10 lines changed), `internal/supervisor/supervisor_test.go` (~80 lines added), `internal/recovery/recovery_test.go` (~60 lines added)
- **APIs:** None
- **Dependencies:** None
- **Risk:** Low — the production code change is a clock-source swap that defaults to `time.Now` when unset
