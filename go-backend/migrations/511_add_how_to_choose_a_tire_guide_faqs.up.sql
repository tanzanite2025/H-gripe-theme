-- Seed editable FAQs and track the affected records for a selective rollback.
CREATE TABLE IF NOT EXISTS tire_selection_guide_faq_migration_511_changes (
    row_type TEXT NOT NULL CHECK (row_type IN ('page', 'answer', 'page_heading')),
    row_id BIGINT NOT NULL,
    original_subtitle TEXT,
    localized_title TEXT,
    PRIMARY KEY (row_type, row_id)
);

WITH localized_faqs(locale, title, size_question, size_answer, hookless_question, hookless_answer) AS (
    VALUES
        ('ar', 'أسئلة شائعة حول اختيار الإطار', 'ما الذي أتحقق منه قبل شراء إطار بمقاس مختلف؟', '<p>تأكد أولاً من تطابق قطر موضع استقرار حافة الإطار مع قطر الجنط عند الموضع نفسه. استخدم العرض الداخلي ونوع الجنط لاختيار عرض مناسب مبدئياً. راجع متطلبات المصنّعين للطرازين، ثم تحقق من المسافة المتاحة عند الهيكل والشوكة. قد يختلف العرض الفعلي لإطار بالعرض الاسمي نفسه عند تركيبه على جنط آخر.</p>', 'هل يصلح أي إطار جاهز للتركيب بلا أنبوب لجنط بلا حافة معقوفة؟', '<p>تأكد من أن طراز الإطار ومقاسه معتمدان صراحة للجنوط بلا حافة معقوفة. راجع حدود العرض والضغط للإطار والجنط. تركيب أنبوب داخلي لا يغيّر هذه المتطلبات.</p>'),
        ('da', 'Ofte stillede spørgsmål om dækvalg', 'Hvad skal jeg kontrollere, før jeg køber et dæk i en anden størrelse?', '<p>Kontrollér først, at dækkets og fælgens sædediameter er den samme. Brug fælgens indvendige bredde og type til at indsnævre valget af dækbredder. Tjek producenternes krav til de konkrete modeller og frigangen ved stel og forgaffel. Samme nominelle dækbredde kan måle forskelligt på forskellige fælge.</p>', 'Kan alle tubeless-ready dæk bruges på en fælg uden kroge?', '<p>Kontrollér, at den konkrete dækmodel og størrelse er godkendt til fælge uden kroge. Overhold bredde- og trykgrænserne for både dæk og fælg. En slange ændrer ikke kravene.</p>'),
        ('de', 'Häufige Fragen zur Reifenwahl', 'Was muss ich vor dem Kauf einer anderen Reifengröße prüfen?', '<p>Prüfe zuerst, ob die Wulstsitzdurchmesser von Reifen und Felge übereinstimmen. Grenze die Reifenbreite mit der Felgeninnenweite und dem Felgentyp ein. Prüfe die Herstellervorgaben für die konkreten Modelle und anschließend den Freiraum an Rahmen und Gabel. Dieselbe Nennbreite kann auf unterschiedlichen Felgen verschieden ausfallen.</p>', 'Passt jeder Tubeless-Ready-Reifen auf eine hakenlose Felge?', '<p>Achte darauf, dass das genaue Reifenmodell in der gewählten Größe ausdrücklich für hakenlose Felgen freigegeben ist. Prüfe die Breiten- und Druckgrenzen von Reifen und Felge. Auch mit Schlauch gelten dieselben Anforderungen.</p>'),
        ('en', 'Tire selection FAQs', 'What should I check before buying a different tire size?', '<p>Match the tire and rim bead-seat diameter first. Use the rim inner width and rim type to narrow down tire widths. Check the exact tire and rim models against the manufacturers’ requirements, then verify clearance at the frame and fork. The same nominal width can measure differently on a different rim.</p>', 'Can I use any tubeless-ready tire on a hookless rim?', '<p>Look for explicit hookless compatibility for the exact tire model and size. Verify the width and pressure limits for both the tire and the rim. Installing an inner tube does not change these requirements.</p>'),
        ('es', 'Preguntas frecuentes sobre la elección de neumáticos', '¿Qué debo comprobar antes de comprar un neumático de otra medida?', '<p>Comprueba primero que el diámetro de asiento del talón coincida en el neumático y la llanta. Usa el ancho interno y el tipo de llanta para acotar la anchura del neumático. Revisa los requisitos de los fabricantes para ambos modelos y el espacio libre en el cuadro y la horquilla. Una misma anchura nominal puede dar medidas distintas según la llanta.</p>', '¿Sirve cualquier neumático compatible con tubeless en una llanta sin gancho?', '<p>Busca una aprobación expresa para llantas sin gancho en el modelo y la medida exactos del neumático. Comprueba los límites de anchura y presión tanto de la llanta como del neumático. Montar una cámara no altera estos requisitos.</p>'),
        ('fi', 'Usein kysyttyä renkaan valinnasta', 'Mitä tarkistan ennen erikokoisen renkaan ostamista?', '<p>Varmista ensin, että renkaan ja vanteen jalkauran halkaisijat täsmäävät. Rajaa rengasleveydet vanteen sisäleveyden ja tyypin perusteella. Tarkista kyseisten rengas- ja vannemallien valmistajavaatimukset sekä renkaan tila rungossa ja haarukassa. Sama nimellisleveys voi mitattuna vaihdella vanteen mukaan.</p>', 'Sopiiko mikä tahansa tubeless ready -rengas koukuttomalle vanteelle?', '<p>Tarkista, että juuri kyseinen rengasmalli ja -koko on hyväksytty koukuttomille vanteille. Noudata renkaan ja vanteen leveys- ja painerajoja. Sisärengas ei muuta näitä vaatimuksia.</p>'),
        ('fr', 'Questions fréquentes sur le choix des pneus', 'Que vérifier avant d’acheter un pneu d’une autre taille ?', '<p>Vérifiez d’abord que le diamètre d’assise du talon correspond entre le pneu et la jante. La largeur interne et le type de jante permettent de présélectionner les largeurs. Consultez les exigences des fabricants pour les modèles précis, puis vérifiez le dégagement au cadre et à la fourche. Une même largeur nominale peut donner des largeurs réelles différentes selon la jante.</p>', 'Peut-on monter n’importe quel pneu Tubeless Ready sur une jante sans crochet ?', '<p>Vérifiez que le modèle et la taille du pneu sont explicitement approuvés pour les jantes sans crochet. Respectez les limites de largeur et de pression du pneu et de la jante. L’ajout d’une chambre à air ne change pas ces exigences.</p>'),
        ('hi', 'टायर चुनने से जुड़े सामान्य सवाल', 'दूसरे आकार का टायर खरीदने से पहले क्या जाँचें?', '<p>पहले सुनिश्चित करें कि टायर और रिम का बीड सीट व्यास समान है। रिम की अंदरूनी चौड़ाई और प्रकार से टायर की उपयुक्त चौड़ाइयाँ चुनें। दोनों मॉडल के लिए निर्माताओं की शर्तें देखें और फ्रेम व फोर्क में खाली जगह जाँचें। अलग-अलग रिम पर समान नाममात्र चौड़ाई वाले टायर की वास्तविक चौड़ाई बदल सकती है।</p>', 'क्या हुकलेस रिम पर कोई भी ट्यूबलेस-रेडी टायर लगा सकते हैं?', '<p>देखें कि टायर का वही मॉडल और आकार हुकलेस रिम के लिए स्पष्ट रूप से स्वीकृत है। टायर और रिम, दोनों की चौड़ाई और दबाव की सीमाएँ जाँचें। अंदर ट्यूब लगाने से ये शर्तें नहीं बदलतीं।</p>'),
        ('id', 'Pertanyaan umum tentang pemilihan ban', 'Apa yang perlu diperiksa sebelum membeli ban dengan ukuran berbeda?', '<p>Pastikan diameter dudukan bead ban dan pelek sama. Gunakan lebar dalam dan jenis pelek untuk menyaring pilihan lebar ban. Periksa ketentuan produsen untuk model yang dipilih, lalu cek ruang bebas pada rangka dan garpu. Lebar nominal yang sama bisa menghasilkan lebar terukur yang berbeda pada pelek lain.</p>', 'Apakah semua ban tubeless-ready bisa dipakai pada pelek tanpa kait?', '<p>Pastikan model dan ukuran ban tersebut secara jelas disetujui untuk pelek tanpa kait. Periksa batas lebar dan tekanan ban maupun pelek. Memasang ban dalam tidak mengubah persyaratan ini.</p>'),
        ('it', 'Domande frequenti sulla scelta degli pneumatici', 'Cosa devo controllare prima di acquistare uno pneumatico di misura diversa?', '<p>Verifica prima che il diametro della sede del tallone coincida su pneumatico e cerchio. Usa la larghezza interna e il tipo di cerchio per restringere le opzioni. Controlla le specifiche dei produttori per i modelli esatti e lo spazio libero nel telaio e nella forcella. Una stessa larghezza nominale può avere misure reali diverse da un cerchio all’altro.</p>', 'Qualsiasi pneumatico Tubeless Ready va bene su un cerchio senza gancio?', '<p>Verifica che il modello e la misura dello pneumatico siano espressamente approvati per i cerchi senza gancio. Controlla i limiti di larghezza e pressione dello pneumatico e del cerchio. La camera d’aria non cambia questi requisiti.</p>'),
        ('ja', 'タイヤ選びのよくある質問', '異なるサイズのタイヤを買う前に何を確認すればよいですか？', '<p>まずタイヤとリムのビード座直径が一致することを確認します。リム内幅とリムの種類でタイヤ幅の候補を絞り、各モデルについてメーカーの指定を確認してから、フレームとフォークのクリアランスを確かめます。同じ公称幅でもリムによって実測幅は変わります。</p>', 'フックレスリムにはどのチューブレスレディタイヤでも使えますか？', '<p>選んだタイヤのモデルとサイズがフックレス対応と明記されていることを確認してください。タイヤとリムの両方で幅と空気圧の制限を守ります。チューブを入れても、この条件は変わりません。</p>'),
        ('ko', '타이어 선택 자주 묻는 질문', '다른 크기의 타이어를 사기 전에 무엇을 확인하나요?', '<p>먼저 타이어와 림의 비드 시트 직경이 같은지 확인하세요. 림 내폭과 종류로 타이어 폭의 후보를 좁히세요. 해당 타이어와 림 모델의 제조사 사양을 확인하고 프레임과 포크의 여유 공간을 점검하세요. 공칭 폭이 같아도 림에 따라 실제 폭이 달라질 수 있습니다.</p>', '후크리스 림에 모든 튜블리스 레디 타이어를 쓸 수 있나요?', '<p>타이어의 정확한 모델과 크기가 후크리스에 적합하다고 명시되어 있는지 확인하세요. 타이어와 림의 폭 및 공기압 한도를 모두 확인하세요. 내부 튜브를 넣어도 이 조건은 달라지지 않습니다.</p>'),
        ('ms', 'Soalan lazim tentang pemilihan tayar', 'Apakah yang perlu diperiksa sebelum membeli tayar dengan saiz berbeza?', '<p>Pastikan diameter tempat duduk bead tayar dan rim sepadan. Gunakan lebar dalam dan jenis rim untuk menapis pilihan lebar tayar. Semak syarat pengeluar bagi model yang dipilih, kemudian periksa ruang pada rangka dan fork. Lebar nominal yang sama boleh menghasilkan lebar sebenar yang berbeza pada rim lain.</p>', 'Bolehkah semua tayar tubeless-ready digunakan pada rim tanpa cangkuk?', '<p>Pastikan model dan saiz tayar itu diluluskan secara jelas untuk rim tanpa cangkuk. Semak had lebar dan tekanan untuk tayar dan rim. Tiub dalam tidak mengubah syarat ini.</p>'),
        ('nl', 'Veelgestelde vragen over banden kiezen', 'Wat moet ik controleren vóór ik een andere bandenmaat koop?', '<p>Controleer eerst of de hieldiameter van de band overeenkomt met de diameter van de hielzitting van de velg. Gebruik de binnenbreedte en het type velg om een geschikte bandbreedte te kiezen. Controleer de eisen voor de exacte modellen en de beschikbare ruimte bij frame en vork. Dezelfde nominale bandbreedte kan per velg een andere werkelijke breedte opleveren.</p>', 'Kan elke tubeless-ready band op een haakloze velg?', '<p>Controleer of het exacte bandmodel in de gekozen maat expliciet is goedgekeurd voor haakloze velgen. Controleer de breedte- en druklimieten van band en velg. Een binnenband verandert die eisen niet.</p>'),
        ('pt', 'Perguntas frequentes sobre a escolha de pneus', 'O que devo verificar antes de comprar um pneu de outra medida?', '<p>Confirme primeiro que o diâmetro de assentamento do talão é igual no pneu e no aro. Use a largura interna e o tipo de aro para reduzir as opções de largura. Verifique as especificações dos fabricantes para os modelos exatos e a folga no quadro e na forqueta. A mesma largura nominal pode medir de forma diferente noutro aro.</p>', 'Posso usar qualquer pneu Tubeless Ready num aro sem gancho?', '<p>Confirme que o modelo e a medida exatos são aprovados para aros sem gancho. Verifique os limites de largura e pressão do pneu e do aro. A montagem de uma câmara de ar não altera estes requisitos.</p>'),
        ('ru', 'Частые вопросы о выборе покрышек', 'Что проверить перед покупкой покрышки другого размера?', '<p>Сначала убедитесь, что посадочные диаметры покрышки и обода совпадают. Подберите ширину по внутренней ширине и типу обода. Сверьте требования производителей для конкретных моделей и проверьте зазоры в раме и вилке. При одинаковой номинальной ширине фактическая ширина может отличаться на разных ободах.</p>', 'Подойдёт ли любая покрышка Tubeless Ready для бескрюкового обода?', '<p>Убедитесь, что конкретные модель и размер покрышки допущены для бескрюковых ободов. Соблюдайте ограничения по ширине и давлению для обода и покрышки. Установка камеры не меняет этих требований.</p>'),
        ('sv', 'Vanliga frågor om däckval', 'Vad ska jag kontrollera innan jag köper en annan däckstorlek?', '<p>Kontrollera först att däckets och fälgens sätesdiameter stämmer överens. Använd fälgens innerbredd och typ för att välja möjliga däckbredder. Kontrollera tillverkarnas krav för modellerna och frigången vid ram och gaffel. Samma nominella bredd kan ge olika uppmätt bredd på olika fälgar.</p>', 'Kan alla tubeless ready-däck användas med krokfria fälgar?', '<p>Kontrollera att modellen och storleken uttryckligen är godkända för krokfria fälgar. Följ bredd- och tryckgränserna för både däcket och fälgen. En innerslang ändrar inte kraven.</p>'),
        ('th', 'คำถามที่พบบ่อยเกี่ยวกับการเลือกยาง', 'ควรตรวจสอบอะไรก่อนซื้อยางขนาดต่างจากเดิม?', '<p>ตรวจสอบก่อนว่าเส้นผ่านศูนย์กลางจุดนั่งขอบยางตรงกับขอบล้อ จากนั้นใช้ความกว้างด้านในและชนิดขอบล้อเพื่อคัดเลือกความกว้างยาง ตรวจข้อกำหนดของผู้ผลิตสำหรับรุ่นที่เลือกและวัดระยะห่างจากเฟรมกับตะเกียบ ยางที่ระบุความกว้างเท่ากันอาจวัดได้ไม่เท่ากันเมื่อติดตั้งบนขอบล้อต่างกัน</p>', 'ใช้ยาง Tubeless Ready ทุกรุ่นกับขอบล้อแบบไม่มีตะขอได้หรือไม่?', '<p>ตรวจว่าผู้ผลิตระบุว่ารุ่นและขนาดยางนั้นใช้กับขอบล้อแบบไม่มีตะขอได้ ตรวจสอบขีดจำกัดความกว้างและแรงดันของทั้งยางและขอบล้อ การใส่ยางในไม่เปลี่ยนข้อกำหนดนี้</p>'),
        ('tr', 'Lastik seçimi hakkında sık sorulan sorular', 'Farklı ölçüde bir lastik almadan önce neyi kontrol etmeliyim?', '<p>Önce lastik ve jantın damak oturma çaplarının eşleştiğini kontrol edin. Genişlik seçeneklerini jantın iç genişliğine ve türüne göre daraltın. Seçtiğiniz modeller için üretici şartlarını, ardından kadro ve maşa boşluğunu kontrol edin. Aynı nominal genişlik farklı jantlarda farklı ölçülebilir.</p>', 'Her Tubeless Ready lastik kancasız janta takılabilir mi?', '<p>Lastiğin tam modelinin ve ölçüsünün kancasız jantlar için açıkça onaylandığını kontrol edin. Hem lastiğin hem jantın genişlik ve basınç sınırlarına uyun. İç lastik takmak bu şartları değiştirmez.</p>'),
        ('zh_cn', '外胎选择常见问题', '更换不同尺寸的外胎前，要核对什么？', '<p>先确认外胎与车圈的胎圈座直径一致，再按车圈内宽和钩型初选胎宽。核对具体车圈和外胎型号的厂商要求，再确认车架与前叉间隙。相同名义胎宽装在不同车圈上，实测宽度也可能不同。</p>', '无钩车圈可以用任意真空就绪外胎吗？', '<p>要确认具体外胎型号及尺寸明确支持无钩车圈，并核对外胎和车圈各自的胎宽、胎压限制。加装内胎不会改变这些要求。</p>')
),
inserted_pages AS (
    INSERT INTO faq_pages (
        page_id, route_path, route_key, manifest_version, route_status, last_seen_at,
        domain, locale, title, subtitle, sort_order, status
    )
    SELECT
        'guides-tireguides-how-to-choose-tire', '/guides/tireguides/how-to-choose-tire',
        'guides-tireguides-how-to-choose-tire', '2026-10-24', 'current', NOW(),
        'guides', locale, title, '', 250, 'active'
    FROM localized_faqs
    ON CONFLICT (page_id, locale) DO NOTHING
    RETURNING id, page_id, locale
),
localized_default_headings AS (
    -- Route sync may already have created an empty page with manifest labels.
    UPDATE faq_pages page
    SET title = localized.title,
        subtitle = '',
        updated_at = NOW()
    FROM localized_faqs localized
    JOIN faq_pages existing ON existing.locale = localized.locale
    WHERE page.id = existing.id
      AND existing.page_id = 'guides-tireguides-how-to-choose-tire'
      AND existing.route_path = '/guides/tireguides/how-to-choose-tire'
      AND existing.status = 'active'
      AND existing.deleted_at IS NULL
      AND existing.title = 'How to choose a tire FAQs'
      AND existing.subtitle = 'Choose a bicycle tire by rim compatibility, size, frame clearance, and riding surface'
      AND NOT EXISTS (
          SELECT 1 FROM faqs existing_faq
          WHERE existing_faq.page_id = existing.page_id AND existing_faq.locale = existing.locale
      )
    RETURNING page.id, existing.subtitle AS original_subtitle, localized.title AS localized_title
),
eligible_pages AS (
    SELECT page_id, locale FROM inserted_pages
    UNION ALL
    SELECT page_id, locale FROM faq_pages
    WHERE page_id = 'guides-tireguides-how-to-choose-tire'
      AND route_path = '/guides/tireguides/how-to-choose-tire'
      AND status = 'active'
      AND deleted_at IS NULL
),
inserted_answers AS (
    INSERT INTO faqs (page_id, locale, question, answer, "order", status)
    SELECT page.page_id, page.locale, seed.question, seed.answer, seed.sort_order, 'published'
    FROM eligible_pages page
    JOIN localized_faqs localized ON localized.locale = page.locale
    CROSS JOIN LATERAL (
        VALUES
            (localized.size_question, localized.size_answer, 110),
            (localized.hookless_question, localized.hookless_answer, 120)
    ) AS seed(question, answer, sort_order)
    WHERE NOT EXISTS (
        SELECT 1 FROM faqs existing
        WHERE existing.page_id = page.page_id AND existing.locale = page.locale
    )
    RETURNING id
)
INSERT INTO tire_selection_guide_faq_migration_511_changes (row_type, row_id, original_subtitle, localized_title)
SELECT 'page', id, NULL, NULL FROM inserted_pages
UNION ALL
SELECT 'answer', id, NULL, NULL FROM inserted_answers
UNION ALL
SELECT 'page_heading', id, original_subtitle, localized_title FROM localized_default_headings;
