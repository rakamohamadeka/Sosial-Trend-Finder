CREATE TABLE public.search_histories (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES auth.users (id) ON DELETE CASCADE,
    keyword_id   UUID NOT NULL,
    platform_id  SMALLINT NOT NULL REFERENCES public.platforms (id),
    job_id       UUID,
    time_range   TEXT NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (keyword_id, user_id)
        REFERENCES public.keywords (id, user_id) ON DELETE CASCADE,
    -- Hanya job_id yang dikosongkan; user_id tetap terisi.
    FOREIGN KEY (job_id, user_id)
        REFERENCES public.search_jobs (id, user_id) ON DELETE SET NULL (job_id)
);

ALTER TABLE public.search_histories ENABLE ROW LEVEL SECURITY;

CREATE INDEX idx_search_histories_user_created ON public.search_histories (user_id, created_at DESC);
CREATE INDEX idx_search_histories_keyword_id ON public.search_histories (keyword_id);
CREATE INDEX idx_search_histories_job_id ON public.search_histories (job_id);
