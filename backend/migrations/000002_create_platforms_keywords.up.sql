CREATE TABLE public.platforms (
    id          SMALLINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code        TEXT NOT NULL UNIQUE,
    name        TEXT NOT NULL,
    is_active   BOOLEAN NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE public.platforms ENABLE ROW LEVEL SECURITY;

INSERT INTO public.platforms (code, name, is_active) VALUES
    ('youtube', 'YouTube', true),
    ('wikipedia', 'Wikipedia', true),
    ('google_trends', 'Google Trends', false);

CREATE TABLE public.keywords (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES auth.users (id) ON DELETE CASCADE,
    term        TEXT NOT NULL CHECK (btrim(term) <> ''),
    region      TEXT NOT NULL DEFAULT 'ID',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- Index unik ini juga melayani filter user_id.
    UNIQUE (user_id, term, region),
    -- Target foreign key gabungan agar pemilik data turunan selalu cocok.
    UNIQUE (id, user_id)
);

ALTER TABLE public.keywords ENABLE ROW LEVEL SECURITY;
