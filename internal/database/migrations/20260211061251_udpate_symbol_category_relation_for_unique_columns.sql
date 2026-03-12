-- +goose Up
-- +goose StatementBegin
-- Remove duplicate entries, keeping the one with the smallest id
DELETE t1
FROM
    symbol_category_relation t1
    INNER JOIN symbol_category_relation t2
WHERE
    t1.id > t2.id
    AND t1.symbol_id = t2.symbol_id
    AND t1.category_id = t2.category_id;

ALTER TABLE symbol_category_relation ADD UNIQUE KEY unique_symbol_category (symbol_id, category_id);

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
SET @idx_exists = (
    SELECT COUNT(*) FROM information_schema.STATISTICS
    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'symbol_category_relation' AND INDEX_NAME = 'unique_symbol_category'
);
SET @sql_drop_idx = IF(@idx_exists > 0,
    'ALTER TABLE symbol_category_relation DROP INDEX unique_symbol_category',
    'SELECT "Index does not exist" AS msg');
PREPARE stmt FROM @sql_drop_idx;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- +goose StatementEnd