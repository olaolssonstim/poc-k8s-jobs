CREATE TABLE works (
    id               SERIAL PRIMARY KEY,
    title            TEXT NOT NULL,
    duration_seconds INTEGER NOT NULL,
    ice_work_key     TEXT NOT NULL UNIQUE
);

CREATE TABLE ips (
    id   SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    role TEXT NOT NULL,
    UNIQUE (name, role)
);

CREATE TABLE work_ips (
    work_id INTEGER NOT NULL REFERENCES works(id),
    ip_id   INTEGER NOT NULL REFERENCES ips(id),
    PRIMARY KEY (work_id, ip_id)
);

CREATE TABLE sources (
    id               SERIAL PRIMARY KEY,
    type             TEXT NOT NULL,
    name             TEXT NOT NULL UNIQUE,
    value_multiplier NUMERIC(10, 6) NOT NULL
);

CREATE TABLE usages (
    id         SERIAL PRIMARY KEY,
    work_id    INTEGER NOT NULL REFERENCES works(id),
    source_id  INTEGER NOT NULL REFERENCES sources(id),
    started_at TIMESTAMPTZ NOT NULL,
    ended_at   TIMESTAMPTZ NOT NULL,
    UNIQUE (work_id, source_id, started_at)
);

CREATE TABLE reports (
    id          SERIAL PRIMARY KEY,
    source_id   INTEGER NOT NULL REFERENCES sources(id),
    start_date  DATE NOT NULL,
    end_date    DATE NOT NULL,
    total_value NUMERIC(14, 6) NOT NULL DEFAULT 0,
    UNIQUE (source_id, start_date, end_date)
);

CREATE TABLE report_rows (
    id        SERIAL PRIMARY KEY,
    report_id INTEGER NOT NULL REFERENCES reports(id),
    usage_id  INTEGER NOT NULL REFERENCES usages(id),
    value     NUMERIC(14, 6) NOT NULL,
    UNIQUE (report_id, usage_id)
);
