CREATE TABLE IF NOT EXISTS kyc_checks (
    id                      BIGINT          NOT NULL AUTO_INCREMENT,
    application_id          VARCHAR(128)    NOT NULL,
    dukcapil_match_status   VARCHAR(30)     NULL,
    liveness_status         VARCHAR(30)     NULL,
    liveness_score          DECIMAL(7, 4)   NULL,
    face_match_status       VARCHAR(30)     NULL,
    face_match_score        DECIMAL(7, 4)   NULL,
    pep_status              VARCHAR(30)     NULL,
    aml_sanctions_status    VARCHAR(30)     NULL,
    risk_rating             VARCHAR(20)     NULL COMMENT 'LOW, MEDIUM, HIGH',
    consent_accepted_at     DATETIME        NULL,
    privacy_policy_version  VARCHAR(50)     NULL,

    created_at              DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,

    PRIMARY KEY (id),
    INDEX idx_kyc_checks_application_id_created_at (application_id, created_at),
    INDEX idx_kyc_checks_risk_rating (risk_rating)
)
ENGINE = InnoDB
DEFAULT CHARSET = utf8mb4
COLLATE = utf8mb4_unicode_ci;
