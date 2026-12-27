CREATE TABLE IF NOT EXISTS addresses (
    id                  BIGINT          NOT NULL AUTO_INCREMENT,
    application_id      VARCHAR(128)    NOT NULL,
    address_type        VARCHAR(20)     NOT NULL COMMENT 'KTP, DOMICILE, OFFICE',
    street_address      VARCHAR(500)    NOT NULL,
    rt                  VARCHAR(10)     NULL,
    rw                  VARCHAR(10)     NULL,
    province_code       VARCHAR(20)     NOT NULL,
    city_code           VARCHAR(20)     NOT NULL,
    district_code       VARCHAR(20)     NOT NULL,
    subdistrict_code    VARCHAR(20)     NOT NULL,
    postal_code         VARCHAR(10)     NOT NULL,
    created_at          DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    PRIMARY KEY (id),
    UNIQUE KEY uk_addresses_app_type (application_id, address_type)
)
ENGINE = InnoDB
DEFAULT CHARSET = utf8mb4
COLLATE = utf8mb4_unicode_ci;
