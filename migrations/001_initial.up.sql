CREATE TABLE route_versions (
    version BIGSERIAL PRIMARY KEY,
    document JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by TEXT NOT NULL
);
CREATE TABLE purge_events (
    id UUID PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    selector JSONB NOT NULL,
    matched INTEGER NOT NULL,
    deleted INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE tenant_quotas (
    tenant_id TEXT PRIMARY KEY,
    max_entries INTEGER NOT NULL CHECK (max_entries > 0),
    max_bytes BIGINT NOT NULL CHECK (max_bytes > 0),
    enabled BOOLEAN NOT NULL DEFAULT true,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE audit_events (
    id BIGSERIAL PRIMARY KEY,
    actor TEXT NOT NULL,
    action TEXT NOT NULL,
    resource TEXT NOT NULL,
    detail JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX purge_events_tenant_created_idx ON purge_events(tenant_id, created_at DESC);
CREATE INDEX audit_events_resource_created_idx ON audit_events(resource, created_at DESC);

