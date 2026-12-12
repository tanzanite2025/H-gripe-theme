CREATE TABLE IF NOT EXISTS global_partnership_inquiries (
    id BIGSERIAL PRIMARY KEY,
    idempotency_key VARCHAR(100) NOT NULL UNIQUE,
    payload_hash VARCHAR(64) NOT NULL,
    partnership_type VARCHAR(40) NOT NULL,
    business_type VARCHAR(40) NOT NULL,
    organization VARCHAR(200) NOT NULL DEFAULT '',
    contact_name VARCHAR(100) NOT NULL,
    contact_email VARCHAR(254) NOT NULL,
    whatsapp VARCHAR(100) NOT NULL DEFAULT '',
    wechat VARCHAR(100) NOT NULL DEFAULT '',
    message TEXT NOT NULL,
    locale VARCHAR(20) NOT NULL DEFAULT 'en',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_global_partnership_inquiries_partnership_type
        CHECK (partnership_type IN ('oem-odm', 'dealer-builder', 'teams-ambassadors')),
    CONSTRAINT chk_global_partnership_inquiries_business_type
        CHECK (business_type IN ('brand', 'bike_shop', 'wheel_builder', 'team', 'rider', 'other')),
    CONSTRAINT chk_global_partnership_inquiries_message_not_empty
        CHECK (length(btrim(message)) > 0)
);

CREATE INDEX IF NOT EXISTS idx_global_partnership_inquiries_created_at
    ON global_partnership_inquiries (created_at DESC, id DESC);

CREATE INDEX IF NOT EXISTS idx_global_partnership_inquiries_partnership_type_created_at
    ON global_partnership_inquiries (partnership_type, created_at DESC, id DESC);
