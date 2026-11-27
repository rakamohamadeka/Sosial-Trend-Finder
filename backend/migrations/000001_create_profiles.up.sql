CREATE TABLE IF NOT EXISTS public.profiles (
    id          UUID PRIMARY KEY REFERENCES auth.users (id) ON DELETE CASCADE,
    email       TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Semua akses data lewat Fiber (role postgres, melewati RLS).
-- RLS tanpa policy memblokir akses langsung lewat Supabase Data API.
ALTER TABLE public.profiles ENABLE ROW LEVEL SECURITY;