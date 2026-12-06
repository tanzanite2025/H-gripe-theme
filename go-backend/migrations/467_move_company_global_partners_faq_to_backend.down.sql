-- Roll back untouched partner FAQ seed content while preserving admin edits.

WITH replacement_faqs(question, answer, previous_question, previous_answer, sort_order) AS (
    VALUES
        (
            'What is the minimum order quantity (MOQ) for OEM / ODM orders?',
            'OEM / ODM minimum quantities and fees are assessed by product model, customization scope, drawing or tooling development requirements, and order quantity; there is no single standard for every project. For projects involving engineering development, tooling or samples, the applicable fees and production minimums will be listed in the project quotation. If paid production orders for the same project reach a quantity or value agreed by both parties, part of the development fee may be credited or a corresponding order discount may apply, as stated in the quotation. Company, brand and project information may be requested during partnership discussions. Paid purchase history from our store may be considered when assessing a partnership, but does not automatically qualify a buyer for OEM / ODM services or count toward the project MOQ. Contact customer service with your requirements for an assessment and quotation.',
            'What are the criteria for becoming a distributor?',
            'We look for partners with established distribution channels, technical service capabilities, and a commitment to brand building. A background in premium cycling components is preferred.',
            110
        ),
        (
            'What are the production and delivery lead times?',
            'Our approximate combined monthly production capacity is 2,000–5,000 pieces (PCS), depending on product models and order mix. Standard production takes about 5–20 days, depending on the model, order quantity, customization and current production schedule. Orders confirmed as in stock are generally dispatched within about 48 hours after order and inventory confirmation. Expedited production may be requested and is subject to schedule availability. These estimates cover production or dispatch preparation only and exclude transit time; the final schedule is confirmed with each order.',
            'Do you offer OEM/ODM services for global brands?',
            'Yes, we provide comprehensive OEM/ODM solutions, including mold design, layup optimization, and private labeling for established bicycle brands.',
            120
        ),
        (
            'How do I request samples, and what are the costs and shipping process?',
            'Sample requests are intended for brands, dealers and business customers with a clear purchasing plan. Please provide your company or brand details, contact information, target market, product model or drawing, and estimated order quantity. Samples are not free: existing models and custom development samples are quoted separately based on the product and project requirements. If subsequent production orders reach the quantity or value agreed in the quotation, the sample fee or part of the development fee may be credited as agreed. Shipping is calculated separately based on destination, quantity and shipping method, and confirmed before payment. Contact customer service with your requirements for a quotation.',
            'How do you handle global evaluations and logistics?',
            'We have extensive experience in global logistics, including DDP shipping to key markets. We can also arrange sample evaluations for potential partners to verify our quality standards.',
            130
        ),
        (
            'Who handles customs clearance, import duties and taxes?',
            'When purchasing, you can select an available shipping method at checkout and review its customs and tax terms. Most routes use DDP (Delivered Duty Paid) door-to-door service, with import clearance, duties and applicable taxes generally covered by the selected option. Some small items or specific shipping routes may have different terms; any exceptions and related charges will be shown when you select a method. Please follow the terms shown for your selected shipping option at checkout and in your order confirmation.',
            'Is regional exclusivity available?',
            'Regional exclusivity is negotiable based on projected volume, market coverage, and a proven track record of sales performance.',
            140
        )
)
UPDATE faqs AS existing
SET question = replacement_faqs.previous_question,
    answer = replacement_faqs.previous_answer,
    "order" = replacement_faqs.sort_order,
    updated_at = NOW()
FROM replacement_faqs, faq_pages AS page
WHERE page.route_path = '/company/global-partners'
  AND page.locale = 'en'
  AND page.deleted_at IS NULL
  AND existing.page_id = page.page_id
  AND existing.locale = 'en'
  AND existing.question = replacement_faqs.question
  AND existing.answer = replacement_faqs.answer
  AND existing."order" = replacement_faqs.sort_order
  AND existing.status = 'published'
  AND existing.created_at < existing.updated_at
  AND existing.deleted_at IS NULL;

WITH replacement_faqs(question, answer, previous_question, previous_answer, sort_order) AS (
    VALUES
        (
            'OEM / ODM 订单的起订量（MOQ）是多少？',
            'OEM/ODM 项目的起订量和费用会根据产品型号、定制范围、图纸或模具开发需求及订单数量评估，没有适用于所有项目的统一标准。涉及工程开发、模具或打样的项目，相关费用和量产起订要求会在项目报价中列明。若同一项目后续的实付量产订单达到双方约定的数量或金额，可按报价约定抵扣部分开发费用或享受相应订单折让。洽谈合作时可能需要提供公司、品牌及项目资料；本店历史实付订单可作为合作评估参考，但不自动构成 OEM/ODM 资质，也不计入项目 MOQ。请联系客服提交需求获取评估和报价。',
            'What are the criteria for becoming a distributor?',
            'We look for partners with established distribution channels, technical service capabilities, and a commitment to brand building. A background in premium cycling components is preferred.',
            110
        ),
        (
            '生产及交货期（Lead Time）需要多久？',
            '我们的月综合产能约为 2,000–5,000 件（PCS），实际产能会随产品型号及订单组合变化。常规产品生产周期约 5–20 天，具体取决于产品型号、订单数量、定制要求及当前排期；确认有库存的订单通常在订单确认并核实库存后约 48 小时内安排发货。可根据项目需求申请加急，具体能否安排以当前生产计划为准。以上生产及发货准备时间不含运输时效，最终交期以订单确认时的排期为准。',
            'Do you offer OEM/ODM services for global brands?',
            'Yes, we provide comprehensive OEM/ODM solutions, including mold design, layup optimization, and private labeling for established bicycle brands.',
            120
        ),
        (
            '如何申请样品，费用和寄送流程是什么？',
            '样品申请面向品牌、经销商及有明确采购计划的企业客户。申请时请提供公司或品牌信息、联系人、目标市场、产品型号或图纸及预计采购量。样品不免费：现有标准型号样品和定制开发样品将根据产品及项目需求分别报价。若后续量产订单达到报价中约定的数量或金额，样品费或部分开发费用可按约定抵扣。运费根据目的地、件数和物流方式另行核算，并在付款前确认。请联系客服提交需求并获取报价。',
            'How do you handle global evaluations and logistics?',
            'We have extensive experience in global logistics, including DDP shipping to key markets. We can also arrange sample evaluations for potential partners to verify our quality standards.',
            130
        ),
        (
            '海关清关、进口关税及税费由谁承担？',
            '购买商品时可在结账页面选择可用物流方式，并查看对应的清关与税费说明。多数线路为 DDP（完税后交货）门到门服务，相关进口清关、关税及适用税费通常已由所选方案覆盖。部分小件商品或特定物流渠道可能适用不同安排，具体责任和费用会在选择物流时明确标注。请以结账页面所选物流方式及订单确认信息为准。',
            'Is regional exclusivity available?',
            'Regional exclusivity is negotiable based on projected volume, market coverage, and a proven track record of sales performance.',
            140
        )
)
UPDATE faqs AS existing
SET question = replacement_faqs.previous_question,
    answer = replacement_faqs.previous_answer,
    "order" = replacement_faqs.sort_order,
    updated_at = NOW()
FROM replacement_faqs, faq_pages AS page
WHERE page.route_path = '/company/global-partners'
  AND page.locale = 'zh_cn'
  AND page.deleted_at IS NULL
  AND existing.page_id = page.page_id
  AND existing.locale = 'zh_cn'
  AND existing.question = replacement_faqs.question
  AND existing.answer = replacement_faqs.answer
  AND existing."order" = replacement_faqs.sort_order
  AND existing.status = 'published'
  AND existing.created_at < existing.updated_at
  AND existing.deleted_at IS NULL;

WITH seeded_faqs(locale, question, answer, sort_order) AS (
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
DELETE FROM faqs AS existing
USING seeded_faqs, faq_pages AS page
WHERE page.route_path = '/company/global-partners'
  AND page.locale = seeded_faqs.locale
  AND existing.page_id = page.page_id
  AND existing.locale = seeded_faqs.locale
  AND existing.question = seeded_faqs.question
  AND existing.answer = seeded_faqs.answer
  AND existing."order" = seeded_faqs.sort_order
  AND existing.status = 'published'
  AND existing.answer_image_url = ''
  AND existing.answer_image_alt = ''
  AND existing.answer_image_width = 0
  AND existing.answer_image_height = 0
  AND existing.created_at = existing.updated_at
  AND existing.deleted_at IS NULL;

UPDATE faq_pages
SET title = 'Global Partnerships FAQ',
    subtitle = 'Common questions about becoming a global partner',
    updated_at = NOW()
WHERE route_path = '/company/global-partners'
  AND locale = 'zh_cn'
  AND title = '合作伙伴常见问答'
  AND subtitle = '关于合作评估、项目起订量、交期、样品和物流的常见问题'
  AND deleted_at IS NULL;
