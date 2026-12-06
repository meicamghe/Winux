# NexaMonitor

NexaMonitor is an on-premises infrastructure monitoring platform for Windows and Linux servers, network devices, and distributed sites.

## Product direction

- More than 1,000 monitored servers and 30+ branches as a capacity target to validate.
- Hybrid collection: installed Agent and Agentless protocols.
- Windows Server central deployment; no mandatory cloud dependency.
- Metrics retention target: 90 days.
- Dedicated private network between branches and the central site.
- Branch-to-central communication is designed to be outbound-only over TCP/8443 using TLS/mTLS.
- Branch Collectors buffer data durably during WAN interruptions and replay it after connectivity returns.

## Current repository status

This repository is the NexaMonitor project baseline, not a production-ready monitoring platform. The current starter implements a minimal Go HTTP service with health endpoints and configuration validation. Authentication, mTLS, database integrations, message transport, agents, collectors, dashboards, alerting, installers, and production hardening remain future milestones.

**Do not expose the starter API to untrusted networks.**

## Technology direction

- Core/API and Agents: Go
- Web UI: React + TypeScript
- Configuration/inventory/identity/policies/audit: PostgreSQL
- Time-series metrics: VictoriaMetrics
- Durable internal transport: NATS JetStream
- Secure transport: HTTPS with mutual TLS

## Quick start

Requires Go 1.23 or newer.

```sh
go test ./...
go run ./cmd/central
```

The service listens on `:8443` by default. For local development only, TLS termination is not yet implemented; production deployment must not treat this starter listener as a secure endpoint.

## Configuration

See `deploy/windows/nexamonitor.env.example`.

## Documentation

- [Architecture](docs/ARCHITECTURE.md)
- [Security](docs/SECURITY.md)
- [Roadmap](docs/ROADMAP.md)
- [Windows deployment direction](deploy/windows/README.md)
- [Linux development direction](deploy/linux/README.md)

## License

License selection is pending.
