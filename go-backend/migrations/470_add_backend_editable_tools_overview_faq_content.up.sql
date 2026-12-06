-- Add editable backend FAQ content to the /tools overview page.
-- The products layout already renders PageFaqSlot from active route content.

WITH supported_locales(locale) AS (
    VALUES
        ('en'), ('fr'), ('de'), ('es'), ('ja'), ('ko'), ('it'), ('pt'),
        ('ru'), ('ar'), ('nl'), ('tr'), ('id'), ('th'), ('sv'), ('da'),
        ('fi'), ('hi'), ('ms'), ('zh_cn')
)
INSERT INTO faq_pages (
    page_id, route_path, route_key, manifest_version, route_status, last_seen_at,
    domain, locale, title, subtitle, sort_order, status, created_at, updated_at
)
SELECT
    'tools', '/tools', 'tools', '2026-10-24', 'current', NOW(), 'tools',
    supported_locales.locale,
    CASE WHEN supported_locales.locale = 'zh_cn'
         THEN '工具总览常见问题' ELSE 'Tools Overview FAQs' END,
    CASE WHEN supported_locales.locale = 'zh_cn'
         THEN '关于工具范围、使用方式和结果说明'
         ELSE 'Questions about the tool catalog, how to use it, and interpreting results' END,
    250, 'active', NOW(), NOW()
FROM supported_locales
WHERE NOT EXISTS (
    SELECT 1 FROM faq_pages existing
    WHERE existing.route_path = '/tools'
      AND existing.locale = supported_locales.locale
      AND existing.deleted_at IS NULL
)
ON CONFLICT (page_id, locale) DO NOTHING;

-- Localize generated route titles while preserving administrator-authored text.
UPDATE faq_pages
SET title = CASE WHEN title IN ('', 'Tools FAQs')
                THEN CASE WHEN locale = 'zh_cn'
                          THEN '工具总览常见问题' ELSE 'Tools Overview FAQs' END
                ELSE title END,
    subtitle = CASE WHEN COALESCE(subtitle, '') IN (
                    '', 'Interactive bicycle component selection tools with explanations'
                ) THEN CASE WHEN locale = 'zh_cn'
                            THEN '关于工具范围、使用方式和结果说明'
                            ELSE 'Questions about the tool catalog, how to use it, and interpreting results' END
                ELSE subtitle END,
    updated_at = NOW()
WHERE route_path = '/tools'
  AND deleted_at IS NULL
  AND (title IN ('', 'Tools FAQs')
       OR COALESCE(subtitle, '') IN (
           '', 'Interactive bicycle component selection tools with explanations'
       ));

WITH seed_faqs(locale, question, answer, sort_order) AS (
    VALUES
        (
            'en',
            'What does each tool in the overview help me do?',
            '<p>Choose a tool by the part or question you are working on. The overview contains ten tools in three groups:</p><ul><li><strong>Tires:</strong> The Schwalbe tire selector searches Schwalbe models and sizes and shows catalog specifications. The tire and rim width calculator compares tire width with rim width. The tire size converter translates ETRTO, inch, and French markings. The dynamic tire pressure calculator explores how load, pressure, speed, and lean affect estimated contact area and cornering force.</li><li><strong>Spokes and wheel building:</strong> Brand wheelset spoke specifications looks up spoke lengths, lacing, and nipple details for a named wheelset. The spoke length calculator calculates front and rear spoke lengths from rim, hub, lacing, correction, and nipple inputs. The lacing topology simulator visualizes hole positions, lacing patterns, G3 and 2:1 layouts, and flange geometry. The stainless steel spoke stress-relief mechanics tool calculates axial spoke elongation from material, section, length, and working tension.</li><li><strong>Fitment:</strong> The freehub and cassette assistant matches cassette standards with freehub bodies, spacers, and adapters. The valve length calculator helps match an inner tube valve to tube and deep-rim requirements.</li></ul><p>The next questions explain which tool to open for common jobs.</p>',
            10
        ),
        (
            'zh_cn',
            '总览里的每个工具分别能解决什么问题？',
            '<p>根据你正在处理的零部件或问题选择工具。总览里的 10 个工具分为三类：</p><ul><li><strong>外胎：</strong>Schwalbe 外胎选型查询用于搜索 Schwalbe 型号和尺寸，并查看目录规格；车圈与外胎宽度兼容计算器用于比较外胎宽度与车圈宽度；轮胎尺寸标注转换工具用于转换 ETRTO、英寸和法式标注；动态胎压计算器用于观察载荷、胎压、速度和倾角对估算接地面积及过弯受力的影响。</li><li><strong>辐条与组轮：</strong>品牌轮组辐条与辐条帽规格速查用于按具体轮组型号查询辐条长度、编法和辐条帽信息；辐条长度计算器根据轮圈、花鼓、编法、修正和辐条帽输入计算前后轮长度；辐条编法拓扑模拟器用于查看孔位、编法、G3 与 2:1 布局及法兰几何；不锈钢辐条应力释放力学工具根据材料、截面、长度和工作张力计算辐条轴向伸长。</li><li><strong>配合适配：</strong>塔基与飞轮兼容助手用于匹配飞轮标准、塔基及所需垫圈或转接件；内胎气嘴长度适配计算器用于结合内胎和高框车圈需求选择气嘴长度。</li></ul><p>下面几条会按常见任务进一步说明该打开哪个工具。</p>',
            10
        ),
        (
            'en',
            'I need help with a tire. Which tool should I open?',
            '<p>These tire tools answer different questions, so start with the result you need:</p><ul><li><strong>Find a Schwalbe tire by model or size:</strong> Use the Schwalbe tire selector to search the catalog and compare the listed construction and specifications.</li><li><strong>Convert a size marking:</strong> Use the tire size converter when you need to relate an ETRTO, inch, or French marking. Conversion explains the marking and does not establish rim compatibility.</li><li><strong>Check tire and rim width:</strong> Use the tire and rim width calculator to compare the selected widths, inspect the fitment simulation, and review the published reference chart.</li><li><strong>Explore pressure and riding inputs:</strong> Use the dynamic tire pressure calculator to see how load, pressure, speed, and lean change the model estimates. It is a demonstration of those relationships, not a recommended pressure for a specific bike.</li></ul><p>If you are both choosing a tire and checking a rim, use the selector to identify a tire, then check that tire and rim combination in the width calculator.</p>',
            20
        ),
        (
            'zh_cn',
            '我在选外胎、核对尺寸或胎压时应该用哪个工具？',
            '<p>这几种外胎工具回答的问题不同，先看你需要什么结果：</p><ul><li><strong>按型号或尺寸查找 Schwalbe 外胎：</strong>使用 Schwalbe 外胎选型查询，搜索目录并查看列出的胎体结构和规格。</li><li><strong>转换轮胎尺寸标注：</strong>使用轮胎尺寸标注转换工具，在 ETRTO、英寸和法式标注之间对照。转换标注本身不能判断是否适配车圈。</li><li><strong>核对外胎与车圈宽度：</strong>使用车圈与外胎宽度兼容计算器比较所选宽度、查看配合模拟，并对照已发布的参考图表。</li><li><strong>观察胎压和骑行参数的影响：</strong>使用动态胎压计算器查看载荷、胎压、速度和倾角如何改变模型估算值。它用于演示参数关系，不会给具体自行车提供建议胎压。</li></ul><p>如果你既要选外胎又要确认车圈配合，可以先用选型查询确定外胎，再用宽度兼容计算器核对这组外胎和车圈。</p>',
            20
        ),
        (
            'en',
            'Which tool should I use to build or repair a wheel?',
            '<p>Choose according to whether you need a published replacement specification, a new spoke calculation, or a visual explanation:</p><ul><li><strong>Replacing spokes on a named factory wheelset:</strong> Search the brand wheelset spoke specifications by brand and exact model. It is intended for looking up listed spoke lengths, lacing, nipple details, and repair-kit notes.</li><li><strong>Calculating spokes for a wheel build:</strong> Use the spoke length calculator. Gather the rim ERD, hub flange dimensions and offsets, spoke count, lacing pattern, and nipple details. Enter front and rear wheel data separately when they differ.</li><li><strong>Understanding a lacing layout:</strong> Use the lacing topology simulator to preview hole mapping, crossing patterns, G3 or 2:1 layouts, and dual-flange geometry. It helps explain a pattern and does not replace the dimensions needed by the length calculator.</li><li><strong>Understanding spoke stretch under tension:</strong> Use the spoke stress-relief mechanics tool with material, cross-section, length, and working tension inputs to calculate axial elongation.</li></ul><p>For a known production wheelset, begin with the specification lookup. For a custom build with measured components, use the spoke calculator.</p>',
            30
        ),
        (
            'zh_cn',
            '组轮或维修轮组时，辐条相关工具该怎么选？',
            '<p>先区分你要查原厂备件规格、计算新轮组辐条长度，还是理解编法结构：</p><ul><li><strong>更换某个量产轮组的辐条：</strong>按品牌和准确型号查询品牌轮组辐条与辐条帽规格。该工具用于查找已收录型号的辐条长度、编法、辐条帽信息和修补包说明。</li><li><strong>为组装轮组计算辐条长度：</strong>使用辐条长度计算器。准备轮圈 ERD、花鼓法兰尺寸与偏距、辐条孔数、编法及辐条帽信息。前后轮数据不同时，分别输入两侧轮组参数。</li><li><strong>理解或预览编法：</strong>使用辐条编法拓扑模拟器查看孔位映射、交叉编法、G3 或 2:1 布局和双法兰几何。它帮助理解结构，不能替代长度计算器所需的尺寸数据。</li><li><strong>了解张力下的辐条伸长：</strong>使用不锈钢辐条应力释放力学工具，输入材料、截面、长度和工作张力，计算辐条轴向伸长。</li></ul><p>维修已知型号的量产轮组时，先查规格速查；使用实测零件组建轮组时，使用辐条长度计算器。</p>',
            30
        ),
        (
            'en',
            'Which tool checks a cassette freehub or an inner-tube valve length?',
            '<p>Use the tool that matches the interface you are checking:</p><ul><li><strong>Cassette and freehub:</strong> Open the freehub and cassette compatibility assistant. Select the exact cassette specification and review the supported freehub standard, spacer or adapter requirement, and mechanical notes. Do not choose from speed count or drivetrain brand alone.</li><li><strong>Inner-tube valve:</strong> Open the valve length fitment calculator. Compare the tube size and valve type with the rim depth and material details, especially for a deep-section rim.</li></ul><p>These tools cover separate interfaces. A cassette result does not check valve length, and a valve result does not confirm cassette or hub compatibility.</p>',
            40
        ),
        (
            'zh_cn',
            '核对飞轮塔基或内胎气嘴长度时应该用哪个工具？',
            '<p>根据正在核对的接口选择对应工具：</p><ul><li><strong>飞轮与塔基：</strong>打开塔基与飞轮兼容助手，选择准确的飞轮规格，再查看支持的塔基标准、垫圈或转接件要求以及机械配合说明。不要只凭速数或传动套件品牌判断。</li><li><strong>内胎气嘴：</strong>打开内胎气嘴长度适配计算器，结合内胎尺寸、气嘴类型、车圈深度和材质信息核对，尤其注意高框车圈。</li></ul><p>这两种工具检查的是不同接口。飞轮结果不会检查气嘴长度，气嘴结果也不会确认飞轮或花鼓兼容性。</p>',
            40
        ),
        (
            'en',
            'What information should I prepare, and how should I interpret a result?',
            '<p>Use the exact markings and measurements for the component you have. The most useful starting information depends on the task:</p><ul><li><strong>Tires:</strong> tire model and size marking, rim width, and the load or riding inputs requested by the pressure demonstration.</li><li><strong>Spoke calculations:</strong> rim ERD, hub flange dimensions and offsets, spoke count, lacing pattern, and nipple details.</li><li><strong>Cassette fitment:</strong> exact cassette model or specification, sprocket count and range, plus the freehub standard being considered.</li><li><strong>Valve length:</strong> inner-tube size and valve type, rim depth, and material details requested by the calculator.</li></ul><p>Results apply to the inputs and catalog entries shown by each tool. If your model or measurement is absent, do not substitute a similar item and treat the result as confirmation. Check the exact manufacturer specifications for dimensions, interface, and operating limits before ordering or installation.</p>',
            50
        ),
        (
            'zh_cn',
            '使用前要准备哪些信息，结果应该怎样理解？',
            '<p>尽量使用零部件上的准确标注和实测尺寸。不同任务需要的信息不同：</p><ul><li><strong>外胎相关：</strong>外胎型号和尺寸标注、车圈宽度，以及胎压演示要求的载荷或骑行参数。</li><li><strong>辐条计算：</strong>轮圈 ERD、花鼓法兰尺寸与偏距、辐条孔数、编法和辐条帽信息。</li><li><strong>飞轮配合：</strong>准确的飞轮型号或规格、速数和齿比范围，以及正在考虑的塔基标准。</li><li><strong>气嘴长度：</strong>内胎尺寸、气嘴类型、车圈深度，以及计算器要求的材质信息。</li></ul><p>结果只适用于工具显示的输入条件和目录数据。如果没有你的型号或尺寸，不要用相似产品替代后把结果当成已确认配合。下单或安装前，请再核对厂商针对具体型号的尺寸、接口和使用限制。</p>',
            50
        )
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
JOIN faq_pages page ON page.route_path = '/tools'
    AND page.locale = seed_faqs.locale
    AND page.deleted_at IS NULL
WHERE NOT EXISTS (
    SELECT 1 FROM faqs existing
    WHERE existing.page_id = page.page_id
      AND existing.locale = seed_faqs.locale
);
