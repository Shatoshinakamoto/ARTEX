# ARTEX Documentation Index

Index of architecture, operations, security, traffic/sandbox specs, optional NEXUS bridge notes, and cross-repository project memory for `ARTEX`.

## Core & Governance

| Document | Description |
|---|---|
| [`CHANGELOG.md`](CHANGELOG.md) | Keep a Changelog index referencing root [`../CHANGELOG.md`](../CHANGELOG.md), recent workflow bridge docs, and verification checkpoints |
| [`SECURITY-LOG.md`](SECURITY-LOG.md) | Security log indexing root [`../SECURITY.md`](../SECURITY.md), `nexus-workflow-bridge.md` scope boundaries, and verified/blocked checks |
| [`../SECURITY.md`](../SECURITY.md) | Vulnerability reporting, authorized testing scope, `insert_assets` trust boundary, outbound LLM guard, and agent process isolation |
| [`../CHANGELOG.md`](../CHANGELOG.md) | Full repository release and `[Unreleased]` changelog |
| [`ARCHITECTURE.md`](ARCHITECTURE.md) | Code-level companion covering planner/worker loop, dual graphs, tools, and persistence |
| [`OPS.md`](OPS.md) | Operational runbook for deployment, backups, upgrades, and maintenance |
| [`local-systemd-deployment.md`](local-systemd-deployment.md) | Local `systemd` service deployment guide (see [`examples/artex.service`](examples/artex.service)) |

## Sandbox, Scope & Execution Isolation

| Document | Description |
|---|---|
| [`SANDBOX.md`](SANDBOX.md) | Container sandbox (`ARTEX_SANDBOX=required` default), runner API, per-task networks, and HTTP/SOCKS5 egress proxy |
| [`sandbox-runtime-evaluation.md`](sandbox-runtime-evaluation.md) | Sandbox runtime evaluation: current Docker/Kubernetes decision and historical research |
| [`bubblewrap-backend-plan.md`](bubblewrap-backend-plan.md) | Historical execution backend plan (superseded by Docker/Kubernetes sandbox) |
| [`MCP-CONTAINERS.md`](MCP-CONTAINERS.md) | Task-scoped stdio MCP server container profiles and execution rules |
| [`managed-execution-scope-and-audit.md`](managed-execution-scope-and-audit.md) | Managed execution scope enforcement and audit trail |
| [`network-access.md`](network-access.md) | Explicit network access requests, target pinning, and approval gates |
| [`runtime-script-targets.md`](runtime-script-targets.md) | Script target extraction in required Docker mode |
| [`task-archive-storage.md`](task-archive-storage.md) | Task archive export, storage layout, and verification |

## Traffic Capture, Rewrite & Evidence

| Document | Description |
|---|---|
| [`traffic-har.md`](traffic-har.md) | Traffic HAR 1.2 import and export |
| [`traffic-rewrite-rules.md`](traffic-rewrite-rules.md) | Capture-proxy traffic rewrite rules |
| [`traffic-socks5.md`](traffic-socks5.md) | Opt-in SOCKS5 inbound proxy and raw TCP recording (P4.1a) |
| [`traffic-socks5-udp.md`](traffic-socks5-udp.md) | Opt-in SOCKS5 UDP ASSOCIATE and raw UDP recording (P4.1c) |
| [`traffic-transparent.md`](traffic-transparent.md) | Opt-in Linux transparent TCP inbound and raw TCP recording (P4.1b) |
| [`traffic-tamper-hooks.md`](traffic-tamper-hooks.md) | Constrained Go tampering hooks (P4.2) |
| [`vulnerability-traffic-evidence.md`](vulnerability-traffic-evidence.md) | Multi-traffic vulnerability evidence binding and provenance |
| [`examples/assessment-run.json`](examples/assessment-run.json) | Sample assessment run fixture used by Python posture/WAF checks |
| [`examples/assessment-waf-events.json`](examples/assessment-waf-events.json) | Sample assessment WAF events fixture |

## Agent Capabilities, Telemetry & Workflows

| Document | Description |
|---|---|
| [`browser-navigation.md`](browser-navigation.md) | Shared browser navigation controls and isolation notes |
| [`chat-bridge.md`](chat-bridge.md) | Inbound chat bridge and excerpt sanitization |
| [`context-telemetry.md`](context-telemetry.md) | LLM context size telemetry (P3.5 Phase A) |
| [`ghidra.md`](ghidra.md) | Ghidra static binary analysis integration |
| [`maas-cache-affinity.md`](maas-cache-affinity.md) | Provider cache affinity scheduling |
| [`scanner-user-agent.md`](scanner-user-agent.md) | Scanner User-Agent handling |
| [`ai-pr-review-technology.md`](ai-pr-review-technology.md) | AI PR review analysis and ARTEX integration notes |
| [`operator-advisory-review.md`](operator-advisory-review.md) | Operator workflow for reviewing published vulnerability advisories |
| [`rsi-lessons.md`](rsi-lessons.md) | Shadow-mode RSI lessons |
| [`install-video-script.md`](install-video-script.md) | Installation walkthrough script |

## Optional NEXUS Integration & Project Memory

| Document | Description |
|---|---|
| [`integrations/nexus-workflow-bridge.md`](integrations/nexus-workflow-bridge.md) | Optional staged NEXUS workflow bridge proposal and non-negotiable ARTEX scope/runner boundary |
| [`project-memory/README.md`](project-memory/README.md) | Public, redacted NexusEngine project-memory snapshot (`nexus-project-memory/v1`, synced `--privacy public`) |
| [`../../nexus-engine/docs/research/cross-project-agent-workflows-and-world-models.md`](../../nexus-engine/docs/research/cross-project-agent-workflows-and-world-models.md) | Shared `v1` cross-project agent workflow and world-model contract in `nexus-engine` |
| [`../../nexus-engine/docs/roadmap/MASTER-UNIFIED-ROADMAP.md`](../../nexus-engine/docs/roadmap/MASTER-UNIFIED-ROADMAP.md) | Ecosystem-wide unified roadmap index |
