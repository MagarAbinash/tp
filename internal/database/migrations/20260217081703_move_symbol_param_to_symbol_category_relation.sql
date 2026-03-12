-- +goose Up
-- +goose StatementBegin
ALTER TABLE symbol_category_relation
ADD COLUMN contract_size INT NOT NULL DEFAULT 100000,
ADD COLUMN digit INT NOT NULL DEFAULT 5,
ADD COLUMN min_lot DECIMAL(10, 2) NOT NULL DEFAULT 0.01,
ADD COLUMN max_lot DECIMAL(10, 2) NOT NULL DEFAULT 100.00,
ADD COLUMN lot_step DECIMAL(10, 2) NOT NULL DEFAULT 0.01,
ADD COLUMN trading_hours TEXT;

UPDATE symbol_category_relation scr
JOIN symbol s ON s.id = scr.symbol_id
SET
    scr.contract_size = s.contract_size,
    scr.digit = s.digit,
    scr.min_lot = s.min_lot,
    scr.max_lot = s.max_lot,
    scr.lot_step = s.lot_step,
    scr.trading_hours = s.trading_hours;

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
ALTER TABLE symbol_category_relation
DROP COLUMN contract_size,
DROP COLUMN digit,
DROP COLUMN min_lot,
DROP COLUMN max_lot,
DROP COLUMN lot_step,
DROP COLUMN trading_hours;

-- +goose StatementEnd