ALTER TABLE product_variants
    ADD CONSTRAINT ck_product_variants_hub_specs_exclude_position_weight_g
    CHECK (
        hub_variant_specification IS NULL
        OR (
            NOT COALESCE((hub_variant_specification #> '{front_hub}') ? 'weight_g', FALSE)
            AND NOT COALESCE((hub_variant_specification #> '{rear_hub}') ? 'weight_g', FALSE)
        )
    );
