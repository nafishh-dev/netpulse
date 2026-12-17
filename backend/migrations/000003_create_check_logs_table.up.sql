CREATE TABLE check_logs (
    id BIGINT NOT NULL AUTO_INCREMENT,
    monitor_id BIGINT NOT NULL,
    status ENUM('UP', 'DOWN') NOT NULL,
    status_code INT NULL,
    latency_ms INT NOT NULL,
    security_score INT NOT NULL,
    headers_snapshot JSON NOT NULL,
    error_message VARCHAR(255) NULL,
    checked_at TIMESTAMP NOT NULL,
    PRIMARY KEY (id),
    KEY check_logs_monitor_checked_idx (monitor_id, checked_at DESC),
    CONSTRAINT check_logs_monitor_id_fk
        FOREIGN KEY (monitor_id) REFERENCES monitors (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
