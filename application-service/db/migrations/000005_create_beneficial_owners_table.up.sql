CREATE TABLE IF NOT EXISTS beneficial_owners (
    id                  BIGINT          NOT NULL AUTO_INCREMENT,
    application_id      VARCHAR(128)    NOT NULL,
    full_name           VARCHAR(255)    NOT NULL,
    nik                 VARCHAR(255)    NOT NULL COMMENT 'Encrypted / hashed',
    date_of_birth       DATE            NOT NULL,
    relationship        VARCHAR(100)    NOT NULL,
    source_of_funds     VARCHAR(100)    NOT NULL,
    created_at          DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    PRIMARY KEY (id),
    INDEX idx_beneficial_owners_application_id (application_id)
)
ENGINE = InnoDB
DEFAULT CHARSET = utf8mb4
COLLATE = utf8mb4_unicode_ci;
