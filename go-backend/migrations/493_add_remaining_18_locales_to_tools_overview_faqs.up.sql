-- Add localized copies of the ten tool-overview FAQs for every storefront locale.
-- Existing FAQ rows are left untouched so administrator edits are preserved.

CREATE TABLE faq_tools_overview_493_added_rows (
    id BIGINT PRIMARY KEY
);

WITH tool_faqs(locale, question, answer, sort_order) AS (
    VALUES
        ('fr', 'Quand utiliser le sélecteur de pneus Schwalbe ?', '<p>Recherchez le modèle et la taille exacts dans le catalogue Schwalbe, puis comparez le nom complet, la carcasse et les spécifications. La présence d’un pneu dans le catalogue ne garantit pas sa compatibilité avec chaque jante, cadre ou fourche.</p>', 10),
        ('fr', 'Comment trouver des rayons de remplacement pour une roue de marque ?', '<p>Recherchez la marque, le modèle et la génération exacts, puis vérifiez la longueur et le côté de chaque rayon ainsi que le montage. Si la roue exacte ne figure pas dans la base, cette recherche ne confirme pas la longueur d’un rayon sur mesure.</p>', 20),
        ('fr', 'Quelles mesures faut-il pour calculer la longueur des rayons ?', '<p>Préparez l’ERD, les diamètres et déports des flasques, le nombre de trous, le montage, les corrections et les données des écrous. Saisissez séparément les mesures avant et arrière et vérifiez-les sur les composants réels avant de commander.</p>', 30),
        ('fr', 'Que permet de vérifier le simulateur de montage des rayons ?', '<p>Il visualise la correspondance des trous, la direction des rayons et les croisements pour les montages sélectionnés. Il ne vérifie ni les dimensions réelles, ni la tension, ni la longueur des rayons ; confirmez le perçage et les spécifications des composants.</p>', 40),
        ('fr', 'Que m’indique le calculateur dynamique de pression des pneus ?', '<p>Il estime l’effet de la charge, de la pression, de la vitesse et de l’inclinaison sur la surface de contact et les forces en virage selon son modèle. Ce résultat n’est pas une mesure ni une pression sûre recommandée ; respectez les limites du pneu et de la jante.</p>', 50),
        ('fr', 'Comment vérifier la compatibilité entre la largeur d’un pneu et celle d’une jante ?', '<p>Saisissez la largeur réelle du pneu et la largeur de jante demandée, puis comparez la simulation au tableau de compatibilité affiché. Le calcul ne vérifie pas le dégagement du cadre, de la fourche, des freins ou des garde-boue.</p>', 60),
        ('fr', 'Quand utiliser le convertisseur de marquages de dimensions des pneus ?', '<p>Utilisez-le pour rapprocher les formats ETRTO, pouces et français, puis vérifiez la dimension exacte dans le catalogue du fabricant. La conversion seule ne confirme ni la compatibilité avec la jante, ni le dégagement du cadre, ni la largeur réelle du pneu.</p>', 70),
        ('fr', 'Comment choisir une valve de chambre à air pour une jante profonde ?', '<p>Comparez la taille de la chambre, le type de valve, la profondeur de jante et les matériaux demandés par le calculateur. Vérifiez aussi la base de valve et les limites d’une éventuelle rallonge dans les instructions des fabricants.</p>', 80),
        ('fr', 'Comment associer une cassette au bon corps de roue libre ?', '<p>Relevez le modèle de cassette, son nombre de pignons, sa plage et le plus petit pignon, puis comparez l’interface avec le corps de roue libre du moyeu et les entretoises requises. En cas de référence absente ou incertaine, confirmez-la auprès du fabricant.</p>', 90),
        ('fr', 'Que calcule l’outil mécanique d’allongement des rayons en acier inoxydable ?', '<p>Il estime l’allongement axial à partir du matériau, de la section, de la longueur et de la tension saisie. Il ne mesure pas la tension d’une roue montée et ne définit pas de cible ; utilisez une méthode de mesure adaptée et respectez les limites du fabricant.</p>', 100),

        ('de', 'Wann sollte ich den Schwalbe-Reifenauswahl-Assistenten verwenden?', '<p>Suchen Sie im Schwalbe-Katalog nach der genauen Modellreihe und Größe und vergleichen Sie vollständigen Namen, Karkasse und Spezifikationen. Ein Katalogeintrag bestätigt nicht, dass der Reifen zu jeder Felge, jedem Rahmen oder jeder Gabel passt.</p>', 10),
        ('de', 'Wie finde ich Ersatzspeichen für ein Marken-Laufrad?', '<p>Suchen Sie nach exakter Marke, Modell und Generation und prüfen Sie Länge, Laufradseite und Einspeichung jeder Speiche. Ist das genaue Laufrad nicht aufgeführt, bestätigt diese Suche keine Länge für einen individuellen Aufbau.</p>', 20),
        ('de', 'Welche Maße benötige ich für die Speichenlängenberechnung?', '<p>Ermitteln Sie ERD, Flanschdurchmesser und Flanschabstände, Lochzahl, Einspeichmuster, Korrekturen und Nippeldaten. Geben Sie Vorder- und Hinterrad getrennt ein und gleichen Sie alle Maße vor der Bestellung mit den tatsächlichen Bauteilen ab.</p>', 30),
        ('de', 'Was kann ich mit dem Speichenmuster-Simulator prüfen?', '<p>Er zeigt die Zuordnung der Löcher, die Speichenrichtung und die Kreuzungen für das gewählte Muster. Er prüft weder reale Bauteilmaße noch Spannung oder Speichenlänge; vergleichen Sie vor dem Einspeichen die tatsächliche Bohrung und die Bauteilspezifikationen.</p>', 40),
        ('de', 'Was zeigt mir der dynamische Reifendruck-Rechner?', '<p>Das Modell schätzt, wie Last, Druck, Geschwindigkeit und Neigung die Kontaktfläche und Kurvenkräfte beeinflussen. Das Ergebnis ist weder eine Messung noch eine sichere Druckempfehlung; halten Sie die Grenzwerte von Reifen und Felge ein.</p>', 50),
        ('de', 'Wie prüfe ich, ob Reifenbreite und Felgenbreite zusammenpassen?', '<p>Geben Sie die tatsächliche Reifenbreite und die verlangte Felgenbreite ein und vergleichen Sie Simulation und Kompatibilitätstabelle. Der Rechner prüft nicht den Abstand zu Rahmen, Gabel, Bremsen oder Schutzblechen.</p>', 60),
        ('de', 'Wann sollte ich den Reifenkennungs-Konverter verwenden?', '<p>Er ordnet ETRTO-, Zoll- und französische Größenangaben einander zu. Prüfen Sie die genaue Reifengröße anschließend im Herstellerkatalog; die Umrechnung bestätigt weder Felgenkompatibilität noch Rahmenfreiheit oder die tatsächliche Reifenbreite.</p>', 70),
        ('de', 'Wie wähle ich ein Schlauchventil für eine tiefe Felge?', '<p>Vergleichen Sie Schlauchgröße, Ventiltyp, Felgentiefe und die abgefragten Materialangaben. Prüfen Sie außerdem Ventilfuß und Grenzen einer möglichen Verlängerung anhand der Herstellerhinweise.</p>', 80),
        ('de', 'Wie ordne ich einer Kassette den passenden Freilaufkörper zu?', '<p>Notieren Sie Kassettenmodell, Ritzelzahl, Übersetzungsbereich und kleinstes Ritzel und gleichen Sie den Anschluss mit dem Freilaufkörper der Nabe sowie nötigen Distanzringen ab. Bei fehlenden oder unklaren Angaben fragen Sie den Hersteller.</p>', 90),
        ('de', 'Was berechnet das Mechanik-Tool zur Dehnung von Edelstahlspeichen?', '<p>Es schätzt die axiale Dehnung anhand von Material, Querschnitt, Länge und eingegebener Spannung. Es misst weder die Spannung eines aufgebauten Laufrads noch legt es einen Zielwert fest; verwenden Sie eine geeignete Messmethode und beachten Sie die Herstellergrenzen.</p>', 100),

        ('es', '¿Cuándo debo usar el selector de neumáticos Schwalbe?', '<p>Busca en el catálogo Schwalbe el modelo y tamaño exactos, y compara el nombre completo, la carcasa y las especificaciones. Que un neumático aparezca en el catálogo no garantiza que sea compatible con todas las llantas, cuadros o horquillas.</p>', 10),
        ('es', '¿Cómo encuentro radios de repuesto para una rueda de marca?', '<p>Busca la marca, el modelo y la generación exactos, y comprueba la longitud, el lado de la rueda y el patrón de cada radio. Si no aparece la rueda exacta, esta consulta no confirma la longitud para un montaje personalizado.</p>', 20),
        ('es', '¿Qué medidas necesito para calcular la longitud de los radios?', '<p>Prepara el ERD, los diámetros y desplazamientos de las alas, el número de orificios, el patrón, las correcciones y los datos de las cabecillas. Introduce por separado las medidas de cada rueda y verifícalas con los componentes reales antes de pedir radios.</p>', 30),
        ('es', '¿Qué puedo comprobar con el simulador de patrones de radiado?', '<p>Visualiza la correspondencia de los orificios, la dirección de los radios y los cruces del patrón elegido. No comprueba las dimensiones reales, la tensión ni la longitud de los radios; confirma el taladrado y las especificaciones de los componentes.</p>', 40),
        ('es', '¿Qué indica la calculadora dinámica de presión de neumáticos?', '<p>El modelo estima cómo influyen la carga, la presión, la velocidad y la inclinación en el área de contacto y las fuerzas en curva. No es una medición ni recomienda una presión segura; respeta los límites publicados para el neumático y la llanta.</p>', 50),
        ('es', '¿Cómo compruebo si el ancho del neumático es adecuado para el de la llanta?', '<p>Introduce el ancho real del neumático y el ancho de llanta que solicita la herramienta, y compara la simulación con la tabla de compatibilidad. El cálculo no comprueba el espacio libre del cuadro, la horquilla, los frenos ni los guardabarros.</p>', 60),
        ('es', '¿Cuándo debo usar el conversor de medidas de neumáticos?', '<p>Úsalo para relacionar las medidas ETRTO, en pulgadas y francesas, y después confirma la medida exacta en el catálogo del fabricante. La conversión no confirma la compatibilidad con la llanta, el espacio del cuadro ni el ancho real del neumático.</p>', 70),
        ('es', '¿Cómo elijo una válvula para una cámara en una llanta profunda?', '<p>Compara la medida de la cámara, el tipo de válvula, la profundidad de la llanta y los datos de material que solicita la herramienta. Comprueba también la base de la válvula y los límites de cualquier alargador según las instrucciones del fabricante.</p>', 80),
        ('es', '¿Cómo puedo emparejar un cassette con el núcleo correcto?', '<p>Anota el modelo del cassette, el número de piñones, el rango y el piñón más pequeño; compara la interfaz con el núcleo del buje y los separadores necesarios. Si el modelo no aparece o no está claro, confírmalo con el fabricante.</p>', 90),
        ('es', '¿Qué calcula la herramienta mecánica de elongación de radios de acero inoxidable?', '<p>Estima la elongación axial según el material, la sección, la longitud y la tensión introducida. No mide la tensión de una rueda montada ni establece un objetivo; utiliza un método de medición adecuado y respeta los límites del fabricante.</p>', 100),

        ('ja', 'Schwalbeタイヤセレクターはどのようなときに使いますか？', '<p>Schwalbeのカタログで正確なモデルとサイズを検索し、正式なモデル名、ケーシング、仕様を照合します。カタログに掲載されていても、すべてのリム、フレーム、フォークに適合するとは限りません。</p>', 10),
        ('ja', 'ブランドホイールの交換用スポークはどう探せますか？', '<p>ブランド、正確なモデル、世代を検索し、各スポークの長さ、前後左右の位置、組み方を照合してください。該当するホイールが掲載されていない場合、この検索では特注組みの長さを確認できません。</p>', 20),
        ('ja', 'スポーク長の計算にはどの寸法が必要ですか？', '<p>ERD、左右フランジの直径とオフセット、穴数、組み方、補正値、ニップル情報を用意します。前後輪は別々に入力し、注文前に実際の部品の寸法と照合してください。</p>', 30),
        ('ja', 'スポーク組み方シミュレーターでは何を確認できますか？', '<p>選択した組み方について、穴の対応、スポークの向き、交差を表示します。実物の寸法、張力、スポーク長は確認できないため、組み立て前に実際の穴配置と部品仕様を確かめてください。</p>', 40),
        ('ja', '動的タイヤ空気圧計算ツールでは何が分かりますか？', '<p>荷重、空気圧、速度、傾斜角が接地面積とコーナリング力に与える影響をモデルで推定します。実測値や安全な空気圧の推奨ではありません。タイヤとリムのメーカーが示す上限を守ってください。</p>', 50),
        ('ja', 'タイヤ幅とリム幅の適合をどう確認しますか？', '<p>実際のタイヤ幅とツールが指定するリム幅を入力し、シミュレーションを互換性表と照合します。フレーム、フォーク、ブレーキ、泥よけとのすき間は確認しません。</p>', 60),
        ('ja', 'タイヤサイズ表記コンバーターはいつ使いますか？', '<p>ETRTO、インチ、フランス式の表記を対応させ、正確なサイズをメーカーのカタログで確認します。換算だけではリムとの適合、フレームのすき間、実測タイヤ幅は確認できません。</p>', 70),
        ('ja', '深いリムにはどのチューブバルブを選べばよいですか？', '<p>チューブサイズ、バルブ形式、リム深さ、ツールが求める材質情報を照合します。バルブベースと延長バルブの制限もメーカーの説明で確認してください。</p>', 80),
        ('ja', 'カセットに合うフリーハブボディはどう確認しますか？', '<p>カセットの型番、段数、歯数範囲、最小コグを確認し、ハブのフリーハブ規格や必要なスペーサーと照合します。型番が未掲載または不明な場合は、注文前にメーカーへ確認してください。</p>', 90),
        ('ja', 'ステンレススポーク応力緩和の力学ツールは何を計算しますか？', '<p>材質、断面、長さ、入力した張力からスポークの軸方向の伸びを推定します。組み上がったホイールの張力を測定したり目標値を指定したりはしません。適切な測定方法を使い、メーカーの上限を守ってください。</p>', 100),

        ('ko', 'Schwalbe 타이어 선택기는 언제 사용하나요?', '<p>Schwalbe 카탈로그에서 정확한 모델과 크기를 검색한 뒤 전체 모델명, 케이싱, 사양을 비교하세요. 카탈로그에 등록되어 있어도 모든 림, 프레임, 포크와 호환된다는 뜻은 아닙니다.</p>', 10),
        ('ko', '브랜드 휠셋의 교체용 스포크는 어떻게 찾나요?', '<p>정확한 브랜드, 모델, 세대를 검색하고 각 스포크의 길이, 휠 위치와 편성 방식을 확인하세요. 해당 휠셋이 등록되어 있지 않으면 이 조회로 맞춤 빌드의 길이를 확인할 수 없습니다.</p>', 20),
        ('ko', '스포크 길이 계산에 어떤 치수가 필요한가요?', '<p>ERD, 좌우 플랜지 직경과 오프셋, 홀 수, 편성 방식, 보정값, 니플 정보를 준비하세요. 앞바퀴와 뒷바퀴를 각각 입력하고 주문 전에 실제 부품 치수와 대조하세요.</p>', 30),
        ('ko', '스포크 편성 시뮬레이터로 무엇을 확인할 수 있나요?', '<p>선택한 편성의 홀 대응, 스포크 방향과 교차 형태를 시각화합니다. 실제 부품 치수, 장력, 스포크 길이는 검증하지 않으므로 조립 전에 실제 홀 배치와 부품 사양을 확인하세요.</p>', 40),
        ('ko', '동적 타이어 공기압 계산기는 무엇을 알려주나요?', '<p>모델을 통해 하중, 공기압, 속도와 기울기가 접지 면적 및 코너링 힘에 미치는 영향을 추정합니다. 실측값이나 안전 공기압 권장이 아니므로 타이어와 림 제조사의 한계를 따르세요.</p>', 50),
        ('ko', '타이어 폭과 림 폭의 호환성을 어떻게 확인하나요?', '<p>실제 타이어 폭과 도구에서 요구하는 림 폭을 입력하고 시뮬레이션을 호환성 표와 비교하세요. 프레임, 포크, 브레이크, 머드가드 간격은 확인하지 않습니다.</p>', 60),
        ('ko', '타이어 사이즈 표기 변환기는 언제 사용하나요?', '<p>ETRTO, 인치, 프랑스식 표기를 연결해 읽고 제조사 카탈로그에서 정확한 크기를 확인할 때 사용하세요. 변환만으로 림 호환성, 프레임 간격, 실제 타이어 폭이 확인되지는 않습니다.</p>', 70),
        ('ko', '깊은 림에는 어떤 튜브 밸브를 선택해야 하나요?', '<p>튜브 크기, 밸브 종류, 림 깊이와 도구에서 요청하는 재질 정보를 비교하세요. 밸브 베이스와 밸브 연장기의 제한도 제조사 안내에서 확인하세요.</p>', 80),
        ('ko', '카세트에 맞는 프리허브 바디는 어떻게 찾나요?', '<p>카세트 모델, 단수, 기어 범위와 가장 작은 코그를 확인하고 허브의 프리허브 규격 및 필요한 스페이서와 대조하세요. 모델이 없거나 불분명하면 주문 전에 제조사에 확인하세요.</p>', 90),
        ('ko', '스테인리스 스포크 응력 완화 역학 도구는 무엇을 계산하나요?', '<p>재료, 단면, 길이와 입력 장력을 바탕으로 스포크의 축 방향 신장을 추정합니다. 완성된 휠의 장력을 측정하거나 목표 장력을 지정하지 않으므로 적절한 측정법과 제조사 한계를 따르세요.</p>', 100),

        ('it', 'Quando dovrei usare il selettore di pneumatici Schwalbe?', '<p>Cerca nel catalogo Schwalbe il modello e la misura esatti, quindi confronta nome completo, carcassa e specifiche. La presenza nel catalogo non garantisce la compatibilità con ogni cerchio, telaio o forcella.</p>', 10),
        ('it', 'Come trovo i raggi di ricambio per una ruota di marca?', '<p>Cerca marca, modello e generazione esatti, quindi controlla lunghezza, posizione della ruota e schema di ciascun raggio. Se il modello preciso non è elencato, la ricerca non conferma la lunghezza per una ruota assemblata su misura.</p>', 20),
        ('it', 'Quali misure servono per calcolare la lunghezza dei raggi?', '<p>Prepara ERD, diametri e offset delle flange, numero di fori, schema, correzioni e dati dei nippli. Inserisci separatamente le misure delle ruote anteriore e posteriore e verificale sui componenti reali prima dell’ordine.</p>', 30),
        ('it', 'Che cosa posso verificare con il simulatore dello schema di raggiatura?', '<p>Mostra la corrispondenza dei fori, la direzione dei raggi e gli incroci dello schema scelto. Non verifica dimensioni reali, tensione o lunghezza dei raggi; controlla la foratura e le specifiche dei componenti prima di assemblare.</p>', 40),
        ('it', 'Che cosa indica il calcolatore dinamico della pressione degli pneumatici?', '<p>Il modello stima come carico, pressione, velocità e inclinazione influenzano area di contatto e forze in curva. Non è una misurazione né una pressione sicura consigliata; rispetta i limiti di pneumatico e cerchio.</p>', 50),
        ('it', 'Come verifico se la larghezza dello pneumatico è adatta a quella del cerchio?', '<p>Inserisci la larghezza reale dello pneumatico e quella del cerchio richiesta, poi confronta la simulazione con la tabella di compatibilità. Il calcolo non controlla lo spazio rispetto a telaio, forcella, freni o parafanghi.</p>', 60),
        ('it', 'Quando usare il convertitore delle misure degli pneumatici?', '<p>Usalo per confrontare le notazioni ETRTO, in pollici e francesi, poi verifica la misura esatta nel catalogo del produttore. La conversione non conferma compatibilità con il cerchio, spazio nel telaio o larghezza reale.</p>', 70),
        ('it', 'Come scelgo una valvola per una camera d’aria su un cerchio profondo?', '<p>Confronta misura della camera, tipo di valvola, profondità del cerchio e dati sui materiali richiesti. Verifica anche la base della valvola e i limiti di eventuali prolunghe nelle istruzioni del produttore.</p>', 80),
        ('it', 'Come abbino una cassetta al corpo ruota libera corretto?', '<p>Annota modello della cassetta, numero di pignoni, rapporti e pignone più piccolo; confronta l’interfaccia con il corpetto del mozzo e gli eventuali distanziali. Se il modello manca o non è chiaro, chiedi conferma al produttore.</p>', 90),
        ('it', 'Che cosa calcola lo strumento meccanico di allungamento dei raggi in acciaio inox?', '<p>Stima l’allungamento assiale in base a materiale, sezione, lunghezza e tensione inserita. Non misura la tensione di una ruota assemblata né definisce un obiettivo; usa un metodo di misura adeguato e rispetta i limiti del produttore.</p>', 100),

        ('pt', 'Quando devo usar o seletor de pneus Schwalbe?', '<p>Pesquise no catálogo Schwalbe o modelo e o tamanho exatos e compare o nome completo, a carcaça e as especificações. A presença no catálogo não garante compatibilidade com todos os aros, quadros ou garfos.</p>', 10),
        ('pt', 'Como encontro raios de reposição para um conjunto de rodas de marca?', '<p>Pesquise a marca, o modelo e a geração exatos e confira o comprimento, a posição da roda e a montagem de cada raio. Se o conjunto exato não estiver listado, esta consulta não confirma o comprimento para uma montagem personalizada.</p>', 20),
        ('pt', 'Quais medidas preciso para calcular o comprimento dos raios?', '<p>Prepare o ERD, os diâmetros e deslocamentos dos flanges, o número de furos, a montagem, as correções e os dados dos niples. Informe separadamente as medidas dianteiras e traseiras e confira os componentes reais antes de comprar.</p>', 30),
        ('pt', 'O que posso verificar no simulador de montagem dos raios?', '<p>Ele mostra a correspondência dos furos, a direção dos raios e os cruzamentos da montagem selecionada. Não verifica dimensões reais, tensão ou comprimento dos raios; confirme a furação e as especificações dos componentes antes de montar.</p>', 40),
        ('pt', 'O que a calculadora dinâmica de pressão dos pneus informa?', '<p>O modelo estima como carga, pressão, velocidade e inclinação afetam a área de contato e as forças nas curvas. Não é uma medição nem recomenda uma pressão segura; respeite os limites do pneu e do aro.</p>', 50),
        ('pt', 'Como verifico se a largura do pneu combina com a largura do aro?', '<p>Informe a largura real do pneu e a largura do aro solicitada e compare a simulação com a tabela de compatibilidade. O cálculo não verifica a folga em relação ao quadro, garfo, freios ou para-lamas.</p>', 60),
        ('pt', 'Quando devo usar o conversor de medidas de pneus?', '<p>Use-o para relacionar as marcações ETRTO, em polegadas e francesas; depois confirme a medida exata no catálogo do fabricante. A conversão não confirma compatibilidade com o aro, espaço no quadro nem a largura real do pneu.</p>', 70),
        ('pt', 'Como escolho uma válvula de câmara para um aro profundo?', '<p>Compare o tamanho da câmara, o tipo de válvula, a profundidade do aro e os dados de material solicitados. Confira também a base da válvula e os limites de qualquer extensor nas instruções do fabricante.</p>', 80),
        ('pt', 'Como combinar um cassete com o corpo de roda livre correto?', '<p>Anote o modelo do cassete, número de velocidades, faixa de dentes e menor pinhão; compare a interface com o corpo de roda livre do cubo e os espaçadores necessários. Se o modelo não constar ou houver dúvida, confirme com o fabricante.</p>', 90),
        ('pt', 'O que a ferramenta mecânica de alongamento de raios de aço inoxidável calcula?', '<p>Ela estima o alongamento axial com base no material, na seção, no comprimento e na tensão informada. Não mede a tensão de uma roda montada nem define uma meta; use um método de medição adequado e respeite os limites do fabricante.</p>', 100),

        ('ru', 'Когда использовать подборщик шин Schwalbe?', '<p>Найдите в каталоге Schwalbe точную модель и размер, затем сравните полное название, конструкцию каркаса и характеристики. Наличие в каталоге не гарантирует совместимость с любым ободом, рамой или вилкой.</p>', 10),
        ('ru', 'Как найти запасные спицы для брендового колеса?', '<p>Укажите точные марку, модель и поколение, затем проверьте длину, сторону колеса и схему каждой спицы. Если нужной модели нет в списке, этот поиск не подтверждает длину для индивидуальной сборки.</p>', 20),
        ('ru', 'Какие размеры нужны для расчёта длины спиц?', '<p>Подготовьте ERD, диаметры и смещения фланцев, число отверстий, схему спицовки, поправки и данные ниппелей. Вводите переднее и заднее колёса отдельно и сверьте измерения с реальными деталями до заказа.</p>', 30),
        ('ru', 'Что можно проверить в симуляторе схемы спицовки?', '<p>Он показывает соответствие отверстий, направление спиц и их пересечения для выбранной схемы. Он не проверяет реальные размеры деталей, натяжение или длину спиц; перед сборкой сверьте сверловку и характеристики компонентов.</p>', 40),
        ('ru', 'Что показывает динамический калькулятор давления в шинах?', '<p>Модель оценивает, как нагрузка, давление, скорость и угол наклона влияют на площадь контакта и силы в повороте. Это не измерение и не рекомендация безопасного давления; соблюдайте ограничения шины и обода.</p>', 50),
        ('ru', 'Как проверить совместимость ширины шины и обода?', '<p>Введите фактическую ширину шины и запрошенную ширину обода, затем сравните симуляцию с таблицей совместимости. Расчёт не проверяет зазоры до рамы, вилки, тормозов или крыльев.</p>', 60),
        ('ru', 'Когда использовать конвертер обозначений размера шин?', '<p>Он сопоставляет обозначения ETRTO, дюймовые и французские, после чего точный размер следует проверить в каталоге производителя. Конвертация сама по себе не подтверждает совместимость с ободом, зазоры рамы или фактическую ширину шины.</p>', 70),
        ('ru', 'Как выбрать камеру с подходящим клапаном для глубокого обода?', '<p>Сопоставьте размер камеры, тип клапана, глубину обода и запрошенные сведения о материале. Также проверьте основание клапана и ограничения удлинителя по инструкциям производителей.</p>', 80),
        ('ru', 'Как подобрать кассету к корпусу втулки?', '<p>Уточните модель кассеты, число звёзд, диапазон и размер наименьшей звезды, затем сравните интерфейс с корпусом втулки и необходимыми проставками. Если модели нет в списке или данные неясны, уточните их у производителя.</p>', 90),
        ('ru', 'Что рассчитывает механический инструмент удлинения нержавеющих спиц?', '<p>Он оценивает осевое удлинение по материалу, сечению, длине и заданному натяжению. Инструмент не измеряет натяжение собранного колеса и не задаёт целевое значение; используйте подходящий метод измерения и соблюдайте ограничения производителя.</p>', 100),

        ('ar', 'متى أستخدم أداة اختيار إطارات Schwalbe؟', '<p>ابحث في كتالوج Schwalbe عن الطراز والمقاس الدقيقين، ثم قارن الاسم الكامل وبنية الإطار والمواصفات. ظهور الإطار في الكتالوج لا يضمن توافقه مع كل جنط أو هيكل أو شوكة.</p>', 10),
        ('ar', 'كيف أجد أسلاكًا بديلة لعجلة من علامة تجارية؟', '<p>ابحث عن العلامة والطراز والجيل بدقة، ثم تحقق من طول كل سلك وموضع العجلة وطريقة التركيب. إذا لم يظهر الطراز المطابق، فلا تؤكد هذه الأداة طول سلك لتجميع مخصص.</p>', 20),
        ('ar', 'ما القياسات اللازمة لحساب طول الأسلاك؟', '<p>جهّز ERD وأقطار الحواف الجانبية وإزاحاتها وعدد الثقوب ونمط التركيب والتصحيحات وبيانات الحلمات. أدخل قياسات العجلتين الأمامية والخلفية كلٌّ على حدة، وطابقها مع القطع الفعلية قبل الطلب.</p>', 30),
        ('ar', 'ما الذي يمكنني التحقق منه بمحاكي نمط تركيب الأسلاك؟', '<p>يعرض تطابق الثقوب واتجاه الأسلاك والتقاطعات للنمط المحدد. لا يتحقق من الأبعاد الفعلية أو الشد أو الطول؛ راجع ثقوب الجنط ومواصفات المكونات قبل التجميع.</p>', 40),
        ('ar', 'ماذا تخبرني حاسبة ضغط الإطارات الديناميكية؟', '<p>يقدّر النموذج أثر الحمولة والضغط والسرعة وزاوية الميل في مساحة التلامس وقوى الانعطاف. هذه ليست قياسات فعلية ولا توصية بضغط آمن؛ التزم بالحدود التي تحددها الشركة المصنعة للإطار والجنط.</p>', 50),
        ('ar', 'كيف أتحقق من توافق عرض الإطار مع عرض الجنط؟', '<p>أدخل عرض الإطار الفعلي وعرض الجنط المطلوب، ثم قارن المحاكاة بجدول التوافق. لا يفحص الحساب الخلوص عن الهيكل أو الشوكة أو المكابح أو واقيات الطين.</p>', 60),
        ('ar', 'متى أستخدم محوّل علامات مقاسات الإطارات؟', '<p>استخدمه لمقارنة صيغ ETRTO والبوصة والفرنسية، ثم تحقق من المقاس الدقيق في كتالوج الشركة المصنعة. التحويل وحده لا يؤكد التوافق مع الجنط أو خلوص الهيكل أو العرض الفعلي للإطار.</p>', 70),
        ('ar', 'كيف أختار صمام أنبوب داخلي لجنط عميق؟', '<p>قارن مقاس الأنبوب ونوع الصمام وعمق الجنط وبيانات المادة المطلوبة. تحقق أيضًا من قاعدة الصمام وحدود أي وصلة تمديد وفق تعليمات الشركات المصنعة.</p>', 80),
        ('ar', 'كيف أوائم الكاسيت مع جسم محور حر مناسب؟', '<p>سجّل طراز الكاسيت وعدد التروس ونطاقها وأصغر ترس، ثم قارن الواجهة بجسم المحور الحر والحلقات المطلوبة. إذا لم يظهر الطراز أو كانت البيانات غير واضحة، فتحقق من الشركة المصنعة.</p>', 90),
        ('ar', 'ماذا تحسب أداة استطالة أسلاك الفولاذ المقاوم للصدأ؟', '<p>تقدّر الاستطالة المحورية وفق المادة والمقطع والطول والشد المُدخل. لا تقيس شد عجلة مركّبة ولا تحدد قيمة مستهدفة؛ استخدم طريقة قياس مناسبة والتزم بحدود الشركة المصنعة.</p>', 100),

        ('nl', 'Wanneer gebruik ik de Schwalbe-bandenzoeker?', '<p>Zoek in de Schwalbe-catalogus op het exacte model en de maat en vergelijk de volledige naam, het karkas en de specificaties. Een vermelding in de catalogus garandeert geen geschiktheid voor elke velg, elk frame of elke vork.</p>', 10),
        ('nl', 'Hoe vind ik vervangende spaken voor een merk wielset?', '<p>Zoek op het exacte merk, model en de generatie en controleer per spaak de lengte, wielpositie en spaakpatroon. Staat de exacte wielset er niet bij, dan bevestigt deze zoekopdracht geen lengte voor een maatwerk wiel.</p>', 20),
        ('nl', 'Welke maten heb ik nodig om de spaaklengte te berekenen?', '<p>Verzamel ERD, flensdiameters en afstanden, het aantal gaten, het spaakpatroon, correcties en gegevens van de nippels. Voer voor- en achterwiel apart in en controleer de maten met de echte onderdelen voordat je bestelt.</p>', 30),
        ('nl', 'Wat kan ik controleren met de spaakpatroonsimulator?', '<p>De simulator toont de koppeling van gaten, de richting van spaken en de kruisingen voor het gekozen patroon. Hij controleert geen werkelijke maten, spanning of spaaklengte; controleer de boringen en onderdeelspecificaties voor het bouwen.</p>', 40),
        ('nl', 'Wat vertelt de dynamische bandenspanningscalculator mij?', '<p>Het model schat hoe belasting, druk, snelheid en hellingshoek het contactvlak en de krachten in bochten beïnvloeden. Dit is geen meting of advies voor een veilige druk; volg de limieten van band en velg.</p>', 50),
        ('nl', 'Hoe controleer ik of de bandbreedte bij de velgbreedte past?', '<p>Vul de werkelijke bandbreedte en de gevraagde velgbreedte in en vergelijk de simulatie met de compatibiliteitstabel. De berekening controleert de ruimte bij frame, vork, remmen of spatborden niet.</p>', 60),
        ('nl', 'Wanneer gebruik ik de omzetter voor bandenmaatnotaties?', '<p>Gebruik deze om ETRTO-, inch- en Franse aanduidingen te vergelijken en controleer daarna de exacte maat in de catalogus van de fabrikant. De omzetting bevestigt geen velgcompatibiliteit, framevrijheid of werkelijke bandbreedte.</p>', 70),
        ('nl', 'Hoe kies ik een binnenbandventiel voor een diepe velg?', '<p>Vergelijk de binnenbandmaat, het ventieltype, de velgdiepte en de gevraagde materiaalgegevens. Controleer ook de ventielvoet en de grenzen van een eventuele verlenger volgens de instructies van de fabrikant.</p>', 80),
        ('nl', 'Hoe combineer ik een cassette met de juiste freehubbody?', '<p>Noteer het cassettemodel, aantal kransjes, bereik en kleinste kransje en vergelijk de aansluiting met de freehubbody en benodigde spacers. Ontbreekt het model of zijn de gegevens onduidelijk, vraag dan bevestiging aan de fabrikant.</p>', 90),
        ('nl', 'Wat berekent de mechanische tool voor rek van roestvrijstalen spaken?', '<p>De tool schat de axiale rek op basis van materiaal, doorsnede, lengte en ingevoerde spanning. Hij meet geen spanning in een gebouwd wiel en bepaalt geen doelwaarde; gebruik een geschikte meetmethode en volg de limieten van de fabrikant.</p>', 100),

        ('tr', 'Schwalbe lastik seçiciyi ne zaman kullanmalıyım?', '<p>Schwalbe kataloğunda tam model ve ebatı arayın, ardından eksiksiz model adını, karkası ve özellikleri karşılaştırın. Katalogda listelenmesi, lastiğin her jant, kadro veya çatalla uyumlu olduğunu garanti etmez.</p>', 10),
        ('tr', 'Markalı bir jant seti için yedek telleri nasıl bulurum?', '<p>Tam marka, model ve nesli arayın; her telin uzunluğunu, tekerlek konumunu ve dizilimini kontrol edin. Tam jant seti listelenmiyorsa bu arama özel bir kurulum için tel uzunluğunu doğrulamaz.</p>', 20),
        ('tr', 'Tel uzunluğunu hesaplamak için hangi ölçüler gerekir?', '<p>ERD, flanş çapları ve uzaklıkları, delik sayısı, dizilim, düzeltmeler ve nipel bilgilerini hazırlayın. Ön ve arka tekerlek ölçülerini ayrı girin ve siparişten önce gerçek parçalarla karşılaştırın.</p>', 30),
        ('tr', 'Tel dizilimi simülatörüyle neleri kontrol edebilirim?', '<p>Seçilen dizilimde delik eşleşmesini, tel yönünü ve çapraz geçişleri gösterir. Gerçek parça ölçülerini, gerginliği veya tel uzunluğunu doğrulamaz; montajdan önce delik düzenini ve bileşen özelliklerini kontrol edin.</p>', 40),
        ('tr', 'Dinamik lastik basıncı hesaplayıcısı ne gösterir?', '<p>Model, yük, basınç, hız ve yatış açısının temas alanı ile viraj kuvvetlerine etkisini tahmin eder. Bu bir ölçüm veya güvenli basınç önerisi değildir; lastik ve jant üreticisinin sınırlarına uyun.</p>', 50),
        ('tr', 'Lastik genişliğinin jant genişliğine uygun olduğunu nasıl kontrol ederim?', '<p>Gerçek lastik genişliğini ve aracın istediği jant genişliğini girin, simülasyonu uyumluluk tablosuyla karşılaştırın. Hesaplama kadro, maşa, fren veya çamurluk boşluğunu kontrol etmez.</p>', 60),
        ('tr', 'Lastik ölçüsü gösterim dönüştürücüsünü ne zaman kullanmalıyım?', '<p>ETRTO, inç ve Fransız ölçü gösterimlerini karşılaştırmak için kullanın, ardından tam ölçüyü üretici kataloğunda doğrulayın. Dönüşüm jant uyumunu, kadro boşluğunu veya gerçek lastik genişliğini kanıtlamaz.</p>', 70),
        ('tr', 'Derin jant için iç lastik supabını nasıl seçerim?', '<p>İç lastik ölçüsünü, supap türünü, jant derinliğini ve aracın istediği malzeme bilgilerini karşılaştırın. Supap tabanını ve uzatıcıların sınırlarını da üretici talimatlarından kontrol edin.</p>', 80),
        ('tr', 'Kaseti doğru ruble gövdesiyle nasıl eşleştiririm?', '<p>Kaset modelini, vites sayısını, dişli aralığını ve en küçük dişliyi belirleyin; arayüzü göbek ruble gövdesi ve gereken ara parçalarla karşılaştırın. Model listede yoksa veya belirsizse üreticiye danışın.</p>', 90),
        ('tr', 'Paslanmaz çelik tel uzama mekaniği aracı neyi hesaplar?', '<p>Malzeme, kesit, uzunluk ve girilen gerilime göre telin eksenel uzamasını tahmin eder. Kurulu tekerleğin gerilimini ölçmez veya hedef belirlemez; uygun bir ölçüm yöntemi kullanın ve üretici sınırlarına uyun.</p>', 100),

        ('id', 'Kapan sebaiknya menggunakan pemilih ban Schwalbe?', '<p>Cari model dan ukuran yang tepat di katalog Schwalbe, lalu bandingkan nama lengkap, konstruksi casing, dan spesifikasinya. Tercantum di katalog tidak menjamin ban cocok dengan setiap pelek, rangka, atau fork.</p>', 10),
        ('id', 'Bagaimana mencari jari-jari pengganti untuk wheelset bermerek?', '<p>Cari merek, model, dan generasi yang tepat, lalu periksa panjang, posisi roda, dan pola setiap jari-jari. Jika wheelset yang persis tidak tercantum, pencarian ini tidak memastikan panjang untuk rakitan khusus.</p>', 20),
        ('id', 'Ukuran apa yang diperlukan untuk menghitung panjang jari-jari?', '<p>Siapkan ERD, diameter dan jarak flange, jumlah lubang, pola, koreksi, serta data nipple. Masukkan ukuran roda depan dan belakang secara terpisah, lalu cocokkan dengan komponen sebenarnya sebelum memesan.</p>', 30),
        ('id', 'Apa yang dapat diperiksa dengan simulator pola jari-jari?', '<p>Simulator menampilkan pemetaan lubang, arah jari-jari, dan persilangan untuk pola yang dipilih. Alat ini tidak memeriksa ukuran komponen sebenarnya, tegangan, atau panjang jari-jari; pastikan pola lubang dan spesifikasi komponen sebelum merakit.</p>', 40),
        ('id', 'Apa yang ditunjukkan kalkulator tekanan ban dinamis?', '<p>Model memperkirakan pengaruh beban, tekanan, kecepatan, dan sudut kemiringan terhadap area kontak dan gaya saat menikung. Hasilnya bukan pengukuran atau rekomendasi tekanan aman; ikuti batas dari produsen ban dan pelek.</p>', 50),
        ('id', 'Bagaimana memeriksa kecocokan lebar ban dengan lebar pelek?', '<p>Masukkan lebar ban sebenarnya dan lebar pelek yang diminta, lalu bandingkan simulasi dengan tabel kompatibilitas. Perhitungan ini tidak memeriksa jarak bebas rangka, fork, rem, atau spatbor.</p>', 60),
        ('id', 'Kapan sebaiknya menggunakan konverter penandaan ukuran ban?', '<p>Gunakan untuk membandingkan format ETRTO, inci, dan Prancis, lalu pastikan ukuran tepat di katalog produsen. Konversi saja tidak memastikan kompatibilitas pelek, jarak bebas rangka, atau lebar ban sebenarnya.</p>', 70),
        ('id', 'Bagaimana memilih katup ban dalam untuk pelek dalam?', '<p>Bandingkan ukuran ban dalam, jenis katup, kedalaman pelek, dan informasi bahan yang diminta. Periksa juga dudukan katup dan batas penggunaan ekstender melalui petunjuk produsen.</p>', 80),
        ('id', 'Bagaimana mencocokkan kaset dengan freehub yang tepat?', '<p>Catat model kaset, jumlah sproket, rentang gigi, dan sproket terkecil, lalu cocokkan antarmukanya dengan freehub hub serta spacer yang dibutuhkan. Jika model tidak tercantum atau tidak jelas, tanyakan kepada produsen.</p>', 90),
        ('id', 'Apa yang dihitung alat mekanika pemanjangan jari-jari baja tahan karat?', '<p>Alat memperkirakan pemanjangan aksial berdasarkan bahan, penampang, panjang, dan tegangan yang dimasukkan. Alat ini tidak mengukur tegangan roda yang sudah dirakit atau menentukan target; gunakan metode ukur yang sesuai dan patuhi batas produsen.</p>', 100),

        ('th', 'ควรใช้เครื่องมือเลือกยาง Schwalbe เมื่อใด?', '<p>ค้นหารุ่นและขนาดที่แน่นอนในแค็ตตาล็อก Schwalbe แล้วเปรียบเทียบชื่อรุ่นเต็ม โครงยาง และข้อมูลจำเพาะ การมีรายการในแค็ตตาล็อกไม่ได้รับประกันว่าจะใช้ได้กับขอบล้อ เฟรม หรือโช้คทุกแบบ</p>', 10),
        ('th', 'จะหาอะไหล่ซี่ลวดสำหรับล้อแบรนด์ได้อย่างไร?', '<p>ค้นหาแบรนด์ รุ่น และเจเนอเรชันที่ตรงกัน แล้วตรวจความยาว ตำแหน่งล้อ และรูปแบบการขึ้นซี่ของแต่ละซี่ หากไม่มีรุ่นล้อตรงกัน รายการค้นหานี้จะยืนยันความยาวสำหรับล้อประกอบสั่งทำไม่ได้</p>', 20),
        ('th', 'ต้องใช้ขนาดใดบ้างในการคำนวณความยาวซี่ลวด?', '<p>เตรียมค่า ERD เส้นผ่านศูนย์กลางและระยะเยื้องของหน้าแปลน จำนวนรู รูปแบบการขึ้นซี่ ค่าปรับแก้ และข้อมูลหัวนมซี่ลวด กรอกล้อหน้าและล้อหลังแยกกัน แล้วตรวจเทียบกับชิ้นส่วนจริงก่อนสั่งซื้อ</p>', 30),
        ('th', 'เครื่องจำลองรูปแบบการขึ้นซี่ลวดช่วยตรวจอะไรได้บ้าง?', '<p>แสดงตำแหน่งรู ทิศทางซี่ลวด และจุดไขว้ตามรูปแบบที่เลือก เครื่องมือนี้ไม่ตรวจขนาดชิ้นส่วนจริง ความตึง หรือความยาวซี่ลวด ควรตรวจรูปแบบรูและข้อมูลจำเพาะของชิ้นส่วนก่อนประกอบ</p>', 40),
        ('th', 'เครื่องคำนวณแรงดันลมยางแบบไดนามิกบอกอะไรได้บ้าง?', '<p>แบบจำลองประมาณผลของน้ำหนักบรรทุก แรงดัน ความเร็ว และมุมเอียงต่อพื้นที่สัมผัสและแรงขณะเข้าโค้ง ผลลัพธ์ไม่ใช่ค่าที่วัดจริงหรือคำแนะนำแรงดันที่ปลอดภัย ให้ปฏิบัติตามขีดจำกัดของยางและขอบล้อ</p>', 50),
        ('th', 'จะตรวจได้อย่างไรว่าความกว้างยางเหมาะกับความกว้างขอบล้อหรือไม่?', '<p>ป้อนความกว้างยางจริงและความกว้างขอบล้อตามที่เครื่องมือกำหนด แล้วเทียบผลจำลองกับตารางความเข้ากันได้ การคำนวณนี้ไม่ตรวจระยะห่างจากเฟรม โช้ค เบรก หรือบังโคลน</p>', 60),
        ('th', 'ควรใช้ตัวแปลงสัญลักษณ์ขนาดยางเมื่อใด?', '<p>ใช้เทียบรูปแบบ ETRTO นิ้ว และฝรั่งเศส จากนั้นตรวจขนาดที่แน่นอนในแค็ตตาล็อกผู้ผลิต การแปลงอย่างเดียวไม่ยืนยันความเข้ากันได้กับขอบล้อ ระยะห่างเฟรม หรือความกว้างยางจริง</p>', 70),
        ('th', 'จะเลือกวาล์วยางในสำหรับขอบล้อลึกได้อย่างไร?', '<p>เปรียบเทียบขนาดยางใน ชนิดวาล์ว ความลึกขอบล้อ และข้อมูลวัสดุที่เครื่องมือร้องขอ ตรวจฐานวาล์วและข้อจำกัดของตัวต่อวาล์วตามคำแนะนำของผู้ผลิตด้วย</p>', 80),
        ('th', 'จะจับคู่เฟืองกับโม่ฟรีฮับที่ถูกต้องได้อย่างไร?', '<p>จดรุ่นเฟือง จำนวนสปีด ช่วงฟัน และเฟืองเล็กสุด แล้วเทียบมาตรฐานกับโม่ฟรีฮับและแหวนรองที่ต้องใช้ หากไม่มีรุ่นในรายการหรือข้อมูลไม่ชัดเจน ให้ยืนยันกับผู้ผลิตก่อน</p>', 90),
        ('th', 'เครื่องมือกลศาสตร์การยืดตัวของซี่ลวดสเตนเลสคำนวณอะไร?', '<p>ประมาณการยืดตัวตามแนวแกนจากวัสดุ พื้นที่หน้าตัด ความยาว และแรงตึงที่ป้อน เครื่องมือไม่วัดแรงตึงของล้อที่ประกอบแล้วและไม่กำหนดค่าเป้าหมาย ให้ใช้วิธีวัดที่เหมาะสมและทำตามขีดจำกัดผู้ผลิต</p>', 100),

        ('sv', 'När ska jag använda Schwalbes däckväljare?', '<p>Sök efter exakt modell och storlek i Schwalbes katalog och jämför fullständigt modellnamn, stomme och specifikationer. En katalogpost garanterar inte att däcket passar alla fälgar, ramar eller gafflar.</p>', 10),
        ('sv', 'Hur hittar jag ersättningsekrar till ett märkes-hjulset?', '<p>Sök efter exakt märke, modell och generation och kontrollera varje ekers längd, hjulposition och ekermönster. Om det exakta hjulsetet saknas bekräftar sökningen inte längden för ett specialbygge.</p>', 20),
        ('sv', 'Vilka mått behöver jag för att beräkna ekrarnas längd?', '<p>Ta fram ERD, flänsdiametrar och avstånd, antal hål, ekermönster, korrigeringar och nippeldata. Ange fram- och bakhjulets mått separat och kontrollera dem mot de faktiska delarna före beställning.</p>', 30),
        ('sv', 'Vad kan jag kontrollera med simulatorn för ekermönster?', '<p>Den visar hålens koppling, ekrarnas riktning och korsningar för det valda mönstret. Den kontrollerar inte verkliga komponentmått, spänning eller ekrarnas längd. Kontrollera borrning och komponentspecifikationer före byggandet.</p>', 40),
        ('sv', 'Vad visar den dynamiska däcktryckskalkylatorn?', '<p>Modellen uppskattar hur belastning, tryck, hastighet och lutningsvinkel påverkar kontaktyta och krafter i kurvor. Det är ingen mätning eller rekommendation om säkert tryck; följ däckets och fälgens gränser.</p>', 50),
        ('sv', 'Hur kontrollerar jag om däckbredden passar fälgbredden?', '<p>Ange däckets faktiska bredd och den fälgbredd som verktyget efterfrågar och jämför simuleringen med kompatibilitetstabellen. Beräkningen kontrollerar inte utrymmet vid ram, gaffel, bromsar eller stänkskärmar.</p>', 60),
        ('sv', 'När ska jag använda konverteraren för däckstorlekar?', '<p>Använd den för att jämföra ETRTO-, tum- och franska beteckningar och kontrollera sedan den exakta storleken i tillverkarens katalog. Omvandlingen bekräftar inte fälgkompatibilitet, ramfrigång eller däckets faktiska bredd.</p>', 70),
        ('sv', 'Hur väljer jag en slangventil till en djup fälg?', '<p>Jämför slangstorlek, ventiltyp, fälgdjup och de materialuppgifter som verktyget frågar efter. Kontrollera även ventilbasen och eventuella förlängares begränsningar enligt tillverkarens anvisningar.</p>', 80),
        ('sv', 'Hur matchar jag en kassett med rätt frihjulskropp?', '<p>Notera kassettmodell, antal drev, utväxlingsspann och minsta drev och jämför gränssnittet med navets frihjulskropp och nödvändiga distanser. Om modellen saknas eller uppgifterna är oklara, fråga tillverkaren.</p>', 90),
        ('sv', 'Vad beräknar verktyget för mekanisk töjning av ekrar i rostfritt stål?', '<p>Det uppskattar axiell töjning utifrån material, tvärsnitt, längd och angiven spänning. Det mäter inte spänningen i ett byggt hjul och anger inget målvärde; använd en lämplig mätmetod och följ tillverkarens gränser.</p>', 100),

        ('da', 'Hvornår skal jeg bruge Schwalbes dækfinder?', '<p>Søg efter den præcise model og størrelse i Schwalbes katalog, og sammenlign det fulde modelnavn, dækkonstruktionen og specifikationerne. En katalogpost garanterer ikke, at dækket passer til alle fælge, stel eller gafler.</p>', 10),
        ('da', 'Hvordan finder jeg erstatningseger til et mærkehjulsæt?', '<p>Søg efter det præcise mærke, model og generation, og kontrollér hver eges længde, hjulplacering og egeropbygning. Hvis det nøjagtige hjulsæt ikke er angivet, bekræfter søgningen ikke længden til et specialbygget hjul.</p>', 20),
        ('da', 'Hvilke mål skal jeg bruge til at beregne egers længde?', '<p>Find ERD, flangediametre og afstande, antal huller, egeropbygning, korrektioner og data for nipler. Indtast for- og baghjulets mål hver for sig, og kontrollér dem mod de faktiske dele før bestilling.</p>', 30),
        ('da', 'Hvad kan jeg kontrollere med simulatoren for egeropbygning?', '<p>Den viser hulplacering, egers retning og krydsninger for den valgte opbygning. Den kontrollerer ikke faktiske komponentmål, spænding eller egers længde; kontrollér boringer og komponentspecifikationer før opbygning.</p>', 40),
        ('da', 'Hvad fortæller den dynamiske dæktryksberegner mig?', '<p>Modellen estimerer, hvordan belastning, tryk, hastighed og hældningsvinkel påvirker kontaktflade og kræfter i sving. Det er ikke en måling eller anbefaling af et sikkert tryk; følg dækkets og fælgens grænser.</p>', 50),
        ('da', 'Hvordan kontrollerer jeg, om dækbredden passer til fælgbredden?', '<p>Indtast dækkets faktiske bredde og den fælgbredde, værktøjet beder om, og sammenlign simuleringen med kompatibilitetstabellen. Beregningen kontrollerer ikke frigang ved stel, gaffel, bremser eller skærme.</p>', 60),
        ('da', 'Hvornår skal jeg bruge konverteren til dækstørrelser?', '<p>Brug den til at sammenholde ETRTO-, tomme- og franske betegnelser, og kontrollér derefter den præcise størrelse i producentens katalog. Konverteringen bekræfter ikke fælgkompatibilitet, stelafstand eller dækkets faktiske bredde.</p>', 70),
        ('da', 'Hvordan vælger jeg en slangeventil til en dyb fælg?', '<p>Sammenlign slangestørrelse, ventiltype, fælghøjde og de materialeoplysninger, værktøjet beder om. Kontrollér også ventilfoden og eventuelle ventilforlængerens begrænsninger i producentens vejledning.</p>', 80),
        ('da', 'Hvordan matcher jeg en kassette med den rigtige friløbskrop?', '<p>Notér kassettens model, antal tandhjul, gearområde og mindste tandhjul, og sammenlign standarden med navets friløbskrop og nødvendige afstandsringe. Hvis modellen mangler eller oplysningerne er uklare, så spørg producenten.</p>', 90),
        ('da', 'Hvad beregner værktøjet til mekanisk forlængelse af eger i rustfrit stål?', '<p>Det estimerer aksial forlængelse ud fra materiale, tværsnit, længde og indtastet spænding. Det måler ikke spændingen i et bygget hjul og fastsætter ikke et mål; brug en egnet målemetode, og overhold producentens grænser.</p>', 100),

        ('fi', 'Milloin Schwalbe-rengasvalitsinta kannattaa käyttää?', '<p>Etsi Schwalben luettelosta tarkka malli ja koko ja vertaa koko mallinimeä, runkorakennetta ja teknisiä tietoja. Luettelomerkintä ei takaa yhteensopivuutta kaikkien vanteiden, runkojen tai haarukoiden kanssa.</p>', 10),
        ('fi', 'Miten löydän vara pinnat merkkikiekkoon?', '<p>Hae tarkka merkki, malli ja sukupolvi ja tarkista kunkin pinnan pituus, kiekon sijainti ja pinnakuvio. Jos täsmällistä kiekkoa ei löydy, haku ei vahvista mittatilauskiekon pinnan pituutta.</p>', 20),
        ('fi', 'Mitä mittoja tarvitsen pinnan pituuden laskemiseen?', '<p>Selvitä ERD, laippojen halkaisijat ja etäisyydet, reikien määrä, pinnakuvio, korjaukset ja nippelitiedot. Syötä etu- ja takakiekon mitat erikseen ja tarkista ne oikeista osista ennen tilaamista.</p>', 30),
        ('fi', 'Mitä voin tarkistaa pinnakuvion simulaattorilla?', '<p>Se näyttää reikien vastaavuuden, pinnan suunnan ja risteämät valitussa kuviossa. Se ei tarkista oikeita osamittoja, kireyttä tai pinnan pituutta; varmista poraukset ja osien tiedot ennen kiekon kokoamista.</p>', 40),
        ('fi', 'Mitä dynaaminen rengaspaineen laskuri kertoo?', '<p>Malli arvioi kuorman, paineen, nopeuden ja kallistuskulman vaikutusta kosketuspintaan ja kaarrevoimiin. Tulos ei ole mittaus eikä turvallisen paineen suositus; noudata renkaan ja vanteen rajoja.</p>', 50),
        ('fi', 'Miten tarkistan, sopiiko renkaan leveys vanteen leveyteen?', '<p>Syötä renkaan todellinen leveys ja työkalun pyytämä vanteen leveys ja vertaa simulaatiota yhteensopivuustaulukkoon. Laskenta ei tarkista rungon, haarukan, jarrujen tai lokasuojien välyksiä.</p>', 60),
        ('fi', 'Milloin rengaskokojen muunninta kannattaa käyttää?', '<p>Käytä sitä ETRTO-, tuuma- ja ranskalaisten kokomerkintöjen vertailuun ja tarkista sitten tarkka koko valmistajan luettelosta. Muunnos ei vahvista yhteensopivuutta vanteen kanssa, rungon välystä eikä renkaan todellista leveyttä.</p>', 70),
        ('fi', 'Miten valitsen sisärenkaan venttiilin syvälle vanteelle?', '<p>Vertaa sisärenkaan kokoa, venttiilityyppiä, vanteen syvyyttä ja työkalun pyytämiä materiaalitietoja. Tarkista myös venttiilin kanta ja mahdollisen jatkeen rajoitukset valmistajan ohjeista.</p>', 80),
        ('fi', 'Miten yhdistän kasetin oikeaan vapaarattaan runkoon?', '<p>Kirjaa kasetin malli, rattaiden määrä, välitysalue ja pienin ratas ja vertaa liitäntää navan vapaarattaan runkoon sekä tarvittaviin välikkeisiin. Jos malli puuttuu tai tiedot ovat epäselvät, varmista asia valmistajalta.</p>', 90),
        ('fi', 'Mitä ruostumattomien pinnojen venymän mekaniikkatyökalu laskee?', '<p>Se arvioi aksiaalisen venymän materiaalin, poikkileikkauksen, pituuden ja syötetyn jännityksen perusteella. Se ei mittaa rakennetun kiekon jännitystä eikä määritä tavoitearvoa; käytä sopivaa mittaustapaa ja noudata valmistajan rajoja.</p>', 100),

        ('hi', 'Schwalbe टायर चयनकर्ता का उपयोग कब करना चाहिए?', '<p>Schwalbe कैटलॉग में सटीक मॉडल और आकार खोजें, फिर पूरा मॉडल नाम, केसिंग और विनिर्देश मिलाएँ। कैटलॉग में सूचीबद्ध होना हर रिम, फ्रेम या फोर्क के साथ अनुकूलता की गारंटी नहीं देता।</p>', 10),
        ('hi', 'ब्रांडेड व्हीलसेट के लिए रिप्लेसमेंट स्पोक कैसे खोजें?', '<p>सटीक ब्रांड, मॉडल और पीढ़ी खोजें, फिर हर स्पोक की लंबाई, पहिए की स्थिति और स्पोकिंग जाँचें। सही व्हीलसेट सूची में न हो तो यह खोज कस्टम बिल्ड की स्पोक लंबाई की पुष्टि नहीं करती।</p>', 20),
        ('hi', 'स्पोक की लंबाई निकालने के लिए कौन से माप चाहिए?', '<p>ERD, फ्लैंज के व्यास और दूरी, छेदों की संख्या, स्पोकिंग पैटर्न, सुधार मान और निप्पल विवरण तैयार करें। आगे और पीछे के पहिए अलग दर्ज करें और ऑर्डर से पहले वास्तविक पुर्जों से माप मिलाएँ।</p>', 30),
        ('hi', 'स्पोकिंग पैटर्न सिम्युलेटर से क्या जाँच सकते हैं?', '<p>यह चुने हुए पैटर्न के छेदों का मिलान, स्पोक की दिशा और क्रॉसिंग दिखाता है। यह वास्तविक पुर्जों के माप, तनाव या स्पोक लंबाई नहीं जाँचता; असेंबली से पहले ड्रिलिंग और पुर्जों के विनिर्देश जाँचें।</p>', 40),
        ('hi', 'डायनेमिक टायर प्रेशर कैलकुलेटर क्या बताता है?', '<p>मॉडल भार, दबाव, गति और झुकाव का संपर्क क्षेत्र तथा मोड़ के बलों पर अनुमानित प्रभाव दिखाता है। यह वास्तविक माप या सुरक्षित दबाव की सलाह नहीं है; टायर और रिम निर्माता की सीमाएँ मानें।</p>', 50),
        ('hi', 'टायर की चौड़ाई रिम की चौड़ाई के अनुकूल है या नहीं, कैसे जाँचें?', '<p>टायर की वास्तविक चौड़ाई और टूल द्वारा माँगी गई रिम चौड़ाई दर्ज करें, फिर सिमुलेशन को अनुकूलता तालिका से मिलाएँ। यह गणना फ्रेम, फोर्क, ब्रेक या मडगार्ड की जगह नहीं जाँचती।</p>', 60),
        ('hi', 'टायर आकार चिह्न कन्वर्टर का उपयोग कब करें?', '<p>ETRTO, इंच और फ्रेंच आकार चिह्नों की तुलना करें, फिर निर्माता कैटलॉग में सटीक आकार जाँचें। केवल रूपांतरण से रिम अनुकूलता, फ्रेम क्लीयरेंस या टायर की वास्तविक चौड़ाई की पुष्टि नहीं होती।</p>', 70),
        ('hi', 'गहरे रिम के लिए इनर-ट्यूब वाल्व कैसे चुनें?', '<p>ट्यूब का आकार, वाल्व का प्रकार, रिम की गहराई और टूल द्वारा माँगी गई सामग्री की जानकारी मिलाएँ। निर्माता के निर्देशों में वाल्व बेस और एक्सटेंडर की सीमाएँ भी जाँचें।</p>', 80),
        ('hi', 'कैसेट को सही फ्रीहब बॉडी से कैसे मिलाएँ?', '<p>कैसेट मॉडल, गियरों की संख्या, रेंज और सबसे छोटे गियर का विवरण लें; इंटरफ़ेस को हब की फ्रीहब बॉडी और आवश्यक स्पेसर से मिलाएँ। मॉडल सूची में न हो या जानकारी अस्पष्ट हो तो निर्माता से पुष्टि करें।</p>', 90),
        ('hi', 'स्टेनलेस स्टील स्पोक स्ट्रेच मैकेनिक्स टूल क्या गणना करता है?', '<p>यह सामग्री, क्रॉस-सेक्शन, लंबाई और दर्ज तनाव से अक्षीय खिंचाव का अनुमान लगाता है। यह बने हुए पहिए का तनाव नहीं मापता और लक्ष्य तय नहीं करता; उपयुक्त मापन विधि अपनाएँ और निर्माता की सीमाएँ मानें।</p>', 100),

        ('ms', 'Bilakah saya patut menggunakan pemilih tayar Schwalbe?', '<p>Cari model dan saiz yang tepat dalam katalog Schwalbe, kemudian bandingkan nama penuh, binaan karkas dan spesifikasinya. Kewujudan dalam katalog tidak menjamin tayar itu sesuai dengan setiap rim, rangka atau garpu.</p>', 10),
        ('ms', 'Bagaimanakah saya mencari jejari ganti untuk set roda berjenama?', '<p>Cari jenama, model dan generasi yang tepat, kemudian semak panjang, kedudukan roda dan corak setiap jejari. Jika set roda tepat tiada dalam senarai, carian ini tidak mengesahkan panjang jejari untuk binaan tersuai.</p>', 20),
        ('ms', 'Apakah ukuran yang diperlukan untuk mengira panjang jejari?', '<p>Sediakan ERD, diameter dan jarak bebibir, bilangan lubang, corak jejari, pembetulan dan maklumat puting jejari. Masukkan ukuran roda depan dan belakang secara berasingan dan semak dengan komponen sebenar sebelum membuat pesanan.</p>', 30),
        ('ms', 'Apakah yang boleh disemak dengan simulator corak jejari?', '<p>Simulator menunjukkan padanan lubang, arah jejari dan persilangan bagi corak yang dipilih. Ia tidak menyemak ukuran komponen sebenar, ketegangan atau panjang jejari; pastikan lubang rim dan spesifikasi komponen sebelum memasang.</p>', 40),
        ('ms', 'Apakah yang ditunjukkan oleh kalkulator tekanan tayar dinamik?', '<p>Model menganggarkan kesan beban, tekanan, kelajuan dan sudut condong terhadap kawasan sentuhan serta daya ketika membelok. Hasilnya bukan ukuran atau saranan tekanan selamat; patuhi had pengeluar tayar dan rim.</p>', 50),
        ('ms', 'Bagaimanakah saya menyemak kesesuaian lebar tayar dengan lebar rim?', '<p>Masukkan lebar tayar sebenar dan lebar rim yang diminta, kemudian bandingkan simulasi dengan jadual keserasian. Pengiraan ini tidak menyemak ruang antara tayar dengan rangka, garpu, brek atau pelindung lumpur.</p>', 60),
        ('ms', 'Bilakah saya patut menggunakan penukar tanda saiz tayar?', '<p>Gunakannya untuk membandingkan format ETRTO, inci dan Perancis, kemudian sahkan saiz tepat dalam katalog pengeluar. Penukaran sahaja tidak mengesahkan keserasian rim, ruang rangka atau lebar sebenar tayar.</p>', 70),
        ('ms', 'Bagaimanakah saya memilih injap tiub untuk rim dalam?', '<p>Bandingkan saiz tiub, jenis injap, kedalaman rim dan maklumat bahan yang diminta oleh alat. Semak juga tapak injap serta had penggunaan pemanjang berdasarkan arahan pengeluar.</p>', 80),
        ('ms', 'Bagaimanakah saya memadankan kaset dengan badan freehub yang betul?', '<p>Catat model kaset, bilangan gear, julat gigi dan gear terkecil, kemudian bandingkan antara muka dengan badan freehub hab serta pengatur jarak yang diperlukan. Jika model tiada atau maklumat tidak jelas, sahkan dengan pengeluar.</p>', 90),
        ('ms', 'Apakah yang dikira oleh alat mekanik pemanjangan jejari keluli tahan karat?', '<p>Alat menganggarkan pemanjangan paksi berdasarkan bahan, keratan rentas, panjang dan ketegangan yang dimasukkan. Ia tidak mengukur ketegangan roda yang telah dipasang atau menetapkan sasaran; gunakan kaedah ukuran yang sesuai dan patuhi had pengeluar.</p>', 100)
), inserted_faqs AS (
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
        SELECT 1
        FROM faqs existing
        WHERE existing.page_id = page.page_id
          AND existing.locale = tool_faqs.locale
          AND existing.question = tool_faqs.question
          AND existing.deleted_at IS NULL
    )
    RETURNING id
)
INSERT INTO faq_tools_overview_493_added_rows (id)
SELECT id FROM inserted_faqs;

CREATE TABLE faq_tools_overview_493_page_metadata (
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
        ('fr', 'FAQ du catalogue des outils', 'Questions sur le catalogue d’outils, leur utilisation et l’interprétation des résultats'),
        ('de', 'FAQ zur Werkzeugübersicht', 'Fragen zum Werkzeugkatalog, zur Nutzung und zur Auswertung der Ergebnisse'),
        ('es', 'Preguntas frecuentes sobre las herramientas', 'Preguntas sobre el catálogo de herramientas, su uso y la interpretación de los resultados'),
        ('ja', 'ツール一覧に関するよくある質問', 'ツールの一覧、使い方、結果の見方についての質問'),
        ('ko', '도구 안내 FAQ', '도구 목록, 사용 방법, 결과 해석에 관한 질문'),
        ('it', 'FAQ sul catalogo degli strumenti', 'Domande sul catalogo degli strumenti, sul loro utilizzo e sull’interpretazione dei risultati'),
        ('pt', 'Perguntas frequentes sobre as ferramentas', 'Dúvidas sobre o catálogo de ferramentas, como usá-las e interpretar os resultados'),
        ('ru', 'Вопросы о каталоге инструментов', 'Вопросы о каталоге инструментов, их использовании и интерпретации результатов'),
        ('ar', 'الأسئلة الشائعة حول الأدوات', 'أسئلة حول دليل الأدوات وطريقة استخدامها وتفسير نتائجها'),
        ('nl', 'Veelgestelde vragen over het tooloverzicht', 'Vragen over de toolcatalogus, het gebruik en de interpretatie van resultaten'),
        ('tr', 'Araç kataloğu hakkında sık sorulan sorular', 'Araç kataloğu, kullanımı ve sonuçların yorumlanması hakkında sorular'),
        ('id', 'FAQ katalog alat', 'Pertanyaan tentang katalog alat, cara menggunakannya, dan memahami hasilnya'),
        ('th', 'คำถามที่พบบ่อยเกี่ยวกับเครื่องมือ', 'คำถามเกี่ยวกับรายการเครื่องมือ วิธีใช้ และการแปลผลลัพธ์'),
        ('sv', 'Vanliga frågor om verktygsöversikten', 'Frågor om verktygskatalogen, hur verktygen används och hur resultaten tolkas'),
        ('da', 'Ofte stillede spørgsmål om værktøjsoversigten', 'Spørgsmål om værktøjskataloget, brugen af værktøjerne og fortolkning af resultater'),
        ('fi', 'Työkaluluettelon usein kysytyt kysymykset', 'Kysymyksiä työkaluluettelosta, työkalujen käytöstä ja tulosten tulkinnasta'),
        ('hi', 'टूल सूची से जुड़े सामान्य प्रश्न', 'टूल कैटलॉग, उनके उपयोग और परिणामों को समझने से जुड़े प्रश्न'),
        ('ms', 'Soalan lazim tentang katalog alat', 'Soalan tentang katalog alat, cara menggunakannya dan memahami hasilnya')
)
INSERT INTO faq_tools_overview_493_page_metadata (
    page_id, locale, original_title, original_subtitle,
    translated_title, translated_subtitle
)
SELECT
    page.page_id, page.locale, page.title, page.subtitle,
    localized_page_metadata.title, localized_page_metadata.subtitle
FROM localized_page_metadata
JOIN faq_pages page
  ON page.route_path = '/tools'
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
FROM faq_tools_overview_493_page_metadata localized
WHERE page.page_id = localized.page_id
  AND page.locale = localized.locale;
