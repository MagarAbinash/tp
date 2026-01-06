-- +goose Up
-- +goose StatementBegin
-- 1. Create Symbol Categories
CREATE TABLE symbol_category (
    id INTEGER AUTO_INCREMENT PRIMARY KEY,
    category VARCHAR(50) NOT NULL UNIQUE,
    description VARCHAR(255),
    leverage int NOT NULL DEFAULT 1,
    commission DECIMAL(15, 5) NOT NULL DEFAULT 0,
    markup DECIMAL(15, 5) NOT NULL DEFAULT 0,
    slippage DECIMAL(15, 5) NOT NULL DEFAULT 0,
    long_swap DECIMAL(15, 5) NOT NULL DEFAULT 0,
    short_swap DECIMAL(15, 5) NOT NULL DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    archived_at TIMESTAMP NULL
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

-- 2. Create Symbol Definitions
CREATE TABLE symbol (
    id INTEGER AUTO_INCREMENT PRIMARY KEY,
    symbol VARCHAR(50) NOT NULL UNIQUE,
    category_id INTEGER NOT NULL,
    description VARCHAR(255),
    contract_size INT NOT NULL DEFAULT 100000,
    digit INT NOT NULL DEFAULT 5,
    quote_ccy VARCHAR(10),
    min_lot DECIMAL(10, 2) NOT NULL DEFAULT 0.01,
    max_lot DECIMAL(10, 2) NOT NULL DEFAULT 100.00,
    lot_step DECIMAL(10, 2) NOT NULL DEFAULT 0.01,
    trading_hours TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    archived_at TIMESTAMP NULL,
    CONSTRAINT fk_symbol_category FOREIGN KEY (category_id) REFERENCES symbol_category (id) ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

-- 3. Create History (Minute Bars)
CREATE TABLE minute_bars (
    symbol_id INTEGER NOT NULL,
    timestamp TIMESTAMP NOT NULL,
    open_bid DECIMAL(20, 8) NOT NULL,
    high_bid DECIMAL(20, 8) NOT NULL,
    low_bid DECIMAL(20, 8) NOT NULL,
    close_bid DECIMAL(20, 8) NOT NULL,
    open_ask DECIMAL(20, 8) NOT NULL,
    high_ask DECIMAL(20, 8) NOT NULL,
    low_ask DECIMAL(20, 8) NOT NULL,
    close_ask DECIMAL(20, 8) NOT NULL,
    tick_count INTEGER NOT NULL DEFAULT 0,
    volume DECIMAL(20, 8) NOT NULL DEFAULT 0,
    last_updated TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    -- Composite Primary Key for speed (Clustered Index)
    PRIMARY KEY (symbol_id, timestamp),
    CONSTRAINT fk_minute_bars_symbol FOREIGN KEY (symbol_id) REFERENCES symbol (id) ON DELETE CASCADE
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

-- 4. Create Symbol Params
CREATE TABLE symbol_parameter (
    symbol_id int NOT NULL,
    leverage int NOT NULL DEFAULT 1,
    commission DECIMAL(15, 5) NOT NULL DEFAULT 0,
    markup DECIMAL(15, 5) NOT NULL DEFAULT 0,
    slippage DECIMAL(15, 5) NOT NULL DEFAULT 0,
    long_swap DECIMAL(15, 5) NOT NULL DEFAULT 0,
    short_swap DECIMAL(15, 5) NOT NULL DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    archived_at TIMESTAMP NULL,
    PRIMARY KEY (symbol_id),
    CONSTRAINT fk_symbol_parameter_symbol FOREIGN KEY (symbol_id) REFERENCES symbol (id) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
-- Drop in reverse order of dependency
DROP TABLE IF EXISTS minute_bars;

DROP TABLE IF EXISTS symbol_parameter;

DROP TABLE IF EXISTS symbol;

DROP TABLE IF EXISTS symbol_category;

-- +goose StatementEnd