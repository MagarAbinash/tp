-- +goose Up
-- +goose StatementBegin
-- Drop the foreign key constraint first (required before dropping primary key)
ALTER TABLE symbol_parameter
DROP FOREIGN KEY fk_symbol_parameter_symbol;

-- Drop the existing primary key on symbol_id
ALTER TABLE symbol_parameter
DROP PRIMARY KEY;

-- Add new auto-increment id column as primary key
ALTER TABLE symbol_parameter
ADD COLUMN id INTEGER AUTO_INCREMENT PRIMARY KEY FIRST;

-- Add index on symbol_id for faster lookups
CREATE INDEX idx_symbol_parameter_symbol_id ON symbol_parameter (symbol_id);

-- Re-add the foreign key constraint
ALTER TABLE symbol_parameter ADD CONSTRAINT fk_symbol_parameter_symbol FOREIGN KEY (symbol_id) REFERENCES symbol (id) ON DELETE CASCADE ON UPDATE CASCADE;

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
-- Drop the foreign key constraint
ALTER TABLE symbol_parameter
DROP FOREIGN KEY fk_symbol_parameter_symbol;

-- Drop the index on symbol_id
DROP INDEX idx_symbol_parameter_symbol_id ON symbol_parameter;

-- Drop the id column (this will also drop the primary key)
ALTER TABLE symbol_parameter
DROP COLUMN id;

-- Restore symbol_id as primary key
ALTER TABLE symbol_parameter ADD PRIMARY KEY (symbol_id);

-- Re-add the original foreign key constraint
ALTER TABLE symbol_parameter ADD CONSTRAINT fk_symbol_parameter_symbol FOREIGN KEY (symbol_id) REFERENCES symbol (id) ON DELETE CASCADE ON UPDATE CASCADE;

-- +goose StatementEnd