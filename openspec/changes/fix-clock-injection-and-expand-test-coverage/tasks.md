## 1. Fix clock injection in supervisor

- [x] 1.1 Add `now func() time.Time` field to `timedCtrl` struct in `internal/supervisor/supervisor.go`
- [x] 1.2 Pass the resolved `now` function when constructing `timedCtrl` in `Run()` (~line 56)
- [x] 1.3 Replace `time.Now()` with `t.now()` in `timedCtrl.Resolve()` (~line 147)
- [x] 1.4 Replace `time.Since(start)` with `now().Sub(start)` in `recoverNow()` (~line 66)
- [x] 1.5 Verify existing tests still pass: `go test ./internal/supervisor/...`

## 2. Add supervisor metrics tests

- [x] 2.1 Add `TestRecoveryUpdatesMetrics` to `internal/supervisor/supervisor_test.go` — inject real `*metrics.Stats` and fake clock via `Deps`, trigger recovery via stale handshake, assert `LastRecoveryDuration() > 0`, `Resolves() > 0`, `TunnelUpSince() > 0`
- [x] 2.2 Add `TestProbeRecordsRTT` to `internal/supervisor/supervisor_test.go` — inject `fakePinger` returning non-zero RTT, inject `*metrics.Stats`, assert `ProbeRTT() > 0`
- [x] 2.3 Verify all supervisor tests pass: `go test ./internal/supervisor/...`

## 3. Add error-path tests for recovery

- [x] 3.1 Extend `fakeCtrl` in `internal/recovery/recovery_test.go` with `resolveErr error` and `reconnectErr error` fields, wire them into `Resolve()` and `Reconnect()` return values
- [x] 3.2 Add `TestRecoverWithResolveErrors` — set `resolveErr = errors.New("dns fail")`, verify recovery still succeeds when handshake eventually appears, verify `OnAttempt` callback receives the error
- [x] 3.3 Add `TestRecoverAllErrors` — both errors non-nil, no handshake recovery, verify `Recover()` returns false and attempt counts are correct
- [x] 3.4 Extend `fakeCtrl` in `internal/supervisor/supervisor_test.go` with same error fields, add `TestSupervisorRecoveryWithCtrlErrors` verifying the supervisor logs errors but continues operating
- [x] 3.5 Verify all tests pass: `go test ./internal/recovery/... ./internal/supervisor/...`

## 4. Final verification

- [x] 4.1 Run full test suite: `go test ./... -count=1`
- [x] 4.2 Run `go vet ./...`
- [ ] 4.3 Run `golangci-lint run` — skipped: not installed locally
- [x] 4.4 Verify supervisor coverage improved: `go test ./internal/supervisor/... -cover` → 89.4% (was 68.2%)
