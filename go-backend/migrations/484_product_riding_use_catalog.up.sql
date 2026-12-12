CREATE TABLE IF NOT EXISTS product_riding_uses (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(80) NOT NULL UNIQUE,
    name_zh VARCHAR(120) NOT NULL,
    name_en VARCHAR(120) NOT NULL,
    is_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_product_riding_uses_code
        CHECK (code ~ '^[a-z0-9]+(-[a-z0-9]+)*$')
);

CREATE INDEX IF NOT EXISTS idx_product_riding_uses_enabled_sort
    ON product_riding_uses (is_enabled, sort_order, id);

INSERT INTO product_riding_uses (code, name_zh, name_en, is_enabled, sort_order)
VALUES
    ('road', '公路骑行', 'Road cycling', TRUE, 10),
    ('gravel', 'Gravel 碎石骑行', 'Gravel cycling', TRUE, 20),
    ('cyclocross', '公路越野 CX', 'Cyclocross', TRUE, 30),
    ('cross-country', '山地越野 XC', 'Cross-country MTB', TRUE, 40),
    ('trail', '山地林道 Trail', 'Trail MTB', TRUE, 50),
    ('all-mountain', '山地全能 AM', 'All-mountain MTB', TRUE, 60),
    ('enduro', '山地耐力 Enduro', 'Enduro MTB', TRUE, 70),
    ('downhill', '山地下坡 DH', 'Downhill MTB', TRUE, 80),
    ('triathlon-time-trial', '铁人三项 / 计时赛', 'Triathlon / time trial', TRUE, 90),
    ('track', '场地骑行', 'Track cycling', TRUE, 100),
    ('touring-bikepacking', '旅行 / Bikepacking', 'Touring / bikepacking', TRUE, 110),
    ('urban-commuting', '城市通勤', 'Urban commuting', TRUE, 120),
    ('folding-bike', '折叠车骑行', 'Folding bike', TRUE, 130),
    ('snow', '雪地骑行', 'Snow cycling', TRUE, 140),
    ('fat-bike', '胖胎骑行', 'Fat biking', TRUE, 150),
    ('bmx', 'BMX 小轮车', 'BMX', TRUE, 160),
    ('dirt-jump', '土坡跳跃', 'Dirt jumping', TRUE, 170),
    ('trials', '攀爬 / 竞速攀爬', 'Trials', TRUE, 180)
ON CONFLICT (code) DO NOTHING;

CREATE OR REPLACE FUNCTION is_valid_hub_product_riding_uses(riding_uses JSONB)
RETURNS BOOLEAN LANGUAGE SQL STABLE AS $$
    SELECT CASE
        WHEN jsonb_typeof(riding_uses) = 'array' THEN
            jsonb_array_length(riding_uses) > 0
            AND NOT EXISTS (
                SELECT 1
                FROM jsonb_array_elements_text(riding_uses) AS selected(code)
                LEFT JOIN product_riding_uses AS catalog ON catalog.code = selected.code
                WHERE catalog.id IS NULL
            )
            AND (SELECT COUNT(*) FROM jsonb_array_elements_text(riding_uses)) =
                (SELECT COUNT(DISTINCT code) FROM jsonb_array_elements_text(riding_uses) AS selected(code))
        ELSE FALSE
    END
$$;

CREATE FUNCTION protect_product_riding_use_code_identity()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        RAISE EXCEPTION 'Product riding-use options cannot be deleted; deactivate them instead'
            USING ERRCODE = '23514';
    END IF;
    IF NEW.code IS DISTINCT FROM OLD.code THEN
        RAISE EXCEPTION 'Product riding-use codes are immutable; create a new option instead'
            USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END
$$;

CREATE TRIGGER protect_product_riding_use_code_identity
BEFORE UPDATE OF code OR DELETE ON product_riding_uses
FOR EACH ROW EXECUTE FUNCTION protect_product_riding_use_code_identity();
