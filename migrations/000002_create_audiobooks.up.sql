CREATE TABLE audiobooks (
    id BIGSERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    descr TEXT NOT NULL,
    cover_image TEXT,
    published_at DATE NOT NULL,
    added_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);