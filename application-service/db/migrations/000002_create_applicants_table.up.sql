CREATE TABLE IF NOT EXISTS applicants (
    id                  BIGINT          NOT NULL AUTO_INCREMENT,
    application_id      VARCHAR(128)    NOT NULL,
    nik                 VARCHAR(255)    NOT NULL COMMENT 'Encrypted / hashed',
    full_name           VARCHAR(255)    NOT NULL,
    place_of_birth      VARCHAR(100)    NOT NULL,
    date_of_birth       DATE            NOT NULL,
    gender              VARCHAR(20)     NOT NULL,
    marital_status      VARCHAR(30)     NOT NULL,
    nationality         VARCHAR(10)     NOT NULL DEFAULT 'WNI' COMMENT 'WNI / WNA',
    mother_maiden_name  VARCHAR(255)    NOT NULL,
    phone_number        VARCHAR(30)     NOT NULL,
    email               VARCHAR(255)    NOT NULL,
    npwp                VARCHAR(50)     NULL,
    created_at          DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    PRIMARY KEY (id),
    UNIQUE KEY uk_applicants_application_id (application_id),
    INDEX idx_applicants_nik (nik),
    INDEX idx_applicants_email (email)
)
ENGINE = InnoDB
DEFAULT CHARSET = utf8mb4
COLLATE = utf8mb4_unicode_ci;
