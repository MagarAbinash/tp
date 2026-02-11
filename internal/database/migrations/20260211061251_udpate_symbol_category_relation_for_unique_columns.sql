-- +goose Up
-- +goose StatementBegin
ALTER TABLE symbol_category_relation ADD UNIQUE KEY unique_symbol_category (symbol_id, category_id);

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
ALTER TABLE symbol_category_relation
DROP INDEX unique_symbol_category;

-- +goose StatementEnd