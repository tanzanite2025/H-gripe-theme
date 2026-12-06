-- Replace untouched general tools FAQs with one detailed, editable FAQ per tool.
-- Preserve any page FAQ that an administrator has edited.

WITH previous_questions(locale, question, sort_order) AS (
    VALUES
        ('en', 'What does each tool in the overview help me do?', 10),
        ('zh_cn', '总览里的每个工具分别能解决什么问题？', 10),
        ('en', 'I need help with a tire. Which tool should I open?', 20),
        ('zh_cn', '我在选外胎、核对尺寸或胎压时应该用哪个工具？', 20),
        ('en', 'Which tool should I use to build or repair a wheel?', 30),
        ('zh_cn', '组轮或维修轮组时，辐条相关工具该怎么选？', 30),
        ('en', 'Which tool checks a cassette freehub or an inner-tube valve length?', 40),
        ('zh_cn', '核对飞轮塔基或内胎气嘴长度时应该用哪个工具？', 40),
        ('en', 'What information should I prepare, and how should I interpret a result?', 50),
        ('zh_cn', '使用前要准备哪些信息，结果应该怎样理解？', 50)
)
DELETE FROM faqs existing
USING previous_questions, faq_pages page
WHERE page.route_path = '/tools'
  AND page.locale = previous_questions.locale
  AND page.deleted_at IS NULL
  AND existing.page_id = page.page_id
  AND existing.locale = previous_questions.locale
  AND existing.question = previous_questions.question
  AND existing."order" = previous_questions.sort_order
  AND existing.status = 'published'
  AND existing.answer_image_url = ''
  AND existing.answer_image_alt = ''
  AND existing.answer_image_width = 0
  AND existing.answer_image_height = 0
  AND existing.updated_at = existing.created_at
  AND existing.deleted_at IS NULL;

WITH tool_faqs(locale, question, answer, sort_order) AS (
    VALUES
        (
            'en',
            'When should I use the Schwalbe tire selector?',
            '<p>Use the Schwalbe tire selector when you are choosing among Schwalbe models or checking the specifications of a tire already under consideration. It searches the published Schwalbe catalog by model and size and shows the construction and specification details available for each result.</p><ul><li>Start with the exact model family or size marking on the tire or product information.</li><li>Compare the complete model name, size, casing label, and listed specifications. Similar model names do not guarantee that the construction or size is the same.</li><li>If you need to compare a tire with a rim, use the tire and rim width compatibility calculator after identifying the tire.</li></ul><p>The selector covers catalog records that are listed in the tool. It does not establish that a tire fits every rim, frame, or fork.</p>',
            10
        ),
        (
            'zh_cn',
            '什么情况下应该使用 Schwalbe 外胎选型查询？',
            '<p>需要在 Schwalbe 不同型号之间选型，或核对某条 Schwalbe 外胎规格时，使用 Schwalbe 外胎选型查询。它按型号和尺寸搜索已发布的 Schwalbe 目录，并展示每条结果中收录的胎体结构与规格信息。</p><ul><li>先从外胎侧壁或产品资料中找到准确的型号系列和尺寸标注。</li><li>对照完整型号、尺寸、胎体标签和目录规格。名称相似并不代表胎体结构或尺寸相同。</li><li>如果还需要判断外胎与车圈的宽度配合，先用本工具确定外胎，再打开车圈与外胎宽度兼容计算器核对。</li></ul><p>本工具只覆盖目录中已收录的外胎记录，不能据此确认该外胎适配所有车圈、车架或前叉。</p>',
            10
        ),
        (
            'en',
            'How do I find replacement spokes for a branded wheelset?',
            '<p>Use Brand Wheelset Spoke and Nipple Specifications when you are repairing a production wheelset and know its brand and exact model. Search by brand or model, then compare the returned wheel, side, spoke length, lacing, nipple, and repair-kit details with the wheel in front of you.</p><ul><li>Match the full model and generation. A family name or rim decal alone may cover different hubs or spoke lengths.</li><li>Keep front and rear wheels and drive-side and non-drive-side entries separate. Do not swap a length across sides because the number looks close.</li><li>If the exact wheelset is not listed, this lookup cannot confirm a replacement length. For a custom build with measured parts, use the spoke length calculator instead.</li></ul><p>This tool is a lookup of published wheelset records, not a calculator for an unlisted or custom wheel.</p>',
            20
        ),
        (
            'zh_cn',
            '如何查找品牌轮组的替换辐条规格？',
            '<p>维修量产轮组且已知品牌和准确型号时，使用品牌轮组辐条与辐条帽规格速查。按品牌或型号搜索结果后，将轮子位置、侧别、辐条长度、编法、辐条帽和修补包信息与手中的轮组逐项核对。</p><ul><li>确认完整型号和代次。仅凭系列名称或轮圈贴花，可能无法区分花鼓配置和辐条长度。</li><li>前后轮、驱动侧和非驱动侧要分别核对。不能因为数值接近就把一侧的辐条长度用于另一侧。</li><li>如果目录没有准确的轮组型号，本工具无法确认替换长度。自定义组轮且有实测零件时，应改用辐条长度计算器。</li></ul><p>本工具查询已发布的品牌轮组记录，不负责计算未收录或自定义轮组的辐条长度。</p>',
            20
        ),
        (
            'en',
            'What measurements do I need for the spoke length calculator?',
            '<p>Use the spoke length calculator for a custom build or a wheel whose exact replacement specification is unavailable. It calculates front and rear spoke lengths from the rim, hub, lacing, correction, and nipple inputs you provide.</p><ul><li>Measure the rim ERD using the method described by the tool or rim maker.</li><li>Record the hub flange diameters and the left and right flange offsets from the hub center.</li><li>Enter spoke hole count, the lacing pattern and crossing count for each side, plus the nipple details requested by the calculator.</li><li>Enter front and rear measurements separately when the rim, hub, or lacing differs between wheels.</li></ul><p>The result depends on the accuracy and units of those measurements. Recheck the entered values before ordering spokes, and use the exact rim and hub specifications rather than dimensions from a similar model.</p>',
            30
        ),
        (
            'zh_cn',
            '辐条长度计算器需要准备哪些尺寸？',
            '<p>自定义组轮，或找不到准确原厂替换规格时，使用辐条长度计算器。它根据输入的轮圈、花鼓、编法、修正和辐条帽信息分别计算前后轮辐条长度。</p><ul><li>按工具或轮圈厂商说明测量轮圈 ERD。</li><li>记录花鼓左右法兰直径，以及两侧法兰相对花鼓中心的偏距。</li><li>填写辐条孔数、左右侧编法与交叉数，以及计算器要求的辐条帽参数。</li><li>如果前后轮的轮圈、花鼓或编法不同，分别输入前后轮的实测数据。</li></ul><p>结果取决于尺寸、单位和修正值是否准确。下单前复核输入，并使用具体轮圈和花鼓的规格，不要用相似型号的数据代替。</p>',
            30
        ),
        (
            'en',
            'What can the spoke lacing topology simulator help me check?',
            '<p>Use the topology simulator when you want to understand or preview a wheel lacing layout before building it. It shows how spoke holes map between rim and hub, how the selected crossing pattern runs, and how G3, 2:1, and dual-flange layouts are arranged.</p><ul><li>Use it to inspect the relationship among hole count, spoke direction, crossings, and flange positions.</li><li>Compare two layouts visually when deciding whether the pattern you intend to build matches the rim and hub arrangement.</li><li>Use the spoke length calculator separately when you need a numeric spoke length. A topology preview does not verify rim ERD, hub offsets, spoke tension, or the physical dimensions of your parts.</li></ul><p>Treat the display as a geometry and layout aid. Confirm the actual drilling and hub specifications before lacing the wheel.</p>',
            40
        ),
        (
            'zh_cn',
            '辐条编法拓扑模拟器可以帮我核对什么？',
            '<p>组轮前想理解或预览编法布局时，使用辐条编法拓扑模拟器。它展示轮圈与花鼓孔位之间的映射、选定的交叉编法，以及 G3、2:1 和双法兰布局的排列方式。</p><ul><li>查看孔数、辐条方向、交叉关系与法兰位置之间的对应关系。</li><li>如果在比较两种编法，可用预览确认计划采用的布局是否与轮圈和花鼓的孔位安排一致。</li><li>需要具体辐条长度时，另用辐条长度计算器。拓扑预览不会核实轮圈 ERD、花鼓偏距、辐条张力或零件实物尺寸。</li></ul><p>请把显示结果作为几何与布局参考，编轮前仍需确认实际轮圈钻孔和花鼓规格。</p>',
            40
        ),
        (
            'en',
            'What does the dynamic tire pressure calculator tell me?',
            '<p>Use the dynamic tire pressure calculator to explore how load, tire pressure, speed, and lean angle change the tool’s estimated contact area and cornering-force outputs. It is useful when you want to compare how changing one input affects the model.</p><ul><li>Enter the requested load and riding values, then change one input at a time so the effect is clear.</li><li>Read contact area and force as model estimates under the displayed assumptions, not as a measured tire footprint or a test of grip.</li><li>The calculator does not prescribe a safe pressure for a particular bicycle, rider, tire, rim, road, or weather condition.</li></ul><p>Set real riding pressure within the limits published for the exact tire and rim and follow the bicycle or wheel maker instructions.</p>',
            50
        ),
        (
            'zh_cn',
            '动态胎压计算器可以告诉我什么？',
            '<p>想观察载荷、胎压、速度和倾角如何影响工具估算的接地面积与过弯受力时，使用动态胎压计算器。它适合比较模型中某个输入变化后结果如何改变。</p><ul><li>按页面要求填写载荷和骑行参数，建议一次只调整一个输入，方便看清它对结果的影响。</li><li>接地面积和受力是页面假设条件下的模型估算，不是外胎实测接地印迹，也不是抓地力测试。</li><li>计算器不会针对某辆自行车、某位骑手、某条外胎、车圈、路面或天气给出安全胎压建议。</li></ul><p>实际胎压应遵循具体外胎和车圈厂商公布的限制，以及自行车或轮组厂商的安装说明。</p>',
            50
        ),
        (
            'en',
            'How do I check whether a tire width suits a rim width?',
            '<p>Use the Tire and Rim Width Compatibility Calculator when you already have a tire width and a rim width to compare. Enter the dimensions requested on the page, inspect the fitment simulation, and compare the result with the published compatibility chart shown by the tool.</p><ul><li>Use the actual tire size and the rim width basis requested by the calculator. Do not substitute outside or overall rim width for an internal width input.</li><li>Compare the calculated combination with the reference chart and read any notes or limits attached to that result.</li><li>This tool checks tire-to-rim width guidance. It does not check frame, fork, fender, brake, or chainstay clearance.</li></ul><p>Before installation, confirm the exact tire and rim maker requirements and the bicycle clearance for your complete setup.</p>',
            60
        ),
        (
            'zh_cn',
            '怎样核对外胎宽度是否适合车圈宽度？',
            '<p>已经有外胎宽度和车圈宽度，想核对两者配合时，使用车圈与外胎宽度兼容计算器。按页面要求输入尺寸，查看配合模拟，并对照工具显示的已发布兼容图表。</p><ul><li>填写准确的外胎尺寸和计算器要求的车圈宽度口径。需要内宽时，不要用车圈外宽或总宽代替。</li><li>将计算组合与参考图表对照，并阅读结果附带的说明和限制。</li><li>本工具核对外胎与车圈的宽度指导，不检查车架、前叉、挡泥板、刹车或后下叉间隙。</li></ul><p>安装前还要确认具体外胎和车圈厂商要求，以及整车配置的实际间隙。</p>',
            60
        ),
        (
            'en',
            'When should I use the tire size marking converter?',
            '<p>Use the Tire Size Marking Converter when a tire or document uses a size system you need to compare with another marking. It links the ETRTO, inch, and French formats and provides the related size reference and explanations.</p><ul><li>Enter the complete marking, including the numbers and format printed on the tire or specification sheet.</li><li>Use the converted value to understand or compare the notation, then confirm the exact tire size in the manufacturer catalog.</li><li>Conversion alone does not confirm tire-to-rim compatibility, frame clearance, or whether two tires have the same measured casing width.</li></ul><p>For a width pairing, use the tire and rim width calculator. For a Schwalbe catalog search, use the Schwalbe tire selector.</p>',
            70
        ),
        (
            'zh_cn',
            '什么时候应该使用轮胎尺寸标注转换工具？',
            '<p>外胎或资料使用了另一种尺寸标注，而你需要对照理解时，使用轮胎尺寸标注转换工具。它联动转换 ETRTO、英寸和法式标注，并提供相关尺寸参考与说明。</p><ul><li>输入外胎侧壁或规格单上的完整标注，包括数字和标注格式。</li><li>用转换结果理解或比较标注，再回到厂商目录核对准确的外胎型号与尺寸。</li><li>仅完成标注转换，不能证明外胎适配车圈、车架间隙足够，也不能证明两条外胎的实测宽度相同。</li></ul><p>要核对宽度配合，请使用车圈与外胎宽度兼容计算器；要搜索 Schwalbe 目录，请使用 Schwalbe 外胎选型查询。</p>',
            70
        ),
        (
            'en',
            'How do I choose an inner-tube valve for a deep rim?',
            '<p>Use the Inner Tube Valve Length Fitment Calculator when you need to match a tube valve to a rim, especially a deep-section rim. Enter the tube size, valve type, rim depth, and material details requested by the tool, then compare the supported valve length and fitment notes.</p><ul><li>Measure rim depth from the rim maker’s specification or the method described in the tool.</li><li>Check the required valve type and available tube size as well as the length. A long enough valve still needs the correct base and tube specification.</li><li>Read the result notes for extensions or limits instead of assuming that every valve extender is compatible.</li></ul><p>Confirm the final tube and valve combination against the rim and tube manufacturer instructions before installation.</p>',
            80
        ),
        (
            'zh_cn',
            '高框车圈应该怎样选择内胎气嘴？',
            '<p>需要让内胎气嘴适配车圈，尤其是高框车圈时，使用内胎气嘴长度适配计算器。按工具要求输入内胎尺寸、气嘴类型、车圈深度和材质信息，再查看支持的气嘴长度与配合说明。</p><ul><li>按车圈厂商规格或工具说明测量车圈深度。</li><li>同时核对气嘴类型和内胎尺寸，不能只看长度。气嘴足够长，也仍需匹配正确的气嘴底座和内胎规格。</li><li>如果结果提到延长嘴或限制，应按说明核实，不要默认所有气嘴延长器都兼容。</li></ul><p>安装前请按车圈和内胎厂商说明确认最终的内胎与气嘴组合。</p>',
            80
        ),
        (
            'en',
            'How do I match a cassette with the correct freehub body?',
            '<p>Use the Freehub and Cassette Compatibility Assistant when selecting a wheel or checking whether a cassette can fit an existing hub. Choose the exact cassette brand and model or the closest complete specification available, then review the freehub standard, spacer or adapter requirement, and mechanical notes.</p><ul><li>Have the cassette model, sprocket count, tooth range, and smallest sprocket ready. The smallest sprocket often distinguishes interfaces that share a brand or speed count.</li><li>Check the cassette interface and the hub maker’s available freehub body separately. A matching cassette standard does not mean every hub can be converted.</li><li>Use the listed spacer or adapter instructions for the selected combination. Do not infer the standard from the derailleur brand alone.</li></ul><p>If the cassette model is not listed or the markings are unclear, confirm the interface from the cassette manufacturer before ordering a wheel or freehub body.</p>',
            90
        ),
        (
            'zh_cn',
            '怎样为飞轮匹配正确的塔基？',
            '<p>选择轮组，或确认飞轮能否安装在现有花鼓上时，使用塔基与飞轮兼容助手。选择准确的飞轮品牌和型号，或输入工具支持的完整规格，再查看塔基标准、垫圈或转接件要求及机械配合说明。</p><ul><li>准备飞轮型号、速数、齿比范围和最小齿片信息。相同品牌或速数的飞轮，可能因最小齿片不同而采用不同接口。</li><li>分别确认飞轮接口和花鼓厂商提供的塔基型号。飞轮标准相同，不代表所有花鼓都能改装。</li><li>按所选组合使用工具列出的垫圈或转接件说明，不要仅凭后拨品牌推断塔基标准。</li></ul><p>如果目录没有该飞轮型号，或刻字无法辨认，下单轮组或塔基前应先向飞轮厂商确认接口。</p>',
            90
        ),
        (
            'en',
            'What does the stainless steel spoke stress-relief mechanics tool calculate?',
            '<p>Use the Stainless Steel Spoke Stress-Relief Mechanics tool to study the axial elongation of a spoke under a stated working tension. It calculates the change from the material, cross-section, spoke length, and tension values entered and explains the mechanical relationship among those inputs.</p><ul><li>Enter the exact material and cross-section rather than treating all stainless spokes as identical.</li><li>Use the actual spoke length and the working tension you want to examine; changing any input changes the calculated elongation.</li><li>Use the result to understand or compare a mechanical model. The tool does not measure tension in a built wheel, judge wheel build quality, or prescribe a tension target.</li></ul><p>For a real wheel, use a suitable tension measurement method and follow the rim and wheel manufacturer limits.</p>',
            100
        ),
        (
            'zh_cn',
            '不锈钢辐条应力释放力学工具计算什么？',
            '<p>想研究辐条在给定工作张力下的轴向伸长时，使用不锈钢辐条应力释放力学工具。它根据输入的材料、截面、辐条长度和张力计算伸长变化，并说明这些参数之间的力学关系。</p><ul><li>填写准确的材料和截面，不要把所有不锈钢辐条当成完全相同。</li><li>使用实际辐条长度和你要分析的工作张力；任一输入变化都会改变计算伸长量。</li><li>结果用于理解或比较力学模型，不会测量已组装轮组的实际张力、评定组轮质量，也不会给出张力目标。</li></ul><p>实际轮组应使用合适的张力测量方法，并遵守轮圈和轮组厂商的张力限制。</p>',
            100
        )
)
INSERT INTO faqs (
    page_id, locale, question, answer,
    answer_image_url, answer_image_alt, answer_image_width, answer_image_height,
    status, "order", created_at, updated_at
)
SELECT
    page.page_id, tool_faqs.locale, tool_faqs.question, tool_faqs.answer,
    '', '', 0, 0, 'published', tool_faqs.sort_order, NOW(), NOW()
FROM tool_faqs
JOIN faq_pages page ON page.route_path = '/tools'
    AND page.locale = tool_faqs.locale
    AND page.deleted_at IS NULL
WHERE NOT EXISTS (
    SELECT 1 FROM faqs existing
    WHERE existing.page_id = page.page_id
      AND existing.locale = tool_faqs.locale
      AND existing.question = tool_faqs.question
);
