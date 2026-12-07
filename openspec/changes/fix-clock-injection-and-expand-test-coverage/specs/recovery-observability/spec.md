## MODIFIED Requirements

### Requirement: Resolve duration gauge
The system SHALL expose a `bifrost_resolve_duration_seconds` gauge metric reporting the wall-clock duration of the most recent `Resolve()` call in seconds. Duration SHALL be measured using the supervisor's injected clock source, not the system clock directly.

#### Scenario: Resolve completed
- **WHEN** the last `Resolve()` call took 0.250 seconds as measured by the injected clock
- **THEN** `bifrost_resolve_duration_seconds` equals `0.25`

#### Scenario: No resolve yet
- **WHEN** no `Resolve()` call has occurred since process start
- **THEN** `bifrost_resolve_duration_seconds` equals `0`

#### Scenario: Resolve with injected clock
- **WHEN** the supervisor's clock is injected (e.g., for testing) and `Resolve()` completes
- **THEN** the reported duration SHALL reflect the injected clock's elapsed time, not wall-clock time

### Requirement: Recovery duration gauge
The system SHALL expose a `bifrost_recovery_duration_seconds` gauge metric reporting the wall-clock duration of the most recently completed recovery episode in seconds. The value SHALL include all retry attempts and backoff sleeps within the episode. Duration SHALL be measured using the supervisor's injected clock source.

#### Scenario: Recovery completed
- **WHEN** a recovery episode started at T and completed successfully at T+45s (injected clock)
- **THEN** `bifrost_recovery_duration_seconds` equals `45`

#### Scenario: Recovery failed
- **WHEN** a recovery episode started at T and exhausted all retries at T+120s without recovering
- **THEN** `bifrost_recovery_duration_seconds` equals `120`

#### Scenario: No recovery yet
- **WHEN** no recovery episode has occurred since process start
- **THEN** `bifrost_recovery_duration_seconds` equals `0`
