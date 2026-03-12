-- +goose Up
-- +goose StatementBegin
-- 1. ADD columns on symbol: display_symbol and category_id (only if they don't exist)
SET @col_display = (
    SELECT COUNT(*) FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'symbol' AND COLUMN_NAME = 'display_symbol'
);
SET @sql_add_display = IF(@col_display = 0,
    'ALTER TABLE symbol ADD COLUMN display_symbol TEXT',
    'SELECT "display_symbol already exists" AS msg');
PREPARE stmt FROM @sql_add_display;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @col_cat = (
    SELECT COUNT(*) FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'symbol' AND COLUMN_NAME = 'category_id'
);
SET @sql_add_cat = IF(@col_cat = 0,
    'ALTER TABLE symbol ADD COLUMN category_id INTEGER DEFAULT NULL',
    'SELECT "category_id already exists" AS msg');
PREPARE stmt FROM @sql_add_cat;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 2. UPDATE existing symbols (category_id <= 6 AND category_id != 0) with display_symbol and category_id
UPDATE symbol s
INNER JOIN symbol_category_relation scr ON scr.symbol_id = s.id
SET s.display_symbol = s.symbol,
    s.category_id = scr.category_id
WHERE scr.category_id <= 6 
  AND scr.category_id != 0
  AND s.display_symbol IS NULL;

-- 3. Insert new symbol records for categories > 6 (avoid duplicates)
INSERT INTO symbol (
    symbol,
    description,
    contract_size,
    digit,
    quote_ccy,
    min_lot,
    max_lot,
    lot_step,
    trading_hours,
    display_symbol
)
SELECT 
    s.symbol, 
    s.description, 
    scr.contract_size, 
    scr.digit, 
    s.quote_ccy, 
    scr.min_lot, 
    scr.max_lot, 
    scr.lot_step, 
    scr.trading_hours, 
    CONCAT(s.symbol, ':', sc.category) as display_symbol_value
FROM symbol s
INNER JOIN symbol_category_relation scr ON scr.symbol_id = s.id 
INNER JOIN symbol_category sc ON sc.id = scr.category_id
WHERE scr.category_id > 6
  AND NOT EXISTS (
    SELECT 1 FROM symbol s2 
    WHERE s2.display_symbol = CONCAT(s.symbol, ':', sc.category)
  );

-- 4. Update newly inserted symbols (category_id > 6) with their correct category_id
UPDATE symbol s
INNER JOIN symbol_category sc ON SUBSTRING_INDEX(s.display_symbol, ':', -1) = sc.category
SET s.category_id = sc.id
WHERE s.category_id IS NULL 
  AND s.display_symbol LIKE '%:%' 
  AND sc.id > 6;

-- 5. Delete symbols with category_id = 0 (invalid data)
DELETE FROM symbol WHERE category_id = 0;

-- 6. Make category_id NOT NULL after data migration (only if not already set)
SET @column_nullable = (
    SELECT IS_NULLABLE 
    FROM information_schema.COLUMNS 
    WHERE TABLE_SCHEMA = DATABASE() 
    AND TABLE_NAME = 'symbol' 
    AND COLUMN_NAME = 'category_id'
);

SET @sql_modify = IF(@column_nullable = 'YES',
    'ALTER TABLE symbol MODIFY COLUMN category_id INTEGER NOT NULL',
    'SELECT "Column already NOT NULL" AS msg');

PREPARE stmt FROM @sql_modify;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 7. Add foreign key constraint to symbol for category_id (only if not exists)
SET @fk_exists = (
    SELECT COUNT(*) 
    FROM information_schema.TABLE_CONSTRAINTS 
    WHERE CONSTRAINT_NAME = 'fk_symbol_category' 
    AND TABLE_SCHEMA = DATABASE() 
    AND TABLE_NAME = 'symbol'
);

SET @sql_fk = IF(@fk_exists = 0, 
    'ALTER TABLE symbol ADD CONSTRAINT fk_symbol_category FOREIGN KEY (category_id) REFERENCES symbol_category (id) ON DELETE RESTRICT ON UPDATE CASCADE',
    'SELECT "FK already exists" AS msg');

PREPARE stmt FROM @sql_fk;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 8. Drop symbol_category_relation table (only if exists)
DROP TABLE IF EXISTS symbol_category_relation;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- 1. Recreate symbol_category_relation table
CREATE TABLE IF NOT EXISTS symbol_category_relation (
    id INTEGER AUTO_INCREMENT PRIMARY KEY,
    symbol_id INTEGER NOT NULL,
    category_id INTEGER NOT NULL,
    contract_size INT NOT NULL DEFAULT 100000,
    digit INT NOT NULL DEFAULT 5,
    min_lot DECIMAL(10, 2) NOT NULL DEFAULT 0.01,
    max_lot DECIMAL(10, 2) NOT NULL DEFAULT 100.00,
    lot_step DECIMAL(10, 2) NOT NULL DEFAULT 0.01,
    trading_hours TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    archived_at TIMESTAMP NULL,
    CONSTRAINT fk_scr_symbol FOREIGN KEY (symbol_id) REFERENCES symbol (id) ON DELETE CASCADE,
    CONSTRAINT fk_scr_category FOREIGN KEY (category_id) REFERENCES symbol_category (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 2. Migrate existing data back to the relation table
INSERT INTO symbol_category_relation (symbol_id, category_id, contract_size, digit, min_lot, max_lot, lot_step, trading_hours)
SELECT 
    id, 
    category_id,
    COALESCE(contract_size, 100000),
    COALESCE(digit, 5),
    COALESCE(min_lot, 0.01),
    COALESCE(max_lot, 100.00),
    COALESCE(lot_step, 0.01),
    trading_hours
FROM symbol
WHERE archived_at IS NULL AND category_id != 0;

-- 3. Drop the foreign key constraint (only if exists)
SET @fk_exists = (
    SELECT COUNT(*) 
    FROM information_schema.TABLE_CONSTRAINTS 
    WHERE CONSTRAINT_NAME = 'fk_symbol_category' 
    AND TABLE_SCHEMA = DATABASE() 
    AND TABLE_NAME = 'symbol'
);

SET @sql_drop_fk = IF(@fk_exists > 0,
    'ALTER TABLE symbol DROP FOREIGN KEY fk_symbol_category',
    'SELECT "FK does not exist" AS msg');

PREPARE stmt FROM @sql_drop_fk;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 4. Drop the category_id column (only if it exists)
SET @col_cat_exists = (
    SELECT COUNT(*) FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'symbol' AND COLUMN_NAME = 'category_id'
);
SET @sql_drop_cat = IF(@col_cat_exists > 0,
    'ALTER TABLE symbol DROP COLUMN category_id',
    'SELECT "category_id does not exist" AS msg');
PREPARE stmt FROM @sql_drop_cat;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 5. Delete duplicate symbols created for category_id > 6
DELETE FROM symbol 
WHERE display_symbol LIKE '%:%';

-- 6. Drop display_symbol column (only if it exists)
SET @col_disp_exists = (
    SELECT COUNT(*) FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'symbol' AND COLUMN_NAME = 'display_symbol'
);
SET @sql_drop_disp = IF(@col_disp_exists > 0,
    'ALTER TABLE symbol DROP COLUMN display_symbol',
    'SELECT "display_symbol does not exist" AS msg');
PREPARE stmt FROM @sql_drop_disp;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
-- +goose StatementEnd