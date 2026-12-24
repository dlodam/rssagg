-- +goose Up
-- API keys are generated in Go with crypto/rand. The old default used random(),
-- which is not cryptographically secure.
ALTER TABLE users ALTER COLUMN api_key DROP DEFAULT;

-- +goose Down
ALTER TABLE users ALTER COLUMN api_key SET DEFAULT(
    encode(sha256(random()::text::bytea), 'hex')
);
