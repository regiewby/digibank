CREATE TABLE IF NOT EXISTS sessions
(
    id                 BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    session_id         VARCHAR(128) NOT NULL,
    user_id            VARCHAR(128) NOT NULL,
    refresh_token_hash VARCHAR(64)  NOT NULL,
    status             VARCHAR(32)  NOT NULL DEFAULT 'ACTIVE',
    last_active_at     TIMESTAMP    NULL,
    expires_at         TIMESTAMP    NOT NULL,
    revoked_at         TIMESTAMP    NULL,
    created_at         TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at         TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    UNIQUE KEY uk_sessions_session_id (session_id),
    UNIQUE KEY uk_sessions_refresh_token_hash (refresh_token_hash),
    INDEX idx_sessions_user_status (user_id, status),
    INDEX idx_sessions_expires_at (expires_at)
) ENGINE = InnoDB
  DEFAULT CHARSET = utf8mb4
  COLLATE = utf8mb4_unicode_ci
  COMMENT = 'User authentication sessions';
