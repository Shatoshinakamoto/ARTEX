# Security Log

Security log for `ARTEX` indexing [`../SECURITY.md`](../SECURITY.md), [`../CHANGELOG.md`](../CHANGELOG.md), optional NEXUS bridge scope boundaries, and cross-platform verification status (following `nexus-engine/CLAUDE.md` documentation conventions).

## Governing Policy & Upstream Hardening History

- **Authoritative Security Policy:** [`../SECURITY.md`](../SECURITY.md) — covers coordinated vulnerability reporting, authorized testing scope, `insert_assets` / `EvaluateAssetGate` trust boundaries, outbound LLM endpoint SSRF controls (`ARTEX_LLM_PRIVATE_ENDPOINTS`), and Linux agent process isolation (`-exec-uid`, `-exec-gid`, `os.Root` confinement, `ARTEX_SANDBOX=required`).
- **Detailed Hardening History:** [`../CHANGELOG.md`](../CHANGELOG.md) — tracks all recent security fixes (sandbox proxy pinning, `insert_assets` DNS/enrichment scope checks, NAT64 & Docker egress `ARTEX_NEVER_CIDRS`, shell/argv deny-rule hardening, `config.Redact` DSN masking, `-P` Python isolation, `os.Root` archive/upload confinement, Markdown image origin CSP, `HS256` JWT issuer/audience checks, and `company_scope` operator approval enforcement).

## 2026-12-23 — Project-Memory Sync (`--privacy public`) & Verification Handoff
- **Type:** hardening / documentation
- **CVE / CWE / advisory:** CWE-200, CWE-359, NIST SC-28 / AC-22
- **Affected:** `docs/project-memory/**`, `.gitattributes`, `docs/README.md`, `docs/CHANGELOG.md`, `docs/SECURITY-LOG.md`
- **What changed:** Synced the public NexusEngine project-memory snapshot into `docs/project-memory/` (`--privacy public`, 49 files), added `docs/project-memory/** text eol=lf` to `.gitattributes`, and created `docs/` index, changelog, and security handoff docs.
- **Why it is secure now:** All 49 snapshot files pass `R01`–`R08` public redaction and SHA-256 manifest verification (`sync_project_memory.py check`), with zero secrets, private notes, or local workstation paths included.
- **Verification:**
  - `python -I ..\nexus-engine\scripts\sync_project_memory.py check --dest docs/project-memory` — PASS (`check: ok (49 files, public)`)
  - `go vet ./...` — PASS (exit 0)
  - `go build ./...` — PASS (exit 0)
  - `python scripts/posture_check_test.py` — PASS (`Ran 7 tests`, OK)
  - `python scripts/test_assessment_waf_check.py` — PASS (`Ran 31 tests`, OK)

## 2026-12-23 (Earlier) — Optional NEXUS Workflow Bridge Boundary (`e6075d91`, `3862f452`)
- **Type:** hardening / architecture boundary (proposal only — no runtime code wired)
- **CVE / CWE / advisory:** CWE-284, CWE-863, CWE-918, OWASP LLM01 / ASVS V4, NIST AC-3 / AC-6
- **Affected:** [`integrations/nexus-workflow-bridge.md`](integrations/nexus-workflow-bridge.md), [`../README.md`](../README.md)
- **What changed:** Documented the 5-stage optional NEXUS bridge plan (1. read-only task/evidence adapter, 2. tenant/scope/provenance tests, 3. non-authoritative compute evaluation, 4. offensive execution strictly inside ARTEX's isolated runner/policy gates, 5. latency/cost/recovery comparison before enabling dispatch) and listed mandatory fail-closed threat tests (prompt injection, forged events, replayed leases, cross-tenant artifact access, scope widening, DNS rebinding, worker compromise, audit-store failure).
- **Non-negotiable scope boundary:** A NEXUS worker lease is **never** authorization to test a target. ARTEX target authorization, scope allow/deny lists, egress proxy controls, rate/noise governor, approval gates, isolated runner, and dual exploration/asset graphs remain 100% ARTEX-owned and mandatory.

## Test Results & Externally Blocked Items (Cross-Platform Handoff)

### Verified Locally on Windows 11 (`2026-12-23`)
- `go vet ./...`: **PASS**
- `go build ./...`: **PASS**
- `go test -p 1 ./...`: **33 / 35 Go packages PASS** (`agent`, `archivestore`, `chatbridge`, `cmd/artex`, `cmd/artex-evidence-verify`, `cmd/artex-mcp-bridge`, `cmd/artex-nmap`, `cmd/artex-runner`, `config`, `db`, `egress`, `enrich`, `evidence`, `evidence/exportverify`, `ghidra`, `guard`, `hardening`, `intercept`, `knowledge`, `llmpolicy`, `llmpool`, `llmrec`, `mcphttp`, `notify`, `report`, `sidequestion`, `traffic`, `traffic/hookvm`, `traffic/rewrite`, plus no-test `cmd/*` packages).
- `python scripts/posture_check_test.py`: **PASS** (7 tests)
- `python scripts/test_assessment_waf_check.py`: **PASS** (31 tests)

### Windows-Host Failures (Linux Target Environment Required)
1. **`github.com/Autumn-27/artex/sandbox`:**
   - `TestExecFailsClosedAndRemovesWorker`, `TestDelayedExecCleanupPreservesReplacementWorker`, `TestExecTimeoutStopsSiblingsButPreservesOtherTask`, `TestMCPLostCreateResponseRetainsOnlyOwnedContainer`, `TestMCPCancelDuringContainerStart`, `TestDockerBackendRejectsUnsafeExistingNetwork`: fail on Windows because temporary AF_UNIX `docker.sock` paths exceed Windows' `sun_path` length limit (`bind: invalid argument`).
   - `TestMCPProfilesAreAdministratorConfiguration`: fails on Windows because `filepath.IsAbs("/usr/bin/rea")` evaluates `false` on Windows.
2. **`github.com/Autumn-27/artex/server`:**
   - `TestExecPython`: invokes `python3`, which resolves to the Windows Microsoft Store app-execution alias (`exit status 9009`) on this host.
   - `TestSkillRelPath`: `skillRelPath` calls `filepath.Clean` on POSIX relative paths (`scripts/run.py`), returning `scripts\run.py` on Windows instead of `scripts/run.py`.

### Externally Blocked Checks (Run on Linux / CI Environment)
- **PostgreSQL integration tests:** `ARTEX_PG_DSN` is unset locally (`postgres:16-alpine` service runs in `.github/workflows/ci.yml`).
- **Root permission migration regressions:** Require Linux `sudo` (`go test -race -c ./server` + `sudo env -u ARTEX_PG_DSN ...`).
- **Frontend (`web/`) TypeScript/lint/build checks:** `web/node_modules/` is not installed locally.
- **Docker worker & egress-proxy runtime checks:** `artex-worker` and `artex-egress-proxy` containers are not built/running locally.
- **Missing security/lint binaries locally:** `govulncheck`, `shellcheck`, and `gitleaks` are not installed on this host.

Run on Linux CI (`.github/workflows/ci.yml`) or a provisioned Linux host:
```bash
go test -race -p 1 ./...
cd web && npm ci && npm run lint && npm run build
govulncheck ./...
shellcheck scripts/*.sh install.sh update.sh
gitleaks detect --no-git --source docs/project-memory
```

## 2026-12-23 - Dependency and toolchain vulnerability fix
- govulncheck reported 7 vulns (GO-2026-7052/7051/7049/7039/7038/7037/6859) on go1.27.3 + x/net v0.63.0.
- Upgraded golang.org/x/net to v0.64.0 and pinned toolchain go1.27.5 in go.mod; govulncheck now reports 'No vulnerabilities found'. go vet and go test ./... pass.
- gitleaks (no-git scan) findings are test fixtures (*_test.go) only; no real secrets identified.
