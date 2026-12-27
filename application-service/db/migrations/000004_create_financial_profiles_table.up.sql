CREATE TABLE IF NOT EXISTS financial_profiles (
    id                              BIGINT          NOT NULL AUTO_INCREMENT,
    application_id                  VARCHAR(128)    NOT NULL,
    occupation                      VARCHAR(100)    NOT NULL,
    employment_status               VARCHAR(50)     NOT NULL,
    company_name                    VARCHAR(255)    NULL,
    business_type                   VARCHAR(100)    NULL,
    source_of_funds                 VARCHAR(100)    NOT NULL,
    monthly_income_range            VARCHAR(50)     NOT NULL,
    estimated_monthly_transaction   VARCHAR(50)     NOT NULL,
    beneficial_owner_flag           BOOLEAN         NOT NULL DEFAULT FALSE,
    created_at                      DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at                      DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    PRIMARY KEY (id),
    UNIQUE KEY uk_financial_profiles_application_id (application_id)
)
ENGINE = InnoDB
DEFAULT CHARSET = utf8mb4
COLLATE = utf8mb4_unicode_ci;
