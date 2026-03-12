-- +goose Up
-- +goose StatementBegin
-- Remove UNIQUE constraint from symbol column
ALTER TABLE symbol
DROP INDEX symbol;

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
-- Restore UNIQUE constraint on symbol column
ALTER TABLE symbol ADD UNIQUE INDEX symbol (symbol);

-- +goose StatementEnd