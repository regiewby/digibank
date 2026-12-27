CREATE TABLE IF NOT EXISTS applications (
    id                  BIGINT          NOT NULL AUTO_INCREMENT,
    application_id      VARCHAR(128)    NOT NULL COMMENT 'Public UUID for the application',
    user_id             VARCHAR(128)    NOT NULL COMMENT 'External UUID from identity-service users.user_id',
    product_code        VARCHAR(50)     NOT NULL,
    account_type        VARCHAR(50)     NOT NULL,
    purpose_of_opening  VARCHAR(100)    NULL,
    `status`            VARCHAR(20)     NOT NULL DEFAULT 'DRAFT' COMMENT 'DRAFT, SUBMITTED, APPROVED, REJECTED, EXPIRED',
    submitted_at        DATETIME        NULL,
    created_at          DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    PRIMARY KEY (id),
    UNIQUE KEY uk_applications_application_id (application_id),
    INDEX idx_applications_user_id_status (user_id, `status`),
    INDEX idx_applications_status_created_at (`status`, created_at)
)
ENGINE = InnoDB
DEFAULT CHARSET = utf8mb4
COLLATE = utf8mb4_unicode_ci;
