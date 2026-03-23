-- +goose Up
-- +goose StatementBegin
-- Remove UNIQUE constraint from symbol column
ALTER TABLE symbol
DROP INDEX symbol;

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
-- Restore UNIQUE constraint on symbol column
-- First, clean up any duplicates that might have been added while the constraint was removed
DELETE s1 FROM symbol s1
INNER JOIN symbol s2
WHERE s1.id > s2.id AND s1.symbol = s2.symbol;

ALTER TABLE symbol ADD UNIQUE INDEX symbol (symbol);

-- +goose StatementEnd