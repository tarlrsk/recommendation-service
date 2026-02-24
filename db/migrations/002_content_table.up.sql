CREATE TABLE content (
    id BIGSERIAL,
    title VARCHAR(255) NOT NULL,
    genre VARCHAR(50) NOT NULL,
    popularity_score DOUBLE PRECISION NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CONSTRAINT content_pkey PRIMARY KEY (id),
    CONSTRAINT content_popularity_score_non_negative_chk CHECK (popularity_score >= 0)
);

CREATE INDEX idx_content_genre ON content(genre);
CREATE INDEX idx_content_popularity ON content(popularity_score DESC);
