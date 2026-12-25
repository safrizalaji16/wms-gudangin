-- Embedded in every JWT. Bumping it revokes the tokens issued before the bump.
ALTER TABLE users
    ADD COLUMN token_version INT NOT NULL DEFAULT 1;
