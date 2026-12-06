-- Use the same FAQ page identity as the storefront route manifest.
WITH localized_page_metadata(locale, title, subtitle) AS (
    VALUES
        ('en', 'Wheel Building & Quality Checks FAQs', 'Wheel building, spoke tension standards, and final quality checks'),
        ('zh_cn', '轮组编制与质检常见问题', '关于辐条编法、张力测量、轮组校正和出厂检查的常见问题')
)
INSERT INTO faq_pages (
    page_id, route_path, route_key, manifest_version, route_status, last_seen_at,
    domain, locale, title, subtitle, sort_order, status, created_at, updated_at
)
SELECT
    'technology-wheelset-building-quality-checks', '/technology/wheel-building-quality-checks',
    'technology-wheelset-building-quality-checks', '2026-10-24', 'current', NOW(),
    'technology', metadata.locale, metadata.title, metadata.subtitle, 520, 'active', NOW(), NOW()
FROM localized_page_metadata AS metadata
WHERE NOT EXISTS (
    SELECT 1 FROM faq_pages AS existing
    WHERE existing.route_path = '/technology/wheel-building-quality-checks'
      AND existing.locale = metadata.locale
)
ON CONFLICT DO NOTHING;

-- Localize manifest defaults on installations that have already synchronized this route.
UPDATE faq_pages
SET title = CASE WHEN title IN ('', 'Wheel Building & Quality Checks FAQs')
                 THEN '轮组编制与质检常见问题' ELSE title END,
    subtitle = CASE WHEN COALESCE(subtitle, '') IN ('', 'Wheel building, spoke tension standards, and final quality checks')
                    THEN '关于辐条编法、张力测量、轮组校正和出厂检查的常见问题' ELSE subtitle END,
    updated_at = NOW()
WHERE route_path = '/technology/wheel-building-quality-checks'
  AND locale = 'zh_cn'
  AND deleted_at IS NULL
  AND (title IN ('', 'Wheel Building & Quality Checks FAQs')
       OR COALESCE(subtitle, '') IN ('', 'Wheel building, spoke tension standards, and final quality checks'));

WITH seed_faqs(locale, sort_order, question, answer) AS (
    VALUES
        (
            'en', 10,
            'What must match before a hub and rim can be laced together?',
            '<p>Start by matching the rim and hub hole counts, the number of spokes on each side, and the lacing pattern supported by both components. On an asymmetric or directionally drilled rim, check its orientation and the direction of each spoke hole before threading nipples. The same total hole count can still leave the spoke paths misaligned.</p><p>Calculate spoke length for each side using the effective rim diameter (ERD) for the chosen nipple setup, the hub flange diameter and offset, and the actual crossing pattern. Check the rim, hub, spokes and nipples for damage, and confirm whether the rim specifies washers. Verify the initial fit before bringing the wheel up to tension.</p>'
        ),
        (
            'zh_cn', 10,
            '花鼓和轮圈开始编装前，需要核对哪些配合条件？',
            '<p>先核对轮圈和花鼓的总孔数、左右侧辐条数量，以及两者支持的编法。使用非对称轮圈或带方向性打孔的轮圈时，先确认轮圈安装方向和各孔的出条方向，再套上辐条帽。总孔数相同，辐条走向也可能对不上。</p><p>使用与辐条帽装配方式对应的轮圈有效直径（ERD）、花鼓法兰直径与偏距，以及实际交叉数，分别计算左右侧辐条长度。检查轮圈、花鼓、辐条和辐条帽是否有损伤，并确认轮圈是否要求使用垫片。初装确认配合后，再开始上张力。</p>'
        ),
        (
            'en', 20,
            'Can J-bend and straight-pull hubs use the same lacing pattern?',
            '<p>A J-bend hub requires the spoke head and elbow to sit properly against the flange. The inside and outside spoke positions must follow the hub and wheel specification. With a straight-pull hub, the shape and direction of the spoke seats determine the exit paths and limit which crossing patterns are possible.</p><p>Even when two builds both specify three-cross, the hole routing can differ. At low tension, check that the spoke heads are fully seated, the spokes follow the specified crossing paths, and the nipples sit squarely in their seats. Confirm the specified thread engagement before tightening, especially if a spoke feels like it has bottomed out or engages only a few threads.</p>'
        ),
        (
            'zh_cn', 20,
            'J 弯辐条和直拉辐条可以套用同一种编法吗？',
            '<p>J 弯花鼓要求辐条头和弯头正确贴合花鼓法兰，内穿与外穿的位置应按花鼓及轮组规格安排。直拉花鼓的辐条座有特定形状和方向，辐条从哪个方向引出、允许采用几交叉，取决于花鼓设计。</p><p>即使两套轮组都标注三交叉，具体走孔也可能不同。低张力时先确认辐条头完全就位、交叉走向符合规格，辐条帽在座面上平正贴合。如果辐条似乎已经顶到底，或只吃进几牙螺纹，先按规格核对有效啮合长度，再继续收紧。</p>'
        ),
        (
            'en', 30,
            'How is the spoke tension target chosen, and why can it differ between sides?',
            '<p>Use the tension range for the specific wheel configuration. The table above gives drive-side reference values by rider weight and use. Check the limits for the actual rim, hub and spoke system before choosing a target, and stay within the lowest applicable limit for that build.</p><p>A rear hub often places the drive-side flange closer to the wheel centerline to make room for the cassette. Its spokes then meet the rim at a shallower angle and normally need higher tension to keep the rim centered. Front disc wheels can have a different side-to-side relationship. Compare spokes within the same side and verify the wheel dish before judging whether a difference is expected.</p>'
        ),
        (
            'zh_cn', 30,
            '辐条张力目标怎么定？为什么同一个轮组的左右张力会不同？',
            '<p>张力目标应按具体轮组配置确定。上方表格按体重和使用场景给出了驱动侧参考值。确定目标前，还需核对实际轮圈、花鼓和辐条系统的限制，并以这套配置中适用的最低上限为准。</p><p>后花鼓为了给飞轮留出空间，驱动侧法兰通常更靠近轮组中心面，辐条与中心面的夹角更小，往往需要较高的张力才能维持轮圈居中。碟刹前轮两侧的张力关系可能不同。判断张力差是否正常时，先比较同一侧辐条，再核对轮圈是否正确居中。</p>'
        ),
        (
            'en', 40,
            'How do you read a spoke tension meter and spot an uneven build?',
            '<p>Measure each spoke on a straight, consistent part of its working section, clear of crossings and butted transitions. Convert the meter reading into force with the calibration table for that meter and spoke. The conversion depends on the spoke material, diameter and profile, so raw readings from round and bladed spokes may represent different forces.</p><p>Record the left and right sides separately and compare each spoke with others on the same side. A single high or low reading can disappear in the average, so remeasure outliers individually. During the build, raise tension in small passes around the wheel and recheck trueness and dish after adjustments.</p>'
        ),
        (
            'zh_cn', 40,
            '张力计读数怎样换算？怎么发现同侧张力不均？',
            '<p>在每根辐条上选取平直且位置一致的工作段测量，避开交叉接触点和变径过渡区。按该张力计与辐条对应的标定表，把刻度换算为实际张力。换算会受辐条材质、直径和截面影响，相同的刻度在圆辐条和扁辐条上可能代表不同的张力。</p><p>左右侧分开记录，同一侧逐根对比。平均值可能掩盖个别异常偏紧或偏松的辐条，因此要单独复测异常读数。编装时沿整圈分多轮小幅上紧，每次调整后再检查跳动和居中量。</p>'
        ),
        (
            'en', 50,
            'What is the difference between lateral runout, radial runout and wheel dish?',
            '<p>Lateral runout is how far the rim moves side to side as it turns. Radial runout is the change in distance between the axle and the rim, which shows up as high and low spots. Both are checked on a truing stand with the axle correctly seated and the gauge against the appropriate rim surface.</p><p>Dish checks whether the rim sits in the specified position relative to the hub end faces. A rim can spin with little runout while still sitting off-center. The assembly guide lists up to 0.2 mm for lateral and radial runout and up to 0.5 mm for dish offset. Check each measurement independently and use the specification for the wheel model being inspected.</p>'
        ),
        (
            'zh_cn', 50,
            '侧向跳动、径向跳动和轮圈居中量分别检查什么？',
            '<p>侧向跳动是轮圈转动时的左右摆动，径向跳动是轮轴到轮圈的距离随转动发生变化，也就是轮圈的高点和低点。测量时将轮轴正确固定在校正台上，再用测头对准轮圈对应的测量面。</p><p>居中量（dish）检查轮圈相对花鼓两端安装基准的位置是否符合设计。轮圈转得很直，也可能整体偏向一侧。上方组装指南列出的公差为侧向和径向跳动各不超过 0.2 mm，居中偏移不超过 0.5 mm。三项应分别测量，并核对所检轮组型号的规格。</p>'
        ),
        (
            'en', 60,
            'Why recheck trueness and tension after stress relief?',
            '<p>Spokes can wind up as nipples turn, and spoke heads, nipples and any specified washers can settle under load. Controlled stress relief during building lets the builder address changes while the wheel is still on the stand.</p><p>After each cycle, recheck same-side tension, lateral and radial runout, and dish. If any measurement shifts, correct it and repeat the check. The guide describes three to five cycles as typical. Use stable measurements between cycles as the criterion for moving on to final inspection.</p>'
        ),
        (
            'zh_cn', 60,
            '为什么每轮去应力之后还要重新检查张力和跳动？',
            '<p>旋转辐条帽时，辐条可能随之扭转。轮组受力后，辐条头、辐条帽和按规格安装的垫片也可能进一步贴合座面。编装时进行受控去应力，可以在轮组仍处于校正台上时发现并修正这些变化。</p><p>每轮处理后都要复测同侧张力、侧向与径向跳动以及轮圈居中量。数据有变化就调整后再复查。上方流程给出的常见次数是 3–5 轮，进入终检以相邻两轮的测量结果保持稳定为准。</p>'
        ),
        (
            'en', 70,
            'What is checked at final inspection, and what does a laboratory report cover?',
            '<p>Final inspection looks at the individual finished wheel. After stress relief, verify spoke tension and same-side consistency, check lateral and radial runout and dish, and spin the wheel to confirm smooth rotation. When rim tape or a tire is installed as part of the assembly, inspect that installation as specified for the setup.</p><p>A rim or wheelset test report describes the test specimen, test method and results under the stated conditions. Use it to understand how the tested configuration behaved. Use the finished wheel measurements to assess the build in front of you.</p>'
        ),
        (
            'zh_cn', 70,
            '出厂终检检查什么？与实验室测试报告有什么区别？',
            '<p>出厂终检针对这只已组装完成的轮组。去应力后，检查辐条张力和同侧一致性，测量侧向跳动、径向跳动和居中量，再转动轮组确认旋转是否顺畅。如果配置包含胎垫或轮胎，还要按该配置检查安装情况。</p><p>轮圈或轮组的实验室报告记录的是试样、测试方法和特定条件下的试验结果，可用来了解受测配置在相应测试中的表现。判断手上的成品轮组编装质量，要看这只轮组的实测结果。</p>'
        ),
        (
            'en', 80,
            'What should I check if a new wheel wobbles, rubs or makes noise?',
            '<p>With the bike stationary, confirm that the wheel is fully seated in the dropouts and the axle is secured to the bike manufacturer’s specification. Turn the wheel slowly and observe the rim and tire separately. A visibly uneven tire bead or rotor rub can help narrow down the source. If you see a rim crack, a broken or clearly loose spoke, or the wheel or tire contacts the frame, stop riding and have it inspected.</p><p>For a persistent issue, share the wheel model, whether it is front or rear, when the symptom occurs and a short video if possible. If a shop measures runout or tension, include the readings and the measurement method. Keep the existing adjustments in place until the cause is identified so the original tension and dish can be checked.</p>'
        ),
        (
            'zh_cn', 80,
            '新轮组有摆动、蹭擦或异响，收到后该怎么排查？',
            '<p>先在车辆静止时确认轮轴已经正确就位，并按整车厂商规格锁紧。缓慢转动轮组，分别观察轮圈和外胎。胎唇明显未均匀就位或碟片蹭擦，都能帮助缩小排查范围。若发现轮圈裂纹、辐条断裂或明显松动，或轮组、外胎碰擦车架，请停止骑行并安排检查。</p><p>问题持续时，提供轮组型号、前后轮位置、出现症状的条件，有条件可附短视频。如果车店已测量跳动或张力，也请提供测值和测量方法。原因查清前先保持原有调整状态，便于复核原来的张力和居中量。</p>'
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
JOIN faq_pages AS page
    ON page.route_path = '/technology/wheel-building-quality-checks'
   AND page.locale = seed_faqs.locale
   AND page.deleted_at IS NULL
WHERE NOT EXISTS (
    -- Any existing record, including a draft or soft deletion, is an editorial decision.
    SELECT 1 FROM faqs AS existing
    WHERE existing.page_id = page.page_id
      AND existing.locale = page.locale
);
