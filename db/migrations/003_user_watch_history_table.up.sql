CREATE TABLE user_watch_history (
    id BIGSERIAL,
    user_id BIGINT NOT NULL,
    content_id BIGINT NOT NULL,
    watched_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CONSTRAINT user_watch_history_pkey PRIMARY KEY (id),
    CONSTRAINT user_watch_history_user_id_fkey
        FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT user_watch_history_content_id_fkey
        FOREIGN KEY (content_id) REFERENCES content(id) ON DELETE CASCADE
);

CREATE INDEX idx_watch_history_user ON user_watch_history(user_id);
CREATE INDEX idx_watch_history_content ON user_watch_history(content_id);
CREATE INDEX idx_watch_history_composite ON user_watch_history(user_id, watched_at DESC);
