# Changelog (`docs/` Index)

All notable changes to `ARTEX` are tracked in Keep a Changelog format. See [`../CHANGELOG.md`](../CHANGELOG.md) for the complete platform and security release history.

## [Unreleased] — 2026-12-23

### Added
- **Documentation & Project Memory (`docs/`):**
  - Added [`docs/README.md`](README.md), `docs/CHANGELOG.md`, and [`docs/SECURITY-LOG.md`](SECURITY-LOG.md) indexing root [`../SECURITY.md`](../SECURITY.md), root [`../CHANGELOG.md`](../CHANGELOG.md), `docs/integrations/nexus-workflow-bridge.md`, and cross-platform Go/Python/Node/PostgreSQL verification status.
  - Added [`docs/project-memory/`](project-memory/README.md) (`--privacy public`, 49 files verified against `manifest.json`) and added `docs/project-memory/** text eol=lf` to `.gitattributes`.
- **Optional NEXUS Workflow Bridge Proposal (`e6075d91`, `3862f452`):**
  - Added [`integrations/nexus-workflow-bridge.md`](integrations/nexus-workflow-bridge.md) and linked it from [`../README.md`](../README.md), defining the 5-stage read-only/opt-in bridge plan while keeping ARTEX independently usable and preserving ARTEX target authorization, egress, and runner policy boundaries.

### Verification Snapshot (2026-12-23)
- `go vet ./...` and `go build ./...`: PASS.
- `go test -p 1 ./...`: 33/35 Go packages passed; `sandbox` and `server` failed on Windows-host environment assumptions (AF_UNIX `docker.sock` path/Linux paths in `sandbox`; `python3` Store alias and POSIX `skillRelPath` slash separator in `server`). Full CI (`ubuntu-latest` + PostgreSQL) remains required before merge.
- `python scripts/posture_check_test.py` (7 tests) and `python scripts/test_assessment_waf_check.py` (31 tests): PASS.
- `python -I ..\nexus-engine\scripts\sync_project_memory.py check --dest docs/project-memory`: PASS (`49 files, public`).
