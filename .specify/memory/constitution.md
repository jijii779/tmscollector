<!--
================================================================================
SYNC IMPACT REPORT
================================================================================
Version Change  : (none) → 1.0.0  [initial ratification]
Modified        : N/A — first-time fill of template placeholders
Added Sections  :
  - Core Principles (I–V)
  - Technology Stack & Constraints
  - Development Workflow
  - Governance
Removed Sections: N/A
Template Updates:
  - .specify/templates/plan-template.md   ✅ Constitution Check section is generic;
                                             no changes required.
  - .specify/templates/spec-template.md   ✅ Requirements & success criteria structure
                                             aligns with all five principles.
  - .specify/templates/tasks-template.md  ✅ "Tests MUST be written and FAIL before
                                             implementation" already enforces Principle II.
  - .specify/templates/checklist-template.md  ✅ Generic; no changes required.
Deferred TODOs  : None — all placeholders resolved.
================================================================================
-->

# tmscollector Constitution

## Core Principles

### I. Code Quality (NON-NEGOTIABLE)

All production code MUST meet the following standards without exception:

- Every exported function, type, and package MUST have a Go doc comment.
- Cyclomatic complexity per function MUST NOT exceed 10; refactor if exceeded.
- `golangci-lint` (or equivalent agreed linter set) MUST pass with zero errors
  on every commit merged to `main`.
- Code reviews MUST verify clarity, naming consistency, and absence of
  dead code before approval.
- No `//nolint` suppression is permitted without a written justification
  comment directly above the suppression line.

**Rationale**: A TMS (Traffic Management System) collector is a long-lived,
operationally critical daemon. Unreadable or brittle code directly translates
to production incidents and costly on-call burden.

### II. Test-First Development (NON-NEGOTIABLE)

The Red-Green-Refactor cycle is strictly enforced on every feature:

1. Write tests that describe the expected behaviour.
2. Obtain approval / review for the test suite shape.
3. Confirm all new tests **FAIL** before writing implementation code.
4. Implement only enough code to make the failing tests pass.
5. Refactor under green tests.

- Unit test coverage for new packages MUST be ≥ 80 % line coverage.
- Integration tests MUST cover RabbitMQ publish/consume contracts and any
  external protocol boundaries.
- `go test ./...` MUST pass before any PR is merged.
- Test files live beside the package they test (`*_test.go`) plus a
  top-level `tests/integration/` directory for cross-package scenarios.

**Rationale**: Data collection correctness is non-negotiable; defects
discovered in production cause silent data loss that is hard to recover.

### III. UX Consistency

All operator-facing interfaces (CLI flags, log output, config files,
RabbitMQ exchange/queue naming) MUST follow a single, documented convention:

- CLI flags use `kebab-case`; config file keys use `snake_case` (TOML/YAML).
- Log lines MUST be structured JSON in production mode and human-readable
  key=value in development mode, controlled by a `LOG_FORMAT` environment
  variable.
- RabbitMQ exchange and queue names MUST follow the pattern
  `<domain>.<entity>.<event>` (e.g., `tms.vehicle.position`).
- Error messages MUST include a machine-readable error code and a
  human-readable description.
- Any breaking change to a public interface (flag rename, exchange rename)
  MUST be accompanied by a deprecation notice for at least one minor version
  before removal.

**Rationale**: Operations teams and downstream consumers depend on stable,
predictable interfaces. Inconsistent naming causes integration failures and
support overhead.

### IV. Performance Requirements

The collector MUST meet the following baseline targets in production:

- Message throughput: ≥ 10,000 messages/second sustained over 60 seconds
  on a single collector instance (commodity hardware, 4 vCPU / 8 GB RAM).
- End-to-end latency (ingest → RabbitMQ publish): p99 ≤ 50 ms under
  nominal load.
- Memory footprint: steady-state RSS MUST NOT exceed 256 MB under
  the above throughput target.
- Graceful shutdown MUST complete within 5 seconds, flushing all
  in-flight messages before exit.
- Any change that degrades these targets by > 10 % MUST include a
  documented justification and an approved mitigation plan.

**Rationale**: A collector that cannot keep pace with TMS event rates causes
back-pressure, data loss, or cascading failures in downstream systems.

### V. Simplicity & Maintainability

Complexity MUST be justified; the simplest solution that satisfies all
requirements is preferred:

- YAGNI (You Aren't Gonna Need It): do NOT implement speculative features.
- Each Go package MUST have a single, clearly stated responsibility.
- Dependency count MUST be minimised; adding a new external module requires
  team consensus and a documented reason.
- Configuration MUST use a single source of truth (one config file or
  environment variable set); no layered overrides without explicit docs.
- Abstractions (interfaces, generics) MUST be introduced only when two or
  more concrete use-cases demand them — not in anticipation of future use.

**Rationale**: Small, focused codebases are easier to audit, on-board new
contributors, and evolve safely over time.

## Technology Stack & Constraints

**Language**: Go 1.22+ (use the latest stable release on the `main` branch).

**Message Broker**: RabbitMQ 3.12+ with AMQP 0-9-1 protocol.
  Use the `github.com/rabbitmq/amqp091-go` client library.

**Build**: Standard `go build`; a `Makefile` MUST expose at minimum:
  `make build`, `make test`, `make lint`, `make run`.

**Containerisation**: A production-ready `Dockerfile` (multi-stage) MUST
  be maintained in the repository root.

**Observability**: Prometheus metrics MUST be exposed on `/metrics`
  (port configurable). Structured logging via `log/slog` (stdlib).

**Configuration**: Environment variables take precedence over config file
  values; config file format is TOML.

**Supported platforms**: Linux/amd64 and Linux/arm64 as primary targets.

## Development Workflow

**Branching**: `main` is the stable production branch. All work happens on
  feature branches named `<issue-number>-<short-description>`.

**Quality Gates** (all MUST pass before merge):
1. `make lint` — zero linter errors.
2. `make test` — all tests green, coverage ≥ 80 % on changed packages.
3. Peer code review — at least one approving review from a team member
   other than the author.
4. Constitution Check — reviewer confirms no principle is violated;
   violations require written justification in the PR description.

**Commit messages**: Follow Conventional Commits
  (`feat:`, `fix:`, `docs:`, `test:`, `refactor:`, `chore:`).

**Release cadence**: Semantic versioning (`MAJOR.MINOR.PATCH`).
  A CHANGELOG entry MUST accompany every release tag.

## Governance

This constitution supersedes all other project practices and conventions.
Any conflict between a team agreement and this document is resolved in
favour of this document until the document is formally amended.

**Amendment procedure**:
1. Open a PR modifying `.specify/memory/constitution.md`.
2. Describe the change, the motivation, and the impact on existing work.
3. Obtain approval from at least two team members.
4. Increment the version number according to semantic versioning rules
   (MAJOR for principle removal/redefinition, MINOR for new sections,
   PATCH for wording clarifications).
5. Update `Last Amended` date and regenerate the Sync Impact Report.

**Compliance reviews**: Constitution compliance MUST be checked in every
PR review. Non-compliance that cannot be justified MUST block the merge.

**Runtime guidance**: See `.github/copilot-instructions.md` for
agent-specific development guidance that operates within these principles.

**Version**: 1.0.0 | **Ratified**: 2026-05-22 | **Last Amended**: 2026-05-22
