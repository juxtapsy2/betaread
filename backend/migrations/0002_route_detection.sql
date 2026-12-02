-- Phase 1 route detection: uploads, analyses, detected holds, color groups,
-- and suggested Beta sequences.
--
-- Do not wrap statements in BEGIN/COMMIT: the migration runner manages the
-- transaction for each file.

CREATE TABLE uploads (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    content_type TEXT NOT NULL,
    byte_size    BIGINT NOT NULL CHECK (byte_size > 0),
    storage_key  TEXT NOT NULL UNIQUE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE analyses (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    upload_id    UUID NOT NULL REFERENCES uploads (id) ON DELETE CASCADE,
    status       TEXT NOT NULL DEFAULT 'pending'
                 CHECK (status IN ('pending', 'processing', 'completed', 'failed')),
    error        TEXT,
    width        INTEGER,
    height       INTEGER,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ
);

CREATE INDEX analyses_created_at_idx ON analyses (created_at DESC);
CREATE INDEX analyses_upload_id_idx ON analyses (upload_id);

-- Detected hold colors, grouped by the AI pipeline. `position` is the stable
-- display order; rgb is the representative color of the group.
CREATE TABLE color_groups (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    analysis_id UUID NOT NULL REFERENCES analyses (id) ON DELETE CASCADE,
    position    INTEGER NOT NULL CHECK (position >= 0),
    r           INTEGER NOT NULL CHECK (r BETWEEN 0 AND 255),
    g           INTEGER NOT NULL CHECK (g BETWEEN 0 AND 255),
    b           INTEGER NOT NULL CHECK (b BETWEEN 0 AND 255),
    label       TEXT NOT NULL,
    UNIQUE (analysis_id, position)
);

-- Detected (source = 'ai') or user-added (source = 'user') holds.
-- Bounding box coordinates are normalized to the original image: x, y are the
-- top-left corner in [0, 1], w and h are (0, 1].
CREATE TABLE holds (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    analysis_id    UUID NOT NULL REFERENCES analyses (id) ON DELETE CASCADE,
    color_group_id UUID REFERENCES color_groups (id) ON DELETE SET NULL,
    x              DOUBLE PRECISION NOT NULL CHECK (x >= 0 AND x <= 1),
    y              DOUBLE PRECISION NOT NULL CHECK (y >= 0 AND y <= 1),
    w              DOUBLE PRECISION NOT NULL CHECK (w > 0 AND w <= 1),
    h              DOUBLE PRECISION NOT NULL CHECK (h > 0 AND h <= 1),
    r              INTEGER NOT NULL CHECK (r BETWEEN 0 AND 255),
    g              INTEGER NOT NULL CHECK (g BETWEEN 0 AND 255),
    b              INTEGER NOT NULL CHECK (b BETWEEN 0 AND 255),
    confidence     DOUBLE PRECISION CHECK (confidence IS NULL OR (confidence >= 0 AND confidence <= 1)),
    source         TEXT NOT NULL CHECK (source IN ('ai', 'user')),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX holds_analysis_id_idx ON holds (analysis_id);
CREATE INDEX holds_color_group_id_idx ON holds (color_group_id);

-- At most one suggested Beta per analysis; regenerating replaces it and
-- corrections delete it.
CREATE TABLE betas (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    analysis_id        UUID NOT NULL UNIQUE REFERENCES analyses (id) ON DELETE CASCADE,
    overall_confidence DOUBLE PRECISION NOT NULL
                       CHECK (overall_confidence >= 0 AND overall_confidence <= 1),
    notes              JSONB NOT NULL DEFAULT '[]'::jsonb,
    confirmed          BOOLEAN NOT NULL DEFAULT FALSE,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE beta_steps (
    beta_id    UUID NOT NULL REFERENCES betas (id) ON DELETE CASCADE,
    position   INTEGER NOT NULL CHECK (position >= 1),
    hold_id    UUID NOT NULL REFERENCES holds (id) ON DELETE CASCADE,
    confidence DOUBLE PRECISION NOT NULL CHECK (confidence >= 0 AND confidence <= 1),
    PRIMARY KEY (beta_id, position)
);
