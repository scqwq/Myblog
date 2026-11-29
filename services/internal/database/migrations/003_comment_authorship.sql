ALTER TABLE comments
    ADD COLUMN user_id bigint REFERENCES users (id) ON DELETE SET NULL,
    ADD COLUMN edited_at timestamptz,
    ADD CONSTRAINT comments_edited_at_check
        CHECK (edited_at IS NULL OR edited_at >= created_at);

CREATE INDEX comments_user_id_idx ON comments (user_id) WHERE user_id IS NOT NULL;
