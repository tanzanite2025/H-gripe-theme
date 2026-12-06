-- Keep the global partners FAQ in the editable backend source used by the
-- storefront FAQ slot, global FAQ search, and server-rendered FAQPage schema.

WITH localized_page_metadata(locale, title, subtitle) AS (
    VALUES
        ('en', 'Global Partnerships FAQ', 'Questions about partner eligibility, project minimums, lead times, samples and shipping.'),
        ('zh_cn', '合作伙伴常见问答', '关于合作评估、项目起订量、交期、样品和物流的常见问题')
)
UPDATE faq_pages AS page
SET title = CASE
        WHEN page.title IN ('', 'Global Partnerships FAQ') THEN localized_page_metadata.title
        ELSE page.title
    END,
    subtitle = CASE
        WHEN COALESCE(page.subtitle, '') IN ('', 'Common questions about becoming a global partner')
            THEN localized_page_metadata.subtitle
        ELSE page.subtitle
    END,
    updated_at = NOW()
FROM localized_page_metadata
WHERE page.route_path = '/company/global-partners'
  AND page.locale = localized_page_metadata.locale
  AND page.deleted_at IS NULL
  AND (
      page.title IN ('', 'Global Partnerships FAQ')
      OR COALESCE(page.subtitle, '') IN ('', 'Common questions about becoming a global partner')
  );

-- Replace only the original English seed questions. Existing administrator
-- page metadata, answer media, status and unrelated FAQ content are retained.
WITH replacement_faqs(old_question, question, answer, sort_order) AS (
    VALUES
        (
            'What are the criteria for becoming a distributor?',
            'What is the minimum order quantity (MOQ) for OEM / ODM orders?',
            'OEM / ODM minimum quantities and fees are assessed by product model, customization scope, drawing or tooling development requirements, and order quantity; there is no single standard for every project. For projects involving engineering development, tooling or samples, the applicable fees and production minimums will be listed in the project quotation. If paid production orders for the same project reach a quantity or value agreed by both parties, part of the development fee may be credited or a corresponding order discount may apply, as stated in the quotation. Company, brand and project information may be requested during partnership discussions. Paid purchase history from our store may be considered when assessing a partnership, but does not automatically qualify a buyer for OEM / ODM services or count toward the project MOQ. Contact customer service with your requirements for an assessment and quotation.',
            110
        ),
        (
            'Do you offer OEM/ODM services for global brands?',
            'What are the production and delivery lead times?',
            'Our approximate combined monthly production capacity is 2,000–5,000 pieces (PCS), depending on product models and order mix. Standard production takes about 5–20 days, depending on the model, order quantity, customization and current production schedule. Orders confirmed as in stock are generally dispatched within about 48 hours after order and inventory confirmation. Expedited production may be requested and is subject to schedule availability. These estimates cover production or dispatch preparation only and exclude transit time; the final schedule is confirmed with each order.',
            120
        ),
        (
            'How do you handle global evaluations and logistics?',
            'How do I request samples, and what are the costs and shipping process?',
            'Sample requests are intended for brands, dealers and business customers with a clear purchasing plan. Please provide your company or brand details, contact information, target market, product model or drawing, and estimated order quantity. Samples are not free: existing models and custom development samples are quoted separately based on the product and project requirements. If subsequent production orders reach the quantity or value agreed in the quotation, the sample fee or part of the development fee may be credited as agreed. Shipping is calculated separately based on destination, quantity and shipping method, and confirmed before payment. Contact customer service with your requirements for a quotation.',
            130
        ),
        (
            'Is regional exclusivity available?',
            'Who handles customs clearance, import duties and taxes?',
            'When purchasing, you can select an available shipping method at checkout and review its customs and tax terms. Most routes use DDP (Delivered Duty Paid) door-to-door service, with import clearance, duties and applicable taxes generally covered by the selected option. Some small items or specific shipping routes may have different terms; any exceptions and related charges will be shown when you select a method. Please follow the terms shown for your selected shipping option at checkout and in your order confirmation.',
            140
        )
)
UPDATE faqs AS existing
SET question = replacement_faqs.question,
    answer = replacement_faqs.answer,
    "order" = replacement_faqs.sort_order,
    updated_at = NOW()
FROM replacement_faqs, faq_pages AS page
WHERE page.route_path = '/company/global-partners'
  AND page.locale = 'en'
  AND page.deleted_at IS NULL
  AND existing.page_id = page.page_id
  AND existing.locale = 'en'
  AND existing.question = replacement_faqs.old_question
  AND existing.deleted_at IS NULL;

-- The existing Chinese backend rows also contain the English seed questions.
-- Replace those rows in place so the storefront and FAQ search both use the
-- complete Chinese answers instead of treating them as translated content.
WITH replacement_faqs(old_question, question, answer, sort_order) AS (
    VALUES
        (
            'What are the criteria for becoming a distributor?',
            'OEM / ODM 订单的起订量（MOQ）是多少？',
            'OEM/ODM 项目的起订量和费用会根据产品型号、定制范围、图纸或模具开发需求及订单数量评估，没有适用于所有项目的统一标准。涉及工程开发、模具或打样的项目，相关费用和量产起订要求会在项目报价中列明。若同一项目后续的实付量产订单达到双方约定的数量或金额，可按报价约定抵扣部分开发费用或享受相应订单折让。洽谈合作时可能需要提供公司、品牌及项目资料；本店历史实付订单可作为合作评估参考，但不自动构成 OEM/ODM 资质，也不计入项目 MOQ。请联系客服提交需求获取评估和报价。',
            110
        ),
        (
            'Do you offer OEM/ODM services for global brands?',
            '生产及交货期（Lead Time）需要多久？',
            '我们的月综合产能约为 2,000–5,000 件（PCS），实际产能会随产品型号及订单组合变化。常规产品生产周期约 5–20 天，具体取决于产品型号、订单数量、定制要求及当前排期；确认有库存的订单通常在订单确认并核实库存后约 48 小时内安排发货。可根据项目需求申请加急，具体能否安排以当前生产计划为准。以上生产及发货准备时间不含运输时效，最终交期以订单确认时的排期为准。',
            120
        ),
        (
            'How do you handle global evaluations and logistics?',
            '如何申请样品，费用和寄送流程是什么？',
            '样品申请面向品牌、经销商及有明确采购计划的企业客户。申请时请提供公司或品牌信息、联系人、目标市场、产品型号或图纸及预计采购量。样品不免费：现有标准型号样品和定制开发样品将根据产品及项目需求分别报价。若后续量产订单达到报价中约定的数量或金额，样品费或部分开发费用可按约定抵扣。运费根据目的地、件数和物流方式另行核算，并在付款前确认。请联系客服提交需求并获取报价。',
            130
        ),
        (
            'Is regional exclusivity available?',
            '海关清关、进口关税及税费由谁承担？',
            '购买商品时可在结账页面选择可用物流方式，并查看对应的清关与税费说明。多数线路为 DDP（完税后交货）门到门服务，相关进口清关、关税及适用税费通常已由所选方案覆盖。部分小件商品或特定物流渠道可能适用不同安排，具体责任和费用会在选择物流时明确标注。请以结账页面所选物流方式及订单确认信息为准。',
            140
        )
)
UPDATE faqs AS existing
SET question = replacement_faqs.question,
    answer = replacement_faqs.answer,
    "order" = replacement_faqs.sort_order,
    updated_at = NOW()
FROM replacement_faqs, faq_pages AS page
WHERE page.route_path = '/company/global-partners'
  AND page.locale = 'zh_cn'
  AND page.deleted_at IS NULL
  AND existing.page_id = page.page_id
  AND existing.locale = 'zh_cn'
  AND existing.question = replacement_faqs.old_question
  AND existing.deleted_at IS NULL;

-- Add English and Chinese defaults only when that locale has no FAQ records.
-- Drafts and soft-deleted rows count as editorial content and prevent reseeding.
WITH seed_faqs(locale, question, answer, sort_order) AS (
    VALUES
        ('en', 'What is the minimum order quantity (MOQ) for OEM / ODM orders?', 'OEM / ODM minimum quantities and fees are assessed by product model, customization scope, drawing or tooling development requirements, and order quantity; there is no single standard for every project. For projects involving engineering development, tooling or samples, the applicable fees and production minimums will be listed in the project quotation. If paid production orders for the same project reach a quantity or value agreed by both parties, part of the development fee may be credited or a corresponding order discount may apply, as stated in the quotation. Company, brand and project information may be requested during partnership discussions. Paid purchase history from our store may be considered when assessing a partnership, but does not automatically qualify a buyer for OEM / ODM services or count toward the project MOQ. Contact customer service with your requirements for an assessment and quotation.', 110),
        ('en', 'What are the production and delivery lead times?', 'Our approximate combined monthly production capacity is 2,000–5,000 pieces (PCS), depending on product models and order mix. Standard production takes about 5–20 days, depending on the model, order quantity, customization and current production schedule. Orders confirmed as in stock are generally dispatched within about 48 hours after order and inventory confirmation. Expedited production may be requested and is subject to schedule availability. These estimates cover production or dispatch preparation only and exclude transit time; the final schedule is confirmed with each order.', 120),
        ('en', 'How do I request samples, and what are the costs and shipping process?', 'Sample requests are intended for brands, dealers and business customers with a clear purchasing plan. Please provide your company or brand details, contact information, target market, product model or drawing, and estimated order quantity. Samples are not free: existing models and custom development samples are quoted separately based on the product and project requirements. If subsequent production orders reach the quantity or value agreed in the quotation, the sample fee or part of the development fee may be credited as agreed. Shipping is calculated separately based on destination, quantity and shipping method, and confirmed before payment. Contact customer service with your requirements for a quotation.', 130),
        ('en', 'Who handles customs clearance, import duties and taxes?', 'When purchasing, you can select an available shipping method at checkout and review its customs and tax terms. Most routes use DDP (Delivered Duty Paid) door-to-door service, with import clearance, duties and applicable taxes generally covered by the selected option. Some small items or specific shipping routes may have different terms; any exceptions and related charges will be shown when you select a method. Please follow the terms shown for your selected shipping option at checkout and in your order confirmation.', 140),
        ('zh_cn', 'OEM / ODM 订单的起订量（MOQ）是多少？', 'OEM/ODM 项目的起订量和费用会根据产品型号、定制范围、图纸或模具开发需求及订单数量评估，没有适用于所有项目的统一标准。涉及工程开发、模具或打样的项目，相关费用和量产起订要求会在项目报价中列明。若同一项目后续的实付量产订单达到双方约定的数量或金额，可按报价约定抵扣部分开发费用或享受相应订单折让。洽谈合作时可能需要提供公司、品牌及项目资料；本店历史实付订单可作为合作评估参考，但不自动构成 OEM/ODM 资质，也不计入项目 MOQ。请联系客服提交需求获取评估和报价。', 110),
        ('zh_cn', '生产及交货期（Lead Time）需要多久？', '我们的月综合产能约为 2,000–5,000 件（PCS），实际产能会随产品型号及订单组合变化。常规产品生产周期约 5–20 天，具体取决于产品型号、订单数量、定制要求及当前排期；确认有库存的订单通常在订单确认并核实库存后约 48 小时内安排发货。可根据项目需求申请加急，具体能否安排以当前生产计划为准。以上生产及发货准备时间不含运输时效，最终交期以订单确认时的排期为准。', 120),
        ('zh_cn', '如何申请样品，费用和寄送流程是什么？', '样品申请面向品牌、经销商及有明确采购计划的企业客户。申请时请提供公司或品牌信息、联系人、目标市场、产品型号或图纸及预计采购量。样品不免费：现有标准型号样品和定制开发样品将根据产品及项目需求分别报价。若后续量产订单达到报价中约定的数量或金额，样品费或部分开发费用可按约定抵扣。运费根据目的地、件数和物流方式另行核算，并在付款前确认。请联系客服提交需求并获取报价。', 130),
        ('zh_cn', '海关清关、进口关税及税费由谁承担？', '购买商品时可在结账页面选择可用物流方式，并查看对应的清关与税费说明。多数线路为 DDP（完税后交货）门到门服务，相关进口清关、关税及适用税费通常已由所选方案覆盖。部分小件商品或特定物流渠道可能适用不同安排，具体责任和费用会在选择物流时明确标注。请以结账页面所选物流方式及订单确认信息为准。', 140)
)
INSERT INTO faqs (
    page_id, locale, question, answer,
    answer_image_url, answer_image_alt, answer_image_width, answer_image_height,
    status, "order", created_at, updated_at
)
SELECT
    page.page_id, seed_faqs.locale, seed_faqs.question, seed_faqs.answer,
    '', '', 0, 0, 'published', seed_faqs.sort_order, NOW(), NOW()
FROM seed_faqs
JOIN faq_pages AS page
  ON page.route_path = '/company/global-partners'
 AND page.locale = seed_faqs.locale
 AND page.deleted_at IS NULL
WHERE NOT EXISTS (
    SELECT 1
    FROM faqs AS existing
    WHERE existing.page_id = page.page_id
      AND existing.locale = seed_faqs.locale
);
