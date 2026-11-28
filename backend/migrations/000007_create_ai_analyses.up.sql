CREATE TABLE public.ai_analyses (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id            UUID NOT NULL REFERENCES auth.users (id) ON DELETE CASCADE,
    keyword_id         UUID NOT NULL,
    job_id             UUID,
    data_hash          TEXT NOT NULL,
    model              TEXT NOT NULL,
    result             JSONB NOT NULL,
    prompt_tokens      INTEGER NOT NULL DEFAULT 0 CHECK (prompt_tokens >= 0),
    completion_tokens  INTEGER NOT NULL DEFAULT 0 CHECK (completion_tokens >= 0),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (keyword_id, user_id)
        REFERENCES public.keywords (id, user_id) ON DELETE CASCADE,
    FOREIGN KEY (job_id, user_id)
        REFERENCES public.search_jobs (id, user_id) ON DELETE SET NULL (job_id)
);

ALTER TABLE public.ai_analyses ENABLE ROW LEVEL SECURITY;

CREATE INDEX idx_ai_analyses_user_id ON public.ai_analyses (user_id);
CREATE INDEX idx_ai_analyses_keyword_hash ON public.ai_analyses (keyword_id, data_hash);
CREATE INDEX idx_ai_analyses_job_id ON public.ai_analyses (job_id);
