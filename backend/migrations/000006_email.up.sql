ALTER TABLE users ADD COLUMN verified_at timestamptz;
CREATE TABLE email_tokens (
 user_id bigint NOT NULL REFERENCES users ON DELETE CASCADE,
 purpose text NOT NULL CHECK (purpose IN ('verify','reset')),
 digest bytea NOT NULL UNIQUE,
 created_at timestamptz NOT NULL DEFAULT now(),
 expires_at timestamptz NOT NULL,
 PRIMARY KEY (user_id,purpose)
);
