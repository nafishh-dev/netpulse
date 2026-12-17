CREATE TABLE monitors (
    id BIGINT NOT NULL AUTO_INCREMENT,
    user_id BIGINT NOT NULL,
    name VARCHAR(100) NOT NULL,
    url VARCHAR(500) NOT NULL,
    interval_seconds INT NOT NULL DEFAULT 60,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    last_status ENUM('PENDING', 'UP', 'DOWN') NOT NULL DEFAULT 'PENDING',
    last_status_code INT NULL,
    last_latency_ms INT NULL,
    last_security_score INT NULL,
    last_checked_at TIMESTAMP NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY monitors_user_id_id_idx (user_id, id),
    KEY monitors_user_created_idx (user_id, created_at),
    KEY monitors_active_checked_idx (is_active, last_checked_at),
    CONSTRAINT monitors_user_id_fk
        FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
