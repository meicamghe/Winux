-- NexaMonitor initial inventory schema.
-- Metrics are stored separately in VictoriaMetrics; this database owns metadata.
CREATE TABLE IF NOT EXISTS sites (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    code TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS monitored_hosts (
    id UUID PRIMARY KEY,
    site_id UUID REFERENCES sites(id),
    hostname TEXT NOT NULL,
    platform TEXT NOT NULL CHECK (platform IN ('windows', 'linux', 'network', 'other')),
    collection_mode TEXT NOT NULL CHECK (collection_mode IN ('agent', 'agentless', 'collector')),
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(site_id, hostname)
);
