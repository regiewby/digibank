CREATE TABLE IF NOT EXISTS users
(
    id                    BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id               VARCHAR(128) NOT NULL,
    phone_number          VARCHAR(128) NULL,
    phone_verified_at     TIMESTAMP    NULL,
    email                 VARCHAR(255) NULL,
    email_verified_at     TIMESTAMP    NULL,
    pin_hash              VARCHAR(255) NULL,
    status                VARCHAR(32)  NOT NULL DEFAULT 'PENDING_VERIFICATION',
    failed_login_attempts INT UNSIGNED NOT NULL DEFAULT 0,
    failed_pin_attempts   INT UNSIGNED NOT NULL DEFAULT 0,
    locked_until          TIMESTAMP    NULL,
    mfa_enabled           TINYINT(1)   NOT NULL DEFAULT 0,
    password_changed_at   TIMESTAMP    NULL,
    pin_changed_at        TIMESTAMP    NULL,
    last_login_at         TIMESTAMP    NULL,
    pin_failed_attempts   INT UNSIGNED NULL,
    pin_locked_until      TIMESTAMP    NULL,
    pin_updated_at        TIMESTAMP    NULL,
    created_at            TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at            TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at            TIMESTAMP    NULL,

    UNIQUE KEY uk_users_user_id (user_id),
    UNIQUE KEY uk_users_phone_number (phone_number),
    UNIQUE KEY uk_users_email (email),
    INDEX idx_users_status (status),
    INDEX idx_users_deleted_at (deleted_at),

    CONSTRAINT chk_users_identifier CHECK (phone_number IS NOT NULL OR email IS NOT NULL)
) ENGINE = InnoDB
  DEFAULT CHARSET = utf8mb4
  COLLATE = utf8mb4_unicode_ci
  COMMENT = 'Core user identities and authentication credentials';
