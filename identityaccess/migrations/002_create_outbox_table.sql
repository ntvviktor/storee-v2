CREATE TABLE IF NOT EXISTS outbox (
    event_id VARCHAR(36) PRIMARY KEY,
    event_type VARCHAR(100) NOT NULL,
    aggregate_id VARCHAR(36) NOT NULL,
    payload TEXT NOT NULL,
    occurred_at DATETIME NOT NULL,
    processed BOOLEAN NOT NULL DEFAULT FALSE,
    processed_at DATETIME NULL,
    error_message TEXT NULL,
    failed_at DATETIME NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_processed (processed),
    INDEX idx_event_type (event_type),
    INDEX idx_aggregate_id (aggregate_id),
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
