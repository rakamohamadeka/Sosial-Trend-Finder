CREATE TABLE public.search_jobs (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       UUID NOT NULL REFERENCES auth.users (id) ON DELETE CASCADE,
    type          TEXT NOT NULL CHECK (type IN ('fetch_trend', 'ai_analysis')),
    payload       JSONB NOT NULL DEFAULT '{}'::jsonb,
    status        TEXT NOT NULL DEFAULT 'pending'
                  CHECK (status IN ('pending', 'running', 'done', 'failed')),
    attempts      INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    max_attempts  INTEGER NOT NULL DEFAULT 3 CHECK (max_attempts > 0),
    run_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    locked_at     TIMESTAMPTZ,
    last_error    TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (id, user_id)
);

ALTER TABLE public.search_jobs ENABLE ROW LEVEL SECURITY;

CREATE INDEX idx_search_jobs_user_id ON public.search_jobs (user_id);
CREATE INDEX idx_search_jobs_status_run_at ON public.search_jobs (status, run_at);
