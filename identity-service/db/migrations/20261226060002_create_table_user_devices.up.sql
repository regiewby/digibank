CREATE TABLE IF NOT EXISTS user_devices
(
    id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    device_id   VARCHAR(128) NOT NULL,
    user_id     VARCHAR(128) NOT NULL,
    device_name VARCHAR(128) NULL,
    device_type VARCHAR(32)  NOT NULL,
    os_version  VARCHAR(64)  NULL,
    app_version VARCHAR(64)  NULL,
    push_token  VARCHAR(512) NULL,
    is_trusted  TINYINT(1)   NOT NULL DEFAULT 1,
    trusted_at  TIMESTAMP    NULL,
    last_seen_at TIMESTAMP   NULL,
    revoked_at  TIMESTAMP    NULL,
    created_at  TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at  TIMESTAMP    NULL,

    UNIQUE KEY uk_user_devices_user_device (user_id, device_id),
    INDEX idx_user_devices_user_id (user_id),
    INDEX idx_user_devices_deleted_at (deleted_at)
) ENGINE = InnoDB
  DEFAULT CHARSET = utf8mb4
  COLLATE = utf8mb4_unicode_ci
  COMMENT = 'Bound and trusted user devices';
