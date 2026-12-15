-- Localize the wheelset lacing topology FAQ for the remaining storefront languages.
-- This route keeps its existing English and Simplified Chinese public indexing scope.

CREATE TABLE faq_wheelset_lacing_topology_505_added_pages (
    id BIGINT PRIMARY KEY
);

CREATE TABLE faq_wheelset_lacing_topology_505_added_faqs (
    id BIGINT PRIMARY KEY
);

CREATE TABLE faq_wheelset_lacing_topology_505_translations (
    locale TEXT NOT NULL,
    question TEXT NOT NULL,
    answer TEXT NOT NULL,
    sort_order INTEGER NOT NULL,
    PRIMARY KEY (locale, sort_order)
);

INSERT INTO faq_wheelset_lacing_topology_505_translations (locale, question, answer, sort_order)
VALUES
    ('fr', 'Les longueurs de rayons sont-elles identiques pour un montage 0X en 16 trous et en 20 trous ?', $faq$<p>Le nombre de trous ne suffit pas à déterminer la longueur des rayons. Le calcul nécessite l’ERD mesuré, le PCD des trous de flasque, l’écartement ou le déport des flasques, la géométrie des trous et la topologie sélectionnée. L’ERD et le PCD sont des diamètres en mm, pas des rayons.</p><p>Avec les mêmes mesures de moyeu et de jante, les montages 0X en 16H et 20H répartissent les angles des trous différemment ; le résultat géométrique peut donc varier. Cette page montre uniquement la correspondance des trous. Utilisez le calculateur de longueur de rayons avec les mesures réelles avant de commander.</p>$faq$, 110),
    ('fr', 'Quelle différence entre un montage G3 2:1 et un montage 2:1 régulier ?', $faq$<p>Les deux montages répartissent les rayons dans un rapport 2:1 entre les côtés, mais leur topologie de trous diffère. Le modèle G3 en 21H répartit 14/7 trous en sept groupes de trois. Le modèle 2:1 régulier en 24H répartit 16/8 trous pour une jante à trous réguliers et suit la séquence A-A-B.</p><p>Ce sont deux modèles topologiques distincts : leur correspondance avec les trous de la jante et leurs paires de rayons ne sont pas interchangeables. Les appellations décrivent la répartition et le tracé affichés ici ; elles ne démontrent pas à elles seules la rigidité, le rendement, la tension ou la sécurité du montage.</p>$faq$, 120),
    ('fr', 'L’ERD et le PCD doivent-ils être saisis comme des diamètres ou des rayons ?', $faq$<p>Saisissez l’ERD et le PCD sous forme de diamètres mesurés en mm. L’ERD est le diamètre effectif de la jante mesuré à la référence du siège d’écrou ; le PCD est le diamètre du cercle passant par les trous de flasque. Ne divisez aucune de ces valeurs par deux avant la saisie. Une formule qui utilise explicitement un rayon peut effectuer cette conversion en interne, mais la convention de mesure de la page et de l’API reste le diamètre en mm.</p>$faq$, 130),
    ('fr', 'Les angles de projection affichés prouvent-ils la rigidité de la roue ou la tension des rayons ?', $faq$<p>Non. Les valeurs de projection décrivent la topologie sélectionnée et sa géométrie d’affichage. Elles ne mesurent ni la rigidité, ni le rendement, ni la tension des rayons, ni la durée de vie en fatigue, ni le dégagement ou la sécurité du montage. Ces évaluations exigent les dimensions réelles des composants, les propriétés des matériaux, le procédé de montage et des mesures ou une validation technique adaptées.</p>$faq$, 140),

    ('de', 'Sind die Speichenlängen bei 16-Loch- und 20-Loch-0X-Mustern gleich?', $faq$<p>Die Lochzahl allein bestimmt nicht die Speichenlänge. Für die Berechnung benötigt man den gemessenen ERD, den Flanschlochkreis-PCD, Flanschabstand oder Versatz, die Geometrie der Speichenlöcher und die gewählte Topologie. ERD und PCD sind Durchmesser in mm, keine Radien.</p><p>Bei gleichen gemessenen Naben- und Felgenmaßen verteilen 16H- und 20H-0X-Muster die Lochwinkel unterschiedlich. Das geometrische Ergebnis kann daher abweichen. Diese Seite zeigt nur die Lochzuordnung. Verwenden Sie vor der Bestellung den Speichenlängen-Rechner mit den tatsächlichen Maßen.</p>$faq$, 110),
    ('de', 'Worin unterscheidet sich ein G3-2:1-Muster von einem gleichmäßigen 2:1-Muster?', $faq$<p>Beide Muster verteilen die Speichen im Verhältnis 2:1 auf die beiden Seiten, ihre Loch-Topologie ist jedoch verschieden. Das 21H-G3-Modell verwendet eine 14/7-Aufteilung in sieben Dreiergruppen. Das gleichmäßige 24H-2:1-Modell nutzt eine 16/8-Aufteilung für eine Felge mit gleichmäßig verteilten Löchern und folgt der Lochfolge A-A-B.</p><p>Es sind getrennte Topologiemodelle. Die Felgenloch-Zuordnung und Speichenpaarung sind daher nicht austauschbar. Die Bezeichnungen erklären die hier gezeigte Verteilung und Zuordnung, belegen aber für sich weder Steifigkeit noch Effizienz, Spannung oder Aufbausicherheit.</p>$faq$, 120),
    ('de', 'Werden ERD und PCD als Durchmesser oder als Radien eingegeben?', $faq$<p>Geben Sie ERD und PCD als gemessene Durchmesser in mm ein. ERD ist der effektive Felgendurchmesser an der Referenz des Nippelsitzes; PCD ist der Durchmesser des Flanschlochkreises. Teilen Sie keinen der Werte vor der Eingabe durch zwei. Eine Formel, die ausdrücklich einen Radius verwendet, kann diese Umrechnung intern vornehmen. Die Messkonvention der Seite und API bleibt jedoch Durchmesser in mm.</p>$faq$, 130),
    ('de', 'Beweisen die angezeigten Projektionswinkel die Laufradsteifigkeit oder Speichenspannung?', $faq$<p>Nein. Die Projektionswerte beschreiben die gewählte Topologie und deren Darstellungsgeometrie. Sie messen weder Steifigkeit noch Effizienz, Speichenspannung, Ermüdungslebensdauer, Freigang oder Montagesicherheit. Dafür sind tatsächliche Bauteilmaße, Materialeigenschaften, der Aufbauprozess und geeignete Messungen oder technische Prüfungen erforderlich.</p>$faq$, 140),

    ('es', '¿Las longitudes de los radios son iguales en los patrones 0X de 16 y 20 orificios?', $faq$<p>El número de orificios por sí solo no determina la longitud del radio. El cálculo necesita el ERD medido, el PCD de los orificios de las alas, la separación o el desplazamiento de las alas, la geometría de los orificios y la topología seleccionada. ERD y PCD son diámetros en mm, no radios.</p><p>Con las mismas medidas reales de buje y llanta, los patrones 0X de 16H y 20H distribuyen los ángulos de los orificios de forma distinta, por lo que el resultado geométrico puede variar. Esta página solo muestra la correspondencia de los orificios. Usa la calculadora de longitud de radios con las medidas reales antes de pedirlos.</p>$faq$, 110),
    ('es', '¿En qué se diferencia un patrón G3 2:1 de un patrón 2:1 uniforme?', $faq$<p>Ambos distribuyen los radios en proporción 2:1 entre los lados, pero la topología de los orificios es distinta. El modelo G3 de 21H distribuye 14/7 orificios en siete grupos de tres. El modelo 2:1 uniforme de 24H distribuye 16/8 en una llanta con orificios uniformes y sigue la secuencia A-A-B.</p><p>Son modelos topológicos separados, por lo que no se pueden intercambiar la correspondencia con los orificios de la llanta ni el emparejamiento de radios. Las etiquetas describen la distribución y el mapeo mostrados aquí; por sí solas no demuestran rigidez, eficiencia, tensión ni seguridad del montaje.</p>$faq$, 120),
    ('es', '¿El ERD y el PCD se introducen como diámetros o radios?', $faq$<p>Introduce tanto el ERD como el PCD como diámetros medidos en mm. El ERD es el diámetro efectivo de la llanta en la referencia del asiento de la cabecilla, y el PCD es el diámetro del círculo de orificios del ala. No dividas ninguno entre dos antes de introducirlo. Una fórmula que use expresamente un radio puede hacer esa conversión internamente, pero la convención de medida de la página y la API sigue siendo diámetro en mm.</p>$faq$, 130),
    ('es', '¿Los ángulos de proyección mostrados demuestran la rigidez de la rueda o la tensión de los radios?', $faq$<p>No. Los valores de proyección describen la topología seleccionada y su geometría visual. No miden la rigidez, eficiencia, tensión de los radios, vida a fatiga, espacio libre ni seguridad del montaje. Para evaluar esos aspectos se necesitan las dimensiones reales de los componentes, las propiedades de los materiales, el proceso de montaje y mediciones o validación técnica adecuadas.</p>$faq$, 140),

    ('ja', '16穴と20穴の0X組みでは、スポーク長は同じですか？', $faq$<p>穴数だけではスポーク長は決まりません。実測ERD、フランジ穴PCD、フランジ間隔またはオフセット、スポーク穴の形状、選択したトポロジーが必要です。ERDとPCDはいずれも半径ではなく直径で、単位はmmです。</p><p>同じハブとリムの実測寸法を使っても、16Hと20Hの0Xでは穴角度の配置が異なるため、幾何学的な計算結果が変わることがあります。このページが示すのは穴の対応関係のみです。注文前に実寸を使ってスポーク長計算機で確認してください。</p>$faq$, 110),
    ('ja', 'G3の2:1組みと均等な2:1組みはどう違いますか？', $faq$<p>どちらも左右にスポークを2:1で配分しますが、穴のトポロジーは異なります。21HのG3モデルは14/7の配分で、3穴を1組とする7組に配置します。均等な24Hの2:1モデルは均等穴のリム向けの16/8配分で、A-A-Bの穴順に従います。</p><p>別々のトポロジーモデルなので、リム穴の対応やスポークの組み合わせは互換ではありません。名称はこのページで示す配分とマッピングを表すものであり、剛性、効率、張力、組み立て安全性を証明するものではありません。</p>$faq$, 120),
    ('ja', 'ERDとPCDは直径と半径のどちらで入力しますか？', $faq$<p>ERDとPCDはどちらも実測した直径をmmで入力してください。ERDはニップル座面の基準で測る有効リム直径、PCDはフランジ穴円の直径です。入力前に2で割らないでください。半径を明示的に使う式は内部で換算できますが、このページとAPIの測定仕様は直径mmです。</p>$faq$, 130),
    ('ja', '表示された投影角度からホイールの剛性やスポーク張力が分かりますか？', $faq$<p>いいえ。投影値は選択したトポロジーと表示上の幾何形状を表します。剛性、効率、スポーク張力、疲労寿命、クリアランス、組み立て安全性の実測値ではありません。これらの評価には実際の部品寸法、材料特性、組み立て工程と、適切な測定または技術検証が必要です。</p>$faq$, 140),

    ('ko', '16홀 및 20홀 0X 패턴의 스포크 길이는 같은가요?', $faq$<p>홀 수만으로 스포크 길이를 결정할 수 없습니다. 실측 ERD, 플랜지 홀 PCD, 플랜지 간 거리 또는 오프셋, 스포크 홀 형상, 선택한 토폴로지가 필요합니다. ERD와 PCD는 반지름이 아니라 직경이며 단위는 mm입니다.</p><p>같은 허브와 림 실측값을 사용해도 16H와 20H 0X 패턴은 홀 각도 분포가 달라 기하학적 결과가 달라질 수 있습니다. 이 페이지는 홀 매핑만 보여 줍니다. 스포크를 주문하기 전에 실제 치수를 스포크 길이 계산기에 입력해 확인하세요.</p>$faq$, 110),
    ('ko', 'G3 2:1 패턴은 균등한 2:1 패턴과 어떻게 다른가요?', $faq$<p>두 패턴 모두 양쪽 스포크를 2:1로 배분하지만 홀 토폴로지는 다릅니다. 21H G3 모델은 14/7 배분이며 세 홀씩 일곱 그룹으로 구성됩니다. 균등한 24H 2:1 모델은 홀 간격이 균일한 림용 16/8 배분이며 A-A-B 홀 순서를 따릅니다.</p><p>서로 다른 토폴로지 모델이므로 림 홀 매핑과 스포크 짝은 서로 바꿔 쓸 수 없습니다. 이름은 이 페이지의 배분과 매핑을 설명할 뿐, 강성, 효율, 장력 또는 조립 안전성을 입증하지 않습니다.</p>$faq$, 120),
    ('ko', 'ERD와 PCD는 직경과 반지름 중 어떤 값으로 입력하나요?', $faq$<p>ERD와 PCD는 모두 실측 직경을 mm 단위로 입력하세요. ERD는 니플 시트 기준의 유효 림 직경이고, PCD는 플랜지 홀 원의 직경입니다. 입력하기 전에 2로 나누지 마세요. 반지름을 명시적으로 사용하는 공식은 내부에서 변환할 수 있지만 페이지와 API의 측정 기준은 직경 mm입니다.</p>$faq$, 130),
    ('ko', '표시된 투영 각도로 휠 강성이나 스포크 장력을 입증할 수 있나요?', $faq$<p>아니요. 투영값은 선택한 토폴로지와 표시 기하를 설명합니다. 실측 강성, 효율, 스포크 장력, 피로 수명, 간격 또는 조립 안전성 값이 아닙니다. 이를 평가하려면 실제 부품 치수, 재료 특성, 조립 공정과 적절한 측정 또는 엔지니어링 검증이 필요합니다.</p>$faq$, 140),

    ('it', 'Le lunghezze dei raggi sono uguali nei pattern 0X da 16 e 20 fori?', $faq$<p>Il solo numero di fori non determina la lunghezza dei raggi. Il calcolo richiede ERD misurato, PCD dei fori delle flange, distanza o offset delle flange, geometria dei fori dei raggi e topologia selezionata. ERD e PCD sono diametri in mm, non raggi.</p><p>A parità di misure reali di mozzo e cerchio, i pattern 0X da 16H e 20H distribuiscono diversamente gli angoli dei fori, quindi il risultato geometrico può cambiare. Questa pagina mostra solo la mappatura dei fori. Prima di ordinare, usa il calcolatore della lunghezza dei raggi con le misure effettive.</p>$faq$, 110),
    ('it', 'In cosa differisce un pattern G3 2:1 da un pattern 2:1 uniforme?', $faq$<p>Entrambi distribuiscono i raggi tra i due lati con rapporto 2:1, ma la topologia dei fori è diversa. Il modello G3 da 21H usa una disposizione 14/7 raggruppata in sette unità da tre fori. Il modello 2:1 uniforme da 24H usa una disposizione 16/8 per un cerchio con fori equidistanti e segue la sequenza A-A-B.</p><p>Sono modelli topologici separati, quindi la mappatura dei fori del cerchio e l’abbinamento dei raggi non sono intercambiabili. Le etichette descrivono la distribuzione e la mappatura mostrate qui; da sole non dimostrano rigidità, efficienza, tensione o sicurezza dell’assemblaggio.</p>$faq$, 120),
    ('it', 'ERD e PCD vanno inseriti come diametri o come raggi?', $faq$<p>Inserisci sia ERD sia PCD come diametri misurati in mm. ERD è il diametro effettivo del cerchio alla sede del nipplo; PCD è il diametro del cerchio dei fori della flangia. Non dividere nessuno dei due valori per due prima dell’inserimento. Una formula che usa esplicitamente un raggio può convertire il valore al suo interno, ma la convenzione di misura della pagina e dell’API resta il diametro in mm.</p>$faq$, 130),
    ('it', 'Gli angoli di proiezione mostrati dimostrano la rigidità della ruota o la tensione dei raggi?', $faq$<p>No. I valori di proiezione descrivono la topologia selezionata e la sua geometria visualizzata. Non misurano rigidità, efficienza, tensione dei raggi, durata a fatica, spazio libero o sicurezza dell’assemblaggio. Queste valutazioni richiedono dimensioni reali dei componenti, proprietà dei materiali, procedura di montaggio e misure o verifiche tecniche adeguate.</p>$faq$, 140),

    ('pt', 'Os comprimentos dos raios são iguais nos padrões 0X de 16 e 20 furos?', $faq$<p>A quantidade de furos, sozinha, não determina o comprimento dos raios. O cálculo precisa do ERD medido, do PCD dos furos dos flanges, da distância ou do deslocamento dos flanges, da geometria dos furos e da topologia selecionada. ERD e PCD são diâmetros em mm, não raios.</p><p>Com as mesmas medidas reais do cubo e do aro, os padrões 0X de 16H e 20H distribuem os ângulos dos furos de modo diferente, então o resultado geométrico pode mudar. Esta página mostra apenas o mapeamento dos furos. Use a calculadora de comprimento de raios com as medidas reais antes de fazer o pedido.</p>$faq$, 110),
    ('pt', 'Qual é a diferença entre um padrão G3 2:1 e um padrão 2:1 uniforme?', $faq$<p>Ambos distribuem os raios na proporção 2:1 entre os lados, mas a topologia dos furos é diferente. O modelo G3 de 21H organiza 14/7 furos em sete grupos de três. O modelo 2:1 uniforme de 24H organiza 16/8 furos para um aro com furos uniformes e segue a sequência A-A-B.</p><p>São modelos topológicos diferentes, portanto o mapeamento dos furos do aro e o pareamento dos raios não são intercambiáveis. Os nomes descrevem a distribuição e o mapeamento mostrados aqui; por si só, não comprovam rigidez, eficiência, tensão nem segurança da montagem.</p>$faq$, 120),
    ('pt', 'ERD e PCD devem ser informados como diâmetros ou raios?', $faq$<p>Informe ERD e PCD como diâmetros medidos em mm. ERD é o diâmetro efetivo do aro na referência do assento do niple; PCD é o diâmetro do círculo de furos do flange. Não divida nenhum dos valores por dois antes de inseri-los. Uma fórmula que use explicitamente um raio pode fazer essa conversão internamente, mas a convenção de medida da página e da API continua sendo diâmetro em mm.</p>$faq$, 130),
    ('pt', 'Os ângulos de projeção exibidos comprovam a rigidez da roda ou a tensão dos raios?', $faq$<p>Não. Os valores de projeção descrevem a topologia selecionada e sua geometria de visualização. Eles não medem rigidez, eficiência, tensão dos raios, vida em fadiga, folga ou segurança da montagem. Essas avaliações exigem dimensões reais dos componentes, propriedades dos materiais, processo de montagem e medições ou validação técnica adequadas.</p>$faq$, 140),

    ('ru', 'Одинакова ли длина спиц для схем 0X на 16 и 20 отверстий?', $faq$<p>По одному числу отверстий длину спиц определить нельзя. Для расчёта нужны измеренный ERD, PCD отверстий фланцев, расстояние или смещение фланцев, геометрия отверстий под спицы и выбранная топология. ERD и PCD — диаметры в мм, а не радиусы.</p><p>Даже при одинаковых измерениях втулки и обода схемы 0X на 16H и 20H по-разному распределяют углы отверстий, поэтому геометрический результат может отличаться. На этой странице показано только соответствие отверстий. Перед заказом рассчитайте длину по фактическим размерам с помощью калькулятора спиц.</p>$faq$, 110),
    ('ru', 'Чем схема G3 2:1 отличается от равномерной схемы 2:1?', $faq$<p>В обеих схемах спицы распределяются между сторонами в отношении 2:1, но топология отверстий различается. Модель G3 на 21H использует распределение 14/7, объединённое в семь групп по три отверстия. Равномерная модель 2:1 на 24H использует распределение 16/8 для обода с равномерными отверстиями и последовательность A-A-B.</p><p>Это разные топологические модели, поэтому соответствие отверстий обода и пары спиц нельзя взаимозаменять. Обозначения описывают показанное здесь распределение и схему; сами по себе они не доказывают жёсткость, эффективность, натяжение или безопасность сборки.</p>$faq$, 120),
    ('ru', 'ERD и PCD вводятся как диаметры или радиусы?', $faq$<p>Вводите ERD и PCD как измеренные диаметры в мм. ERD — эффективный диаметр обода по опорной точке посадочного места ниппеля, а PCD — диаметр окружности отверстий фланца. Не делите значения на два перед вводом. Формула, которой явно нужен радиус, может выполнить преобразование внутри расчёта, но соглашение страницы и API — диаметр в мм.</p>$faq$, 130),
    ('ru', 'Доказывают ли показанные углы проекции жёсткость колеса или натяжение спиц?', $faq$<p>Нет. Значения проекции описывают выбранную топологию и её геометрию на экране. Это не измерения жёсткости, эффективности, натяжения спиц, усталостного ресурса, зазоров или безопасности сборки. Для таких выводов нужны фактические размеры компонентов, свойства материалов, процесс сборки и соответствующие измерения или инженерная проверка.</p>$faq$, 140),

    ('ar', 'هل تتساوى أطوال الأسلاك في نمطي 0X ذي 16 و20 ثقبًا؟', $faq$<p>لا يكفي عدد الثقوب وحده لتحديد طول السلك. يحتاج الحساب إلى ERD المقاس وPCD لثقوب الحواف والمسافة أو الإزاحة بين الحواف وهندسة ثقوب الأسلاك والطوبولوجيا المحددة. ERD وPCD قطران بوحدة مم وليسا نصفَي قطر.</p><p>حتى مع ثبات قياسات المحور والجنط، يوزع نمطا 0X ذوا 16H و20H زوايا الثقوب بشكل مختلف، لذا قد تختلف النتيجة الهندسية. تعرض هذه الصفحة مطابقة الثقوب فقط. استخدم حاسبة طول الأسلاك مع القياسات الفعلية قبل الطلب.</p>$faq$, 110),
    ('ar', 'ما الفرق بين نمط G3 بنسبة 2:1 ونمط 2:1 منتظم؟', $faq$<p>يوزع كلا النمطين الأسلاك بين الجانبين بنسبة 2:1، لكن طوبولوجيا الثقوب مختلفة. يستخدم نموذج G3 ذي 21H توزيعًا 14/7 ضمن سبع مجموعات من ثلاثة ثقوب. أما نموذج 2:1 المنتظم ذي 24H فيستخدم توزيعًا 16/8 لجنط ذي ثقوب منتظمة ويتبع تسلسل الثقوب A-A-B.</p><p>هما نموذجان طوبولوجيان منفصلان؛ لذلك لا يمكن تبديل مطابقة ثقوب الجنط وأزواج الأسلاك بينهما. تصف التسميات التوزيع والمطابقة المعروضين هنا، ولا تثبت وحدها الصلابة أو الكفاءة أو الشد أو سلامة التجميع.</p>$faq$, 120),
    ('ar', 'هل يُدخل ERD وPCD كقطرين أم كنصفي قطر؟', $faq$<p>أدخل ERD وPCD كقطرين مقاسين بوحدة مم. ERD هو القطر الفعلي للجنط عند مرجع مقعد الحلمة، وPCD قطر دائرة ثقوب الحافة. لا تقسّم أيًا منهما على اثنين قبل الإدخال. يمكن لصيغة تستخدم نصف القطر صراحة أن تجري التحويل داخليًا، لكن معيار القياس في الصفحة وAPI هو القطر بالملليمتر.</p>$faq$, 130),
    ('ar', 'هل تثبت زوايا الإسقاط المعروضة صلابة العجلة أو شد الأسلاك؟', $faq$<p>لا. تصف قيم الإسقاط الطوبولوجيا المحددة وهندسة عرضها. وهي ليست قياسًا للصلابة أو الكفاءة أو شد الأسلاك أو عمر الكلال أو الخلوص أو سلامة التجميع. تتطلب هذه التقييمات أبعاد المكونات الفعلية وخصائص المواد وعملية التجميع وقياسات مناسبة أو تحققًا هندسيًا.</p>$faq$, 140),

    ('nl', 'Zijn de spaaklengtes voor 16-gaats- en 20-gaats-0X-patronen gelijk?', $faq$<p>Het aantal gaten alleen bepaalt de spaaklengte niet. De berekening vereist de gemeten ERD, de PCD van de flensgaten, flensafstand of -offset, de geometrie van de spaakgaten en de gekozen topologie. ERD en PCD zijn diameters in mm, geen radii.</p><p>Bij dezelfde gemeten naaf- en velgmaten verdelen 16H- en 20H-0X-patronen de gat-hoeken verschillend, waardoor de geometrische uitkomst kan verschillen. Deze pagina toont alleen de mapping van de gaten. Gebruik vóór bestelling de spaaklengtecalculator met de werkelijke maten.</p>$faq$, 110),
    ('nl', 'Wat is het verschil tussen een G3 2:1-patroon en een gelijkmatig 2:1-patroon?', $faq$<p>Beide patronen verdelen de spaken 2:1 over de twee zijden, maar de gatentopologie verschilt. Het 21H-G3-model gebruikt een verdeling van 14/7 in zeven groepen van drie gaten. Het gelijkmatige 24H-2:1-model gebruikt 16/8 voor een velg met gelijkmatig verdeelde gaten en volgt de A-A-B-gatvolgorde.</p><p>Het zijn aparte topologiemodellen. De mapping van velggaten en de spaakparen zijn daarom niet uitwisselbaar. De labels beschrijven de hier getoonde verdeling en mapping en bewijzen op zichzelf geen stijfheid, efficiëntie, spanning of veilige opbouw.</p>$faq$, 120),
    ('nl', 'Voer ik ERD en PCD in als diameters of als stralen?', $faq$<p>Voer ERD en PCD beide in als gemeten diameters in mm. ERD is de effectieve velgdiameter bij de referentie van de nippelzitting; PCD is de diameter van de flensgatcirkel. Deel geen van beide waarden vóór invoer door twee. Een formule die expliciet een straal gebruikt kan intern omrekenen, maar de meetconventie van de pagina en API blijft diameter in mm.</p>$faq$, 130),
    ('nl', 'Bewijzen de weergegeven projectiehoeken de stijfheid van het wiel of de spaakspanning?', $faq$<p>Nee. De projectiewaarden beschrijven de geselecteerde topologie en de weergavegeometrie. Ze meten geen stijfheid, efficiëntie, spaakspanning, vermoeiingslevensduur, ruimte of montageveiligheid. Daarvoor zijn de werkelijke componentmaten, materiaaleigenschappen, het montageproces en passende metingen of technische validatie nodig.</p>$faq$, 140),

    ('tr', '16 ve 20 delikli 0X örüm düzenlerinde tel uzunlukları aynı mıdır?', $faq$<p>Tel uzunluğunu yalnızca delik sayısı belirlemez. Hesaplama için ölçülmüş ERD, flanş deliklerinin PCD değeri, flanş aralığı veya ofseti, tel deliği geometrisi ve seçilen topoloji gerekir. ERD ve PCD yarıçap değil, mm cinsinden çaptır.</p><p>Göbek ve jant ölçüleri aynı olsa bile 16H ve 20H 0X düzenleri delik açılarını farklı dağıtır; bu nedenle geometrik sonuç değişebilir. Bu sayfa yalnızca delik eşleşmesini gösterir. Sipariş vermeden önce gerçek ölçülerle tel uzunluğu hesaplayıcısını kullanın.</p>$faq$, 110),
    ('tr', 'G3 2:1 düzeni ile eşit dağılımlı 2:1 düzeni arasındaki fark nedir?', $faq$<p>Her iki düzen de telleri iki taraf arasında 2:1 oranında dağıtır, ancak delik topolojileri farklıdır. 21H G3 modeli, yedi adet üçlü grup hâlinde 14/7 düzenini kullanır. Eşit dağılımlı 24H 2:1 modeli, delikleri eşit aralıklı bir jant için 16/8 düzenini kullanır ve A-A-B delik sırasını izler.</p><p>Bunlar ayrı topoloji modelleridir; jant deliği eşlemesi ve tel çiftleri birbirinin yerine kullanılamaz. Adlar burada gösterilen dağılım ve eşlemeyi açıklar; tek başına rijitlik, verimlilik, gerilim veya güvenli montaj sonucu kanıtlamaz.</p>$faq$, 120),
    ('tr', 'ERD ve PCD çap olarak mı yoksa yarıçap olarak mı girilir?', $faq$<p>ERD ve PCD değerlerini ölçülmüş çap olarak mm cinsinden girin. ERD, nipel yatağı referansındaki etkin jant çapıdır; PCD ise flanş delik dairesinin çapıdır. Girmeden önce ikisini de ikiye bölmeyin. Yarıçapı açıkça kullanan bir formül bu dönüşümü kendi içinde yapabilir, ancak sayfanın ve API’nin ölçüm standardı mm cinsinden çaptır.</p>$faq$, 130),
    ('tr', 'Gösterilen izdüşüm açıları tekerlek rijitliğini veya tel gerginliğini kanıtlar mı?', $faq$<p>Hayır. İzdüşüm değerleri seçilen topolojiyi ve ekranda gösterilen geometrisini açıklar. Ölçülmüş rijitlik, verimlilik, tel gerginliği, yorulma ömrü, boşluk veya montaj güvenliği sonucu değildir. Bunları değerlendirmek için gerçek parça ölçüleri, malzeme özellikleri, montaj süreci ve uygun ölçümler veya mühendislik doğrulaması gerekir.</p>$faq$, 140),

    ('id', 'Apakah panjang jari-jari untuk pola 0X 16 lubang dan 20 lubang sama?', $faq$<p>Jumlah lubang saja tidak menentukan panjang jari-jari. Perhitungan memerlukan ERD terukur, PCD lubang flange, jarak atau offset flange, geometri lubang jari-jari, dan topologi yang dipilih. ERD dan PCD adalah diameter dalam mm, bukan radius.</p><p>Dengan ukuran hub dan pelek terukur yang sama, pola 0X 16H dan 20H memiliki distribusi sudut lubang berbeda, sehingga hasil geometrinya dapat berbeda. Halaman ini hanya menampilkan pemetaan lubang. Gunakan kalkulator panjang jari-jari dengan ukuran sebenarnya sebelum memesan.</p>$faq$, 110),
    ('id', 'Apa perbedaan pola G3 2:1 dengan pola 2:1 yang seragam?', $faq$<p>Keduanya membagi jari-jari dengan rasio 2:1 di antara kedua sisi, tetapi topologi lubangnya berbeda. Model G3 21H menggunakan susunan 14/7 yang dikelompokkan menjadi tujuh unit berisi tiga lubang. Model 2:1 seragam 24H menggunakan susunan 16/8 untuk pelek dengan lubang berjarak seragam dan mengikuti urutan lubang A-A-B.</p><p>Keduanya adalah model topologi terpisah, sehingga pemetaan lubang pelek dan pasangan jari-jari tidak dapat saling ditukar. Label tersebut menjelaskan distribusi dan pemetaan yang ditampilkan di sini; label saja tidak membuktikan kekakuan, efisiensi, tegangan, atau keamanan perakitan.</p>$faq$, 120),
    ('id', 'Apakah ERD dan PCD dimasukkan sebagai diameter atau radius?', $faq$<p>Masukkan ERD dan PCD sebagai diameter terukur dalam mm. ERD adalah diameter efektif pelek pada acuan dudukan nipple, sedangkan PCD adalah diameter lingkaran lubang flange. Jangan membagi keduanya dengan dua sebelum dimasukkan. Rumus yang secara eksplisit memakai radius dapat melakukan konversi di dalamnya, tetapi standar pengukuran halaman dan API tetap diameter dalam mm.</p>$faq$, 130),
    ('id', 'Apakah sudut proyeksi yang ditampilkan membuktikan kekakuan roda atau tegangan jari-jari?', $faq$<p>Tidak. Nilai proyeksi menjelaskan topologi yang dipilih dan geometri tampilannya. Nilai tersebut bukan pengukuran kekakuan, efisiensi, tegangan jari-jari, umur lelah, jarak bebas, atau keselamatan perakitan. Penilaian tersebut membutuhkan ukuran komponen sebenarnya, sifat material, proses perakitan, serta pengukuran atau validasi teknis yang sesuai.</p>$faq$, 140),

    ('th', 'ความยาวซี่ลวดของรูปแบบ 0X แบบ 16 รูและ 20 รูเท่ากันหรือไม่?', $faq$<p>จำนวนรูเพียงอย่างเดียวไม่สามารถกำหนดความยาวซี่ลวดได้ การคำนวณต้องใช้ ERD ที่วัดจริง PCD ของรูหน้าแปลน ระยะห่างหรือออฟเซ็ตของหน้าแปลน รูปทรงรูซี่ลวด และโทโพโลยีที่เลือก ERD และ PCD เป็นเส้นผ่านศูนย์กลางหน่วย mm ไม่ใช่รัศมี</p><p>แม้ใช้ขนาดดุมและขอบล้อที่วัดจริงชุดเดียวกัน รูปแบบ 0X แบบ 16H และ 20H จะกระจายมุมรูต่างกัน ผลทางเรขาคณิตจึงอาจต่างกัน หน้านี้แสดงเฉพาะการจับคู่รู ก่อนสั่งซี่ลวดให้ใช้เครื่องคำนวณความยาวซี่ลวดกับขนาดจริง</p>$faq$, 110),
    ('th', 'รูปแบบ G3 2:1 ต่างจากรูปแบบ 2:1 ที่กระจายเท่า ๆ กันอย่างไร?', $faq$<p>ทั้งสองรูปแบบกระจายซี่ลวดระหว่างสองด้านในอัตรา 2:1 แต่โทโพโลยีของรูต่างกัน แบบ G3 21H จัดสัดส่วน 14/7 เป็นเจ็ดกลุ่ม กลุ่มละสามรู ส่วนแบบ 2:1 ปกติ 24H จัดสัดส่วน 16/8 สำหรับขอบล้อที่มีระยะรูสม่ำเสมอ และเรียงรูตามลำดับ A-A-B</p><p>ทั้งสองเป็นโมเดลโทโพโลยีคนละแบบ จึงใช้การจับคู่รูขอบล้อและการจับคู่ซี่ลวดแทนกันไม่ได้ ชื่อเหล่านี้อธิบายการกระจายและการจับคู่ที่แสดงในหน้านี้ แต่ไม่ได้พิสูจน์ความแข็ง ประสิทธิภาพ แรงตึง หรือความปลอดภัยในการประกอบด้วยตัวมันเอง</p>$faq$, 120),
    ('th', 'ควรกรอก ERD และ PCD เป็นเส้นผ่านศูนย์กลางหรือรัศมี?', $faq$<p>กรอกทั้ง ERD และ PCD เป็นเส้นผ่านศูนย์กลางที่วัดจริง หน่วย mm โดย ERD คือเส้นผ่านศูนย์กลางประสิทธิผลของขอบล้อที่ตำแหน่งอ้างอิงบ่าหัวซี่ ส่วน PCD คือเส้นผ่านศูนย์กลางวงกลมรูหน้าแปลน อย่าหารค่าทั้งสองด้วยสองก่อนกรอก สูตรที่ระบุว่าใช้รัศมีสามารถแปลงค่าภายในได้ แต่มาตรฐานการวัดของหน้าเว็บและ API ยังคงเป็นเส้นผ่านศูนย์กลางหน่วย mm</p>$faq$, 130),
    ('th', 'มุมฉายที่แสดงพิสูจน์ความแข็งของล้อหรือแรงตึงซี่ลวดได้หรือไม่?', $faq$<p>ไม่ได้ ค่าฉายอธิบายโทโพโลยีที่เลือกและเรขาคณิตในการแสดงผล ไม่ใช่ค่าที่วัดความแข็ง ประสิทธิภาพ แรงตึงซี่ลวด อายุความล้า ระยะห่าง หรือความปลอดภัยในการประกอบ การประเมินเหล่านี้ต้องใช้ขนาดชิ้นส่วนจริง คุณสมบัติวัสดุ ขั้นตอนการประกอบ และการวัดหรือการตรวจสอบทางวิศวกรรมที่เหมาะสม</p>$faq$, 140),

    ('sv', 'Är ekrarnas längd densamma för 16- och 20-håls 0X-mönster?', $faq$<p>Antalet hål räcker inte för att avgöra ekrarnas längd. Beräkningen behöver uppmätt ERD, PCD för flänshålen, flänsavstånd eller förskjutning, hålens geometri och vald topologi. ERD och PCD är diametrar i mm, inte radier.</p><p>Med samma uppmätta nav- och fälgmått fördelar 16H- och 20H-0X-mönster hålvinklarna olika, så det geometriska resultatet kan skilja sig. Den här sidan visar bara hålmappningen. Använd ekerräknaren med de faktiska måtten innan du beställer.</p>$faq$, 110),
    ('sv', 'Hur skiljer sig ett G3 2:1-mönster från ett jämnt 2:1-mönster?', $faq$<p>Båda mönstren fördelar ekrarna 2:1 mellan sidorna, men håltopologin skiljer sig. G3-modellen med 21H använder en 14/7-fördelning grupperad i sju enheter med tre hål. Den jämna 24H 2:1-modellen använder 16/8 för en fälg med jämnt fördelade hål och följer hålsekvensen A-A-B.</p><p>Det är separata topologimodeller, så fälghålens mappning och ekrarnas parning kan inte bytas mellan dem. Etiketterna beskriver fördelningen och mappningen som visas här; de bevisar inte i sig styvhet, effektivitet, spänning eller säker montering.</p>$faq$, 120),
    ('sv', 'Matas ERD och PCD in som diametrar eller radier?', $faq$<p>Ange både ERD och PCD som uppmätta diametrar i mm. ERD är fälgens effektiva diameter vid referensen för nippelsätet, och PCD är diametern på flänshålens cirkel. Dela inte något av värdena med två före inmatning. En formel som uttryckligen använder radie kan göra omräkningen internt, men sidans och API:ets måttkonvention är diameter i mm.</p>$faq$, 130),
    ('sv', 'Bevisar de visade projektionsvinklarna hjulstyvhet eller eker­spänning?', $faq$<p>Nej. Projektionsvärdena beskriver den valda topologin och dess visningsgeometri. De mäter inte styvhet, effektivitet, ekerspänning, utmattningslivslängd, frigång eller monteringssäkerhet. Sådana bedömningar kräver faktiska komponentmått, materialegenskaper, monteringsprocess och lämpliga mätningar eller teknisk validering.</p>$faq$, 140),

    ('da', 'Er egerlængden den samme i 16- og 20-hullers 0X-mønstre?', $faq$<p>Antallet af huller alene afgør ikke egerlængden. Beregningen kræver målt ERD, PCD for flangehullerne, flangeafstand eller -offset, hulgeometri og den valgte topologi. ERD og PCD er diametre i mm, ikke radier.</p><p>Med de samme målte nav- og fælgmål fordeler 16H- og 20H-0X-mønstre hulvinklerne forskelligt, så det geometriske resultat kan variere. Denne side viser kun hulmappet. Brug egerlængdeberegneren med de faktiske mål, før du bestiller.</p>$faq$, 110),
    ('da', 'Hvad er forskellen på et G3 2:1-mønster og et jævnt 2:1-mønster?', $faq$<p>Begge mønstre fordeler egerne 2:1 mellem siderne, men hultopologien er forskellig. G3-modellen med 21H har en 14/7-fordeling grupperet i syv enheder med tre huller. Det jævne 24H 2:1-mønster bruger en 16/8-fordeling til en fælg med jævnt fordelte huller og følger hulrækkefølgen A-A-B.</p><p>Det er separate topologimodeller, så fælgens hulmønster og egerparringen kan ikke udskiftes mellem dem. Betegnelserne beskriver den viste fordeling og mapping; de beviser ikke i sig selv stivhed, effektivitet, spænding eller sikker opbygning.</p>$faq$, 120),
    ('da', 'Indtastes ERD og PCD som diametre eller radier?', $faq$<p>Indtast både ERD og PCD som målte diametre i mm. ERD er fælgens effektive diameter ved nippelsædets reference, og PCD er diameteren på flangens hulcirkel. Del ikke værdierne med to før indtastning. En formel, der udtrykkeligt bruger en radius, kan omregne internt, men sidens og API’ets målekonvention er diameter i mm.</p>$faq$, 130),
    ('da', 'Beviser de viste projektionsvinkler hjulstivhed eller egerspænding?', $faq$<p>Nej. Projektionsværdierne beskriver den valgte topologi og dens viste geometri. De måler ikke stivhed, effektivitet, egerspænding, udmattelseslevetid, frigang eller sikker opbygning. Sådanne vurderinger kræver faktiske komponentmål, materialeegenskaber, opbygningsproces og passende målinger eller teknisk validering.</p>$faq$, 140),

    ('fi', 'Ovatko pinnojen pituudet samat 16- ja 20-reikäisissä 0X-kuvioissa?', $faq$<p>Pelkkä reikien määrä ei määritä pinnojen pituutta. Laskenta tarvitsee mitatun ERD:n, laipan reikien PCD:n, laippaetäisyyden tai siirtymän, pinnanreikien geometrian ja valitun topologian. ERD ja PCD ovat halkaisijoita millimetreinä, eivät säteitä.</p><p>Samoilla mitatuilla navan ja vanteen mitoilla 16H- ja 20H-0X-kuviot jakavat reikien kulmat eri tavoin, joten geometrinen tulos voi erota. Tämä sivu näyttää vain reikien kohdistuksen. Käytä pinnanpituuslaskuria todellisilla mitoilla ennen tilaamista.</p>$faq$, 110),
    ('fi', 'Miten G3 2:1 -kuvio eroaa tasaisesta 2:1-kuviosta?', $faq$<p>Molemmat kuviot jakavat pinnat puolille suhteessa 2:1, mutta reikien topologia on erilainen. 21H G3 -mallissa on jako 14/7 seitsemään kolmen reiän ryhmään. Tasainen 24H 2:1 -malli käyttää jakoa 16/8 tasaväliselle vannereikäkuviolle ja noudattaa A-A-B-reikäjärjestystä.</p><p>Kyseessä ovat eri topologiamallit, joten vanteen reikäkohdistusta ja pinnojen pareja ei voi vaihtaa keskenään. Nimitykset kuvaavat tässä esitettyä jakoa ja kohdistusta; ne eivät yksin todista jäykkyyttä, tehokkuutta, jännitystä tai turvallista kiekonrakennusta.</p>$faq$, 120),
    ('fi', 'Syötetäänkö ERD ja PCD halkaisijoina vai säteinä?', $faq$<p>Syötä sekä ERD että PCD mitattuina halkaisijoina millimetreissä. ERD on vanteen tehollinen halkaisija nippelin istukan viitekohdassa, ja PCD on laipan reikien muodostaman ympyrän halkaisija. Älä jaa arvoja kahdella ennen syöttämistä. Säteen nimenomaisesti käyttävä kaava voi tehdä muunnoksen sisäisesti, mutta sivun ja API:n mittauskäytäntö on halkaisija millimetreinä.</p>$faq$, 130),
    ('fi', 'Todistavatko näytetyt projektio­kulmat kiekon jäykkyyden tai pinnojen jännityksen?', $faq$<p>Eivät. Projektioarvot kuvaavat valittua topologiaa ja sen esitysgeometriaa. Ne eivät mittaa jäykkyyttä, tehokkuutta, pinnojen jännitystä, väsymisikää, välyksiä tai kiekonrakennuksen turvallisuutta. Näiden arviointi vaatii todelliset komponenttimitat, materiaalien ominaisuudet, rakennusprosessin sekä asianmukaiset mittaukset tai teknisen varmennuksen.</p>$faq$, 140),

    ('hi', 'क्या 16-होल और 20-होल 0X पैटर्न में स्पोक की लंबाई समान होती है?', $faq$<p>केवल छेदों की संख्या से स्पोक की लंबाई तय नहीं होती। गणना के लिए मापा हुआ ERD, फ्लैंज-छेद PCD, फ्लैंज की दूरी या ऑफसेट, स्पोक-छेद की ज्यामिति और चुनी हुई टोपोलॉजी चाहिए। ERD और PCD mm में व्यास हैं, त्रिज्या नहीं।</p><p>हब और रिम के समान माप होने पर भी 16H और 20H 0X पैटर्न छेदों के कोण अलग तरह से बाँटते हैं, इसलिए ज्यामितीय परिणाम अलग हो सकता है। यह पेज केवल छेदों की मैपिंग दिखाता है। स्पोक मँगाने से पहले वास्तविक माप के साथ स्पोक लंबाई कैलकुलेटर का उपयोग करें।</p>$faq$, 110),
    ('hi', 'G3 2:1 पैटर्न और समान 2:1 पैटर्न में क्या अंतर है?', $faq$<p>दोनों पैटर्न में दोनों तरफ स्पोक 2:1 अनुपात में बाँटे जाते हैं, लेकिन छेदों की टोपोलॉजी अलग होती है। 21H G3 मॉडल 14/7 वितरण को तीन-छेद वाले सात समूहों में रखता है। समान 24H 2:1 मॉडल समान दूरी वाले छेदों के रिम के लिए 16/8 व्यवस्था उपयोग करता है और A-A-B छेद क्रम का पालन करता है।</p><p>ये अलग टोपोलॉजी मॉडल हैं, इसलिए रिम-छेद मैपिंग और स्पोक जोड़ी को एक-दूसरे की जगह नहीं रखा जा सकता। नाम यहाँ दिखाए गए वितरण और मैपिंग का वर्णन करते हैं; वे अपने-आप कठोरता, दक्षता, तनाव या सुरक्षित असेंबली सिद्ध नहीं करते।</p>$faq$, 120),
    ('hi', 'ERD और PCD को व्यास के रूप में दर्ज करना चाहिए या त्रिज्या के रूप में?', $faq$<p>ERD और PCD दोनों को mm में मापे गए व्यास के रूप में दर्ज करें। ERD निप्पल सीट के संदर्भ पर प्रभावी रिम व्यास है और PCD फ्लैंज-छेद वृत्त का व्यास है। दर्ज करने से पहले किसी मान को दो से भाग न दें। त्रिज्या का स्पष्ट उपयोग करने वाला सूत्र रूपांतरण अंदर कर सकता है, लेकिन पेज और API का मापन मानक mm में व्यास है।</p>$faq$, 130),
    ('hi', 'क्या दिखाए गए प्रोजेक्शन कोण पहिए की कठोरता या स्पोक तनाव सिद्ध करते हैं?', $faq$<p>नहीं। प्रोजेक्शन मान चुनी हुई टोपोलॉजी और उसकी दृश्य ज्यामिति बताते हैं। वे मापी हुई कठोरता, दक्षता, स्पोक तनाव, थकान आयु, क्लियरेंस या असेंबली सुरक्षा नहीं हैं। इन बातों के आकलन के लिए वास्तविक पुर्जों के माप, सामग्री के गुण, असेंबली प्रक्रिया और उपयुक्त मापन या इंजीनियरिंग सत्यापन चाहिए।</p>$faq$, 140),

    ('ms', 'Adakah panjang jejari sama untuk corak 0X 16 lubang dan 20 lubang?', $faq$<p>Bilangan lubang sahaja tidak menentukan panjang jejari. Pengiraan memerlukan ERD yang diukur, PCD lubang bebibir, jarak atau ofset bebibir, geometri lubang jejari dan topologi yang dipilih. ERD dan PCD ialah diameter dalam mm, bukannya jejari.</p><p>Dengan ukuran hab dan rim yang sama, corak 0X 16H dan 20H mengagihkan sudut lubang secara berbeza, maka hasil geometri boleh berbeza. Halaman ini hanya menunjukkan pemetaan lubang. Gunakan kalkulator panjang jejari dengan ukuran sebenar sebelum membuat pesanan.</p>$faq$, 110),
    ('ms', 'Apakah perbezaan corak G3 2:1 dengan corak 2:1 seragam?', $faq$<p>Kedua-dua corak mengagihkan jejari antara sisi pada nisbah 2:1, tetapi topologi lubangnya berbeza. Model G3 21H menggunakan susunan 14/7 dalam tujuh kumpulan tiga lubang. Model 2:1 seragam 24H menggunakan susunan 16/8 untuk rim yang mempunyai lubang seragam dan mengikut urutan lubang A-A-B.</p><p>Kedua-duanya model topologi yang berasingan, jadi pemetaan lubang rim dan pasangan jejari tidak boleh saling ditukar. Label tersebut menerangkan pengagihan dan pemetaan yang dipaparkan di sini; label sahaja tidak membuktikan kekakuan, kecekapan, ketegangan atau keselamatan binaan.</p>$faq$, 120),
    ('ms', 'Adakah ERD dan PCD dimasukkan sebagai diameter atau jejari?', $faq$<p>Masukkan ERD dan PCD sebagai diameter yang diukur dalam mm. ERD ialah diameter rim berkesan pada rujukan tempat duduk puting, manakala PCD ialah diameter bulatan lubang bebibir. Jangan bahagi mana-mana nilai dengan dua sebelum memasukkannya. Formula yang menggunakan jejari secara jelas boleh membuat penukaran dalaman, tetapi konvensyen ukuran halaman dan API kekal diameter dalam mm.</p>$faq$, 130),
    ('ms', 'Adakah sudut unjuran yang dipaparkan membuktikan kekakuan roda atau ketegangan jejari?', $faq$<p>Tidak. Nilai unjuran menerangkan topologi yang dipilih dan geometri paparannya. Nilai ini bukan ukuran kekakuan, kecekapan, ketegangan jejari, jangka hayat lesu, kelegaan atau keselamatan binaan. Penilaian tersebut memerlukan ukuran komponen sebenar, sifat bahan, proses binaan serta ukuran atau pengesahan kejuruteraan yang sesuai.</p>$faq$, 140);

CREATE TABLE faq_wheelset_lacing_topology_505_page_metadata (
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
        ('fr', 'FAQ sur la topologie du rayonnage des roues', 'Questions sur la topologie des trous, la répartition des rayons et les mesures ERD/PCD'),
        ('de', 'FAQ zur Speichentopologie von Laufrädern', 'Fragen zu Loch-Topologie, Speichenverteilung und ERD/PCD-Messkonventionen'),
        ('es', 'Preguntas frecuentes sobre la topología del radiado de ruedas', 'Preguntas sobre topología de orificios, distribución de radios y medidas ERD/PCD'),
        ('ja', 'ホイールのスポーク組みトポロジーに関するよくある質問', '穴のトポロジー、スポーク配分、ERD/PCDの測定基準について'),
        ('ko', '휠 스포크 레이싱 토폴로지 FAQ', '홀 토폴로지, 스포크 배분 및 ERD/PCD 측정 기준에 관한 질문'),
        ('it', 'FAQ sulla topologia di raggiatura delle ruote', 'Domande su topologia dei fori, distribuzione dei raggi e convenzioni di misura ERD/PCD'),
        ('pt', 'Perguntas frequentes sobre a topologia do enraiamento de rodas', 'Dúvidas sobre topologia dos furos, distribuição dos raios e convenções de medição ERD/PCD'),
        ('ru', 'Частые вопросы о топологии спицовки колёс', 'Вопросы о топологии отверстий, распределении спиц и измерениях ERD/PCD'),
        ('ar', 'الأسئلة الشائعة حول طوبولوجيا ربط أسلاك العجلات', 'أسئلة حول طوبولوجيا الثقوب وتوزيع الأسلاك ومعايير قياس ERD/PCD'),
        ('nl', 'Veelgestelde vragen over de spaaktopologie van wielen', 'Vragen over gatentopologie, spaakverdeling en ERD/PCD-meetconventies'),
        ('tr', 'Jant örüm topolojisi hakkında sık sorulan sorular', 'Delik topolojisi, tel dağılımı ve ERD/PCD ölçüm kuralları hakkında sorular'),
        ('id', 'FAQ topologi penyilangan jari-jari roda', 'Pertanyaan tentang topologi lubang, distribusi jari-jari, dan konvensi pengukuran ERD/PCD'),
        ('th', 'คำถามที่พบบ่อยเกี่ยวกับโทโพโลยีการขึ้นซี่ล้อ', 'คำถามเกี่ยวกับโทโพโลยีรู การกระจายซี่ลวด และเกณฑ์การวัด ERD/PCD'),
        ('sv', 'Vanliga frågor om hjulens ekertopologi', 'Frågor om håltopologi, ekerfördelning och ERD/PCD-mätkonventioner'),
        ('da', 'Ofte stillede spørgsmål om hjulenes eger-topologi', 'Spørgsmål om hultopologi, egerfordeling og ERD/PCD-målekonventioner'),
        ('fi', 'Usein kysyttyä kiekon pinnauksen topologiasta', 'Kysymyksiä reikien topologiasta, pinnojen jaosta sekä ERD/PCD-mittauskäytännöistä'),
        ('hi', 'व्हील स्पोक लेसिंग टोपोलॉजी से जुड़े सामान्य प्रश्न', 'छेदों की टोपोलॉजी, स्पोक वितरण और ERD/PCD मापन मानकों से जुड़े प्रश्न'),
        ('ms', 'Soalan lazim topologi jejari roda', 'Soalan tentang topologi lubang, agihan jejari dan konvensyen ukuran ERD/PCD')
),
english_page AS (
    SELECT *
    FROM faq_pages
    WHERE page_id = 'resources-wheelset-lacing-topology'
      AND locale = 'en'
      AND deleted_at IS NULL
),
inserted_pages AS (
    INSERT INTO faq_pages (
        page_id,
        route_path,
        route_key,
        manifest_version,
        route_status,
        last_seen_at,
        domain,
        locale,
        title,
        subtitle,
        sort_order,
        status,
        created_at,
        updated_at
    )
    SELECT
        english_page.page_id,
        english_page.route_path,
        english_page.route_key,
        english_page.manifest_version,
        english_page.route_status,
        english_page.last_seen_at,
        english_page.domain,
        localized_page_metadata.locale,
        localized_page_metadata.title,
        localized_page_metadata.subtitle,
        english_page.sort_order,
        english_page.status,
        NOW(),
        NOW()
    FROM localized_page_metadata
    CROSS JOIN english_page
    WHERE NOT EXISTS (
        SELECT 1
        FROM faq_pages existing
        WHERE existing.page_id = english_page.page_id
          AND existing.locale = localized_page_metadata.locale
    )
    RETURNING id
)
INSERT INTO faq_wheelset_lacing_topology_505_added_pages (id)
SELECT id FROM inserted_pages;

WITH localized_page_metadata(locale, title, subtitle) AS (
    VALUES
        ('fr', 'FAQ sur la topologie du rayonnage des roues', 'Questions sur la topologie des trous, la répartition des rayons et les mesures ERD/PCD'),
        ('de', 'FAQ zur Speichentopologie von Laufrädern', 'Fragen zu Loch-Topologie, Speichenverteilung und ERD/PCD-Messkonventionen'),
        ('es', 'Preguntas frecuentes sobre la topología del radiado de ruedas', 'Preguntas sobre topología de orificios, distribución de radios y medidas ERD/PCD'),
        ('ja', 'ホイールのスポーク組みトポロジーに関するよくある質問', '穴のトポロジー、スポーク配分、ERD/PCDの測定基準について'),
        ('ko', '휠 스포크 레이싱 토폴로지 FAQ', '홀 토폴로지, 스포크 배분 및 ERD/PCD 측정 기준에 관한 질문'),
        ('it', 'FAQ sulla topologia di raggiatura delle ruote', 'Domande su topologia dei fori, distribuzione dei raggi e convenzioni di misura ERD/PCD'),
        ('pt', 'Perguntas frequentes sobre a topologia do enraiamento de rodas', 'Dúvidas sobre topologia dos furos, distribuição dos raios e convenções de medição ERD/PCD'),
        ('ru', 'Частые вопросы о топологии спицовки колёс', 'Вопросы о топологии отверстий, распределении спиц и измерениях ERD/PCD'),
        ('ar', 'الأسئلة الشائعة حول طوبولوجيا ربط أسلاك العجلات', 'أسئلة حول طوبولوجيا الثقوب وتوزيع الأسلاك ومعايير قياس ERD/PCD'),
        ('nl', 'Veelgestelde vragen over de spaaktopologie van wielen', 'Vragen over gatentopologie, spaakverdeling en ERD/PCD-meetconventies'),
        ('tr', 'Jant örüm topolojisi hakkında sık sorulan sorular', 'Delik topolojisi, tel dağılımı ve ERD/PCD ölçüm kuralları hakkında sorular'),
        ('id', 'FAQ topologi penyilangan jari-jari roda', 'Pertanyaan tentang topologi lubang, distribusi jari-jari, dan konvensi pengukuran ERD/PCD'),
        ('th', 'คำถามที่พบบ่อยเกี่ยวกับโทโพโลยีการขึ้นซี่ล้อ', 'คำถามเกี่ยวกับโทโพโลยีรู การกระจายซี่ลวด และเกณฑ์การวัด ERD/PCD'),
        ('sv', 'Vanliga frågor om hjulens ekertopologi', 'Frågor om håltopologi, ekerfördelning och ERD/PCD-mätkonventioner'),
        ('da', 'Ofte stillede spørgsmål om hjulenes eger-topologi', 'Spørgsmål om hultopologi, egerfordeling og ERD/PCD-målekonventioner'),
        ('fi', 'Usein kysyttyä kiekon pinnauksen topologiasta', 'Kysymyksiä reikien topologiasta, pinnojen jaosta sekä ERD/PCD-mittauskäytännöistä'),
        ('hi', 'व्हील स्पोक लेसिंग टोपोलॉजी से जुड़े सामान्य प्रश्न', 'छेदों की टोपोलॉजी, स्पोक वितरण और ERD/PCD मापन मानकों से जुड़े प्रश्न'),
        ('ms', 'Soalan lazim topologi jejari roda', 'Soalan tentang topologi lubang, agihan jejari dan konvensyen ukuran ERD/PCD')
),
english_page AS (
    SELECT *
    FROM faq_pages
    WHERE page_id = 'resources-wheelset-lacing-topology'
      AND locale = 'en'
      AND deleted_at IS NULL
)
INSERT INTO faq_wheelset_lacing_topology_505_page_metadata (
    page_id,
    locale,
    original_title,
    original_subtitle,
    translated_title,
    translated_subtitle
)
SELECT
    page.page_id,
    page.locale,
    page.title,
    page.subtitle,
    localized_page_metadata.title,
    localized_page_metadata.subtitle
FROM localized_page_metadata
JOIN faq_pages page
  ON page.page_id = 'resources-wheelset-lacing-topology'
 AND page.locale = localized_page_metadata.locale
 AND page.deleted_at IS NULL
CROSS JOIN english_page
WHERE page.id NOT IN (SELECT id FROM faq_wheelset_lacing_topology_505_added_pages)
  AND page.title = english_page.title
  AND page.subtitle = english_page.subtitle;

UPDATE faq_pages page
SET title = localized.translated_title,
    subtitle = localized.translated_subtitle,
    updated_at = NOW()
FROM faq_wheelset_lacing_topology_505_page_metadata localized
WHERE page.page_id = localized.page_id
  AND page.locale = localized.locale;

WITH inserted_faqs AS (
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
        page.page_id,
        translated.locale,
        translated.question,
        translated.answer,
        '',
        '',
        0,
        0,
        'published',
        translated.sort_order,
        NOW(),
        NOW()
    FROM faq_wheelset_lacing_topology_505_translations translated
    JOIN faq_pages page
      ON page.page_id = 'resources-wheelset-lacing-topology'
     AND page.locale = translated.locale
     AND page.deleted_at IS NULL
    WHERE NOT EXISTS (
        SELECT 1
        FROM faqs existing
        WHERE existing.deleted_at IS NULL
          AND existing.page_id = page.page_id
          AND existing.locale = translated.locale
          AND existing."order" = translated.sort_order
    )
    RETURNING id
)
INSERT INTO faq_wheelset_lacing_topology_505_added_faqs (id)
SELECT id FROM inserted_faqs;
