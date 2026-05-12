-- +goose Up
CREATE TABLE users (
    id TEXT PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    display_name TEXT NOT NULL,
    avatar_url TEXT,
    role TEXT NOT NULL CHECK (role IN ('dev', 'qa', 'tl', 'em', 'sre', 'admin')),
    status TEXT NOT NULL CHECK (status IN ('active', 'suspended')),
    created_from TEXT NOT NULL CHECK (created_from IN ('google_sso')),
    first_login_at TIMESTAMPTZ NOT NULL,
    last_login_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (email = lower(email))
);

CREATE TABLE sessions (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id),
    session_hash TEXT NOT NULL UNIQUE,
    csrf_secret_hash TEXT NOT NULL,
    ip_address TEXT,
    user_agent TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ
);

CREATE INDEX sessions_user_id_idx ON sessions(user_id);
CREATE INDEX sessions_active_idx ON sessions(session_hash, expires_at) WHERE revoked_at IS NULL;

CREATE TABLE role_assignments (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id),
    role TEXT NOT NULL CHECK (role IN ('dev', 'qa', 'tl', 'em', 'sre', 'admin')),
    scope_type TEXT NOT NULL CHECK (scope_type IN ('global', 'service', 'service_environment')),
    service_name TEXT,
    environment_name TEXT,
    granted_by TEXT REFERENCES users(id),
    granted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    revoked_at TIMESTAMPTZ,
    CHECK (
        (scope_type = 'global' AND service_name IS NULL AND environment_name IS NULL)
        OR (scope_type = 'service' AND service_name IS NOT NULL AND environment_name IS NULL)
        OR (scope_type = 'service_environment' AND service_name IS NOT NULL AND environment_name IS NOT NULL)
    )
);

CREATE INDEX role_assignments_user_id_idx ON role_assignments(user_id);
CREATE INDEX role_assignments_active_scope_idx ON role_assignments(scope_type, service_name, environment_name) WHERE revoked_at IS NULL;

CREATE TABLE services (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    owner_team TEXT NOT NULL,
    deployment_type TEXT NOT NULL CHECK (deployment_type IN ('gke', 'cloud_run', 'mixed')),
    status TEXT NOT NULL CHECK (status IN ('active', 'archived')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE environments (
    id TEXT PRIMARY KEY,
    service_id TEXT NOT NULL REFERENCES services(id),
    name TEXT NOT NULL,
    stage TEXT NOT NULL CHECK (stage IN ('dev', 'stage', 'prod')),
    is_qa_environment BOOLEAN NOT NULL DEFAULT false,
    region TEXT,
    status TEXT NOT NULL CHECK (status IN ('active', 'disabled')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (service_id, name)
);

CREATE INDEX environments_service_id_idx ON environments(service_id);

CREATE TABLE sources (
    id TEXT PRIMARY KEY,
    service_id TEXT NOT NULL REFERENCES services(id),
    environment_id TEXT NOT NULL REFERENCES environments(id),
    source_type TEXT NOT NULL CHECK (source_type IN ('helm_values', 'kubernetes_secret', 'cloud_run_envs', 'cloud_run_envs_secret', 'nfs_file', 'secret_manager_secret')),
    display_name TEXT NOT NULL,
    native_ref JSONB NOT NULL DEFAULT '{}'::jsonb,
    current_version_id TEXT,
    status TEXT NOT NULL CHECK (status IN ('active', 'disabled')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX sources_scope_idx ON sources(service_id, environment_id);

CREATE TABLE fragments (
    id TEXT PRIMARY KEY,
    source_id TEXT NOT NULL REFERENCES sources(id),
    fragment_key TEXT NOT NULL,
    display_name TEXT NOT NULL,
    fragment_type TEXT NOT NULL CHECK (fragment_type IN ('yaml', 'json', 'env_table', 'secret_table', 'text_file')),
    selector JSONB NOT NULL DEFAULT '{}'::jsonb,
    sensitivity_policy JSONB NOT NULL DEFAULT '{}'::jsonb,
    editable BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (source_id, fragment_key)
);

CREATE INDEX fragments_source_id_idx ON fragments(source_id);

CREATE TABLE requests (
    id TEXT PRIMARY KEY,
    request_no TEXT NOT NULL UNIQUE,
    type TEXT NOT NULL CHECK (type IN ('change_config', 'view_secret', 'rotate_secret', 'restore')),
    status TEXT NOT NULL CHECK (status IN ('draft', 'pending_approval', 'approved', 'executing', 'conflicted', 'failed', 'completed', 'finalize_failed', 'cancelled', 'rejected', 'expired')),
    service_id TEXT NOT NULL REFERENCES services(id),
    environment_id TEXT NOT NULL REFERENCES environments(id),
    source_id TEXT NOT NULL REFERENCES sources(id),
    fragment_id TEXT REFERENCES fragments(id),
    requester_id TEXT NOT NULL REFERENCES users(id),
    requester_role TEXT NOT NULL CHECK (requester_role IN ('dev', 'qa', 'tl', 'em', 'sre', 'admin')),
    required_approver_role TEXT,
    approval_rule TEXT,
    idempotency_key TEXT,
    expected_native_revision TEXT,
    payload_ref TEXT,
    redacted_payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    redacted_diff JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    submitted_at TIMESTAMPTZ,
    approved_at TIMESTAMPTZ,
    executed_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX requests_idempotency_key_idx ON requests(requester_id, service_id, environment_id, type, idempotency_key) WHERE idempotency_key IS NOT NULL;
CREATE UNIQUE INDEX requests_executing_scope_idx ON requests(service_id, environment_id) WHERE status = 'executing';
CREATE INDEX requests_scope_status_idx ON requests(service_id, environment_id, status);
CREATE INDEX requests_requester_id_idx ON requests(requester_id);

CREATE TABLE request_decisions (
    id TEXT PRIMARY KEY,
    request_id TEXT NOT NULL REFERENCES requests(id),
    decision TEXT NOT NULL CHECK (decision IN ('approved', 'rejected')),
    actor_id TEXT NOT NULL REFERENCES users(id),
    actor_role TEXT NOT NULL CHECK (actor_role IN ('dev', 'qa', 'tl', 'em', 'sre', 'admin')),
    reason TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX request_decisions_request_id_idx ON request_decisions(request_id);

CREATE TABLE request_steps (
    id TEXT PRIMARY KEY,
    request_id TEXT NOT NULL REFERENCES requests(id),
    step_name TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('pending', 'running', 'succeeded', 'failed', 'skipped')),
    started_at TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,
    error_code TEXT,
    redacted_error_message TEXT,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX request_steps_request_id_idx ON request_steps(request_id);

CREATE TABLE snapshots (
    id TEXT PRIMARY KEY,
    source_id TEXT NOT NULL REFERENCES sources(id),
    storage_uri TEXT NOT NULL,
    content_hash TEXT NOT NULL,
    encryption_key_ref TEXT NOT NULL,
    contains_sensitive_material BOOLEAN NOT NULL DEFAULT false,
    created_by_request_id TEXT REFERENCES requests(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX snapshots_source_id_idx ON snapshots(source_id);

CREATE TABLE source_versions (
    id TEXT PRIMARY KEY,
    source_id TEXT NOT NULL REFERENCES sources(id),
    version_no BIGINT NOT NULL,
    parent_version_id TEXT REFERENCES source_versions(id),
    origin_request_id TEXT REFERENCES requests(id),
    native_revision TEXT NOT NULL,
    snapshot_id TEXT REFERENCES snapshots(id),
    redacted_summary JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (source_id, version_no)
);

CREATE INDEX source_versions_source_id_idx ON source_versions(source_id);

ALTER TABLE sources
    ADD CONSTRAINT sources_current_version_id_fkey
    FOREIGN KEY (current_version_id) REFERENCES source_versions(id);

CREATE TABLE restore_jobs (
    id TEXT PRIMARY KEY,
    request_id TEXT NOT NULL REFERENCES requests(id),
    source_id TEXT NOT NULL REFERENCES sources(id),
    from_version_id TEXT NOT NULL REFERENCES source_versions(id),
    target_version_id TEXT REFERENCES source_versions(id),
    status TEXT NOT NULL CHECK (status IN ('draft', 'pending_approval', 'approved', 'executing', 'failed', 'completed', 'finalize_failed')),
    started_at TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,
    error_code TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX restore_jobs_request_id_idx ON restore_jobs(request_id);
CREATE INDEX restore_jobs_source_id_idx ON restore_jobs(source_id);

CREATE TABLE secret_views (
    id TEXT PRIMARY KEY,
    request_id TEXT NOT NULL REFERENCES requests(id),
    source_id TEXT NOT NULL REFERENCES sources(id),
    fragment_id TEXT REFERENCES fragments(id),
    secret_ref JSONB NOT NULL DEFAULT '{}'::jsonb,
    viewer_id TEXT NOT NULL REFERENCES users(id),
    status TEXT NOT NULL CHECK (status IN ('created', 'approved', 'consumed', 'expired', 'revoked')),
    single_use_token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    consumed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX secret_views_request_id_idx ON secret_views(request_id);
CREATE INDEX secret_views_viewer_id_idx ON secret_views(viewer_id);

CREATE TABLE audit_events (
    id TEXT PRIMARY KEY,
    actor_user_id TEXT REFERENCES users(id),
    actor_email TEXT NOT NULL,
    actor_role TEXT,
    action TEXT NOT NULL,
    result TEXT NOT NULL,
    service_id TEXT REFERENCES services(id),
    environment_id TEXT REFERENCES environments(id),
    source_id TEXT REFERENCES sources(id),
    fragment_id TEXT REFERENCES fragments(id),
    request_id TEXT REFERENCES requests(id),
    client_ip TEXT,
    user_agent TEXT,
    redacted_metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX audit_events_actor_user_id_idx ON audit_events(actor_user_id);
CREATE INDEX audit_events_scope_idx ON audit_events(service_id, environment_id, source_id, fragment_id);
CREATE INDEX audit_events_request_id_idx ON audit_events(request_id);
CREATE INDEX audit_events_created_at_idx ON audit_events(created_at);

-- +goose Down
DROP TABLE audit_events;
DROP TABLE secret_views;
DROP TABLE restore_jobs;
ALTER TABLE sources DROP CONSTRAINT sources_current_version_id_fkey;
DROP TABLE source_versions;
DROP TABLE snapshots;
DROP TABLE request_steps;
DROP TABLE request_decisions;
DROP TABLE requests;
DROP TABLE fragments;
DROP TABLE sources;
DROP TABLE environments;
DROP TABLE services;
DROP TABLE role_assignments;
DROP TABLE sessions;
DROP TABLE users;
