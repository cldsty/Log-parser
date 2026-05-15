
CREATE TABLE IF NOT EXISTS schema_migrations (
    version TEXT PRIMARY KEY,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS logs (

    id BIGSERIAL PRIMARY KEY,

    file_path TEXT NOT NULL,

    status TEXT NOT NULL CHECK (status IN ('processing', 'parsed', 'failed')),

    node_count INTEGER NOT NULL DEFAULT 0,

    port_count INTEGER NOT NULL DEFAULT 0,

    error TEXT NOT NULL DEFAULT '',

    uploaded_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    parsed_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS nodes (
    id BIGSERIAL PRIMARY KEY,

    log_id BIGINT NOT NULL REFERENCES logs(id) ON DELETE CASCADE,

    description TEXT NOT NULL,

    num_ports INTEGER NOT NULL,

    type TEXT NOT NULL CHECK (type IN ('host', 'switch', 'unknown')),

    raw_type INTEGER NOT NULL,

    class_version INTEGER NOT NULL,
    base_version INTEGER NOT NULL,

    system_image_guid TEXT NOT NULL,
    node_guid TEXT NOT NULL,
    port_guid TEXT NOT NULL,

    UNIQUE (log_id, node_guid)
);

CREATE TABLE IF NOT EXISTS ports (
    id BIGSERIAL PRIMARY KEY,

    log_id BIGINT NOT NULL REFERENCES logs(id) ON DELETE CASCADE,

    node_id BIGINT NOT NULL REFERENCES nodes(id) ON DELETE CASCADE,

    node_guid TEXT NOT NULL,

    port_guid TEXT NOT NULL,

    port_num INTEGER NOT NULL,

    lid INTEGER NOT NULL,

    local_port_num INTEGER NOT NULL,

    port_state INTEGER NOT NULL,

    port_phy_state INTEGER NOT NULL,

    link_width_active INTEGER NOT NULL,
    link_width_supported INTEGER NOT NULL,
    link_width_enabled INTEGER NOT NULL,

    link_speed_active INTEGER NOT NULL,
    link_speed_supported INTEGER NOT NULL,
    link_speed_enabled INTEGER NOT NULL,

    raw_attributes JSONB NOT NULL DEFAULT '{}'::jsonb,

    UNIQUE (log_id, node_guid, port_num)
);

CREATE TABLE IF NOT EXISTS switches (
    id BIGSERIAL PRIMARY KEY,
    log_id BIGINT NOT NULL REFERENCES logs(id) ON DELETE CASCADE,
    node_id BIGINT NOT NULL REFERENCES nodes(id) ON DELETE CASCADE,

    node_guid TEXT NOT NULL,

    linear_fdb_cap INTEGER NOT NULL,
    random_fdb_cap INTEGER NOT NULL,
    mcast_fdb_cap INTEGER NOT NULL,

    linear_fdb_top INTEGER NOT NULL,
    mcast_fdb_top INTEGER NOT NULL,

    raw_attributes JSONB NOT NULL DEFAULT '{}'::jsonb,

    UNIQUE (log_id, node_guid)
);

CREATE TABLE IF NOT EXISTS nodes_info (
    id BIGSERIAL PRIMARY KEY,
    log_id BIGINT NOT NULL REFERENCES logs(id) ON DELETE CASCADE,
    node_id BIGINT NOT NULL REFERENCES nodes(id) ON DELETE CASCADE,

    node_guid TEXT NOT NULL,

    serial_number TEXT NOT NULL,

    part_number TEXT NOT NULL,

    revision TEXT NOT NULL,

    product_name TEXT NOT NULL,

    UNIQUE (log_id, node_guid)
);

CREATE TABLE IF NOT EXISTS sharp_infos (
    id BIGSERIAL PRIMARY KEY,
    log_id BIGINT NOT NULL REFERENCES logs(id) ON DELETE CASCADE,

    node_id BIGINT REFERENCES nodes(id) ON DELETE SET NULL,

    switch_guid TEXT NOT NULL,

    endianness INTEGER NOT NULL,
    enable_endianness_per_job INTEGER NOT NULL,
    reproducibility_disable INTEGER NOT NULL,

    raw_attributes JSONB NOT NULL DEFAULT '{}'::jsonb,

    UNIQUE (log_id, switch_guid)
);

CREATE INDEX IF NOT EXISTS idx_nodes_log_id ON nodes(log_id);
CREATE INDEX IF NOT EXISTS idx_ports_log_id ON ports(log_id);
CREATE INDEX IF NOT EXISTS idx_ports_node_id ON ports(node_id);
CREATE INDEX IF NOT EXISTS idx_switches_log_id ON switches(log_id);
CREATE INDEX IF NOT EXISTS idx_nodes_info_log_id ON nodes_info(log_id);
CREATE INDEX IF NOT EXISTS idx_sharp_infos_log_id ON sharp_infos(log_id);
