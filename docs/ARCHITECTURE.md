# NexaMonitor Architecture

## Goals

NexaMonitor targets centralized on-premises monitoring of Windows/Linux servers and network devices across 30+ branches and 1,000+ hosts. Those numbers are capacity goals, not measured performance claims.

## Components

- Central API and control plane: Go, hosted as a native Windows Service.
- Branch Collector: gathers local telemetry, buffers it durably, and forwards it centrally.
- Windows and Linux Agents: outbound authenticated telemetry.
- Agentless adapters: WinRM/WMI, SSH, SNMPv3, and ICMP where explicitly enabled.
- PostgreSQL: inventory, sites, identities, policies, alert definitions, audit metadata.
- VictoriaMetrics: time-series metrics with a 90-day retention target.
- NATS JetStream: durable internal event/command transport.
- Web UI: React and TypeScript.

## Network boundary requirement

Branch-to-central communication must be initiated outbound from the branch and use TCP/8443 with TLS and mutual certificate authentication. No inbound connection from the central site to branch hosts is required for the standard Agent/Collector path. Avoid dynamic RPC across the WAN.

Agentless polling is a separate, explicitly configured local-network capability. Windows WinRM, Linux SSH, and SNMP ports must be opened only between the Collector and the specific managed endpoints that require them.

## Data flow

1. Agents and local Agentless adapters send telemetry to the branch Collector or central endpoint.
2. The Collector validates, timestamps, deduplicates, and durably buffers telemetry.
3. Collector forwards batches to the central ingestion API over mTLS TCP/8443.
4. Central services publish internal work through NATS JetStream.
5. Metrics are written to VictoriaMetrics; inventory and policy metadata are stored in PostgreSQL.
6. Alert evaluation produces events for the UI and notification adapters.

## Reliability

Collectors require bounded disk queues, backpressure, exponential retry, stable event IDs, idempotent ingestion, replay after WAN recovery, and low-disk alerts. HA collectors may be deployed at critical branches.

## Capacity validation

Before production, benchmark host count, scrape interval, series cardinality, metric payload size, network device count, event rates, concurrent sessions, retention, disk throughput, and WAN interruption/replay behavior. Pilot progressively: about 50 hosts across 3 sites, then about 300 across 10 sites, then the full estate.
