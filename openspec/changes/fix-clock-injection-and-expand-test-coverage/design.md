## Context

The supervisor package already supports clock injection via `Deps.Now` (defaults to `time.Now` when nil). However, two code paths bypass this:

1. `timedCtrl.Resolve()` calls `time.Now()` directly to measure resolve duration
2. `recoverNow()` uses `time.Since(start)` which internally calls `time.Now()`, even though `start` is obtained from the injected clock

All existing supervisor tests pass `Stats: nil` in `Deps`, so the `timedCtrl` wrapper is never constructed and the metrics-instrumented path is entirely untested. Recovery tests also use `fakeCtrl` implementations that never return errors.

## Goals / Non-Goals

**Goals:**
- Make all duration measurements in the supervisor use the injected clock consistently
- Cover the metrics-instrumented code path with deterministic tests
- Verify recovery behavior when `Resolve()`/`Reconnect()` return errors

**Non-Goals:**
- Increasing `cmd/bifrost` coverage (Linux-only Netlink glue)
- Changing runtime behavior (the clock fix is a no-op in production)
- Adding new metrics or modifying metric semantics

## Decisions

### 1. Pass clock into `timedCtrl` struct

**Choice:** Add a `now func() time.Time` field to `timedCtrl` and set it from the already-resolved `now` variable in `Run()`.

**Alternative considered:** Make `timedCtrl` read `d.Now` directly — rejected because `d.Now` can be nil (the resolution `if d.Now == nil { now = time.Now }` happens in `Run`), so `timedCtrl` would need its own nil check. Passing the resolved function is cleaner.

### 2. Replace `time.Since(start)` with `now().Sub(start)` in `recoverNow`

**Choice:** Use the closure-captured `now` variable that `Run()` already resolves.

**Rationale:** `time.Since` is sugar for `time.Now().Sub(t)`. Since `start` comes from the injected clock, the duration must also use the injected clock for consistency.

### 3. Extend `fakeCtrl` with error fields rather than a callback

**Choice:** Add `resolveErr error` and `reconnectErr error` fields to both `fakeCtrl` implementations (recovery and supervisor).

**Alternative considered:** A `func() error` callback for maximum flexibility — rejected as over-engineered for the two scenarios we need (always-error and never-error).

## Risks / Trade-offs

- **[Low] Test coupling to `metrics.Stats` internals** → Tests assert on exported getters (`LastRecoveryDuration()`, `Resolves()`, etc.) which are part of the package's public API, not implementation details.
- **[Low] Clock precision in tests** → Fake clocks return exact values, so duration assertions are deterministic. No flakiness risk from real time.
