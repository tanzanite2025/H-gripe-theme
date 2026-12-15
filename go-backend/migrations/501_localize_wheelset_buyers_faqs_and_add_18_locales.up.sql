-- Translate the existing Simplified Chinese wheelset FAQ placeholders and add
-- the remaining storefront locales while preserving FAQ row identities.

CREATE TABLE faq_wheelset_buyers_501_added_rows (
    id BIGINT PRIMARY KEY
);

CREATE TABLE faq_wheelset_buyers_501_translations (
    locale TEXT NOT NULL,
    question TEXT NOT NULL,
    answer TEXT NOT NULL,
    sort_order INTEGER NOT NULL,
    PRIMARY KEY (locale, sort_order)
);

INSERT INTO faq_wheelset_buyers_501_translations (locale, question, answer, sort_order)
VALUES
    ('zh_cn', '怎样根据骑行风格选择合适的轮组？', '<p>选择轮组时可以考虑以下因素：<br><strong>骑行类型：</strong>公路、Gravel、山地或混合用途。<br><strong>轮圈框高：</strong>较深的轮圈更有利于空气动力表现，较浅的轮圈更适合爬坡。<br><strong>轮圈宽度：</strong>较宽的轮圈可提供更好的外胎支撑和舒适度。<br><strong>重量：</strong>爬坡时可优先考虑轻量化，崎岖路面则要兼顾耐用性。<br><strong>刹车类型：</strong>确认与圈刹或碟刹系统兼容。</p>', 110),
    ('zh_cn', '什么是 Mullet 混搭轮组？', '<p>Mullet 轮组前后使用不同尺寸的车轮，常见搭配是 29 英寸前轮配 27.5 英寸后轮。较大的前轮有助于保持滚动效率并越过障碍，较小的后轮则更灵活、加速更快。这种搭配常见于 Enduro 和 Trail 骑行。</p>', 120),
    ('zh_cn', '应该选择碳纤维还是铝合金轮圈？', '<p><strong>碳纤维轮圈</strong>的刚度重量比和空气动力表现更好，也能做出更精细的造型，适合注重性能的骑手。<br><br><strong>铝合金轮圈</strong>价格更亲民、维修更方便，也能较好地应对冲击，适合日常骑行和崎岖路况。</p>', 130),
    ('zh_cn', '可以定制轮组外观吗？', '<p>可以，我们提供多种定制方式：<br><strong>激光雕刻：</strong>环保，可雕刻浅灰色的精细图案。<br><strong>水转印贴花：</strong>支持全彩图案。<br><strong>乙烯基贴纸：</strong>可移除，也可激光裁切。<br>我们的图形设计团队可以与你一起设计理想的外观。</p>', 210),
    ('zh_cn', '什么是激光雕刻，为什么选择它？', '<p>激光雕刻使用精密激光技术，直接在碳纤维轮圈表面蚀刻图案。它能减少贴纸产生的塑料废弃物，图案持久、不易剥落或褪色，呈现低调的浅灰色效果，而且不会增加重量。</p>', 220),
    ('zh_cn', '应该选择多少根辐条？', '<p>辐条数量会影响强度、重量和空气动力表现：<br><strong>20–24 根：</strong>更轻、空气动力表现更好，适合体重较轻的骑手和较平整的路面。<br><strong>28–32 根：</strong>更强、更耐用，适合体重较大的骑手和崎岖路面。<br>我们可以根据你的体重和骑行风格，协助选择合适的辐条数量。</p>', 310),
    ('zh_cn', '有哪些花鼓选项？', '<p>我们提供多种花鼓配置：<br>不同的棘轮啮合齿数（36T、54T 等）。<br>多种轴规格（快拆 QR、桶轴）。<br>多种塔基选项（Shimano、SRAM XD、Campagnolo）。<br>如需针对具体用途推荐花鼓，请联系我们。</p>', 320),

    ('fr', 'Comment choisir un jeu de roues adapté à ma pratique ?', '<p>Tenez compte de ces critères :<br><strong>Discipline :</strong> route, gravel, VTT ou usage mixte.<br><strong>Hauteur de jante :</strong> une jante plus haute favorise l’aérodynamisme ; une jante moins haute facilite les montées.<br><strong>Largeur de jante :</strong> une jante plus large soutient mieux le pneu et améliore le confort.<br><strong>Poids :</strong> privilégiez la légèreté en montée et la robustesse sur terrain accidenté.<br><strong>Freinage :</strong> vérifiez la compatibilité avec les freins sur jante ou à disque.</p>', 110),
    ('fr', 'Qu’est-ce qu’un jeu de roues « mullet » ?', '<p>Un jeu de roues mullet associe deux diamètres différents, généralement une roue avant de 29 pouces et une roue arrière de 27,5 pouces. La grande roue avant facilite le franchissement et conserve son efficacité de roulement ; la petite roue arrière favorise l’agilité et l’accélération. Cette configuration est appréciée en enduro et en trail.</p>', 120),
    ('fr', 'Dois-je choisir des jantes en carbone ou en aluminium ?', '<p><strong>Les jantes en carbone</strong> offrent un meilleur rapport rigidité/poids, une meilleure aérodynamique et davantage de liberté de forme. Elles conviennent aux cyclistes axés sur la performance.<br><br><strong>Les jantes en aluminium</strong> sont plus abordables, plus faciles à réparer et résistent bien aux chocs. Elles conviennent au quotidien et aux terrains difficiles.</p>', 130),
    ('fr', 'Puis-je personnaliser l’apparence de mon jeu de roues ?', '<p>Oui, plusieurs options sont disponibles :<br><strong>Gravure laser :</strong> une méthode écologique pour créer des motifs précis en gris clair.<br><strong>Décalcomanies à l’eau :</strong> graphismes en couleur.<br><strong>Autocollants en vinyle :</strong> amovibles et découpés au laser.<br>Notre équipe graphique peut vous aider à concevoir le style souhaité.</p>', 210),
    ('fr', 'Qu’est-ce que la gravure laser et pourquoi la choisir ?', '<p>La gravure laser utilise un laser de précision pour marquer directement la surface carbone de la jante. Elle réduit les déchets plastiques des autocollants, reste en place sans se décoller ni se décolorer, donne un rendu discret gris clair et n’ajoute aucun poids.</p>', 220),
    ('fr', 'Combien de rayons choisir ?', '<p>Le nombre de rayons influe sur la solidité, le poids et l’aérodynamisme :<br><strong>20 à 24 rayons :</strong> plus léger et aérodynamique, adapté aux cyclistes légers et aux routes lisses.<br><strong>28 à 32 rayons :</strong> plus robuste et durable, adapté aux cyclistes plus lourds et aux terrains accidentés.<br>Nous pouvons vous aider à choisir selon votre poids et votre pratique.</p>', 310),
    ('fr', 'Quelles options de moyeu sont disponibles ?', '<p>Plusieurs configurations sont proposées :<br>Différents nombres de points d’engagement (36T, 54T, etc.).<br>Différents standards d’axe (QR à serrage rapide, axe traversant).<br>Plusieurs corps de roue libre (Shimano, SRAM XD, Campagnolo).<br>Contactez-nous pour une recommandation adaptée à votre usage.</p>', 320),

    ('de', 'Wie wähle ich den passenden Laufradsatz für meinen Fahrstil?', '<p>Berücksichtigen Sie folgende Punkte:<br><strong>Einsatzbereich:</strong> Straße, Gravel, MTB oder gemischte Nutzung.<br><strong>Felgenhöhe:</strong> höhere Felgen für Aerodynamik, niedrigere fürs Klettern.<br><strong>Felgenbreite:</strong> breitere Felgen stützen den Reifen besser und erhöhen den Komfort.<br><strong>Gewicht:</strong> geringes Gewicht hilft am Berg, auf rauem Untergrund zählt Robustheit.<br><strong>Bremssystem:</strong> Kompatibilität mit Felgen- oder Scheibenbremsen prüfen.</p>', 110),
    ('de', 'Was ist ein Mullet-Laufradsatz?', '<p>Ein Mullet-Laufradsatz verwendet vorne und hinten unterschiedliche Laufradgrößen, meist 29 Zoll vorne und 27,5 Zoll hinten. Das größere Vorderrad rollt effizienter und überwindet Hindernisse leichter, während das kleinere Hinterrad agiler beschleunigt. Diese Kombination ist bei Enduro und Trail beliebt.</p>', 120),
    ('de', 'Soll ich Carbon- oder Aluminiumfelgen wählen?', '<p><strong>Carbonfelgen</strong> bieten ein besseres Steifigkeits-Gewichts-Verhältnis, mehr Aerodynamik und größere Freiheit bei der Formgebung. Sie eignen sich für leistungsorientierte Fahrer.<br><br><strong>Aluminiumfelgen</strong> sind günstiger, leichter zu reparieren und verkraften Stöße gut. Sie eignen sich für den Alltag und raue Bedingungen.</p>', 130),
    ('de', 'Kann ich das Aussehen meines Laufradsatzes individuell gestalten?', '<p>Ja, wir bieten mehrere Möglichkeiten:<br><strong>Lasergravur:</strong> umweltfreundliche, präzise Designs in Hellgrau.<br><strong>Wassertransfer-Aufkleber:</strong> vollfarbige Grafiken.<br><strong>Vinylaufkleber:</strong> abnehmbar und lasergeschnitten.<br>Unser Grafikteam unterstützt Sie beim Entwurf Ihres Wunschdesigns.</p>', 210),
    ('de', 'Was ist eine Lasergravur und warum sollte ich sie wählen?', '<p>Bei der Lasergravur werden Designs mit einem Präzisionslaser direkt in die Carbonoberfläche der Felge eingebracht. Sie reduziert Kunststoffabfälle durch Aufkleber, ist dauerhaft und blättert nicht ab oder verblasst. Das dezente hellgraue Finish fügt kein Gewicht hinzu.</p>', 220),
    ('de', 'Wie viele Speichen sollte ich wählen?', '<p>Die Speichenzahl beeinflusst Festigkeit, Gewicht und Aerodynamik:<br><strong>20–24 Speichen:</strong> leichter und aerodynamischer, ideal für leichtere Fahrer und glatte Straßen.<br><strong>28–32 Speichen:</strong> stabiler und langlebiger, besser für schwerere Fahrer und raues Gelände.<br>Wir helfen Ihnen gern bei der Wahl anhand von Gewicht und Einsatzbereich.</p>', 310),
    ('de', 'Welche Nabenoptionen gibt es?', '<p>Wir bieten verschiedene Nabenoptionen:<br>Unterschiedliche Eingriffspunkte (36T, 54T usw.).<br>Verschiedene Achsstandards (QR-Schnellspanner, Steckachse).<br>Mehrere Freilaufkörper (Shimano, SRAM XD, Campagnolo).<br>Für eine konkrete Empfehlung zu Ihrem Einsatz kontaktieren Sie uns.</p>', 320),

    ('es', '¿Cómo elijo el juego de ruedas adecuado para mi estilo de ciclismo?', '<p>Ten en cuenta estos factores:<br><strong>Disciplina:</strong> carretera, gravel, MTB o uso mixto.<br><strong>Perfil de la llanta:</strong> más alto para mejorar la aerodinámica y más bajo para subir.<br><strong>Ancho de llanta:</strong> uno mayor ofrece mejor apoyo al neumático y más comodidad.<br><strong>Peso:</strong> menor peso para escalar y durabilidad para terrenos irregulares.<br><strong>Frenos:</strong> comprueba la compatibilidad con freno de llanta o de disco.</p>', 110),
    ('es', '¿Qué es un juego de ruedas mullet?', '<p>Un juego de ruedas mullet combina tamaños diferentes delante y detrás, normalmente una rueda delantera de 29 pulgadas con una trasera de 27,5 pulgadas. La rueda delantera más grande rueda mejor y supera obstáculos con más facilidad; la trasera más pequeña aporta agilidad y aceleración. Es una combinación popular para enduro y trail.</p>', 120),
    ('es', '¿Debería elegir llantas de carbono o de aluminio?', '<p><strong>Las llantas de carbono</strong> ofrecen una mejor relación rigidez-peso, ventajas aerodinámicas y más libertad de forma. Son ideales para quienes priorizan el rendimiento.<br><br><strong>Las llantas de aluminio</strong> son más económicas, fáciles de reparar y soportan bien los impactos. Son adecuadas para el uso diario y terrenos difíciles.</p>', 130),
    ('es', '¿Puedo personalizar el aspecto de mi juego de ruedas?', '<p>Sí, ofrecemos varias opciones:<br><strong>Grabado láser:</strong> método ecológico para crear diseños precisos en gris claro.<br><strong>Calcomanías al agua:</strong> gráficos a todo color.<br><strong>Adhesivos de vinilo:</strong> extraíbles y cortados con láser.<br>Nuestro equipo gráfico puede ayudarte a diseñar el aspecto que buscas.</p>', 210),
    ('es', '¿Qué es el grabado láser y por qué elegirlo?', '<p>El grabado láser utiliza tecnología de precisión para marcar los diseños directamente en la superficie de carbono de la llanta. Reduce los residuos plásticos de los adhesivos, es permanente y no se despega ni pierde color. El acabado gris claro es discreto y no añade peso.</p>', 220),
    ('es', '¿Cuántos radios debería elegir?', '<p>El número de radios influye en la resistencia, el peso y la aerodinámica:<br><strong>20–24 radios:</strong> más ligeros y aerodinámicos, ideales para ciclistas ligeros y carreteras lisas.<br><strong>28–32 radios:</strong> más resistentes y duraderos, mejores para ciclistas de más peso y terrenos irregulares.<br>Podemos ayudarte a elegir según tu peso y estilo de ciclismo.</p>', 310),
    ('es', '¿Qué opciones de buje hay disponibles?', '<p>Ofrecemos varias opciones de buje:<br>Diferentes puntos de enganche (36T, 54T, etc.).<br>Varios estándares de eje (QR de cierre rápido y eje pasante).<br>Distintos núcleos de rueda libre (Shimano, SRAM XD y Campagnolo).<br>Contáctanos para recibir una recomendación según tu uso.</p>', 320),

    ('ja', '自分の走り方に合うホイールセットはどう選べばよいですか？', '<p>選ぶ際は次の点を考慮してください。<br><strong>用途：</strong>ロード、グラベル、MTB、または兼用。<br><strong>リムハイト：</strong>高いリムは空力性能に、低いリムは登坂に有利です。<br><strong>リム幅：</strong>広いリムはタイヤを支えやすく、快適性も高まります。<br><strong>重量：</strong>登りでは軽さ、荒れた路面では耐久性を重視します。<br><strong>ブレーキ：</strong>リムブレーキまたはディスクブレーキとの適合を確認してください。</p>', 110),
    ('ja', 'マレットホイールセットとは何ですか？', '<p>前後で異なるホイール径を組み合わせる構成で、一般的には前輪が29インチ、後輪が27.5インチです。大きな前輪は転がり効率と障害物の乗り越えやすさに優れ、小さな後輪は機敏さと加速性を高めます。エンデューロやトレイルでよく使われます。</p>', 120),
    ('ja', 'カーボンリムとアルミリムのどちらを選ぶべきですか？', '<p><strong>カーボンリム</strong>は剛性重量比と空力性能に優れ、形状も細かく設計できます。性能を重視するライダーに適しています。<br><br><strong>アルミリム</strong>は価格を抑えやすく、修理しやすいうえ、衝撃にもよく耐えます。日常走行や荒れた路面に適しています。</p>', 130),
    ('ja', 'ホイールセットの外観をカスタマイズできますか？', '<p>はい、いくつかの方法があります。<br><strong>レーザー刻印：</strong>環境に配慮した、淡いグレーの精密なデザイン。<br><strong>水転写デカール：</strong>フルカラーのグラフィック。<br><strong>ビニールステッカー：</strong>取り外し可能で、レーザーカットにも対応。<br>グラフィックチームが理想のデザインづくりをお手伝いします。</p>', 210),
    ('ja', 'レーザー刻印とは何ですか？選ぶメリットは何ですか？', '<p>精密なレーザーでカーボンリムの表面に直接デザインを刻みます。ステッカー由来のプラスチックごみを減らせ、剥がれたり色あせたりしにくく、控えめな淡いグレーに仕上がります。重量も増えません。</p>', 220),
    ('ja', 'スポークは何本を選べばよいですか？', '<p>スポーク本数は強度、重量、空力性能に影響します。<br><strong>20～24本：</strong>軽量で空力性能に優れ、体重の軽いライダーや平坦な路面に適しています。<br><strong>28～32本：</strong>強度と耐久性が高く、体重のあるライダーや荒れた路面に適しています。<br>体重と走り方に合わせた本数選びをお手伝いします。</p>', 310),
    ('ja', 'どのようなハブを選べますか？', '<p>用途に合わせてさまざまなハブを選べます。<br>異なるかみ合いポイント数（36T、54Tなど）。<br>複数のアクスル規格（QR、スルーアクスル）。<br>複数のフリーハブボディ（Shimano、SRAM XD、Campagnolo）。<br>具体的な用途に合うハブについてはお問い合わせください。</p>', 320),

    ('ko', '라이딩 스타일에 맞는 휠셋은 어떻게 고르나요?', '<p>휠셋을 고를 때 다음 요소를 고려하세요.<br><strong>라이딩 분야:</strong> 로드, 그래블, MTB 또는 혼합 사용.<br><strong>림 높이:</strong> 높은 림은 공기역학에, 낮은 림은 오르막에 유리합니다.<br><strong>림 폭:</strong> 넓은 림은 타이어 지지력과 편안함을 높여 줍니다.<br><strong>무게:</strong> 오르막에는 경량화, 거친 지형에는 내구성이 중요합니다.<br><strong>브레이크 종류:</strong> 림 브레이크 또는 디스크 브레이크와의 호환성을 확인하세요.</p>', 110),
    ('ko', '멀릿 휠셋이란 무엇인가요?', '<p>앞뒤 휠 크기를 다르게 조합한 휠셋으로, 보통 앞에는 29인치, 뒤에는 27.5인치 휠을 사용합니다. 큰 앞바퀴는 구름 효율과 장애물 통과에 유리하고, 작은 뒷바퀴는 민첩성과 가속력을 높여 줍니다. 엔듀로와 트레일 라이딩에서 많이 사용됩니다.</p>', 120),
    ('ko', '카본 림과 알루미늄 림 중 어떤 것을 골라야 하나요?', '<p><strong>카본 림</strong>은 강성 대비 무게와 공기역학 성능이 뛰어나며 더 정교한 형태로 만들 수 있습니다. 성능을 중시하는 라이더에게 적합합니다.<br><br><strong>알루미늄 림</strong>은 가격이 저렴하고 수리가 쉬우며 충격에도 잘 견딥니다. 일상 주행과 거친 환경에 적합합니다.</p>', 130),
    ('ko', '휠셋 외관을 맞춤 제작할 수 있나요?', '<p>네, 여러 맞춤 옵션이 있습니다.<br><strong>레이저 각인:</strong> 친환경 방식으로 정밀한 연회색 디자인을 새깁니다.<br><strong>물전사 데칼:</strong> 풀컬러 그래픽을 적용합니다.<br><strong>비닐 스티커:</strong> 제거할 수 있고 레이저 커팅이 가능합니다.<br>그래픽 팀이 원하는 디자인을 함께 만들어 드립니다.</p>', 210),
    ('ko', '레이저 각인이란 무엇이며 왜 선택하나요?', '<p>정밀 레이저 기술로 카본 림 표면에 디자인을 직접 새기는 방식입니다. 스티커로 인한 플라스틱 폐기물을 줄이고, 쉽게 벗겨지거나 색이 바래지 않으며, 은은한 연회색으로 표현됩니다. 무게도 늘지 않습니다.</p>', 220),
    ('ko', '스포크는 몇 개를 선택해야 하나요?', '<p>스포크 수는 강도, 무게와 공기역학 성능에 영향을 줍니다.<br><strong>20–24개:</strong> 더 가볍고 공기역학적이며 체중이 가벼운 라이더와 평탄한 도로에 적합합니다.<br><strong>28–32개:</strong> 더 강하고 내구성이 높아 체중이 많이 나가거나 거친 지형을 달리는 라이더에게 적합합니다.<br>체중과 라이딩 스타일에 맞춰 스포크 수를 선택하도록 도와드릴 수 있습니다.</p>', 310),
    ('ko', '어떤 허브 옵션을 선택할 수 있나요?', '<p>다양한 허브 옵션을 제공합니다.<br>여러 단계의 체결 포인트(36T, 54T 등).<br>다양한 액슬 규격(QR, 쓰루액슬).<br>여러 프리허브 바디(Shimano, SRAM XD, Campagnolo).<br>구체적인 용도에 맞는 허브를 추천받으려면 문의해 주세요.</p>', 320),

    ('it', 'Come scelgo il set di ruote adatto al mio stile di guida?', '<p>Valuta questi fattori:<br><strong>Disciplina:</strong> strada, gravel, MTB o uso misto.<br><strong>Altezza del cerchio:</strong> più alto per l’aerodinamica, più basso per le salite.<br><strong>Larghezza del cerchio:</strong> maggiore supporto dello pneumatico e più comfort con un cerchio più largo.<br><strong>Peso:</strong> leggerezza in salita, robustezza sui terreni sconnessi.<br><strong>Freni:</strong> verifica la compatibilità con freni sul cerchio o a disco.</p>', 110),
    ('it', 'Che cos’è un set di ruote mullet?', '<p>Un set mullet usa ruote di dimensioni diverse davanti e dietro, di solito una ruota anteriore da 29 pollici abbinata a una posteriore da 27,5 pollici. La ruota anteriore più grande favorisce scorrevolezza e superamento degli ostacoli; quella posteriore più piccola migliora agilità e accelerazione. È una configurazione diffusa nell’enduro e nel trail.</p>', 120),
    ('it', 'È meglio scegliere cerchi in carbonio o in alluminio?', '<p><strong>I cerchi in carbonio</strong> offrono un migliore rapporto rigidità/peso, vantaggi aerodinamici e maggiore libertà di forma. Sono ideali per chi cerca prestazioni.<br><br><strong>I cerchi in alluminio</strong> costano meno, sono più facili da riparare e resistono bene agli impatti. Sono adatti all’uso quotidiano e ai terreni difficili.</p>', 130),
    ('it', 'Posso personalizzare l’aspetto del set di ruote?', '<p>Sì, sono disponibili diverse opzioni:<br><strong>Incisione laser:</strong> disegni precisi in grigio chiaro, senza adesivi in plastica.<br><strong>Decalcomanie ad acqua:</strong> grafiche a colori.<br><strong>Adesivi in vinile:</strong> rimovibili e tagliati al laser.<br>Il nostro team grafico può aiutarti a creare l’aspetto che desideri.</p>', 210),
    ('it', 'Che cos’è l’incisione laser e perché sceglierla?', '<p>L’incisione laser usa una tecnologia di precisione per incidere i disegni direttamente sulla superficie in carbonio del cerchio. Riduce i rifiuti di plastica degli adesivi, è permanente e non si stacca né sbiadisce. Ha un aspetto discreto grigio chiaro e non aggiunge peso.</p>', 220),
    ('it', 'Quanti raggi dovrei scegliere?', '<p>Il numero di raggi influisce su robustezza, peso e aerodinamica:<br><strong>20–24 raggi:</strong> più leggeri e aerodinamici, ideali per ciclisti leggeri e strade lisce.<br><strong>28–32 raggi:</strong> più robusti e durevoli, più adatti a ciclisti pesanti e terreni accidentati.<br>Possiamo aiutarti a scegliere in base al tuo peso e al tuo stile di guida.</p>', 310),
    ('it', 'Quali opzioni di mozzo sono disponibili?', '<p>Offriamo diverse opzioni di mozzo:<br>Differenti punti di ingaggio (36T, 54T, ecc.).<br>Vari standard per l’asse (QR a sgancio rapido, perno passante).<br>Diversi corpi ruota libera (Shimano, SRAM XD, Campagnolo).<br>Contattaci per consigli specifici sul mozzo più adatto.</p>', 320),

    ('pt', 'Como escolho o conjunto de rodas certo para o meu estilo de pedalada?', '<p>Considere estes fatores:<br><strong>Modalidade:</strong> estrada, gravel, MTB ou uso misto.<br><strong>Altura do aro:</strong> aros mais altos favorecem a aerodinâmica; mais baixos ajudam nas subidas.<br><strong>Largura do aro:</strong> aros mais largos dão melhor apoio ao pneu e mais conforto.<br><strong>Peso:</strong> leveza para subir e durabilidade para terrenos irregulares.<br><strong>Freios:</strong> confirme a compatibilidade com freio no aro ou a disco.</p>', 110),
    ('pt', 'O que é um conjunto de rodas mullet?', '<p>Um conjunto mullet usa tamanhos diferentes de roda na frente e atrás, geralmente uma roda dianteira de 29 polegadas com uma traseira de 27,5 polegadas. A roda dianteira maior facilita a rolagem e a passagem por obstáculos; a traseira menor oferece agilidade e aceleração. Essa combinação é popular no enduro e no trail.</p>', 120),
    ('pt', 'Devo escolher aros de carbono ou de alumínio?', '<p><strong>Aros de carbono</strong> oferecem melhor relação rigidez/peso, vantagens aerodinâmicas e mais liberdade de formato. São ideais para quem prioriza desempenho.<br><br><strong>Aros de alumínio</strong> são mais acessíveis, mais fáceis de reparar e lidam bem com impactos. São ótimos para o uso diário e condições difíceis.</p>', 130),
    ('pt', 'Posso personalizar a aparência do meu conjunto de rodas?', '<p>Sim, oferecemos várias opções:<br><strong>Gravação a laser:</strong> método ecológico para criar desenhos precisos em cinza-claro.<br><strong>Decalques hidrográficos:</strong> gráficos em cores.<br><strong>Adesivos de vinil:</strong> removíveis e cortados a laser.<br>Nossa equipe de design pode ajudar a criar o visual ideal.</p>', 210),
    ('pt', 'O que é gravação a laser e por que escolhê-la?', '<p>A gravação a laser usa tecnologia de precisão para gravar desenhos diretamente na superfície de carbono do aro. Reduz o lixo plástico dos adesivos, é permanente e não descasca nem desbota. O acabamento cinza-claro é discreto e não acrescenta peso.</p>', 220),
    ('pt', 'Quantos raios devo escolher?', '<p>A quantidade de raios afeta resistência, peso e aerodinâmica:<br><strong>20–24 raios:</strong> mais leves e aerodinâmicos, ideais para ciclistas mais leves e estradas lisas.<br><strong>28–32 raios:</strong> mais fortes e duráveis, melhores para ciclistas mais pesados e terrenos irregulares.<br>Podemos ajudar a escolher com base no seu peso e estilo de pedalada.</p>', 310),
    ('pt', 'Quais opções de cubo estão disponíveis?', '<p>Oferecemos várias opções de cubo:<br>Diferentes pontos de engate (36T, 54T etc.).<br>Vários padrões de eixo (QR de blocagem rápida e eixo passante).<br>Opções de corpo de roda livre (Shimano, SRAM XD, Campagnolo).<br>Fale conosco para receber uma recomendação específica.</p>', 320),

    ('ru', 'Как выбрать колёсный комплект для своего стиля езды?', '<p>Учитывайте следующие факторы:<br><strong>Дисциплина:</strong> шоссе, гравий, MTB или смешанное использование.<br><strong>Высота обода:</strong> высокий обод улучшает аэродинамику, низкий удобнее на подъёмах.<br><strong>Ширина обода:</strong> более широкий обод лучше поддерживает шину и повышает комфорт.<br><strong>Вес:</strong> малый вес важен в подъёмах, прочность — на неровном покрытии.<br><strong>Тип тормозов:</strong> проверьте совместимость с ободными или дисковыми тормозами.</p>', 110),
    ('ru', 'Что такое комплект колёс «муллет»?', '<p>В комплекте «муллет» используются колёса разного диаметра: обычно 29 дюймов спереди и 27,5 дюйма сзади. Большое переднее колесо эффективнее катится и легче преодолевает препятствия, а меньшее заднее повышает манёвренность и ускорение. Такая комбинация популярна в эндуро и трейле.</p>', 120),
    ('ru', 'Что выбрать: карбоновые или алюминиевые обода?', '<p><strong>Карбоновые обода</strong> обеспечивают лучшее соотношение жёсткости и веса, аэродинамику и больше свободы формы. Они подходят тем, кто ориентируется на высокие характеристики.<br><br><strong>Алюминиевые обода</strong> доступнее, проще в ремонте и хорошо выдерживают удары. Они подходят для повседневной езды и сложных условий.</p>', 130),
    ('ru', 'Можно ли настроить внешний вид колёсного комплекта?', '<p>Да, доступны разные варианты:<br><strong>Лазерная гравировка:</strong> экологичный способ нанесения точного светло-серого рисунка.<br><strong>Водные деколи:</strong> полноцветная графика.<br><strong>Виниловые наклейки:</strong> съёмные, с лазерной резкой.<br>Наша команда дизайнеров поможет создать желаемый внешний вид.</p>', 210),
    ('ru', 'Что такое лазерная гравировка и зачем её выбирать?', '<p>При лазерной гравировке точный лазер наносит рисунок непосредственно на карбоновую поверхность обода. Это сокращает пластиковые отходы от наклеек. Рисунок долговечен, не отслаивается и не выцветает, имеет сдержанный светло-серый вид и не добавляет веса.</p>', 220),
    ('ru', 'Сколько спиц выбрать?', '<p>Число спиц влияет на прочность, вес и аэродинамику:<br><strong>20–24 спицы:</strong> легче и аэродинамичнее, подходят лёгким велосипедистам и ровным дорогам.<br><strong>28–32 спицы:</strong> прочнее и долговечнее, подходят более тяжёлым велосипедистам и неровному покрытию.<br>Мы поможем выбрать число спиц с учётом вашего веса и стиля езды.</p>', 310),
    ('ru', 'Какие варианты втулок доступны?', '<p>Доступны различные варианты втулок:<br>Разное число точек зацепления (36T, 54T и т. д.).<br>Разные стандарты осей (QR, сквозная ось).<br>Несколько вариантов барабанов свободного хода (Shimano, SRAM XD, Campagnolo).<br>Свяжитесь с нами, чтобы получить рекомендацию для вашего велосипеда.</p>', 320),

    ('ar', 'كيف أختار مجموعة العجلات المناسبة لأسلوب ركوب الدراجة؟', '<p>ضع هذه العوامل في الحسبان:<br><strong>نوع الركوب:</strong> طريق أو حصى أو دراجات جبلية أو استخدام مختلط.<br><strong>ارتفاع الجنط:</strong> الجنط الأعلى أفضل للديناميكا الهوائية، والأقل أنسب للتسلق.<br><strong>عرض الجنط:</strong> الجنط الأعرض يدعم الإطار بشكل أفضل ويوفر راحة أكبر.<br><strong>الوزن:</strong> الخفة مفيدة في الصعود، والمتانة مهمة على الطرق الوعرة.<br><strong>نوع الفرامل:</strong> تحقق من التوافق مع فرامل الجنط أو القرص.</p>', 110),
    ('ar', 'ما مجموعة العجلات المختلطة «Mullet»؟', '<p>تستخدم مجموعة Mullet مقاسين مختلفين للعجلة الأمامية والخلفية، عادةً عجلة أمامية 29 بوصة مع خلفية 27.5 بوصة. تساعد العجلة الأمامية الأكبر على التدحرج وتجاوز العوائق، بينما تمنح الخلفية الأصغر رشاقة وتسارعًا أفضل. هذا التكوين شائع في سباقات Enduro وركوب Trail.</p>', 120),
    ('ar', 'هل أختار جنوط الكربون أم الألومنيوم؟', '<p><strong>جنوط الكربون</strong> توفر نسبة أفضل بين الصلابة والوزن ومزايا هوائية وحرية أكبر في تشكيلها، وهي مناسبة لمن يركزون على الأداء.<br><br><strong>جنوط الألومنيوم</strong> أقل تكلفة وأسهل إصلاحًا وتتحمل الصدمات جيدًا، وهي مناسبة للاستخدام اليومي والظروف الوعرة.</p>', 130),
    ('ar', 'هل يمكنني تخصيص مظهر مجموعة العجلات؟', '<p>نعم، نوفر عدة خيارات:<br><strong>النقش بالليزر:</strong> طريقة صديقة للبيئة لإنتاج تصاميم دقيقة باللون الرمادي الفاتح.<br><strong>ملصقات النقل المائي:</strong> رسومات كاملة الألوان.<br><strong>ملصقات الفينيل:</strong> قابلة للإزالة ومقصوصة بالليزر.<br>يمكن لفريق الرسومات مساعدتك في تصميم المظهر الذي تريده.</p>', 210),
    ('ar', 'ما النقش بالليزر ولماذا أختاره؟', '<p>يستخدم النقش بالليزر تقنية دقيقة لحفر التصاميم مباشرة على سطح الجنط الكربوني. يقلل نفايات البلاستيك الناتجة عن الملصقات، ويدوم دون تقشر أو بهتان، ويمنح مظهرًا رماديًا فاتحًا هادئًا من دون إضافة وزن.</p>', 220),
    ('ar', 'كم عدد الأسلاك التي ينبغي اختيارها؟', '<p>يؤثر عدد الأسلاك في القوة والوزن والديناميكا الهوائية:<br><strong>20–24 سلكًا:</strong> أخف وأكثر انسيابية، ومناسب للراكبين الأخف وزنًا والطرق الممهدة.<br><strong>28–32 سلكًا:</strong> أقوى وأطول عمرًا، وأنسب للراكبين الأثقل والطرق الوعرة.<br>يمكننا مساعدتك في اختيار العدد المناسب حسب وزنك وأسلوب ركوبك.</p>', 310),
    ('ar', 'ما خيارات المحور المتاحة؟', '<p>نوفر خيارات مختلفة للمحاور:<br>نقاط تعشيق متعددة (36T و54T وغيرها).<br>معايير محاور متنوعة (QR سريع الفك ومحور نافذ).<br>خيارات متعددة لجسم الكاسيت (Shimano وSRAM XD وCampagnolo).<br>تواصل معنا للحصول على توصية تناسب استخدامك.</p>', 320),

    ('nl', 'Hoe kies ik een wielset die bij mijn rijstijl past?', '<p>Houd rekening met deze factoren:<br><strong>Discipline:</strong> weg, gravel, MTB of gemengd gebruik.<br><strong>Velghoogte:</strong> hogere velgen voor aerodynamica, lagere voor klimmen.<br><strong>Velgbreedte:</strong> bredere velgen ondersteunen de band beter en bieden meer comfort.<br><strong>Gewicht:</strong> licht voor klimmen, duurzaam voor ruig terrein.<br><strong>Remtype:</strong> controleer of de velg bij velgremmen of schijfremmen past.</p>', 110),
    ('nl', 'Wat is een mullet-wielset?', '<p>Een mullet-wielset gebruikt voor en achter verschillende wielmaten, meestal een voorwiel van 29 inch met een achterwiel van 27,5 inch. Het grotere voorwiel rolt efficiënt en rijdt makkelijker over obstakels; het kleinere achterwiel is wendbaarder en accelereert sneller. Deze combinatie is populair voor enduro en trail.</p>', 120),
    ('nl', 'Kies ik carbon- of aluminiumvelgen?', '<p><strong>Carbonvelgen</strong> bieden een betere verhouding tussen stijfheid en gewicht, aerodynamische voordelen en meer vormvrijheid. Ze zijn ideaal voor prestatiegerichte fietsers.<br><br><strong>Aluminiumvelgen</strong> zijn betaalbaarder, eenvoudiger te repareren en kunnen goed tegen stoten. Ze zijn geschikt voor dagelijks gebruik en ruige omstandigheden.</p>', 130),
    ('nl', 'Kan ik het uiterlijk van mijn wielset aanpassen?', '<p>Ja, we bieden verschillende opties:<br><strong>Lasergravure:</strong> een milieuvriendelijke manier om nauwkeurige ontwerpen in lichtgrijs te maken.<br><strong>Watertransfers:</strong> afbeeldingen in kleur.<br><strong>Vinylstickers:</strong> verwijderbaar en met laser uitgesneden.<br>Ons grafische team helpt je graag het gewenste ontwerp te maken.</p>', 210),
    ('nl', 'Wat is lasergravure en waarom zou ik daarvoor kiezen?', '<p>Lasergravure gebruikt een precisielaser om ontwerpen rechtstreeks in het carbonoppervlak van de velg te etsen. Het vermindert plastic afval van stickers, blijft permanent zitten zonder los te laten of te vervagen, heeft een subtiele lichtgrijze afwerking en voegt geen gewicht toe.</p>', 220),
    ('nl', 'Hoeveel spaken moet ik kiezen?', '<p>Het aantal spaken beïnvloedt sterkte, gewicht en aerodynamica:<br><strong>20–24 spaken:</strong> lichter en aerodynamischer, ideaal voor lichtere fietsers en gladde wegen.<br><strong>28–32 spaken:</strong> sterker en duurzamer, beter voor zwaardere fietsers en ruig terrein.<br>We helpen je graag kiezen op basis van je gewicht en rijstijl.</p>', 310),
    ('nl', 'Welke naafopties zijn beschikbaar?', '<p>We bieden verschillende naafopties:<br>Verschillende aangrijppunten (36T, 54T enzovoort).<br>Diverse asstandaarden (QR-snelspanner en steekas).<br>Meerdere freehubbody-opties (Shimano, SRAM XD, Campagnolo).<br>Neem contact op voor advies over een naaf voor jouw gebruik.</p>', 320),

    ('tr', 'Sürüş tarzıma uygun jant setini nasıl seçerim?', '<p>Seçim yaparken şu etkenleri göz önünde bulundurun:<br><strong>Sürüş türü:</strong> yol, gravel, MTB veya karma kullanım.<br><strong>Jant yüksekliği:</strong> aerodinamik için yüksek, tırmanış için daha alçak jantlar.<br><strong>Jant genişliği:</strong> geniş jantlar lastiği daha iyi destekler ve konforu artırır.<br><strong>Ağırlık:</strong> tırmanışta hafiflik, bozuk zeminde dayanıklılık önemlidir.<br><strong>Fren türü:</strong> jant freni veya disk fren uyumluluğunu doğrulayın.</p>', 110),
    ('tr', 'Mullet jant seti nedir?', '<p>Mullet jant setinde ön ve arka tekerlek farklı boyuttadır; genellikle önde 29 inç, arkada 27,5 inç tekerlek kullanılır. Büyük ön tekerlek daha verimli yuvarlanır ve engelleri daha kolay aşar; küçük arka tekerlek çeviklik ve hızlanma sağlar. Bu kombinasyon enduro ve trail sürüşlerinde yaygındır.</p>', 120),
    ('tr', 'Karbon mu yoksa alüminyum jant mı seçmeliyim?', '<p><strong>Karbon jantlar</strong> daha iyi rijitlik/ağırlık oranı, aerodinamik avantaj ve daha hassas şekillendirme olanağı sunar. Performansa odaklanan sürücüler için uygundur.<br><br><strong>Alüminyum jantlar</strong> daha ekonomiktir, daha kolay onarılır ve darbelere iyi dayanır. Günlük sürüş ve zorlu koşullar için uygundur.</p>', 130),
    ('tr', 'Jant setimin görünümünü özelleştirebilir miyim?', '<p>Evet, çeşitli özelleştirme seçenekleri sunuyoruz:<br><strong>Lazer kazıma:</strong> çevre dostu yöntemle açık gri renkte hassas tasarımlar.<br><strong>Su transfer çıkartmaları:</strong> tam renkli grafikler.<br><strong>Vinil etiketler:</strong> çıkarılabilir ve lazer kesim seçenekleri.<br>Grafik ekibimiz istediğiniz görünümü tasarlamanıza yardımcı olur.</p>', 210),
    ('tr', 'Lazer kazıma nedir ve neden tercih edilir?', '<p>Lazer kazıma, tasarımları doğrudan karbon jant yüzeyine işlemek için hassas lazer teknolojisi kullanır. Etiketlerden kaynaklanan plastik atığı azaltır, kalıcıdır ve soyulup solmaz. İnce açık gri bir görünüm verir ve ağırlık eklemez.</p>', 220),
    ('tr', 'Kaç tel seçmeliyim?', '<p>Tel sayısı dayanıklılığı, ağırlığı ve aerodinamiği etkiler:<br><strong>20–24 tel:</strong> daha hafif ve aerodinamiktir; hafif sürücüler ve düzgün yollar için uygundur.<br><strong>28–32 tel:</strong> daha güçlü ve dayanıklıdır; daha ağır sürücüler ve bozuk zeminler için daha uygundur.<br>Kilonuza ve sürüş tarzınıza göre doğru tel sayısını seçmenize yardımcı olabiliriz.</p>', 310),
    ('tr', 'Hangi göbek seçenekleri sunuluyor?', '<p>İhtiyacınıza göre çeşitli göbek seçenekleri sunuyoruz:<br>Farklı kavrama noktaları (36T, 54T vb.).<br>Çeşitli aks standartları (QR, thru-axle).<br>Birden fazla ruble gövdesi seçeneği (Shimano, SRAM XD, Campagnolo).<br>Kullanımınıza uygun göbek önerisi için bizimle iletişime geçin.</p>', 320),

    ('id', 'Bagaimana memilih wheelset yang sesuai dengan gaya berkendara saya?', '<p>Pertimbangkan faktor berikut saat memilih wheelset:<br><strong>Jenis berkendara:</strong> jalan raya, gravel, MTB, atau penggunaan campuran.<br><strong>Kedalaman rim:</strong> rim lebih dalam untuk aerodinamika, lebih dangkal untuk menanjak.<br><strong>Lebar rim:</strong> rim lebih lebar memberi dukungan ban dan kenyamanan lebih baik.<br><strong>Berat:</strong> ringan untuk tanjakan, kuat untuk medan kasar.<br><strong>Jenis rem:</strong> pastikan kompatibel dengan rem rim atau rem cakram.</p>', 110),
    ('id', 'Apa itu wheelset mullet?', '<p>Wheelset mullet menggunakan ukuran roda depan dan belakang yang berbeda, biasanya roda depan 29 inci dipasangkan dengan roda belakang 27,5 inci. Roda depan yang lebih besar membantu efisiensi gulir dan melewati rintangan, sedangkan roda belakang yang lebih kecil memberi kelincahan dan akselerasi. Kombinasi ini populer untuk enduro dan trail.</p>', 120),
    ('id', 'Sebaiknya pilih rim karbon atau aluminium?', '<p><strong>Rim karbon</strong> menawarkan rasio kekakuan terhadap bobot yang lebih baik, aerodinamika, dan kebebasan bentuk yang lebih presisi. Cocok bagi pesepeda yang mengutamakan performa.<br><br><strong>Rim aluminium</strong> lebih terjangkau, lebih mudah diperbaiki, dan mampu menahan benturan dengan baik. Cocok untuk penggunaan harian dan medan kasar.</p>', 130),
    ('id', 'Bisakah tampilan wheelset disesuaikan?', '<p>Ya, tersedia beberapa opsi kustomisasi:<br><strong>Ukiran laser:</strong> cara ramah lingkungan untuk membuat desain presisi berwarna abu-abu muda.<br><strong>Decal transfer air:</strong> grafis penuh warna.<br><strong>Stiker vinil:</strong> dapat dilepas dan dipotong dengan laser.<br>Tim grafis kami dapat membantu merancang tampilan yang Anda inginkan.</p>', 210),
    ('id', 'Apa itu ukiran laser dan mengapa memilihnya?', '<p>Ukiran laser menggunakan teknologi presisi untuk mengukir desain langsung pada permukaan rim karbon. Cara ini mengurangi limbah plastik dari stiker, bersifat permanen, tidak mengelupas atau memudar, memberi tampilan abu-abu muda yang halus, dan tidak menambah bobot.</p>', 220),
    ('id', 'Berapa jumlah jari-jari yang sebaiknya dipilih?', '<p>Jumlah jari-jari memengaruhi kekuatan, bobot, dan aerodinamika:<br><strong>20–24 jari-jari:</strong> lebih ringan dan aerodinamis, cocok untuk pesepeda berbobot ringan dan jalan mulus.<br><strong>28–32 jari-jari:</strong> lebih kuat dan tahan lama, lebih cocok untuk pesepeda berbobot lebih besar dan medan kasar.<br>Kami dapat membantu memilih jumlah yang sesuai dengan bobot dan gaya berkendara Anda.</p>', 310),
    ('id', 'Pilihan hub apa saja yang tersedia?', '<p>Kami menawarkan berbagai pilihan hub:<br>Jumlah titik engagement yang berbeda (36T, 54T, dan lainnya).<br>Beragam standar as (QR, thru-axle).<br>Beberapa pilihan freehub body (Shimano, SRAM XD, Campagnolo).<br>Hubungi kami untuk rekomendasi hub sesuai kebutuhan.</p>', 320),

    ('th', 'จะเลือกชุดล้อให้เหมาะกับสไตล์การขี่ได้อย่างไร?', '<p>พิจารณาปัจจัยเหล่านี้เมื่อเลือกชุดล้อ:<br><strong>ประเภทการขี่:</strong> ถนน Gravel MTB หรือใช้งานหลายแบบ<br><strong>ความลึกขอบล้อ:</strong> ขอบล้อลึกช่วยด้านอากาศพลศาสตร์ ขอบตื้นเหมาะกับการปีน<br><strong>ความกว้างขอบล้อ:</strong> ขอบที่กว้างขึ้นช่วยรองรับยางและเพิ่มความสบาย<br><strong>น้ำหนัก:</strong> เน้นน้ำหนักเบาสำหรับทางชัน และความทนทานสำหรับทางขรุขระ<br><strong>ประเภทเบรก:</strong> ตรวจความเข้ากันได้กับเบรกขอบล้อหรือดิสก์เบรก</p>', 110),
    ('th', 'ชุดล้อแบบ Mullet คืออะไร?', '<p>ชุดล้อแบบ Mullet ใช้ล้อหน้าและหลังคนละขนาด โดยทั่วไปคือล้อหน้า 29 นิ้วจับคู่กับล้อหลัง 27.5 นิ้ว ล้อหน้าที่ใหญ่กว่าช่วยให้หมุนได้คล่องและข้ามสิ่งกีดขวางได้ดี ส่วนล้อหลังที่เล็กกว่าจะคล่องตัวและเร่งความเร็วได้ไว ชุดแบบนี้นิยมใช้กับการขี่ Enduro และ Trail</p>', 120),
    ('th', 'ควรเลือกขอบล้อคาร์บอนหรืออะลูมิเนียม?', '<p><strong>ขอบล้อคาร์บอน</strong> มีอัตราส่วนความแข็งต่อน้ำหนักที่ดีกว่า มีข้อดีด้านอากาศพลศาสตร์ และขึ้นรูปได้ละเอียด เหมาะกับผู้ขี่ที่เน้นสมรรถนะ<br><br><strong>ขอบล้ออะลูมิเนียม</strong> ราคาย่อมเยากว่า ซ่อมง่ายกว่า และรับแรงกระแทกได้ดี เหมาะกับการใช้งานประจำวันและสภาพทางขรุขระ</p>', 130),
    ('th', 'สามารถปรับแต่งรูปลักษณ์ของชุดล้อได้หรือไม่?', '<p>ได้ เรามีตัวเลือกหลายแบบ:<br><strong>เลเซอร์แกะสลัก:</strong> วิธีที่เป็นมิตรต่อสิ่งแวดล้อมสำหรับสร้างลวดลายละเอียดสีเทาอ่อน<br><strong>สติกเกอร์ถ่ายโอนน้ำ:</strong> กราฟิกสีเต็มรูปแบบ<br><strong>สติกเกอร์ไวนิล:</strong> ลอกออกได้และตัดด้วยเลเซอร์<br>ทีมกราฟิกของเราช่วยออกแบบรูปลักษณ์ที่ต้องการได้</p>', 210),
    ('th', 'การเลเซอร์แกะสลักคืออะไร และทำไมจึงเลือกใช้?', '<p>การเลเซอร์แกะสลักใช้เลเซอร์ความแม่นยำสูงสลักลวดลายลงบนผิวขอบล้อคาร์บอนโดยตรง ช่วยลดขยะพลาสติกจากสติกเกอร์ ลวดลายติดทนนาน ไม่ลอกหรือซีด ให้ผิวสีเทาอ่อนแบบเรียบหรู และไม่เพิ่มน้ำหนัก</p>', 220),
    ('th', 'ควรเลือกซี่ลวดกี่เส้น?', '<p>จำนวนซี่ลวดส่งผลต่อความแข็งแรง น้ำหนัก และอากาศพลศาสตร์:<br><strong>20–24 เส้น:</strong> เบาและลู่ลมกว่า เหมาะกับผู้ขี่น้ำหนักเบาและถนนเรียบ<br><strong>28–32 เส้น:</strong> แข็งแรงและทนทานกว่า เหมาะกับผู้ขี่น้ำหนักมากและทางขรุขระ<br>เราช่วยเลือกจำนวนซี่ลวดให้เหมาะกับน้ำหนักและสไตล์การขี่ได้</p>', 310),
    ('th', 'มีตัวเลือกดุมแบบใดบ้าง?', '<p>เรามีตัวเลือกดุมหลายแบบ:<br>จำนวนจุดขบต่างกัน (36T, 54T เป็นต้น)<br>มาตรฐานเพลาหลายชนิด (QR, thru-axle)<br>ตัวเลือกโม่หลายแบบ (Shimano, SRAM XD, Campagnolo)<br>ติดต่อเราเพื่อขอคำแนะนำดุมให้เหมาะกับการใช้งาน</p>', 320),

    ('sv', 'Hur väljer jag ett hjulset som passar min cykelstil?', '<p>Tänk på följande faktorer när du väljer hjulset:<br><strong>Disciplin:</strong> landsväg, gravel, MTB eller blandad användning.<br><strong>Fälghöjd:</strong> högre fälgar för aerodynamik, lägre för klättring.<br><strong>Fälgbredd:</strong> bredare fälgar ger bättre däckstöd och komfort.<br><strong>Vikt:</strong> låg vikt för klättring, hållbarhet för ojämn terräng.<br><strong>Bromstyp:</strong> kontrollera kompatibilitet med fälg- eller skivbroms.</p>', 110),
    ('sv', 'Vad är ett mullet-hjulset?', '<p>Ett mullet-hjulset använder olika hjulstorlekar fram och bak, vanligtvis ett 29-tums framhjul tillsammans med ett 27,5-tums bakhjul. Det större framhjulet rullar effektivt och tar sig lättare över hinder, medan det mindre bakhjulet ger smidighet och snabb acceleration. Kombinationen är populär för enduro och trail.</p>', 120),
    ('sv', 'Ska jag välja kolfiber- eller aluminiumfälgar?', '<p><strong>Kolfiberfälgar</strong> ger bättre styvhet i förhållande till vikt, aerodynamik och större frihet i utformningen. De passar prestationsinriktade cyklister.<br><br><strong>Aluminiumfälgar</strong> är billigare, enklare att reparera och klarar stötar bra. De passar vardagscykling och tuffa förhållanden.</p>', 130),
    ('sv', 'Kan jag anpassa utseendet på mitt hjulset?', '<p>Ja, vi erbjuder flera anpassningsalternativ:<br><strong>Lasergravyr:</strong> en miljövänlig metod för precisa motiv i ljusgrått.<br><strong>Vattendekaler:</strong> grafik i fullfärg.<br><strong>Vinylklistermärken:</strong> avtagbara och laserskurna alternativ.<br>Vårt grafikteam hjälper dig att ta fram önskat utseende.</p>', 210),
    ('sv', 'Vad är lasergravyr och varför välja det?', '<p>Lasergravyr använder precisionsteknik för att etsa motiv direkt på kolfiberfälgens yta. Det minskar plastavfall från klistermärken, är permanent och lossnar eller bleknar inte. Ytan får en diskret ljusgrå finish utan extra vikt.</p>', 220),
    ('sv', 'Hur många ekrar ska jag välja?', '<p>Antalet ekrar påverkar styrka, vikt och aerodynamik:<br><strong>20–24 ekrar:</strong> lättare och mer aerodynamiskt, bäst för lättare cyklister och jämna vägar.<br><strong>28–32 ekrar:</strong> starkare och mer hållbart, bättre för tyngre cyklister och ojämn terräng.<br>Vi kan hjälpa dig välja antal utifrån din vikt och cykelstil.</p>', 310),
    ('sv', 'Vilka navalternativ finns?', '<p>Vi erbjuder olika navalternativ:<br>Olika antal ingreppspunkter (36T, 54T och liknande).<br>Olika axelstandarder (QR-snabbkoppling, genomgående axel).<br>Flera frihjulskroppar (Shimano, SRAM XD, Campagnolo).<br>Kontakta oss för en navrekommendation som passar ditt behov.</p>', 320),

    ('da', 'Hvordan vælger jeg det rigtige hjulsæt til min kørestil?', '<p>Overvej disse faktorer, når du vælger hjulsæt:<br><strong>Disciplin:</strong> landevej, gravel, MTB eller blandet brug.<br><strong>Fælghøjde:</strong> højere fælge til aerodynamik, lavere til stigninger.<br><strong>Fælgens bredde:</strong> bredere fælge støtter dækket bedre og giver mere komfort.<br><strong>Vægt:</strong> lav vægt til stigninger, holdbarhed til ujævnt terræn.<br><strong>Bremsetype:</strong> kontrollér kompatibilitet med fælgbremser eller skivebremser.</p>', 110),
    ('da', 'Hvad er et mullet-hjulsæt?', '<p>Et mullet-hjulsæt bruger forskellige hjulstørrelser for og bag, typisk et 29-tommers forhjul sammen med et 27,5-tommers baghjul. Det større forhjul ruller effektivt og klarer forhindringer bedre, mens det mindre baghjul giver smidighed og hurtigere acceleration. Kombinationen er populær til enduro og trail.</p>', 120),
    ('da', 'Skal jeg vælge carbon- eller aluminiumfælge?', '<p><strong>Carbonfælge</strong> giver et bedre forhold mellem stivhed og vægt, aerodynamiske fordele og større frihed i udformningen. De passer til ryttere, der fokuserer på ydeevne.<br><br><strong>Aluminiumfælge</strong> er billigere, lettere at reparere og tåler stød godt. De egner sig til daglig brug og ujævne forhold.</p>', 130),
    ('da', 'Kan jeg tilpasse hjulsættets udseende?', '<p>Ja, vi tilbyder flere tilpasningsmuligheder:<br><strong>Lasergravering:</strong> en miljøvenlig metode til præcise motiver i lysegrå.<br><strong>Vandtransfer-dekaler:</strong> grafik i fuld farve.<br><strong>Vinylklistermærker:</strong> aftagelige og laserskårne muligheder.<br>Vores grafikteam hjælper gerne med at designe det ønskede udseende.</p>', 210),
    ('da', 'Hvad er lasergravering, og hvorfor vælge det?', '<p>Lasergravering bruger præcisionslaser til at ætse motiver direkte i carbonfælgens overflade. Det reducerer plastaffald fra klistermærker, er permanent og skaller eller falmer ikke. Det giver en diskret lysegrå finish uden ekstra vægt.</p>', 220),
    ('da', 'Hvor mange eger skal jeg vælge?', '<p>Antallet af eger påvirker styrke, vægt og aerodynamik:<br><strong>20–24 eger:</strong> lettere og mere aerodynamiske, bedst til lettere ryttere og jævne veje.<br><strong>28–32 eger:</strong> stærkere og mere holdbare, bedre til tungere ryttere og ujævnt terræn.<br>Vi kan hjælpe med at vælge antal ud fra din vægt og kørestil.</p>', 310),
    ('da', 'Hvilke navmuligheder findes der?', '<p>Vi tilbyder forskellige navmuligheder:<br>Forskellige antal indgrebspunkter (36T, 54T osv.).<br>Flere akselstandarder (QR-hurtigspænder, gennemgående aksel).<br>Flere friløbskroppe (Shimano, SRAM XD, Campagnolo).<br>Kontakt os for en anbefaling af nav til dit behov.</p>', 320),

    ('fi', 'Miten valitsen ajotyyliini sopivan kiekkosarjan?', '<p>Huomioi nämä tekijät kiekkosarjaa valitessasi:<br><strong>Ajolaji:</strong> maantie, gravel, maastopyöräily tai sekakäyttö.<br><strong>Vanteen korkeus:</strong> korkea vanne parantaa aerodynamiikkaa, matala sopii nousuihin.<br><strong>Vanteen leveys:</strong> leveämpi vanne tukee rengasta paremmin ja lisää mukavuutta.<br><strong>Paino:</strong> keveys auttaa nousuissa, kestävyys on tärkeää epätasaisessa maastossa.<br><strong>Jarrut:</strong> varmista yhteensopivuus vanne- tai levyjarrujen kanssa.</p>', 110),
    ('fi', 'Mikä on mullet-kiekkosarja?', '<p>Mullet-kiekkosarjassa etu- ja takapyörä ovat erikokoiset. Tavallinen yhdistelmä on 29-tuumainen etupyörä ja 27,5-tuumainen takapyörä. Suurempi etupyörä rullaa tehokkaasti ja ylittää esteet helpommin, kun taas pienempi takapyörä parantaa ketteryyttä ja kiihtyvyyttä. Yhdistelmä on suosittu enduro- ja trail-ajossa.</p>', 120),
    ('fi', 'Valitsenko hiilikuitu- vai alumiinivanteet?', '<p><strong>Hiilikuituvanteet</strong> tarjoavat paremman jäykkyys-painosuhteen, aerodynaamisia etuja ja enemmän muotoiluvapautta. Ne sopivat suorituskykyä painottaville ajajille.<br><br><strong>Alumiinivanteet</strong> ovat edullisempia ja helpompia korjata sekä kestävät iskuja hyvin. Ne sopivat päivittäiseen ajoon ja vaativiin olosuhteisiin.</p>', 130),
    ('fi', 'Voinko mukauttaa kiekkosarjan ulkonäköä?', '<p>Kyllä, tarjoamme useita mukautusvaihtoehtoja:<br><strong>Laserkaiverrus:</strong> ympäristöystävällinen tapa tehdä tarkkoja vaaleanharmaita kuvioita.<br><strong>Vesisiirtotarrat:</strong> täysvärisiä grafiikoita.<br><strong>Vinyylitarrat:</strong> irrotettavia ja laserleikattuja vaihtoehtoja.<br>Grafiikkatiimimme auttaa suunnittelemaan haluamasi ilmeen.</p>', 210),
    ('fi', 'Mitä laserkaiverrus tarkoittaa ja miksi valita se?', '<p>Laserkaiverruksessa tarkka laser etsaa kuvion suoraan hiilikuituvanteen pintaan. Se vähentää tarrojen muovijätettä, on pysyvä eikä irtoa tai haalistu. Lopputulos on hillitty vaaleanharmaa, eikä se lisää painoa.</p>', 220),
    ('fi', 'Kuinka monta pinnaa kannattaa valita?', '<p>Pinnamäärä vaikuttaa lujuuteen, painoon ja aerodynamiikkaan:<br><strong>20–24 pinnaa:</strong> kevyempi ja aerodynaamisempi vaihtoehto kevyille ajajille ja tasaisille teille.<br><strong>28–32 pinnaa:</strong> vahvempi ja kestävämpi vaihtoehto painavammille ajajille ja epätasaiseen maastoon.<br>Autamme valitsemaan sopivan määrän painosi ja ajotyylisi mukaan.</p>', 310),
    ('fi', 'Millaisia napavaihtoehtoja on saatavilla?', '<p>Tarjoamme erilaisia napavaihtoehtoja:<br>Useita kytkeytymispisteiden määriä (36T, 54T jne.).<br>Erilaisia akselistandardeja (QR-pikavapautus, läpiakseli).<br>Useita vapaaratasrunkoja (Shimano, SRAM XD, Campagnolo).<br>Ota yhteyttä, niin suosittelemme käyttöösi sopivaa napaa.</p>', 320),

    ('hi', 'अपनी राइडिंग शैली के लिए सही व्हीलसेट कैसे चुनें?', '<p>व्हीलसेट चुनते समय इन बातों पर विचार करें:<br><strong>राइडिंग का प्रकार:</strong> रोड, ग्रेवल, MTB या मिश्रित उपयोग।<br><strong>रिम की गहराई:</strong> एयरो के लिए गहरा रिम, चढ़ाई के लिए कम गहरा रिम।<br><strong>रिम की चौड़ाई:</strong> चौड़ा रिम टायर को बेहतर सहारा और अधिक आराम देता है।<br><strong>वजन:</strong> चढ़ाई के लिए हल्कापन, ऊबड़-खाबड़ रास्तों के लिए टिकाऊपन।<br><strong>ब्रेक प्रकार:</strong> रिम ब्रेक या डिस्क ब्रेक के साथ अनुकूलता जाँचें।</p>', 110),
    ('hi', 'मलेट व्हीलसेट क्या होता है?', '<p>मलेट व्हीलसेट में आगे और पीछे अलग आकार के पहिए होते हैं, आम तौर पर आगे 29 इंच और पीछे 27.5 इंच। बड़ा अगला पहिया बेहतर रोल करता है और बाधाओं को आसानी से पार करता है; छोटा पिछला पहिया फुर्ती और तेज़ त्वरण देता है। यह संयोजन एंड्यूरो और ट्रेल राइडिंग में लोकप्रिय है।</p>', 120),
    ('hi', 'कार्बन या एल्युमिनियम रिम में से क्या चुनना चाहिए?', '<p><strong>कार्बन रिम</strong> बेहतर कठोरता-से-वजन अनुपात, एयरो लाभ और अधिक सटीक आकार देने की सुविधा देते हैं। प्रदर्शन पर ध्यान देने वाले राइडरों के लिए अच्छे हैं।<br><br><strong>एल्युमिनियम रिम</strong> किफायती, मरम्मत में आसान और प्रभाव सहने में अच्छे होते हैं। रोज़मर्रा की राइडिंग और कठिन परिस्थितियों के लिए उपयुक्त हैं।</p>', 130),
    ('hi', 'क्या मैं अपने व्हीलसेट का रूप कस्टमाइज़ कर सकता हूँ?', '<p>हाँ, हमारे पास कई विकल्प हैं:<br><strong>लेज़र नक्काशी:</strong> पर्यावरण-अनुकूल तरीके से हल्के स्लेटी रंग में सटीक डिज़ाइन।<br><strong>वॉटर-स्लाइड डेकल:</strong> पूरे रंगों वाले ग्राफ़िक्स।<br><strong>विनाइल स्टिकर:</strong> हटाने योग्य और लेज़र-कट विकल्प।<br>हमारी ग्राफ़िक्स टीम मनचाहा रूप डिज़ाइन करने में मदद करेगी।</p>', 210),
    ('hi', 'लेज़र नक्काशी क्या है और इसे क्यों चुनें?', '<p>लेज़र नक्काशी में सटीक लेज़र तकनीक से कार्बन रिम की सतह पर सीधे डिज़ाइन उकेरे जाते हैं। इससे स्टिकर का प्लास्टिक कचरा घटता है, डिज़ाइन स्थायी रहता है और न छिलता है न फीका पड़ता है। हल्का स्लेटी फिनिश आकर्षक और सूक्ष्म होता है, और वजन नहीं बढ़ाता।</p>', 220),
    ('hi', 'कितने स्पोक चुनने चाहिए?', '<p>स्पोक की संख्या मजबूती, वजन और एयरो प्रदर्शन को प्रभावित करती है:<br><strong>20–24 स्पोक:</strong> हल्के और अधिक एयरो, हल्के राइडरों तथा समतल सड़कों के लिए बेहतर।<br><strong>28–32 स्पोक:</strong> अधिक मजबूत और टिकाऊ, भारी राइडरों तथा ऊबड़-खाबड़ रास्तों के लिए बेहतर।<br>आपके वजन और राइडिंग शैली के आधार पर सही संख्या चुनने में हम मदद कर सकते हैं।</p>', 310),
    ('hi', 'हब के कौन-कौन से विकल्प उपलब्ध हैं?', '<p>हम कई प्रकार के हब विकल्प देते हैं:<br>अलग-अलग एंगेजमेंट पॉइंट (36T, 54T आदि)।<br>विभिन्न एक्सल मानक (QR, थ्रू-एक्सल)।<br>कई फ्रीहब बॉडी विकल्प (Shimano, SRAM XD, Campagnolo)।<br>विशिष्ट हब सुझाव के लिए हमसे संपर्क करें।</p>', 320),

    ('ms', 'Bagaimanakah saya memilih set roda yang sesuai dengan gaya tunggangan?', '<p>Pertimbangkan faktor berikut semasa memilih set roda:<br><strong>Disiplin tunggangan:</strong> jalan raya, gravel, MTB atau penggunaan campuran.<br><strong>Kedalaman rim:</strong> rim lebih dalam untuk aerodinamik, rim lebih cetek untuk mendaki.<br><strong>Lebar rim:</strong> rim lebih lebar memberi sokongan tayar dan keselesaan yang lebih baik.<br><strong>Berat:</strong> ringan untuk mendaki, tahan lasak untuk permukaan kasar.<br><strong>Jenis brek:</strong> pastikan serasi dengan brek rim atau brek cakera.</p>', 110),
    ('ms', 'Apakah set roda mullet?', '<p>Set roda mullet menggunakan saiz roda depan dan belakang yang berbeza, biasanya roda depan 29 inci dipadankan dengan roda belakang 27.5 inci. Roda depan yang lebih besar membantu kecekapan gelindingan dan mengatasi halangan, manakala roda belakang yang lebih kecil memberi ketangkasan dan pecutan. Gabungan ini popular untuk tunggangan enduro dan trail.</p>', 120),
    ('ms', 'Patutkah saya memilih rim karbon atau aluminium?', '<p><strong>Rim karbon</strong> menawarkan nisbah kekakuan kepada berat yang lebih baik, kelebihan aerodinamik dan lebih banyak kebebasan bentuk. Rim ini sesuai untuk penunggang yang mengutamakan prestasi.<br><br><strong>Rim aluminium</strong> lebih mampu milik, lebih mudah dibaiki dan tahan hentaman dengan baik. Rim ini sesuai untuk tunggangan harian dan keadaan lasak.</p>', 130),
    ('ms', 'Bolehkah saya menyesuaikan rupa set roda?', '<p>Ya, kami menawarkan beberapa pilihan penyesuaian:<br><strong>Ukiran laser:</strong> kaedah mesra alam untuk menghasilkan reka bentuk tepat berwarna kelabu muda.<br><strong>Decal pindahan air:</strong> grafik warna penuh.<br><strong>Pelekat vinil:</strong> pilihan boleh tanggal dan dipotong laser.<br>Pasukan grafik kami boleh membantu mereka bentuk rupa yang diingini.</p>', 210),
    ('ms', 'Apakah ukiran laser dan mengapa memilihnya?', '<p>Ukiran laser menggunakan teknologi tepat untuk mengukir reka bentuk terus pada permukaan rim karbon. Ia mengurangkan sisa plastik daripada pelekat, kekal lama tanpa mengelupas atau pudar, menghasilkan kemasan kelabu muda yang kemas dan tidak menambah berat.</p>', 220),
    ('ms', 'Berapa banyak jejari yang patut saya pilih?', '<p>Bilangan jejari mempengaruhi kekuatan, berat dan aerodinamik:<br><strong>20–24 jejari:</strong> lebih ringan dan aerodinamik, sesuai untuk penunggang lebih ringan dan jalan rata.<br><strong>28–32 jejari:</strong> lebih kuat dan tahan lama, sesuai untuk penunggang lebih berat dan permukaan kasar.<br>Kami boleh membantu memilih bilangan yang sesuai berdasarkan berat dan gaya tunggangan anda.</p>', 310),
    ('ms', 'Apakah pilihan hab yang tersedia?', '<p>Kami menawarkan pelbagai pilihan hab:<br>Bilangan titik cengkaman yang berbeza (36T, 54T dan sebagainya).<br>Pelbagai piawaian gandar (QR, thru-axle).<br>Beberapa pilihan badan freehub (Shimano, SRAM XD, Campagnolo).<br>Hubungi kami untuk cadangan hab khusus mengikut kegunaan anda.</p>', 320);

CREATE TABLE faq_wheelset_buyers_501_original_zh_rows AS
SELECT simplified_chinese.*
FROM faqs simplified_chinese
JOIN faqs english
  ON english.page_id = simplified_chinese.page_id
 AND english.locale = 'en'
 AND english."order" = simplified_chinese."order"
 AND english.status = 'published'
 AND english.deleted_at IS NULL
WHERE simplified_chinese.page_id = 'guides-wheelset-buyers'
  AND simplified_chinese.locale = 'zh_cn'
  AND simplified_chinese.status = 'published'
  AND simplified_chinese.deleted_at IS NULL
  AND simplified_chinese.question = english.question
  AND simplified_chinese.answer = english.answer;

UPDATE faqs simplified_chinese
SET question = translated.question,
    answer = translated.answer,
    "order" = translated.sort_order,
    updated_at = NOW()
FROM faq_wheelset_buyers_501_translations translated
JOIN faqs english
  ON english.page_id = 'guides-wheelset-buyers'
 AND english.locale = 'en'
 AND english."order" = translated.sort_order
 AND english.status = 'published'
 AND english.deleted_at IS NULL
WHERE translated.locale = 'zh_cn'
  AND simplified_chinese.id IN (
      SELECT original.id FROM faq_wheelset_buyers_501_original_zh_rows original
  )
  AND simplified_chinese.page_id = english.page_id
  AND simplified_chinese.locale = 'zh_cn'
  AND simplified_chinese."order" = translated.sort_order
  AND simplified_chinese.question = english.question
  AND simplified_chinese.answer = english.answer;

WITH inserted_faqs AS (
    INSERT INTO faqs (
        page_id, locale, question, answer,
        answer_image_url, answer_image_alt, answer_image_width, answer_image_height,
        status, "order", created_at, updated_at
    )
    SELECT
        page.page_id, translated.locale, translated.question, translated.answer,
        '', '', 0, 0, 'published', translated.sort_order, NOW(), NOW()
    FROM faq_wheelset_buyers_501_translations translated
    JOIN faq_pages page
      ON page.page_id = 'guides-wheelset-buyers'
     AND page.locale = translated.locale
     AND page.deleted_at IS NULL
    WHERE translated.locale <> 'zh_cn'
      AND NOT EXISTS (
          SELECT 1
          FROM faqs existing
          WHERE existing.page_id = page.page_id
            AND existing.locale = translated.locale
            AND existing.question = translated.question
            AND existing.deleted_at IS NULL
      )
    RETURNING id
)
INSERT INTO faq_wheelset_buyers_501_added_rows (id)
SELECT id FROM inserted_faqs;

CREATE TABLE faq_wheelset_buyers_501_page_metadata (
    page_id TEXT NOT NULL,
    locale TEXT NOT NULL,
    original_title TEXT NOT NULL,
    original_subtitle TEXT NOT NULL,
    translated_title TEXT NOT NULL,
    translated_subtitle TEXT NOT NULL,
    PRIMARY KEY (page_id, locale)
);

WITH localized_page_metadata(locale, title, subtitle) AS (
    VALUES
        ('zh_cn', '轮组购买指南常见问题', '关于轮组选择与定制的常见问题'),
        ('fr', 'FAQ sur le choix d’un jeu de roues', 'Questions fréquentes sur le choix et la personnalisation des jeux de roues'),
        ('de', 'FAQ zur Laufradauswahl', 'Häufige Fragen zur Auswahl und Individualisierung von Laufradsätzen'),
        ('es', 'Preguntas frecuentes sobre juegos de ruedas', 'Preguntas habituales sobre la elección y personalización de juegos de ruedas'),
        ('ja', 'ホイールセット選びに関するよくある質問', 'ホイールセットの選択とカスタマイズについて'),
        ('ko', '휠셋 구매 가이드 FAQ', '휠셋 선택 및 맞춤 제작에 관한 주요 질문'),
        ('it', 'FAQ sulla scelta di un set di ruote', 'Domande frequenti sulla scelta e personalizzazione dei set di ruote'),
        ('pt', 'Perguntas frequentes sobre conjuntos de rodas', 'Dúvidas comuns sobre a escolha e personalização de conjuntos de rodas'),
        ('ru', 'Частые вопросы о выборе колёсного комплекта', 'Ответы на вопросы о выборе и настройке колёсных комплектов'),
        ('ar', 'الأسئلة الشائعة حول اختيار مجموعة العجلات', 'أسئلة شائعة حول اختيار مجموعات العجلات وتخصيصها'),
        ('nl', 'Veelgestelde vragen over wielsets', 'Veelgestelde vragen over het kiezen en aanpassen van wielsets'),
        ('tr', 'Jant seti satın alma rehberi hakkında sık sorulan sorular', 'Jant seti seçimi ve özelleştirme hakkında yaygın sorular'),
        ('id', 'FAQ panduan memilih wheelset', 'Pertanyaan umum tentang memilih dan menyesuaikan wheelset'),
        ('th', 'คำถามที่พบบ่อยเกี่ยวกับการเลือกชุดล้อ', 'คำถามทั่วไปเกี่ยวกับการเลือกและปรับแต่งชุดล้อ'),
        ('sv', 'Vanliga frågor om val av hjulset', 'Vanliga frågor om att välja och anpassa hjulset'),
        ('da', 'Ofte stillede spørgsmål om valg af hjulsæt', 'Almindelige spørgsmål om valg og tilpasning af hjulsæt'),
        ('fi', 'Usein kysyttyä kiekkosarjan valinnasta', 'Yleisiä kysymyksiä kiekkosarjojen valinnasta ja mukauttamisesta'),
        ('hi', 'व्हीलसेट खरीदने से जुड़े सामान्य प्रश्न', 'व्हीलसेट चुनने और कस्टमाइज़ करने से जुड़े आम प्रश्न'),
        ('ms', 'Soalan lazim panduan memilih set roda', 'Soalan umum tentang pemilihan dan penyesuaian set roda')
)
INSERT INTO faq_wheelset_buyers_501_page_metadata (
    page_id, locale, original_title, original_subtitle,
    translated_title, translated_subtitle
)
SELECT
    page.page_id, page.locale, page.title, page.subtitle,
    localized_page_metadata.title, localized_page_metadata.subtitle
FROM localized_page_metadata
JOIN faq_pages page
  ON page.page_id = 'guides-wheelset-buyers'
 AND page.locale = localized_page_metadata.locale
 AND page.deleted_at IS NULL
JOIN faq_pages english_page
  ON english_page.page_id = page.page_id
 AND english_page.locale = 'en'
 AND english_page.deleted_at IS NULL
WHERE page.title = english_page.title
  AND page.subtitle = english_page.subtitle;

UPDATE faq_pages page
SET title = localized.translated_title,
    subtitle = localized.translated_subtitle,
    updated_at = NOW()
FROM faq_wheelset_buyers_501_page_metadata localized
WHERE page.page_id = localized.page_id
  AND page.locale = localized.locale;
