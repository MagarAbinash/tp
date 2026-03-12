-- +goose Up
-- +goose StatementBegin
-- Create the new relation table
CREATE TABLE symbol_category_relation (
    id INTEGER AUTO_INCREMENT PRIMARY KEY,
    symbol_id INTEGER NOT NULL,
    category_id INTEGER NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    archived_at TIMESTAMP NULL,
    CONSTRAINT fk_scr_symbol FOREIGN KEY (symbol_id) REFERENCES symbol (id) ON DELETE CASCADE,
    CONSTRAINT fk_scr_category FOREIGN KEY (category_id) REFERENCES symbol_category (id) ON DELETE CASCADE
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

-- Migrate existing data to the relation table
INSERT INTO
    symbol_category_relation (symbol_id, category_id)
SELECT
    id,
    category_id
FROM
    symbol
WHERE
    archived_at IS NULL;

-- Drop the foreign key constraint first
ALTER TABLE symbol
DROP FOREIGN KEY fk_symbol_category;

-- Now drop the category_id column
ALTER TABLE symbol
DROP COLUMN category_id;

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
-- Add back the category_id column to symbol table
ALTER TABLE symbol
ADD COLUMN category_id INTEGER NOT NULL;

-- Restore data from relation table
UPDATE symbol s
INNER JOIN symbol_category_relation scr ON s.id = scr.symbol_id
SET
    s.category_id = scr.category_id
WHERE
    scr.archived_at IS NULL;

-- Recreate the foreign key constraint
ALTER TABLE symbol ADD CONSTRAINT fk_symbol_category FOREIGN KEY (category_id) REFERENCES symbol_category (id) ON DELETE RESTRICT ON UPDATE CASCADE;

-- Drop the relation table
DROP TABLE symbol_category_relation;

-- +goose StatementEnd