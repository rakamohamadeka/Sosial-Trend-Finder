CREATE TABLE public.related_keywords (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES auth.users (id) ON DELETE CASCADE,
    keyword_id   UUID NOT NULL,
    platform_id  SMALLINT NOT NULL REFERENCES public.platforms (id),
    term         TEXT NOT NULL CHECK (btrim(term) <> ''),
    score        NUMERIC,
    source       TEXT NOT NULL,
    captured_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (keyword_id, user_id)
        REFERENCES public.keywords (id, user_id) ON DELETE CASCADE
);

ALTER TABLE public.related_keywords ENABLE ROW LEVEL SECURITY;

CREATE INDEX idx_related_keywords_user_id ON public.related_keywords (user_id);
CREATE INDEX idx_related_keywords_keyword_captured ON public.related_keywords (keyword_id, captured_at DESC);
