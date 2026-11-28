CREATE TABLE public.trend_snapshots (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       UUID NOT NULL REFERENCES auth.users (id) ON DELETE CASCADE,
    keyword_id    UUID NOT NULL,
    platform_id   SMALLINT NOT NULL REFERENCES public.platforms (id),
    region        TEXT NOT NULL,
    query_params  JSONB NOT NULL DEFAULT '{}'::jsonb,
    raw_data      JSONB NOT NULL,
    captured_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (id, keyword_id, user_id),
    FOREIGN KEY (keyword_id, user_id)
        REFERENCES public.keywords (id, user_id) ON DELETE CASCADE
);

ALTER TABLE public.trend_snapshots ENABLE ROW LEVEL SECURITY;

CREATE INDEX idx_trend_snapshots_user_id ON public.trend_snapshots (user_id);
CREATE INDEX idx_trend_snapshots_keyword_captured ON public.trend_snapshots (keyword_id, captured_at DESC);
CREATE INDEX idx_trend_snapshots_captured_at ON public.trend_snapshots (captured_at);

CREATE TABLE public.trend_metrics (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES auth.users (id) ON DELETE CASCADE,
    keyword_id   UUID NOT NULL,
    snapshot_id  UUID NOT NULL,
    name         TEXT NOT NULL,
    value        NUMERIC,
    label        TEXT,
    observed_at  TIMESTAMPTZ NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- Snapshot harus milik keyword dan user yang sama.
    FOREIGN KEY (snapshot_id, keyword_id, user_id)
        REFERENCES public.trend_snapshots (id, keyword_id, user_id) ON DELETE CASCADE
);

ALTER TABLE public.trend_metrics ENABLE ROW LEVEL SECURITY;

CREATE INDEX idx_trend_metrics_user_id ON public.trend_metrics (user_id);
CREATE INDEX idx_trend_metrics_keyword_observed ON public.trend_metrics (keyword_id, observed_at);
CREATE INDEX idx_trend_metrics_snapshot_id ON public.trend_metrics (snapshot_id);
