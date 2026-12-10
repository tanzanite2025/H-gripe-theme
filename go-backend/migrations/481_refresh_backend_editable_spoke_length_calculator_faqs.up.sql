-- Refresh the five legacy spoke-calculator FAQs and extend the editable page
-- content to ten questions in English and Simplified Chinese.

CREATE TABLE faq_spoke_length_calculator_481_original_rows AS
SELECT *
FROM faqs
WHERE page_id = 'guides-spokeguides-spoke-length-calculator'
  AND locale IN ('en', 'zh_cn');

CREATE TABLE faq_spoke_length_calculator_481_added_rows (
    id BIGINT PRIMARY KEY
);

WITH seed_faqs(locale, position, question, answer) AS (
    VALUES
        (
            'en', 1,
            'How do I use the spoke length calculator?',
            '<p>Work through the six steps in order:</p><ol><li>Choose J-bend or straight-pull spokes to match the hub.</li><li>Enter the front and rear rim ERD and any measured rim offsets.</li><li>Choose the hole count and lacing topology for each wheel, then enter its left and right hub-flange dimensions.</li><li>Set spoke-hole details and physical corrections only when they match the actual build.</li><li>Choose external or internal nipples and enter the internal nipple length when required.</li><li>Calculate and review the front and rear results.</li></ol><p>Changing an input clears the previous result. Calculate again after editing.</p>'
        ),
        (
            'zh_cn', 1,
            '如何按步骤使用辐条长度计算器？',
            '<p>按六个步骤依次填写：</p><ol><li>选择与花鼓相符的 J 弯头或直拉式辐条。</li><li>填写前后轮 ERD 和实际轮圈偏移量。</li><li>分别选择前后轮孔数与编法拓扑，再填写各自花鼓左右法兰尺寸。</li><li>只有与实际组装相符时，才填写法兰孔和物理修正参数。</li><li>选择外置或内置辐条帽，使用内置式时填写实际长度。</li><li>点击计算并核对前后轮结果。</li></ol><p>修改输入会清除旧结果，修改后需要重新计算。</p>'
        ),
        (
            'en', 2,
            'Which measurements do I need before calculating?',
            '<p>For both the front and rear wheel, enter ERD, the left and right flange PCDs, and WL and WR. PCDL and PCDR are flange pitch-circle diameters. WL and WR are the distances from the hub centerline to the left and right flange. Enter all values in millimetres and use measurements or a drawing for the actual rim and hub.</p>'
        ),
        (
            'zh_cn', 2,
            '计算前需要准备哪些尺寸？',
            '<p>前轮和后轮都要分别填写 ERD、左右法兰 PCD，以及 WL 和 WR。PCDL、PCDR 是左右法兰孔圈直径；WL、WR 是花鼓中心线到左右法兰的距离。所有数值都使用毫米，并按实际轮圈、花鼓测量或核对厂商图纸。</p>'
        ),
        (
            'en', 3,
            'What ERD measurement does this calculator expect?',
            '<p>This calculator defines ERD using the SAPIM POLYAX reference setup. The spoke ends reach the bottoms of the screwdriver slots in the nipple heads, so the value includes the distance from each rim nipple seat to the slot bottom. That adds about 1.5 mm per side, or roughly 3 mm total for this reference. Rim and nipple designs vary. This distance is already part of the measured ERD, so do not add another 3 mm. Check that a manufacturer ERD uses the same endpoints.</p>'
        ),
        (
            'zh_cn', 3,
            '本计算器采用哪种 ERD 测量口径？',
            '<p>本计算器按 SAPIM POLYAX 参考方式定义 ERD：两端辐条分别到达辐条帽头部一字槽底部。因此，测量值包含轮圈条帽承托面到槽底的距离，按此参考每侧约 1.5 mm、两侧合计约 3 mm。不同轮圈和辐条帽结构会有差异。这段距离已经包含在 ERD 测量值中，不要再额外加 3 mm。使用厂商 ERD 时，请确认测量端点一致。</p>'
        ),
        (
            'en', 4,
            'How should I choose the spoke head type and lacing topology?',
            '<p>Choose J-bend or straight-pull to match the hub and spokes you are building with. Then select the rim hole count, spoke distribution such as 1:1, 2:1 or G3, and crossing count that match the actual rim and hub layout. The option label shows the hole count and crossing pattern. Do not substitute a similar-looking topology if the component hole arrangement does not match.</p>'
        ),
        (
            'zh_cn', 4,
            '辐条头类型和编法拓扑应该怎么选择？',
            '<p>按实际花鼓和辐条选择 J 弯头或直拉式。再选择与轮圈、花鼓孔位相符的孔数、辐条分配方式（例如 1:1、2:1 或 G3）和交叉数。选项标签会显示孔数和交叉编法。实际孔位不匹配时，不要只因选项名称相近就代替使用。</p>'
        ),
        (
            'en', 5,
            'Does the catalog below fill the manual calculator?',
            '<p>No. The catalog and search below show saved, published build records. They help look up an existing specification, but they do not populate or change the manual calculator above. The calculator uses the dimensions and settings you enter in its six steps. If a rim or hub is not in the catalog, you can still calculate with its measured dimensions.</p>'
        ),
        (
            'zh_cn', 5,
            '下方的目录会自动填入上面的手动计算器吗？',
            '<p>不会。下方目录和搜索用于查看已保存并发布的轮组规格，不会填入或修改上方的手动计算器。计算器只使用六个步骤中输入的尺寸和参数。目录里没有对应轮圈或花鼓时，只要有实际测量尺寸，仍可手动计算。</p>'
        ),
        (
            'en', 6,
            'Why can front, rear, left and right spoke lengths differ?',
            '<p>Spoke length depends on the rim ERD, flange PCD, flange distance from the wheel centerline, lacing topology, and any applicable offsets or corrections. Front and rear hubs often have different geometry, and the two sides of a hub may also differ. Enter each wheel and side from its own measurements rather than copying a value across the wheelset.</p>'
        ),
        (
            'zh_cn', 6,
            '为什么前后轮或左右侧的辐条长度会不同？',
            '<p>辐条长度受轮圈 ERD、法兰 PCD、法兰到轮组中心线的距离、编法拓扑，以及适用的偏移或修正值影响。前后花鼓的几何尺寸通常不同，同一花鼓左右两侧也可能不同。请按各轮及各侧的实际尺寸分别填写，不要直接照搬另一侧或另一只轮子的数值。</p>'
        ),
        (
            'en', 7,
            'Why can another spoke calculator return a different result?',
            '<p>Calculators can use different ERD endpoints, hub dimension conventions, topology geometry, or correction settings. Compare results only after confirming that both tools use the same rim and nipple measurement endpoints, flange dimensions, lacing, spoke-head type, and corrections. This calculator reports the result from the values entered; it cannot verify whether those measurements match the physical parts.</p>'
        ),
        (
            'zh_cn', 7,
            '为什么其他辐条计算器给出的结果可能不同？',
            '<p>不同计算器可能采用不同的 ERD 测量端点、花鼓尺寸口径、拓扑几何或修正参数。比较结果前，请先确认两边使用相同的轮圈与辐条帽测量端点、法兰尺寸、编法、辐条头类型和修正值。本计算器根据输入值计算，无法替你核实测量值是否与实物一致。</p>'
        ),
        (
            'en', 8,
            'How does the calculator handle external and internal nipples?',
            '<p>SAPIM POLYAX external nipples are the reference, with 1.5 mm included per spoke. No length entry is needed for an external nipple. For an internal nipple, enter its actual length. The calculator adds the entered length minus 1.5 mm compared with the external reference. For example, a 12 mm internal nipple adds 10.5 mm. Use the actual model specification or drawing.</p>'
        ),
        (
            'zh_cn', 8,
            '外置和内置辐条帽的长度如何计算？',
            '<p>本计算器以 SAPIM POLYAX 外置辐条帽为基准，按单侧 1.5 mm 计入辐条长度。外置式无需填写长度。使用内置式时，填写实际长度，计算时会用该长度减去 1.5 mm。比如 12 mm 内置辐条帽会比外置基准加长 10.5 mm。请按实际型号规格或图纸填写。</p>'
        ),
        (
            'en', 9,
            'Do I need to enter the physical correction values?',
            '<p>Enter a correction only when it describes the actual build. Rim-bed offset and alternating-drilling offset are separate measurements. Interlacing and spoke-elongation corrections are optional and should use values appropriate to the spoke and hub geometry. Leave an optional value unused when you do not have a reliable measurement. If you change a correction, calculate again.</p>'
        ),
        (
            'zh_cn', 9,
            '物理修正参数都需要填写吗？',
            '<p>只有修正值确实对应实际组装时才填写。轮圈床偏心量和交错钻孔偏移是两项不同的测量。交叉压条和辐条拉长修正为可选项，应按实际辐条与花鼓几何确定；没有可靠测量依据时，不要猜数值。修改修正参数后请重新计算。</p>'
        ),
        (
            'en', 10,
            'Can I share the result with customer service?',
            '<p>After a calculation, use Share setup to copy or share the wheel configuration and spoke lengths. Send to customer service opens the chat and prepares a draft with the front and rear setup details. Select an agent, review the draft, and send it from the chat when it is ready. The calculator does not send the message automatically.</p>'
        ),
        (
            'zh_cn', 10,
            '可以把计算结果分享给客服吗？',
            '<p>计算完成后，可用“分享计算结果”复制或分享轮组配置和辐条长度。“发送给客服”会打开聊天，并准备包含前后轮配置的消息草稿。选择客服后，请先检查草稿，再由你在聊天中发送；计算器不会自动发出消息。</p>'
        )
), ranked_existing_faqs AS (
    SELECT
        id,
        locale,
        ROW_NUMBER() OVER (PARTITION BY locale ORDER BY "order", id) AS position
    FROM faqs
    WHERE page_id = 'guides-spokeguides-spoke-length-calculator'
      AND locale IN ('en', 'zh_cn')
      AND status = 'published'
      AND deleted_at IS NULL
), updated_legacy_faqs AS (
    UPDATE faqs AS existing
    SET question = seed.question,
        answer = seed.answer,
        "order" = seed.position * 10,
        updated_at = NOW()
    FROM ranked_existing_faqs AS ranked
    JOIN seed_faqs AS seed
      ON seed.locale = ranked.locale
     AND seed.position = ranked.position
    WHERE existing.id = ranked.id
      AND ranked.position <= 5
    RETURNING existing.id, existing.locale, existing.question
), faq_rows_to_insert AS (
    SELECT
        page.page_id,
        seed.locale,
        seed.question,
        seed.answer,
        seed.position * 10 AS sort_order
    FROM seed_faqs AS seed
    JOIN faq_pages AS page
      ON page.page_id = 'guides-spokeguides-spoke-length-calculator'
     AND page.locale = seed.locale
     AND page.deleted_at IS NULL
    WHERE NOT EXISTS (
        SELECT 1
        FROM updated_legacy_faqs AS updated
        WHERE updated.locale = seed.locale
          AND updated.question = seed.question
    )
      AND NOT EXISTS (
        SELECT 1
        FROM faqs AS existing
        WHERE existing.page_id = page.page_id
          AND existing.locale = seed.locale
          AND existing.question = seed.question
          AND existing.deleted_at IS NULL
    )
), inserted_faqs AS (
    INSERT INTO faqs (
        page_id,
        locale,
        question,
        answer,
        answer_image_url,
        answer_image_alt,
        answer_image_width,
        answer_image_height,
        status,
        "order",
        created_at,
        updated_at
    )
    SELECT
        page_id,
        locale,
        question,
        answer,
        '',
        '',
        0,
        0,
        'published',
        sort_order,
        NOW(),
        NOW()
    FROM faq_rows_to_insert
    RETURNING id
)
INSERT INTO faq_spoke_length_calculator_481_added_rows (id)
SELECT id FROM inserted_faqs;
