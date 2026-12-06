# Roadmap

## Phase 0 — Repository baseline
- Go service skeleton and configuration validation.
- Health/API starter endpoints.
- Initial PostgreSQL inventory schema.
- Architecture and security decisions.

## Phase 1 — Central persistence and ingestion
- PostgreSQL migrations and repository layer.
- VictoriaMetrics write/read integration.
- NATS JetStream integration.
- Authenticated ingestion contract, idempotency, quotas, and real readiness checks.

## Phase 2 — Secure enrollment and branch collection
- PKI, mTLS, enrollment, rotation, revocation.
- Durable Collector spool and replay.
- Windows/Linux Agent foundations.

## Phase 3 — Agentless collection
- WinRM/WMI, SSH, SNMPv3, ICMP adapters.
- Credential vault and per-site collection policy.

## Phase 4 — Product experience
- React/TypeScript dashboard.
- Inventory, topology, alert rules, notifications, RBAC, audit.

## Phase 5 — Production readiness
- Windows Server service packaging and offline installer.
- Backup/restore, HA, upgrade/rollback, observability.
- Security review and load/failure testing at 1,000+ hosts and 30+ sites.

The initial starter is not a production monitoring product. Schedule estimates must be revised against implemented scope and test evidence.
