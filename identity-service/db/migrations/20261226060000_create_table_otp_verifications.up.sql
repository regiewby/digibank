CREATE TABLE IF NOT EXISTS otp_verifications
(
    id           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    challenge_id VARCHAR(128) NOT NULL,
    user_id      VARCHAR(128) NOT NULL,
    target       VARCHAR(255) NOT NULL,
    channel      VARCHAR(32)  NOT NULL,
    purpose      VARCHAR(50)  NOT NULL,
    code_hash    VARCHAR(64)  NOT NULL,
    attempts     INT UNSIGNED NOT NULL DEFAULT 0,
    max_attempts INT UNSIGNED NOT NULL DEFAULT 3,
    status       VARCHAR(32)  NOT NULL DEFAULT 'PENDING',
    expires_at   TIMESTAMP    NOT NULL,
    verified_at  TIMESTAMP    NULL,
    created_at   TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    UNIQUE KEY uk_otp_challenge_id (challenge_id),
    INDEX idx_otp_target_purpose_status (target, purpose, status),
    INDEX idx_otp_user_id (user_id),
    INDEX idx_otp_expires_at (expires_at)
) ENGINE = InnoDB
  DEFAULT CHARSET = utf8mb4
  COLLATE = utf8mb4_unicode_ci
  COMMENT = 'OTP verification challenges for signup and first-time login';
