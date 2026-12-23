# Optional NEXUS Workflow Bridge

**Status:** integration proposal; ARTEX remains independently usable and does not require NEXUS.

## Why integrate

ARTEX already has planner/worker workflows, dual evidence graphs, scoped tool execution, and audit-oriented findings. NEXUS may provide shared compute placement and model routing while ARTEX remains authoritative for target scope, evidence integrity, approvals, and security-specific policy.

## Non-negotiable boundary

A NEXUS worker lease is not authorization to test a target. ARTEX target authorization, scope allow/deny lists, egress controls, rate/noise governor, approval gates, and runner isolation remain mandatory for every operation. No model, gateway, or external workflow can widen target scope.

## Candidate mapping

- ARTEX task intent ↔ NEXUS task node.
- ARTEX worker ↔ NEXUS execution adapter, subject to ARTEX runner policy.
- ARTEX evidence artifact ↔ NEXUS artifact reference plus ARTEX evidence hash/provenance.
- ARTEX finding ↔ verified domain result, not generic agent completion.
- ARTEX exploration and asset graphs remain ARTEX-owned sources of truth.

## Staged approach

1. Build a read-only adapter for task status and evidence references.
2. Test tenant identity, target scope, artifact hash, and provenance.
3. Evaluate NEXUS scheduling only for non-authoritative compute tasks.
4. Keep offensive tool execution inside ARTEX's existing isolated runner and policy gates.
5. Compare latency, cost, and recovery against ARTEX's current scheduler before enabling dispatch.

Threat tests: prompt injection in captured traffic, malicious repository content, forged events, replayed leases, cross-tenant artifact access, scope widening, DNS rebinding, worker compromise, and audit-store failure. All must fail closed.
