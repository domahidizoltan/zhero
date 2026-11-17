CREATE TABLE IF NOT EXISTS schema_meta (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    identifier TEXT NOT NULL,
    secondary_identifier TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS schema_meta_properties (
    schema_name TEXT NOT NULL,
    name TEXT NOT NULL,
    mandatory INTEGER DEFAULT 0,
    searchable INTEGER default 0,
    listable INTEGER DEFAULT 0,
    "type" TEXT NOT NULL,
    component TEXT,
    "order" INTEGER NOT NULL DEFAULT 0
);


CREATE TABLE IF NOT EXISTS page (
    schema_name TEXT NOT NULL,
    identifier TEXT NOT NULL,
    secondary_identifier TEXT NOT NULL,
    listable_data TEXT,
    data TEXT,
    meta TEXT,
    "references" TEXT,
    enabled INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS page_schema_id_idx ON page(schema_name, identifier);

CREATE VIRTUAL TABLE IF NOT EXISTS page_search USING FTS5(schema_name, identifier, col0, col1, col2, col3, col4);

CREATE TABLE IF NOT EXISTS route (
    route TEXT PRIMARY KEY,
    page TEXT NOT NULL,
    version INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_route_page_version ON route(page, version);

CREATE TABLE IF NOT EXISTS template (
    identifier TEXT NOT NULL,
    secondary_identifier TEXT NOT NULL,
    template TEXT,
    meta TEXT,
    enabled INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (identifier, secondary_identifier)
);
