-- Initial schema for a new database; existing databases require migrations.
BEGIN;

CREATE TABLE public.users (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    login text NOT NULL UNIQUE,
    password_hash text NOT NULL,
    refresh_token text NOT NULL,
    expires_at timestamptz NOT NULL,
    created_at timestamptz DEFAULT now() NOT NULL,

    CONSTRAINT users_login_not_empty CHECK (length(btrim(login)) > 0),
    CONSTRAINT users_password_hash_not_empty CHECK (length(password_hash) > 0),
    CONSTRAINT users_access_token_not_empty CHECK (length(refresh_token) > 0)
);

CREATE INDEX users_access_token_idx ON public.users (refresh_token);

COMMIT;

