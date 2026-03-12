-- +goose Up
-- +goose StatementBegin
-- Add category_id column (nullable to handle existing rows)
ALTER TABLE symbol_parameter
ADD COLUMN category_id INTEGER NULL;

-- Add foreign key constraint
ALTER TABLE symbol_parameter ADD CONSTRAINT fk_symbol_parameter_category FOREIGN KEY (category_id) REFERENCES symbol_category (id) ON DELETE SET NULL ON UPDATE CASCADE;

-- Add index for better query performance
CREATE INDEX idx_symbol_parameter_category_id ON symbol_parameter (category_id);

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
-- Drop the foreign key constraint first (before dropping index)
ALTER TABLE symbol_parameter
DROP FOREIGN KEY fk_symbol_parameter_category;

-- Drop the index
DROP INDEX idx_symbol_parameter_category_id ON symbol_parameter;

-- Drop the column
ALTER TABLE symbol_parameter
DROP COLUMN category_id;

-- +goose StatementEnd