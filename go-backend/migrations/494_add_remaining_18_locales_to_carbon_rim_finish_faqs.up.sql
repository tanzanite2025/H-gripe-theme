-- Add the missing storefront translations for the carbon-rim finish FAQ page.
-- Insert only missing entries so existing administrator content is preserved.

CREATE TABLE faq_carbon_rim_finish_494_added_rows (
    id BIGINT PRIMARY KEY
);

WITH seed_faqs(locale, question, answer, sort_order) AS (
    VALUES
        ('fr', 'Quelle est la différence entre un revêtement UD et une finition carbone brute ou sans peinture ?', '<p>Un revêtement UD donne un aspect simple et uniforme. Une finition sans peinture évite une couche supplémentaire et conserve l’aspect du carbone. Ces choix de surface ne définissent ni le tissu, ni le drapage, ni les performances de la jante. Confirmez le marquage du logo, son emplacement et son rendu.</p>', 10),
        ('fr', 'Une jante en tissu de carbone 3K peut-elle recevoir un revêtement UD ?', '<p>Oui. 3K décrit le motif du tissu, tandis que le revêtement UD décrit le traitement de surface : les deux peuvent être associés. La disponibilité du 3K, du 12K, du sergé, du motif marbré et d’autres finitions, ainsi que le matériau et le drapage, dépendent de la jante choisie et de la commande personnalisée.</p>', 20),
        ('fr', 'Quelles différences entre les finitions carbone mate, satinée et brillante ?', '<p>Le mat réfléchit peu la lumière, le satiné présente un léger éclat et le brillant en réfléchit davantage. Le niveau de brillance et le motif du carbone sont deux choix distincts ; une surface sans peinture n’est pas une finition mate. Confirmez l’association, le traitement et le délai de production supplémentaire avant de commander.</p>', 30),
        ('fr', 'Quelle est la résistance à la chaleur de la piste de freinage pour freins sur jante ?', '<p>Notre résine haute température optimisée donne à la piste de freinage une résistance thermique spécifiée de 260 °C. Cette valeur concerne uniquement les pistes pour freins sur jante ; elle ne définit ni la résistance des autres zones de la jante ni le comportement dans toutes les conditions de freinage.</p>', 40),
        ('fr', 'Quels sont les compromis d’une piste de freinage traitée au laser ?', '<p>Le traitement laser peut augmenter la friction de surface et affecter la couche externe de fibres de carbone. Ces options ont été testées, mais impliquent toujours un compromis. Nous privilégions la piste standard à surface optimisée, selon le modèle de jante. Le marquage laser du logo et le traitement laser de la piste ont des fonctions différentes.</p>', 50),

        ('de', 'Worin unterscheiden sich eine UD-Beschichtung und ein rohes oder unlackiertes Carbon-Finish?', '<p>Eine UD-Beschichtung sorgt für eine schlichte, gleichmäßige Oberfläche. Ein unlackiertes Finish verzichtet auf zusätzliche Lackierung und lässt die Carbonoberfläche sichtbar. Diese Oberflächenwahl bestimmt weder Gewebe noch Layup oder Felgenleistung. Klären Sie nach der Finish-Auswahl Logoverfahren, Position und Erscheinungsbild.</p>', 10),
        ('de', 'Kann eine Felge aus 3K-Carbongewebe eine UD-Beschichtung haben?', '<p>Ja. 3K beschreibt das Gewebemuster, UD die Oberflächenbehandlung; beides lässt sich kombinieren. Ob 3K, 12K, Köper, Marmoroptik oder andere Designs verfügbar sind und welches Material und Layup verwendet werden, hängt von der gewählten Felgenspezifikation und dem Sonderauftrag ab.</p>', 20),
        ('de', 'Wie unterscheiden sich matte, satinierte und glänzende Carbonfelgen?', '<p>Matt reflektiert wenig Licht, Satin hat einen dezenten Schimmer und Glanz reflektiert stärker. Glanzgrad und Carbonmuster sind getrennte Gestaltungsoptionen. Eine unlackierte Oberfläche ist nicht dasselbe wie eine matte Beschichtung. Klären Sie Kombination, Behandlung und zusätzliche Produktionszeit vor der Bestellung.</p>', 30),
        ('de', 'Welche Hitzebeständigkeit ist für die Felgenbremsflanke angegeben?', '<p>Unser optimiertes Hochtemperaturharzsystem gibt für die Bremsflanke insgesamt eine Hitzebeständigkeit von 260 °C an. Der Wert gilt für Felgenbremsflanken. Er legt weder die Hitzebeständigkeit anderer Felgenbereiche noch das Verhalten unter allen Bremsbedingungen fest.</p>', 40),
        ('de', 'Welche Nachteile und Vorteile hat eine laserbehandelte Bremsflanke?', '<p>Eine Laserbehandlung kann die Oberflächenreibung erhöhen und zugleich die äußere Carbonfaserschicht beeinflussen. Die Optionen wurden getestet, bringen aber weiterhin Zielkonflikte mit sich. Je nach Felgenmodell empfehlen wir zuerst die Standardbremsflanke mit optimierter Oberfläche. Laserlogos und eine Laserbehandlung der Bremsflanke erfüllen unterschiedliche Zwecke.</p>', 50),

        ('es', '¿Qué diferencia hay entre un recubrimiento UD y un acabado de carbono crudo o sin pintura?', '<p>Un recubrimiento UD ofrece un aspecto sencillo y uniforme. El acabado sin pintura evita una capa adicional y conserva la superficie del carbono. Estas opciones no determinan el tejido, el laminado ni el rendimiento de la llanta. Después de elegir el acabado, confirma el método, la posición y el aspecto del logotipo.</p>', 10),
        ('es', '¿Puede una llanta de tejido de carbono 3K llevar un recubrimiento UD?', '<p>Sí. 3K describe el patrón del tejido y UD el tratamiento superficial, por lo que se pueden combinar. La disponibilidad de 3K, 12K, sarga, mármol y otros acabados, así como el material y el laminado, depende de la especificación de la llanta elegida y del pedido personalizado.</p>', 20),
        ('es', '¿En qué se diferencian los acabados mate, satinado y brillante?', '<p>El mate refleja menos luz, el satinado tiene un brillo suave y el brillante refleja más. El nivel de brillo y el patrón del carbono son opciones distintas; una superficie sin pintura no equivale a un recubrimiento mate. Confirma la combinación, el tratamiento y el tiempo adicional de producción antes de pedir.</p>', 30),
        ('es', '¿Qué resistencia al calor tiene la pista de frenado para freno de llanta?', '<p>Nuestro sistema optimizado de resina para altas temperaturas especifica 260 °C para el conjunto de la pista de frenado. Este valor corresponde a pistas para freno de llanta; no determina la resistencia térmica de otras zonas ni el rendimiento en todas las condiciones de frenado.</p>', 40),
        ('es', '¿Qué ventajas e inconvenientes tiene una pista de frenado tratada con láser?', '<p>El tratamiento láser puede aumentar la fricción superficial y también afectar a la capa exterior de fibra de carbono. Estas opciones se han probado, pero siguen implicando una compensación. Según el modelo, recomendamos primero la pista estándar con superficie optimizada. El grabado láser del logotipo y el tratamiento láser de la pista tienen funciones distintas.</p>', 50),

        ('ja', 'UDコーティングと、未塗装のカーボン仕上げは何が違いますか？', '<p>UDコーティングはシンプルで均一な外観に仕上がります。未塗装仕上げは追加塗装を省き、カーボン表面を残します。これらは表面の選択肢であり、繊維素材、積層構成、リム性能を示すものではありません。仕上げを選んだ後、ロゴの加工方法、位置、見え方を確認してください。</p>', 10),
        ('ja', '3Kカーボン織物のリムにUDコーティングを施せますか？', '<p>はい。3Kは織物の模様、UDコーティングは表面処理を指すため、組み合わせられます。3K、12K、綾織り、大理石調などの外観の可否や、素材と積層構成は、選択したリム仕様とカスタム注文によって異なります。</p>', 20),
        ('ja', 'マット、サテン、グロスのカーボンリムはどう違いますか？', '<p>マットは光の反射が少なく、サテンは控えめな光沢、グロスはより強い反射があります。光沢とカーボンの模様は別々の外観要素です。未塗装仕上げはマットコーティングとは異なります。注文前に組み合わせ、表面処理、追加の製造期間を確認してください。</p>', 30),
        ('ja', 'リムブレーキ面の耐熱仕様はどのくらいですか？', '<p>最適化した高温樹脂システムにより、ブレーキ面全体の耐熱仕様は260°Cです。この数値はリムブレーキ面に限られ、リムの他の部分の耐熱性や、あらゆる制動条件での性能を示すものではありません。</p>', 40),
        ('ja', 'レーザー加工したブレーキ面にはどのようなトレードオフがありますか？', '<p>レーザー処理は表面摩擦を高める一方、カーボン繊維の外層にも影響します。各方式はテスト済みですが、トレードオフは残ります。リムのモデルに応じて、表面を最適化した標準ブレーキ面をまず推奨します。ロゴのレーザー加工とブレーキ面のレーザー処理は用途が異なります。</p>', 50),

        ('ko', 'UD 코팅과 원래 카본 표면 또는 무도장 마감은 어떻게 다른가요?', '<p>UD 코팅은 단순하고 균일한 표면 외관을 제공합니다. 무도장 마감은 추가 도장을 생략하고 카본 표면을 그대로 보여 줍니다. 이는 표면 선택이며 원단, 적층 구조 또는 림 성능을 뜻하지 않습니다. 마감을 선택한 뒤 로고 가공 방식, 위치와 외관을 확인하세요.</p>', 10),
        ('ko', '3K 카본 원단 림에 UD 코팅을 적용할 수 있나요?', '<p>네. 3K는 원단 패턴을, UD 코팅은 표면 처리를 뜻하므로 함께 적용할 수 있습니다. 3K, 12K, 능직, 대리석 무늬 등의 제공 여부와 소재 및 적층 구조는 선택한 림 사양과 맞춤 주문에 따라 달라집니다.</p>', 20),
        ('ko', '무광, 새틴, 유광 카본 림은 어떻게 다른가요?', '<p>무광은 빛을 적게 반사하고, 새틴은 은은한 광택이 있으며, 유광은 빛을 더 많이 반사합니다. 광택 수준과 카본 패턴은 별개의 외관 선택입니다. 무도장 표면은 무광 코팅과 다릅니다. 주문 전에 조합, 표면 처리와 추가 제작 기간을 확인하세요.</p>', 30),
        ('ko', '림 브레이크 트랙의 내열 사양은 얼마인가요?', '<p>최적화된 고온 수지 시스템을 적용해 브레이크 트랙 전체의 내열 사양은 260°C입니다. 이 수치는 림 브레이크 트랙에만 해당하며 림의 다른 부위의 내열성이나 모든 제동 조건에서의 성능을 의미하지 않습니다.</p>', 40),
        ('ko', '레이저 처리한 브레이크 트랙에는 어떤 장단점이 있나요?', '<p>레이저 처리는 표면 마찰을 높일 수 있지만 카본 섬유 바깥층에도 영향을 줍니다. 여러 방식이 테스트되었으나 여전히 장단점이 있습니다. 림 모델에 따라 표면을 최적화한 기본 브레이크 트랙을 먼저 권장합니다. 로고 레이저 각인과 브레이크 트랙 레이저 처리는 목적이 다릅니다.</p>', 50),

        ('it', 'Qual è la differenza tra un rivestimento UD e una finitura in carbonio grezzo o non verniciata?', '<p>Un rivestimento UD offre un aspetto semplice e uniforme. La finitura non verniciata evita un ulteriore strato di vernice e mantiene visibile la superficie in carbonio. Sono scelte estetiche e non definiscono tessuto, stratificazione o prestazioni del cerchio. Dopo aver scelto la finitura, verifica tecnica, posizione e aspetto del logo.</p>', 10),
        ('it', 'Un cerchio in tessuto di carbonio 3K può avere un rivestimento UD?', '<p>Sì. 3K descrive il motivo del tessuto, mentre UD indica il trattamento superficiale; possono essere abbinati. La disponibilità di 3K, 12K, saia, marmo e altre finiture, oltre a materiale e stratificazione, dipende dalle specifiche del cerchio scelto e dall’ordine personalizzato.</p>', 20),
        ('it', 'Quali differenze ci sono tra cerchi in carbonio opachi, satinati e lucidi?', '<p>L’opaco riflette meno luce, il satinato ha una lucentezza tenue e il lucido ne riflette di più. Livello di lucentezza e motivo del carbonio sono scelte estetiche separate; la superficie non verniciata non equivale a una verniciatura opaca. Prima dell’ordine, verifica abbinamento, trattamento e tempi di produzione aggiuntivi.</p>', 30),
        ('it', 'Qual è la specifica di resistenza al calore della pista frenante per freni sul cerchio?', '<p>Il nostro sistema ottimizzato di resina ad alta temperatura specifica una resistenza di 260 °C per l’intera pista frenante. Il valore riguarda le piste per freni sul cerchio e non definisce la resistenza delle altre zone né il comportamento in ogni condizione di frenata.</p>', 40),
        ('it', 'Quali compromessi comporta il trattamento laser della pista frenante?', '<p>Il trattamento laser può aumentare l’attrito superficiale e influire anche sullo strato esterno di fibra di carbonio. Le opzioni sono state testate, ma comportano ancora compromessi. In base al modello, consigliamo prima la pista standard con superficie ottimizzata. La marcatura laser del logo e il trattamento laser della pista hanno scopi diversi.</p>', 50),

        ('pt', 'Qual é a diferença entre um revestimento UD e um acabamento de carbono bruto ou sem pintura?', '<p>Um revestimento UD cria uma aparência simples e uniforme. O acabamento sem pintura dispensa uma camada adicional e mantém a superfície de carbono visível. Essas opções de superfície não definem o tecido, a laminação nem o desempenho do aro. Depois de escolher o acabamento, confirme o método, a posição e a aparência do logotipo.</p>', 10),
        ('pt', 'Um aro de tecido de carbono 3K pode receber revestimento UD?', '<p>Sim. 3K descreve o padrão do tecido, enquanto UD descreve o tratamento da superfície; os dois podem ser combinados. A disponibilidade de 3K, 12K, sarja, mármore e outros acabamentos, além do material e da laminação, depende da especificação do aro escolhido e do pedido personalizado.</p>', 20),
        ('pt', 'Quais são as diferenças entre acabamentos fosco, acetinado e brilhante?', '<p>O fosco reflete menos luz, o acetinado tem brilho suave e o brilhante reflete mais. O nível de brilho e o padrão do carbono são escolhas visuais distintas; uma superfície sem pintura não é igual a um revestimento fosco. Confirme a combinação, o tratamento e o prazo extra de produção antes de pedir.</p>', 30),
        ('pt', 'Qual é a especificação de resistência ao calor da pista de frenagem para freio no aro?', '<p>Nosso sistema otimizado de resina para altas temperaturas especifica 260 °C para a pista de frenagem como um todo. Esse valor se aplica a pistas para freio no aro e não define a resistência de outras áreas nem o desempenho em todas as condições de frenagem.</p>', 40),
        ('pt', 'Quais são as vantagens e desvantagens de uma pista de frenagem tratada a laser?', '<p>O tratamento a laser pode aumentar o atrito superficial e também afetar a camada externa de fibra de carbono. As opções foram testadas, mas ainda envolvem concessões. Conforme o modelo do aro, recomendamos primeiro a pista padrão com superfície otimizada. A gravação a laser do logotipo e o tratamento a laser da pista têm finalidades diferentes.</p>', 50),

        ('ru', 'Чем покрытие UD отличается от необработанной или неокрашенной поверхности карбона?', '<p>Покрытие UD создаёт простой и равномерный внешний вид. Неокрашенная отделка исключает дополнительную покраску и сохраняет поверхность карбона. Эти варианты относятся к поверхности и не определяют ткань, укладку слоёв или характеристики обода. После выбора отделки уточните способ нанесения логотипа, его расположение и внешний вид.</p>', 10),
        ('ru', 'Можно ли нанести покрытие UD на обод из карбоновой ткани 3K?', '<p>Да. 3K обозначает рисунок ткани, а UD — обработку поверхности, поэтому их можно сочетать. Доступность 3K, 12K, саржи, мраморного рисунка и других вариантов, а также материал и укладка слоёв зависят от спецификации выбранного обода и индивидуального заказа.</p>', 20),
        ('ru', 'Чем отличаются матовые, сатиновые и глянцевые карбоновые обода?', '<p>Матовая поверхность отражает меньше света, сатиновая имеет мягкий блеск, а глянцевая отражает больше. Уровень блеска и рисунок карбона — отдельные варианты внешнего вида. Неокрашенная поверхность не равна матовому покрытию. До заказа уточните сочетание, обработку и дополнительный срок производства.</p>', 30),
        ('ru', 'Какова заявленная термостойкость тормозной дорожки для ободных тормозов?', '<p>Для тормозной дорожки в целом указана термостойкость 260 °C благодаря оптимизированной высокотемпературной смоле. Значение относится к дорожкам для ободных тормозов и не определяет термостойкость других частей обода или поведение при любых условиях торможения.</p>', 40),
        ('ru', 'Какие компромиссы есть у лазерной обработки тормозной дорожки?', '<p>Лазерная обработка может повысить трение поверхности и одновременно затрагивает внешний слой карбонового волокна. Варианты протестированы, но компромисс сохраняется. В зависимости от модели мы сначала рекомендуем стандартную тормозную дорожку с оптимизированной поверхностью. Лазерная маркировка логотипа и обработка тормозной дорожки имеют разные цели.</p>', 50),

        ('ar', 'ما الفرق بين طلاء UD وتشطيب الكربون الخام أو غير المطلي؟', '<p>يمنح طلاء UD السطح مظهرًا بسيطًا ومتجانسًا. أما التشطيب غير المطلي فيتجنب طبقة طلاء إضافية ويُبقي سطح الكربون ظاهرًا. هذه خيارات سطحية ولا تحدد نوع النسيج أو ترتيب الطبقات أو أداء الجنط. بعد اختيار التشطيب، تأكد من طريقة وضع الشعار وموقعه ومظهره.</p>', 10),
        ('ar', 'هل يمكن أن يحصل جنط من نسيج كربون 3K على طلاء UD؟', '<p>نعم. يشير 3K إلى نمط النسيج، بينما يصف UD معالجة السطح، ويمكن الجمع بينهما. يعتمد توفر 3K و12K والنسيج المائل ونقشة الرخام وغيرها، وكذلك المادة وترتيب الطبقات، على مواصفات الجنط المحدد والطلب المخصص.</p>', 20),
        ('ar', 'ما الفرق بين تشطيبات الكربون المطفي والساتان واللامع؟', '<p>يعكس المطفي ضوءًا أقل، ويتميز الساتان بلمعان ناعم، بينما يعكس اللامع ضوءًا أكثر. مستوى اللمعان ونمط الكربون خياران منفصلان، والسطح غير المطلي ليس مثل الطلاء المطفي. تأكد من التركيبة والمعالجة ومدة الإنتاج الإضافية قبل الطلب.</p>', 30),
        ('ar', 'ما مواصفة مقاومة الحرارة لمسار فرملة الجنط؟', '<p>يمنح نظام الراتنج المحسّن لدرجات الحرارة العالية مسار الفرملة بالكامل مواصفة مقاومة حرارة تبلغ 260°C. تنطبق هذه القيمة على مسارات فرامل الجنط، ولا تحدد مقاومة أجزاء الجنط الأخرى أو الأداء في جميع ظروف الكبح.</p>', 40),
        ('ar', 'ما مزايا وعيوب معالجة مسار الفرملة بالليزر؟', '<p>قد تزيد المعالجة بالليزر الاحتكاك السطحي، كما تؤثر في الطبقة الخارجية من ألياف الكربون. اختُبرت هذه الخيارات، لكن تظل لها مفاضلات. وبحسب طراز الجنط، نوصي أولًا بمسار الفرملة القياسي ذي السطح المحسّن. نقش الشعار بالليزر ومعالجة مسار الفرملة بالليزر لهما غرضان مختلفان.</p>', 50),

        ('nl', 'Wat is het verschil tussen een UD-coating en een ruwe of ongelakte carbonafwerking?', '<p>Een UD-coating geeft een eenvoudig, gelijkmatig uiterlijk. Een ongelakte afwerking slaat een extra verflaag over en behoudt het carbonoppervlak. Dit zijn oppervlaktekeuzes en ze bepalen het weefsel, de laagopbouw of velgprestaties niet. Controleer na je keuze de logomethode, plaatsing en uitstraling.</p>', 10),
        ('nl', 'Kan een velg van 3K-carbonweefsel een UD-coating krijgen?', '<p>Ja. 3K beschrijft het weefpatroon en UD de oppervlaktebehandeling; ze kunnen worden gecombineerd. De beschikbaarheid van 3K, 12K, keper, marmer en andere patronen, en het materiaal en de laagopbouw, hangen af van de gekozen velgspecificatie en de maatwerkbestelling.</p>', 20),
        ('nl', 'Wat is het verschil tussen matte, satijnen en glanzende carbonvelgen?', '<p>Mat reflecteert minder licht, satijn heeft een zachte glans en glans reflecteert meer. Glansniveau en carbonpatroon zijn aparte uiterlijke keuzes. Een ongelakt oppervlak is niet hetzelfde als een matte coating. Bevestig de combinatie, behandeling en extra productietijd voordat je bestelt.</p>', 30),
        ('nl', 'Wat is de hittebestendigheid van het remvlak voor velgremmen?', '<p>Ons geoptimaliseerde hittebestendige harssysteem geeft het volledige remvlak een opgegeven hittebestendigheid van 260 °C. Deze waarde geldt voor remvlakken voor velgremmen en bepaalt niet de hittebestendigheid van andere delen of de prestaties onder alle remomstandigheden.</p>', 40),
        ('nl', 'Welke voor- en nadelen heeft een met laser behandeld remvlak?', '<p>Laserbehandeling kan de oppervlakfrictie verhogen en beïnvloedt ook de buitenste carbonvezellaag. De opties zijn getest, maar er blijft een afweging. Afhankelijk van het velgmodel raden we eerst het standaard remvlak met geoptimaliseerd oppervlak aan. Laserlogo’s en laserbehandeling van het remvlak hebben verschillende doelen.</p>', 50),

        ('tr', 'UD kaplama ile ham veya boyasız karbon yüzey arasındaki fark nedir?', '<p>UD kaplama sade ve tutarlı bir yüzey görünümü verir. Boyasız yüzey ek boya katmanını atlar ve karbon yüzeyi korur. Bunlar yüzey tercihleridir; kumaşı, katman yapısını veya jant performansını belirlemez. Kaplamayı seçtikten sonra logo yöntemini, konumunu ve görünümünü doğrulayın.</p>', 10),
        ('tr', '3K karbon kumaşlı bir janta UD kaplama uygulanabilir mi?', '<p>Evet. 3K kumaş desenini, UD ise yüzey işlemini tanımlar; birlikte kullanılabilirler. 3K, 12K, dimi, mermer ve diğer görünümlerin yanı sıra temel malzeme ve katman yapısının uygunluğu, seçilen jant özelliklerine ve özel siparişe bağlıdır.</p>', 20),
        ('tr', 'Mat, saten ve parlak karbon jantlar nasıl farklıdır?', '<p>Mat yüzey daha az ışık yansıtır, saten yumuşak bir parlaklığa, parlak yüzey ise daha güçlü yansımaya sahiptir. Parlaklık seviyesi ve karbon deseni ayrı görünüm tercihleridir. Boyasız yüzey mat kaplamayla aynı değildir. Siparişten önce kombinasyonu, işlemi ve ek üretim süresini doğrulayın.</p>', 30),
        ('tr', 'Jant fren yüzeyinin ısı dayanımı özelliği nedir?', '<p>Optimize edilmiş yüksek sıcaklık reçine sistemimiz, fren yüzeyinin tamamı için 260°C ısı dayanımı özelliği sunar. Bu değer yalnızca jant fren yüzeyleri için geçerlidir; jantın diğer bölümlerinin dayanımını veya her frenleme koşulundaki performansı belirtmez.</p>', 40),
        ('tr', 'Lazerle işlenmiş fren yüzeyinin avantaj ve dezavantajları nelerdir?', '<p>Lazer işlemi yüzey sürtünmesini artırabilir ve dış karbon fiber katmanını da etkiler. Seçenekler test edilmiştir ancak ödünleşimler devam eder. Jant modeline bağlı olarak önce yüzeyi iyileştirilmiş standart fren yüzeyini öneriyoruz. Logo lazer işleme ile fren yüzeyi lazer işleminin amaçları farklıdır.</p>', 50),

        ('id', 'Apa perbedaan lapisan UD dengan tampilan karbon mentah atau tanpa cat?', '<p>Lapisan UD menghasilkan tampilan permukaan yang sederhana dan merata. Finishing tanpa cat tidak menambahkan lapisan cat dan mempertahankan permukaan karbon. Ini adalah pilihan permukaan, bukan penentu pola kain, susunan lapisan, atau performa rim. Setelah memilih finishing, pastikan metode, posisi, dan tampilan logo.</p>', 10),
        ('id', 'Apakah rim berbahan kain karbon 3K dapat menggunakan lapisan UD?', '<p>Ya. 3K menjelaskan pola kain, sedangkan lapisan UD menjelaskan perlakuan permukaan; keduanya dapat dipadukan. Ketersediaan tampilan 3K, 12K, twill, marmer, dan lainnya, serta bahan dan susunan lapisan, bergantung pada spesifikasi rim yang dipilih dan pesanan khusus.</p>', 20),
        ('id', 'Apa perbedaan rim karbon dengan finishing matte, satin, dan glossy?', '<p>Matte memantulkan lebih sedikit cahaya, satin memiliki kilau lembut, dan glossy lebih memantulkan cahaya. Tingkat kilap dan pola karbon adalah pilihan tampilan yang terpisah. Permukaan tanpa cat tidak sama dengan lapisan matte. Pastikan kombinasi, perlakuan, dan tambahan waktu produksi sebelum memesan.</p>', 30),
        ('id', 'Berapa spesifikasi ketahanan panas jalur pengereman rim brake?', '<p>Sistem resin suhu tinggi yang dioptimalkan menetapkan ketahanan panas 260°C untuk keseluruhan jalur pengereman. Nilai ini berlaku untuk jalur pengereman rim brake dan tidak menentukan ketahanan bagian rim lainnya atau performa dalam setiap kondisi pengereman.</p>', 40),
        ('id', 'Apa pertimbangan dari jalur pengereman yang diberi perlakuan laser?', '<p>Perlakuan laser dapat meningkatkan gesekan permukaan dan juga memengaruhi lapisan luar serat karbon. Pilihannya telah diuji, tetapi tetap memiliki kompromi. Bergantung pada model rim, kami lebih dahulu menyarankan jalur pengereman standar dengan permukaan yang dioptimalkan. Laser logo dan perlakuan laser pada jalur pengereman memiliki tujuan berbeda.</p>', 50),

        ('th', 'การเคลือบ UD ต่างจากผิวคาร์บอนดิบหรือแบบไม่พ่นสีอย่างไร?', '<p>การเคลือบ UD ให้พื้นผิวที่เรียบง่ายและสม่ำเสมอ ส่วนแบบไม่พ่นสีจะไม่มีชั้นสีเพิ่มเติมและคงผิวคาร์บอนไว้ ทั้งสองเป็นตัวเลือกด้านพื้นผิว ไม่ได้ระบุชนิดผ้า โครงสร้างชั้นวัสดุ หรือสมรรถนะของขอบล้อ หลังเลือกผิวแล้ว ให้ยืนยันวิธีทำโลโก้ ตำแหน่ง และรูปลักษณ์</p>', 10),
        ('th', 'ขอบล้อที่ใช้ผ้าคาร์บอน 3K สามารถเคลือบ UD ได้หรือไม่?', '<p>ได้ 3K หมายถึงลวดลายของผ้า ส่วนการเคลือบ UD หมายถึงการปรับสภาพพื้นผิว จึงใช้ร่วมกันได้ ความพร้อมของลาย 3K, 12K, ลายทแยง ลายหินอ่อน และแบบอื่น รวมถึงวัสดุและโครงสร้างชั้นวัสดุ ขึ้นอยู่กับสเปกขอบล้อและคำสั่งผลิตแบบกำหนดเอง</p>', 20),
        ('th', 'ขอบล้อคาร์บอนผิวด้าน ซาติน และเงาต่างกันอย่างไร?', '<p>ผิวด้านสะท้อนแสงน้อย ซาตินมีความเงานุ่มนวล และผิวเงาสะท้อนแสงมากกว่า ระดับความเงากับลายคาร์บอนเป็นตัวเลือกคนละด้าน ผิวแบบไม่พ่นสีไม่เหมือนการเคลือบผิวด้าน ก่อนสั่งซื้อให้ยืนยันการผสมผิว ขั้นตอนปรับสภาพ และเวลาผลิตที่เพิ่มขึ้น</p>', 30),
        ('th', 'ผิวเบรกสำหรับเบรกขอบล้อมีสเปกทนความร้อนเท่าใด?', '<p>ระบบเรซินทนความร้อนสูงที่ปรับสูตรแล้วกำหนดสเปกทนความร้อนของผิวเบรกโดยรวมไว้ที่ 260°C ค่านี้ใช้กับผิวเบรกสำหรับเบรกขอบล้อ ไม่ได้ระบุความทนความร้อนของส่วนอื่นหรือสมรรถนะในทุกสภาวะการเบรก</p>', 40),
        ('th', 'การทำผิวเบรกด้วยเลเซอร์มีข้อดีและข้อแลกเปลี่ยนอะไรบ้าง?', '<p>การทำเลเซอร์อาจเพิ่มแรงเสียดทานที่พื้นผิวและส่งผลต่อชั้นใยคาร์บอนด้านนอกด้วย ตัวเลือกเหล่านี้ผ่านการทดสอบแล้วแต่ยังมีข้อแลกเปลี่ยน ตามรุ่นขอบล้อ เราแนะนำผิวเบรกมาตรฐานที่ปรับพื้นผิวแล้วก่อน การทำโลโก้ด้วยเลเซอร์และการทำผิวเบรกด้วยเลเซอร์มีจุดประสงค์ต่างกัน</p>', 50),

        ('sv', 'Vad är skillnaden mellan en UD-beläggning och en rå eller olackerad kolfiberyta?', '<p>En UD-beläggning ger ett enkelt och enhetligt utseende. En olackerad yta hoppar över extra lackering och behåller kolfiberytan. Det här är ytval och fastställer inte väv, laminering eller fälgens prestanda. Bekräfta logotypmetod, placering och utseende efter att du valt finish.</p>', 10),
        ('sv', 'Kan en fälg av 3K-kolfiberväv ha en UD-beläggning?', '<p>Ja. 3K beskriver vävmönstret och UD beskriver ytbehandlingen, så de kan kombineras. Tillgängligheten för 3K, 12K, kypert, marmor och andra utseenden samt material och laminering beror på den valda fälgspecifikationen och specialbeställningen.</p>', 20),
        ('sv', 'Vad skiljer matta, satin- och blanka kolfiberfälgar åt?', '<p>Matt reflekterar mindre ljus, satin har en mjuk glans och blankt reflekterar mer. Glansnivå och kolfibermönster är separata utseendeval. En olackerad yta är inte samma sak som en matt beläggning. Bekräfta kombination, behandling och eventuell extra produktionstid före beställning.</p>', 30),
        ('sv', 'Vilken värmetålighet anges för bromsytan för fälgbroms?', '<p>Vårt optimerade högtemperaturhartssystem anger 260 °C som värmetålighet för hela bromsytan. Värdet gäller bromsytor för fälgbroms och fastställer inte värmetåligheten hos andra delar eller prestandan under alla bromsförhållanden.</p>', 40),
        ('sv', 'Vilka avvägningar finns med en laserbehandlad bromsyta?', '<p>Laserbehandling kan öka ytfriktionen och påverkar även det yttre kolfiberlagret. Alternativen har testats, men det finns fortfarande avvägningar. Beroende på fälgmodell rekommenderar vi först standardbromsytan med optimerad yta. Laserlogotyper och laserbehandling av bromsytan har olika syften.</p>', 50),

        ('da', 'Hvad er forskellen på en UD-belægning og en rå eller ulakeret carbonoverflade?', '<p>En UD-belægning giver et enkelt og ensartet udseende. En ulakeret finish springer ekstra lakering over og bevarer carbonoverfladen. Det er overfladevalg, som ikke fastlægger væv, lagopbygning eller fælgens ydeevne. Bekræft logometode, placering og udseende, når du har valgt finish.</p>', 10),
        ('da', 'Kan en fælg af 3K-carbonvæv få en UD-belægning?', '<p>Ja. 3K beskriver vævsmønstret, mens UD beskriver overfladebehandlingen, så de kan kombineres. Muligheden for 3K, 12K, twill, marmor og andre udtryk samt materiale og lagopbygning afhænger af den valgte fælg og specialordren.</p>', 20),
        ('da', 'Hvad er forskellen på matte, satin- og blanke carbonfælge?', '<p>Mat reflekterer mindre lys, satin har en blød glans, og blank reflekterer mere. Glansniveau og carbonmønster er separate udseendevalg. En ulakeret overflade er ikke det samme som en mat belægning. Bekræft kombination, behandling og ekstra produktionstid før bestilling.</p>', 30),
        ('da', 'Hvilken varmebestandighed er angivet for bremsefladen til fælgbremser?', '<p>Vores optimerede højtemperaturharpikssystem angiver en varmebestandighed på 260 °C for hele bremsefladen. Værdien gælder bremseflader til fælgbremser og fastlægger ikke varmebestandigheden i andre områder eller ydeevnen under alle bremseforhold.</p>', 40),
        ('da', 'Hvilke afvejninger er der ved en laserbehandlet bremseflade?', '<p>Laserbehandling kan øge overfladefriktionen og påvirker også det yderste carbonfiberlag. Mulighederne er testet, men der er stadig afvejninger. Afhængigt af fælgmodellen anbefaler vi først standardbremsefladen med optimeret overflade. Laserlogoer og laserbehandling af bremsefladen har forskellige formål.</p>', 50),

        ('fi', 'Mitä eroa on UD-pinnoitteella ja käsittelemättömällä tai maalaamattomalla hiilipinnalla?', '<p>UD-pinnoite tekee pinnasta yksinkertaisen ja tasaisen. Maalaamaton pinta jättää ylimääräisen maalikerroksen pois ja säilyttää hiilikuitupinnan. Nämä ovat pintavaihtoehtoja, eivätkä ne määritä kudosta, kerrosrakennetta tai vanteen suorituskykyä. Varmista logon toteutustapa, sijainti ja ulkonäkö pintakäsittelyn valinnan jälkeen.</p>', 10),
        ('fi', 'Voiko 3K-hiilikuitukudoksesta tehdyssä vanteessa olla UD-pinnoite?', '<p>Kyllä. 3K kuvaa kudoskuviota ja UD pintakäsittelyä, joten ne voidaan yhdistää. 3K-, 12K-, toimikas-, marmori- ja muiden kuvioiden saatavuus sekä materiaali ja kerrosrakenne riippuvat valitun vanteen teknisistä tiedoista ja tilaustyöstä.</p>', 20),
        ('fi', 'Miten matta, satiini ja kiiltävä hiilikuituvanne eroavat toisistaan?', '<p>Matta heijastaa vähemmän valoa, satiinissa on pehmeä kiilto ja kiiltävä pinta heijastaa enemmän. Kiiltoaste ja hiilikuitukuvio ovat erillisiä ulkonäkövalintoja. Maalaamaton pinta ei ole sama kuin mattapinnoite. Varmista yhdistelmä, käsittely ja mahdollinen lisävalmistusaika ennen tilausta.</p>', 30),
        ('fi', 'Mikä on vannejarrupinnan ilmoitettu lämmönkesto?', '<p>Optimoidun korkean lämpötilan hartsijärjestelmämme ansiosta koko jarrupinnan ilmoitettu lämmönkesto on 260 °C. Arvo koskee vannejarrupintoja, eikä se määritä vanteen muiden alueiden lämmönkestoa tai toimintaa kaikissa jarrutusolosuhteissa.</p>', 40),
        ('fi', 'Mitä kompromisseja laserilla käsiteltyyn jarrupintaan liittyy?', '<p>Laserkäsittely voi lisätä pinnan kitkaa ja vaikuttaa myös uloimpaan hiilikuitukerrokseen. Vaihtoehtoja on testattu, mutta kompromisseja jää. Vannemallista riippuen suosittelemme ensin vakiojarrupintaa, jonka pinta on optimoitu. Logon lasermerkintä ja jarrupinnan laserkäsittely palvelevat eri tarkoituksia.</p>', 50),

        ('hi', 'UD कोटिंग और कच्ची या बिना पेंट वाली कार्बन फिनिश में क्या अंतर है?', '<p>UD कोटिंग सतह को सरल और एकसमान रूप देती है। बिना पेंट वाली फिनिश अतिरिक्त पेंटिंग छोड़कर कार्बन की सतह को बनाए रखती है। ये सतह के विकल्प हैं, कपड़े, लेअप या रिम के प्रदर्शन को निर्धारित नहीं करते। फिनिश चुनने के बाद लोगो की विधि, जगह और रूप की पुष्टि करें।</p>', 10),
        ('hi', 'क्या 3K कार्बन कपड़े वाले रिम पर UD कोटिंग हो सकती है?', '<p>हाँ। 3K कपड़े का पैटर्न बताता है, जबकि UD सतह के उपचार को बताता है; दोनों साथ हो सकते हैं। 3K, 12K, ट्विल, मार्बल और अन्य रूपों की उपलब्धता तथा सामग्री और लेअप चुने गए रिम विनिर्देश और कस्टम ऑर्डर पर निर्भर करते हैं।</p>', 20),
        ('hi', 'मैट, सैटिन और चमकदार कार्बन रिम में क्या अंतर है?', '<p>मैट कम प्रकाश लौटाता है, सैटिन में हल्की चमक होती है और चमकदार सतह अधिक प्रकाश लौटाती है। चमक का स्तर और कार्बन पैटर्न अलग-अलग रूप विकल्प हैं। बिना पेंट वाली सतह मैट कोटिंग जैसी नहीं होती। ऑर्डर से पहले संयोजन, उपचार और अतिरिक्त उत्पादन समय की पुष्टि करें।</p>', 30),
        ('hi', 'रिम-ब्रेक ट्रैक की ताप-प्रतिरोध विशिष्टता क्या है?', '<p>हमारी अनुकूलित उच्च-तापमान रेज़िन प्रणाली पूरे ब्रेक ट्रैक के लिए 260°C ताप-प्रतिरोध निर्दिष्ट करती है। यह मान केवल रिम-ब्रेक ट्रैक पर लागू है; इससे रिम के अन्य हिस्सों की ताप-प्रतिरोध क्षमता या हर ब्रेकिंग स्थिति का प्रदर्शन तय नहीं होता।</p>', 40),
        ('hi', 'लेज़र-ट्रीट किए गए ब्रेक ट्रैक के क्या लाभ और समझौते हैं?', '<p>लेज़र उपचार सतह का घर्षण बढ़ा सकता है और बाहरी कार्बन फाइबर परत को भी प्रभावित करता है। विकल्पों का परीक्षण हुआ है, फिर भी कुछ समझौते रहते हैं। रिम मॉडल के अनुसार हम पहले अनुकूलित सतह वाले मानक ब्रेक ट्रैक की सलाह देते हैं। लोगो की लेज़र मार्किंग और ब्रेक ट्रैक का लेज़र उपचार अलग उद्देश्यों के लिए हैं।</p>', 50),

        ('ms', 'Apakah perbezaan antara salutan UD dengan kemasan karbon mentah atau tanpa cat?', '<p>Salutan UD memberikan rupa permukaan yang ringkas dan sekata. Kemasan tanpa cat mengelakkan lapisan cat tambahan dan mengekalkan permukaan karbon. Ini ialah pilihan permukaan, bukannya penentu corak kain, susunan lapisan atau prestasi rim. Selepas memilih kemasan, sahkan kaedah, kedudukan dan rupa logo.</p>', 10),
        ('ms', 'Bolehkah rim daripada kain karbon 3K menerima salutan UD?', '<p>Boleh. 3K menerangkan corak kain, manakala UD menerangkan rawatan permukaan; kedua-duanya boleh digabungkan. Ketersediaan rupa 3K, 12K, twill, marmar dan lain-lain, serta bahan dan susunan lapisan, bergantung pada spesifikasi rim yang dipilih dan pesanan khas.</p>', 20),
        ('ms', 'Apakah perbezaan antara kemasan karbon matte, satin dan berkilat?', '<p>Matte memantulkan kurang cahaya, satin mempunyai kilauan lembut dan kemasan berkilat memantulkan lebih banyak cahaya. Tahap kilauan dan corak karbon ialah pilihan rupa yang berasingan. Permukaan tanpa cat tidak sama dengan salutan matte. Sahkan gabungan, rawatan dan masa pengeluaran tambahan sebelum membuat pesanan.</p>', 30),
        ('ms', 'Apakah spesifikasi ketahanan haba bagi trek brek rim?', '<p>Sistem resin suhu tinggi yang dioptimumkan menetapkan ketahanan haba 260°C bagi keseluruhan trek brek. Nilai ini terpakai pada trek brek rim dan tidak menentukan ketahanan bahagian rim lain atau prestasi dalam semua keadaan membrek.</p>', 40),
        ('ms', 'Apakah pertimbangan bagi trek brek yang dirawat dengan laser?', '<p>Rawatan laser boleh meningkatkan geseran permukaan dan turut menjejaskan lapisan luar gentian karbon. Pilihan ini telah diuji, tetapi masih mempunyai pertimbangan. Bergantung pada model rim, kami mengutamakan trek brek standard dengan permukaan yang dioptimumkan. Ukiran logo laser dan rawatan laser pada trek brek mempunyai tujuan berbeza.</p>', 50)
), inserted_faqs AS (
    INSERT INTO faqs (
        page_id, locale, question, answer,
        answer_image_url, answer_image_alt, answer_image_width, answer_image_height,
        status, "order", created_at, updated_at
    )
    SELECT
        page.page_id, seed_faqs.locale, seed_faqs.question, seed_faqs.answer,
        '', '', 0, 0, 'published', seed_faqs.sort_order, NOW(), NOW()
    FROM seed_faqs
    JOIN faq_pages page
      ON page.page_id = 'company-about-appearance'
     AND page.locale = seed_faqs.locale
     AND page.deleted_at IS NULL
    WHERE NOT EXISTS (
        SELECT 1
        FROM faqs existing
        WHERE existing.page_id = page.page_id
          AND existing.locale = seed_faqs.locale
          AND existing.question = seed_faqs.question
          AND existing.deleted_at IS NULL
    )
    RETURNING id
)
INSERT INTO faq_carbon_rim_finish_494_added_rows (id)
SELECT id FROM inserted_faqs;

CREATE TABLE faq_carbon_rim_finish_494_page_metadata (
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
        ('fr', 'FAQ sur les finitions et procédés des jantes carbone', 'Questions sur les revêtements UD, les surfaces sans peinture, les niveaux de brillance et les traitements des pistes de freinage'),
        ('de', 'FAQ zu Carbonfelgen-Finishes und Fertigungsverfahren', 'Fragen zu UD-Beschichtungen, unlackierten Oberflächen, Glanzgraden und Bremsflankenbehandlungen'),
        ('es', 'Preguntas frecuentes sobre acabados y procesos de llantas de carbono', 'Preguntas sobre recubrimientos UD, superficies sin pintura, niveles de brillo y tratamientos de las pistas de frenado'),
        ('ja', 'カーボンリムの仕上げと製法に関するよくある質問', 'UDコーティング、未塗装面、光沢、ブレーキ面の処理について'),
        ('ko', '카본 림 마감 및 제조 공정 FAQ', 'UD 코팅, 무도장 표면, 광택 단계와 브레이크 트랙 처리에 관한 질문'),
        ('it', 'FAQ su finiture e processi dei cerchi in carbonio', 'Domande su rivestimenti UD, superfici non verniciate, livelli di lucentezza e trattamenti delle piste frenanti'),
        ('pt', 'Perguntas frequentes sobre acabamentos e processos de aros de carbono', 'Dúvidas sobre revestimentos UD, superfícies sem pintura, níveis de brilho e tratamentos da pista de frenagem'),
        ('ru', 'Вопросы об отделке и обработке карбоновых ободов', 'Вопросы о покрытиях UD, неокрашенных поверхностях, уровнях блеска и обработке тормозной дорожки'),
        ('ar', 'الأسئلة الشائعة حول تشطيبات جنوط الكربون وطرق تصنيعها', 'أسئلة حول طلاء UD والأسطح غير المطلية ومستويات اللمعان ومعالجة مسارات الفرملة'),
        ('nl', 'Veelgestelde vragen over carbonvelgafwerkingen en processen', 'Vragen over UD-coatings, ongelakte oppervlakken, glansniveaus en behandelingen van remvlakken'),
        ('tr', 'Karbon jant kaplamaları ve üretim süreçleri hakkında sık sorulan sorular', 'UD kaplamalar, boyasız yüzeyler, parlaklık seviyeleri ve fren yüzeyi işlemleri hakkında sorular'),
        ('id', 'FAQ tentang finishing dan proses rim karbon', 'Pertanyaan tentang lapisan UD, permukaan tanpa cat, tingkat kilap, dan perlakuan jalur pengereman'),
        ('th', 'คำถามที่พบบ่อยเกี่ยวกับผิวขอบล้อคาร์บอนและกระบวนการผลิต', 'คำถามเกี่ยวกับการเคลือบ UD ผิวแบบไม่พ่นสี ระดับความเงา และการปรับสภาพผิวเบรก'),
        ('sv', 'Vanliga frågor om kolfiberfälgars finish och tillverkning', 'Frågor om UD-beläggningar, olackerade ytor, glansnivåer och behandling av bromsytor'),
        ('da', 'Ofte stillede spørgsmål om carbonfælgens finish og processer', 'Spørgsmål om UD-belægninger, ulakerede overflader, glansniveauer og behandling af bremseflader'),
        ('fi', 'Usein kysyttyä hiilikuituvanteiden pinnoista ja valmistuksesta', 'Kysymyksiä UD-pinnoitteista, maalaamattomista pinnoista, kiiltoasteista ja jarrupintojen käsittelystä'),
        ('hi', 'कार्बन रिम की फिनिश और प्रक्रियाओं से जुड़े सामान्य प्रश्न', 'UD कोटिंग, बिना पेंट वाली सतहों, चमक के स्तर और ब्रेक ट्रैक उपचार से जुड़े प्रश्न'),
        ('ms', 'Soalan lazim tentang kemasan dan proses rim karbon', 'Soalan tentang salutan UD, permukaan tanpa cat, tahap kilauan dan rawatan trek brek')
)
INSERT INTO faq_carbon_rim_finish_494_page_metadata (
    page_id, locale, original_title, original_subtitle,
    translated_title, translated_subtitle
)
SELECT
    page.page_id, page.locale, page.title, page.subtitle,
    localized_page_metadata.title, localized_page_metadata.subtitle
FROM localized_page_metadata
JOIN faq_pages page
  ON page.page_id = 'company-about-appearance'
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
FROM faq_carbon_rim_finish_494_page_metadata localized
WHERE page.page_id = localized.page_id
  AND page.locale = localized.locale;
