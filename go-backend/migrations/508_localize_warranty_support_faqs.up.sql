-- Localize warranty support FAQs while preserving English and existing edits.

CREATE TABLE faq_warranty_508_added_rows (
    id BIGINT PRIMARY KEY
);

CREATE TABLE faq_warranty_508_added_pages (
    id BIGINT PRIMARY KEY
);

CREATE TABLE faq_warranty_508_translations (
    locale TEXT NOT NULL,
    question TEXT NOT NULL,
    answer TEXT NOT NULL,
    sort_order INTEGER NOT NULL,
    PRIMARY KEY (locale, sort_order)
);

CREATE TABLE faq_warranty_508_page_translations (
    locale TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    subtitle TEXT NOT NULL
);

INSERT INTO faq_warranty_508_translations (locale, question, answer, sort_order)
VALUES
    ('zh_cn', '你们车轮的保修期是多久？', $faq$<p>符合条件的车轮/轮圈提供两种保障选项：</p><ul><li><strong>标准保修：</strong>自购买之日起 5 年（默认包含）。</li><li><strong>终身保修：</strong>可升级，每个轮圈需支付 USD $100。</li></ul>$faq$, 110),
    ('zh_cn', '保修涵盖哪些内容？', $faq$<p>保修涵盖材料和工艺方面的<strong>制造缺陷</strong>。如果在保修期内因缺陷发生结构性故障，我们会为你更换轮圈。</p>$faq$, 120),
    ('zh_cn', '保修可以转让吗？', $faq$<p>不可以。保修仅适用于<strong>原始购买者</strong>，不可转让。提交任何保修申请时都必须提供有效的购买凭证。</p>$faq$, 130),
    ('zh_cn', '哪些情况不在保修范围内？', $faq$<p>保修不涵盖因<strong>组装不当</strong>、使用不兼容零件、未经授权的改装或正常磨损造成的损坏。意外损坏（例如摔车）可按我们的撞车更换政策处理。</p>$faq$, 140),
    ('zh_cn', '如果我的轮圈停产了怎么办？', $faq$<p>如果保修更换申请获批，但你的轮圈型号已经停产，我们会免费为你升级到<strong>最新的同等级型号</strong>。</p>$faq$, 150),
    ('zh_cn', '你们提供撞车更换服务吗？', $faq$<p>提供。对于标准保修不涵盖的意外损坏（例如摔车、跳跃或受到石块撞击），我们提供<strong>撞车更换政策</strong>。</p>$faq$, 210),
    ('zh_cn', '撞车更换政策有哪些条款？', $faq$<p>这项保障自购买之日起有效期为<strong>3 年</strong>。你可以按<strong>九折</strong>购买替换轮圈。</p>$faq$, 220),
    ('zh_cn', '如何提交保修申请？', $faq$<p>你可以在本页面的<strong>“提交保修申请”</strong>标签页直接提交申请。请准备好订单号、照片和问题描述。</p>$faq$, 310),
    ('zh_cn', '运费由谁承担？', $faq$<p>运费由谁承担取决于提交申请的时间：</p><ul><li><strong>收到商品后 30 天内：</strong>我们承担运费。</li><li><strong>收到商品超过 30 天后：</strong>运费由客户承担。</li></ul>$faq$, 320),
    ('zh_cn', '需要寄回损坏的产品吗？', $faq$<p>大多数情况下<strong>不需要</strong>。通常提供清晰的损坏照片和视频即可。如果确实需要寄回商品进行检查，我们会提供退货授权。</p>$faq$, 330),

    ('fr', 'Quelle est la durée de la garantie de vos roues ?', $faq$<p>Deux options de garantie sont proposées pour toutes les roues et jantes admissibles :</p><ul><li><strong>Garantie standard :</strong> 5 ans à compter de la date d’achat, incluse par défaut.</li><li><strong>Garantie à vie :</strong> disponible en option au prix de 100 USD par jante.</li></ul>$faq$, 110),
    ('fr', 'Que couvre la garantie ?', $faq$<p>La garantie couvre les <strong>défauts de fabrication</strong> des matériaux et de la main-d’œuvre. Si un défaut entraîne une défaillance structurelle pendant la période de garantie, nous remplacerons la jante.</p>$faq$, 120),
    ('fr', 'La garantie est-elle transférable ?', $faq$<p>Non. La garantie s’applique uniquement à l’<strong>acheteur initial</strong> et ne peut pas être transférée. Une preuve d’achat valide est requise pour toute demande de garantie.</p>$faq$, 130),
    ('fr', 'Qu’est-ce qui n’est pas couvert par la garantie ?', $faq$<p>La garantie ne couvre pas les dommages causés par un <strong>montage incorrect</strong>, l’utilisation de pièces incompatibles, des modifications non autorisées ou l’usure normale. Les dommages accidentels, comme une chute à vélo, relèvent de notre politique de remplacement après accident.</p>$faq$, 140),
    ('fr', 'Que se passe-t-il si ma jante n’est plus fabriquée ?', $faq$<p>Si le remplacement au titre de la garantie est approuvé alors que votre modèle de jante n’est plus fabriqué, nous vous proposerons sans frais supplémentaires le <strong>modèle équivalent le plus récent</strong>.</p>$faq$, 150),
    ('fr', 'Proposez-vous un remplacement après accident ?', $faq$<p>Oui. Nous proposons une <strong>politique de remplacement après accident</strong> pour les dommages accidentels (chutes, sauts ou impacts de pierres, par exemple) qui ne sont pas couverts par la garantie standard.</p>$faq$, 210),
    ('fr', 'Quelles sont les conditions du remplacement après accident ?', $faq$<p>Cette couverture est valable pendant <strong>3 ans</strong> à compter de la date d’achat. Vous pouvez obtenir une jante de remplacement avec une <strong>remise de 10 %</strong>.</p>$faq$, 220),
    ('fr', 'Comment déposer une demande de garantie ?', $faq$<p>Vous pouvez déposer votre demande directement sur cette page, dans l’onglet <strong>« Demande de garantie »</strong>. Préparez votre numéro de commande, des photos et une description du problème.</p>$faq$, 310),
    ('fr', 'Qui prend en charge les frais d’expédition ?', $faq$<p>La prise en charge des frais d’expédition dépend de la date de la demande :</p><ul><li><strong>Dans les 30 jours suivant la réception :</strong> nous prenons les frais d’expédition en charge.</li><li><strong>Après 30 jours :</strong> les frais d’expédition sont à la charge du client.</li></ul>$faq$, 320),
    ('fr', 'Dois-je renvoyer le produit endommagé ?', $faq$<p>Dans la plupart des cas, <strong>non</strong>. Des photos et vidéos nettes des dommages suffisent généralement. Si nous devons récupérer l’article pour l’inspecter, nous vous fournirons une autorisation de retour.</p>$faq$, 330),

    ('de', 'Wie lange gilt die Garantie für Ihre Laufräder?', $faq$<p>Für alle berechtigten Laufräder und Felgen stehen zwei Garantieoptionen zur Verfügung:</p><ul><li><strong>Standardgarantie:</strong> 5 Jahre ab Kaufdatum, standardmäßig enthalten.</li><li><strong>Lebenslange Garantie:</strong> als Upgrade für 100 USD pro Felge erhältlich.</li></ul>$faq$, 110),
    ('de', 'Was deckt die Garantie ab?', $faq$<p>Die Garantie deckt <strong>Herstellungsfehler</strong> bei Material und Verarbeitung ab. Kommt es während der Garantiezeit aufgrund eines Mangels zu einem strukturellen Defekt, ersetzen wir die Felge.</p>$faq$, 120),
    ('de', 'Ist die Garantie übertragbar?', $faq$<p>Nein. Die Garantie gilt nur für den <strong>Erstkäufer</strong> und ist nicht übertragbar. Für jeden Garantieanspruch ist ein gültiger Kaufbeleg erforderlich.</p>$faq$, 130),
    ('de', 'Was ist von der Garantie ausgeschlossen?', $faq$<p>Die Garantie deckt keine Schäden durch <strong>unsachgemäße Montage</strong>, inkompatible Teile, nicht genehmigte Änderungen oder normale Abnutzung ab. Unfallschäden, etwa durch Stürze, fallen unter unsere Crash-Replacement-Richtlinie.</p>$faq$, 140),
    ('de', 'Was passiert, wenn meine Felge nicht mehr hergestellt wird?', $faq$<p>Wird ein Garantieaustausch genehmigt, aber dein Felgenmodell nicht mehr hergestellt, bieten wir dir ohne Aufpreis das <strong>neueste gleichwertige Modell</strong> an.</p>$faq$, 150),
    ('de', 'Bieten Sie einen Ersatz bei Unfallschäden an?', $faq$<p>Ja. Für Unfallschäden, die nicht von der Standardgarantie abgedeckt sind, etwa durch Stürze, Sprünge oder Steinschläge, gilt unsere <strong>Crash-Replacement-Richtlinie</strong>.</p>$faq$, 210),
    ('de', 'Welche Bedingungen gelten für den Ersatz bei Unfallschäden?', $faq$<p>Diese Absicherung gilt <strong>3 Jahre</strong> ab dem Kaufdatum. Du kannst eine Ersatzfelge mit <strong>10 % Rabatt</strong> erhalten.</p>$faq$, 220),
    ('de', 'Wie reiche ich einen Garantieanspruch ein?', $faq$<p>Du kannst den Anspruch direkt auf dieser Seite über den Tab <strong>„Garantie einreichen“</strong> einreichen. Halte dafür deine Bestellnummer, Fotos und eine Beschreibung des Problems bereit.</p>$faq$, 310),
    ('de', 'Wer übernimmt die Versandkosten?', $faq$<p>Wer die Versandkosten trägt, hängt davon ab, wann der Anspruch eingereicht wird:</p><ul><li><strong>Innerhalb von 30 Tagen nach Erhalt:</strong> Wir übernehmen die Versandkosten.</li><li><strong>Nach 30 Tagen:</strong> Der Kunde trägt die Versandkosten.</li></ul>$faq$, 320),
    ('de', 'Muss ich das beschädigte Produkt zurücksenden?', $faq$<p>In den meisten Fällen <strong>nein</strong>. Normalerweise reichen aussagekräftige Fotos und Videos des Schadens aus. Falls wir den Artikel zur Prüfung zurückbenötigen, stellen wir eine Rücksendegenehmigung aus.</p>$faq$, 330),

    ('es', '¿Cuál es el periodo de garantía de sus ruedas?', $faq$<p>Ofrecemos dos opciones de cobertura para todas las ruedas y llantas que cumplan los requisitos:</p><ul><li><strong>Garantía estándar:</strong> 5 años desde la fecha de compra, incluida de forma predeterminada.</li><li><strong>Garantía de por vida:</strong> disponible como mejora por 100 USD por llanta.</li></ul>$faq$, 110),
    ('es', '¿Qué cubre la garantía?', $faq$<p>La garantía cubre los <strong>defectos de fabricación</strong> en los materiales y la mano de obra. Si se produce un fallo estructural debido a un defecto durante el periodo de garantía, sustituiremos la llanta.</p>$faq$, 120),
    ('es', '¿Se puede transferir la garantía?', $faq$<p>No. La garantía solo se aplica al <strong>comprador original</strong> y no se puede transferir. Para presentar cualquier reclamación es necesario aportar un comprobante de compra válido.</p>$faq$, 130),
    ('es', '¿Qué no cubre la garantía?', $faq$<p>La garantía no cubre daños causados por un <strong>montaje incorrecto</strong>, el uso de piezas incompatibles, modificaciones no autorizadas ni el desgaste normal. Los daños accidentales, como las caídas, están cubiertos por nuestra política de sustitución por accidente.</p>$faq$, 140),
    ('es', '¿Qué ocurre si mi llanta deja de fabricarse?', $faq$<p>Si se aprueba la sustitución en garantía, pero tu modelo de llanta ya no se fabrica, te ofreceremos sin coste adicional el <strong>modelo equivalente más reciente</strong>.</p>$faq$, 150),
    ('es', '¿Ofrecen sustitución por accidente?', $faq$<p>Sí. Ofrecemos una <strong>política de sustitución por accidente</strong> para daños accidentales (por ejemplo, caídas, saltos o impactos de piedras) que no estén cubiertos por la garantía estándar.</p>$faq$, 210),
    ('es', '¿Cuáles son las condiciones de la sustitución por accidente?', $faq$<p>Esta cobertura es válida durante <strong>3 años</strong> desde la fecha de compra. Puedes recibir una llanta de sustitución con un <strong>10 % de descuento</strong>.</p>$faq$, 220),
    ('es', '¿Cómo presento una reclamación de garantía?', $faq$<p>Puedes presentar la reclamación directamente en esta página, en la pestaña <strong>«Solicitud de garantía»</strong>. Ten a mano el número de pedido, fotos y una descripción del problema.</p>$faq$, 310),
    ('es', '¿Quién paga los gastos de envío?', $faq$<p>La responsabilidad de los gastos de envío depende de cuándo se presente la reclamación:</p><ul><li><strong>Durante los 30 días posteriores a la recepción:</strong> nosotros pagamos los gastos de envío.</li><li><strong>Después de 30 días:</strong> el cliente paga los gastos de envío.</li></ul>$faq$, 320),
    ('es', '¿Tengo que devolver el producto dañado?', $faq$<p>En la mayoría de los casos, <strong>no</strong>. Normalmente bastan fotos y vídeos nítidos de los daños. Si necesitamos que devuelvas el artículo para inspeccionarlo, emitiremos una autorización de devolución.</p>$faq$, 330),

    ('ja', 'ホイールの保証期間はどのくらいですか？', $faq$<p>保証対象のホイール／リムには、次の2種類の保証があります。</p><ul><li><strong>標準保証：</strong>購入日から5年間。標準で付帯します。</li><li><strong>生涯保証：</strong>アップグレードとして、リム1本につき100 USDで選択できます。</li></ul>$faq$, 110),
    ('ja', '保証の対象となる内容を教えてください。', $faq$<p>保証では、素材および製造工程における<strong>製造上の欠陥</strong>を対象としています。保証期間内に欠陥が原因で構造上の故障が発生した場合、リムを交換します。</p>$faq$, 120),
    ('ja', '保証を譲渡できますか？', $faq$<p>いいえ。保証は<strong>最初の購入者</strong>のみが対象で、譲渡できません。すべての保証請求には有効な購入証明が必要です。</p>$faq$, 130),
    ('ja', '保証の対象外となるのはどのような場合ですか？', $faq$<p><strong>不適切な組み立て</strong>、互換性のない部品の使用、無断の改造、通常の摩耗による損傷は保証の対象外です。転倒などの偶発的な損傷は、クラッシュ交換ポリシーの対象となります。</p>$faq$, 140),
    ('ja', '使用中のリムが廃番になった場合はどうなりますか？', $faq$<p>保証交換が承認されたものの、お使いのリムが廃番になっている場合は、追加料金なしで<strong>最新の同等モデル</strong>に交換します。</p>$faq$, 150),
    ('ja', 'クラッシュ交換に対応していますか？', $faq$<p>はい。標準保証の対象外となる転倒、ジャンプ、石の衝突などの偶発的な損傷には、<strong>クラッシュ交換ポリシー</strong>をご利用いただけます。</p>$faq$, 210),
    ('ja', 'クラッシュ交換の条件を教えてください。', $faq$<p>この補償は購入日から<strong>3年間</strong>有効です。交換用リムを<strong>10%割引</strong>でご購入いただけます。</p>$faq$, 220),
    ('ja', '保証請求を行うにはどうすればよいですか？', $faq$<p>このページの<strong>「保証申請」</strong>タブから直接申請できます。注文番号、写真、問題の説明をご用意ください。</p>$faq$, 310),
    ('ja', '送料は誰が負担しますか？', $faq$<p>送料の負担者は、保証請求を行う時期によって異なります。</p><ul><li><strong>商品受領後30日以内：</strong>当社が送料を負担します。</li><li><strong>受領後30日を過ぎた場合：</strong>お客様に送料をご負担いただきます。</li></ul>$faq$, 320),
    ('ja', '破損した商品を返送する必要はありますか？', $faq$<p>ほとんどの場合、<strong>必要ありません</strong>。通常は損傷がはっきりわかる写真や動画をご用意いただければ十分です。検査のために返送が必要な場合は、返品承認を発行します。</p>$faq$, 330),

    ('ko', '휠 보증 기간은 얼마인가요?', $faq$<p>보증 대상 휠/림에는 다음 두 가지 보장 옵션이 제공됩니다.</p><ul><li><strong>표준 보증:</strong> 구매일로부터 5년이며 기본으로 포함됩니다.</li><li><strong>평생 보증:</strong> 림 한 개당 USD 100을 내고 업그레이드할 수 있습니다.</li></ul>$faq$, 110),
    ('ko', '보증은 무엇을 보장하나요?', $faq$<p>보증은 소재와 제조상의 <strong>제조 결함</strong>을 보장합니다. 보증 기간 중 결함으로 구조적 고장이 발생하면 림을 교체해 드립니다.</p>$faq$, 120),
    ('ko', '보증을 양도할 수 있나요?', $faq$<p>아니요. 보증은 <strong>최초 구매자</strong>에게만 적용되며 양도할 수 없습니다. 모든 보증 청구에는 유효한 구매 증빙이 필요합니다.</p>$faq$, 130),
    ('ko', '보증에서 보장하지 않는 항목은 무엇인가요?', $faq$<p><strong>잘못된 조립</strong>, 호환되지 않는 부품의 사용, 무단 개조 또는 정상적인 마모로 인한 손상은 보증 대상이 아닙니다. 충돌이나 낙차 같은 우발적 손상은 크래시 교체 정책으로 처리됩니다.</p>$faq$, 140),
    ('ko', '림이 단종되면 어떻게 되나요?', $faq$<p>보증 교체가 승인되었지만 해당 림 모델이 단종된 경우 추가 비용 없이 <strong>가장 최신의 동급 모델</strong>로 업그레이드해 드립니다.</p>$faq$, 150),
    ('ko', '크래시 교체 서비스를 제공하나요?', $faq$<p>네. 표준 보증에서 보장하지 않는 충돌, 점프, 돌에 부딪히는 사고 등의 우발적 손상에는 <strong>크래시 교체 정책</strong>을 제공합니다.</p>$faq$, 210),
    ('ko', '크래시 교체 조건은 어떻게 되나요?', $faq$<p>이 보장은 구매일로부터 <strong>3년</strong> 동안 유효합니다. 교체 림을 <strong>10% 할인</strong>된 가격으로 구매할 수 있습니다.</p>$faq$, 220),
    ('ko', '보증 청구는 어떻게 제출하나요?', $faq$<p>이 페이지의 <strong>‘보증 신청’</strong> 탭에서 바로 청구할 수 있습니다. 주문 번호, 사진, 문제 설명을 준비해 주세요.</p>$faq$, 310),
    ('ko', '배송비는 누가 부담하나요?', $faq$<p>배송비 부담은 보증 청구 시점에 따라 달라집니다.</p><ul><li><strong>상품 수령 후 30일 이내:</strong> 저희가 배송비를 부담합니다.</li><li><strong>수령 후 30일이 지난 경우:</strong> 고객이 배송비를 부담합니다.</li></ul>$faq$, 320),
    ('ko', '손상된 제품을 반송해야 하나요?', $faq$<p>대부분의 경우 <strong>아니요</strong>. 일반적으로 손상 부위가 잘 보이는 사진과 동영상이면 충분합니다. 검사를 위해 제품을 반송해야 하는 경우에는 반품 승인을 발급해 드립니다.</p>$faq$, 330),

    ('it', 'Qual è il periodo di garanzia delle vostre ruote?', $faq$<p>Per tutte le ruote e i cerchi idonei sono disponibili due opzioni di copertura:</p><ul><li><strong>Garanzia standard:</strong> 5 anni dalla data di acquisto, inclusa per impostazione predefinita.</li><li><strong>Garanzia a vita:</strong> disponibile come estensione al costo di 100 USD per cerchio.</li></ul>$faq$, 110),
    ('it', 'Che cosa copre la garanzia?', $faq$<p>La garanzia copre i <strong>difetti di fabbricazione</strong> dei materiali e della lavorazione. Se un difetto causa un cedimento strutturale durante il periodo di garanzia, sostituiremo il cerchio.</p>$faq$, 120),
    ('it', 'La garanzia è trasferibile?', $faq$<p>No. La garanzia si applica solo all’<strong>acquirente originale</strong> e non è trasferibile. Per ogni richiesta è necessario fornire una prova d’acquisto valida.</p>$faq$, 130),
    ('it', 'Che cosa non è coperto dalla garanzia?', $faq$<p>La garanzia non copre i danni causati da <strong>montaggio improprio</strong>, uso di componenti incompatibili, modifiche non autorizzate o normale usura. I danni accidentali, come quelli dovuti a cadute, sono coperti dalla nostra politica di sostituzione in caso di incidente.</p>$faq$, 140),
    ('it', 'Cosa succede se il mio cerchio è fuori produzione?', $faq$<p>Se la sostituzione in garanzia viene approvata ma il tuo modello di cerchio è fuori produzione, ti offriremo senza costi aggiuntivi il <strong>modello equivalente più recente</strong>.</p>$faq$, 150),
    ('it', 'Offrite la sostituzione in caso di incidente?', $faq$<p>Sì. Offriamo una <strong>politica di sostituzione in caso di incidente</strong> per i danni accidentali (ad esempio cadute, salti o impatti con pietre) non coperti dalla garanzia standard.</p>$faq$, 210),
    ('it', 'Quali sono le condizioni per la sostituzione in caso di incidente?', $faq$<p>La copertura è valida per <strong>3 anni</strong> dalla data di acquisto. Puoi ricevere un cerchio sostitutivo con uno <strong>sconto del 10%</strong>.</p>$faq$, 220),
    ('it', 'Come posso presentare una richiesta di garanzia?', $faq$<p>Puoi inviare la richiesta direttamente da questa pagina, nella scheda <strong>«Richiesta di garanzia»</strong>. Tieni a portata di mano il numero dell’ordine, le foto e una descrizione del problema.</p>$faq$, 310),
    ('it', 'Chi paga le spese di spedizione?', $faq$<p>La responsabilità delle spese di spedizione dipende da quando viene presentata la richiesta:</p><ul><li><strong>Entro 30 giorni dalla ricezione:</strong> le spese di spedizione sono a nostro carico.</li><li><strong>Dopo 30 giorni:</strong> le spese di spedizione sono a carico del cliente.</li></ul>$faq$, 320),
    ('it', 'Devo restituire il prodotto danneggiato?', $faq$<p>Nella maggior parte dei casi, <strong>no</strong>. Di solito sono sufficienti foto e video nitidi del danno. Se dovremo ricevere l’articolo per un’ispezione, emetteremo un’autorizzazione al reso.</p>$faq$, 330),

    ('pt', 'Qual é o período de garantia das vossas rodas?', $faq$<p>Estão disponíveis duas opções de cobertura para todas as rodas e jantes elegíveis:</p><ul><li><strong>Garantia padrão:</strong> 5 anos a partir da data de compra, incluída por predefinição.</li><li><strong>Garantia vitalícia:</strong> disponível como atualização por 100 USD por jante.</li></ul>$faq$, 110),
    ('pt', 'O que está coberto pela garantia?', $faq$<p>A garantia cobre <strong>defeitos de fabrico</strong> nos materiais e na mão de obra. Se ocorrer uma falha estrutural causada por um defeito durante o período de garantia, substituiremos a jante.</p>$faq$, 120),
    ('pt', 'A garantia é transferível?', $faq$<p>Não. A garantia aplica-se apenas ao <strong>comprador original</strong> e não é transferível. É necessário apresentar um comprovativo de compra válido para qualquer reclamação.</p>$faq$, 130),
    ('pt', 'O que não está coberto pela garantia?', $faq$<p>A garantia não cobre danos causados por <strong>montagem incorreta</strong>, utilização de peças incompatíveis, modificações não autorizadas ou desgaste normal. Os danos acidentais, como quedas, são abrangidos pela nossa política de substituição em caso de acidente.</p>$faq$, 140),
    ('pt', 'O que acontece se a minha jante deixar de ser fabricada?', $faq$<p>Se a substituição ao abrigo da garantia for aprovada, mas o seu modelo de jante já não for fabricado, iremos oferecer-lhe o <strong>modelo equivalente mais recente</strong> sem custos adicionais.</p>$faq$, 150),
    ('pt', 'Oferecem substituição em caso de acidente?', $faq$<p>Sim. Oferecemos uma <strong>política de substituição em caso de acidente</strong> para danos acidentais (por exemplo, quedas, saltos ou impactos de pedras) que não estejam cobertos pela garantia padrão.</p>$faq$, 210),
    ('pt', 'Quais são as condições da substituição em caso de acidente?', $faq$<p>Esta cobertura é válida durante <strong>3 anos</strong> a partir da data de compra. Pode receber uma jante de substituição com um <strong>desconto de 10%</strong>.</p>$faq$, 220),
    ('pt', 'Como posso apresentar um pedido de garantia?', $faq$<p>Pode apresentar o pedido diretamente nesta página, no separador <strong>«Pedido de garantia»</strong>. Tenha à mão o número da encomenda, fotografias e uma descrição do problema.</p>$faq$, 310),
    ('pt', 'Quem paga os custos de envio?', $faq$<p>A responsabilidade pelos custos de envio depende do momento em que o pedido é apresentado:</p><ul><li><strong>Até 30 dias após a receção:</strong> pagamos os custos de envio.</li><li><strong>Após 30 dias:</strong> os custos de envio ficam a cargo do cliente.</li></ul>$faq$, 320),
    ('pt', 'Tenho de devolver o produto danificado?', $faq$<p>Na maioria dos casos, <strong>não</strong>. Normalmente, bastam fotografias e vídeos nítidos dos danos. Se precisarmos de receber o artigo para inspeção, emitiremos uma autorização de devolução.</p>$faq$, 330),

    ('ru', 'Каков срок гарантии на ваши колеса?', $faq$<p>Для всех подходящих колес и ободов доступны два варианта гарантии:</p><ul><li><strong>Стандартная гарантия:</strong> 5 лет со дня покупки, включена по умолчанию.</li><li><strong>Пожизненная гарантия:</strong> доступна как дополнительная опция за 100 USD за обод.</li></ul>$faq$, 110),
    ('ru', 'Что покрывает гарантия?', $faq$<p>Гарантия покрывает <strong>производственные дефекты</strong> материалов и изготовления. Если в течение гарантийного срока из-за дефекта произойдет структурная поломка, мы заменим обод.</p>$faq$, 120),
    ('ru', 'Можно ли передать гарантию другому владельцу?', $faq$<p>Нет. Гарантия распространяется только на <strong>первоначального покупателя</strong> и не передается другому владельцу. Для любого обращения по гарантии необходимо предоставить действительное подтверждение покупки.</p>$faq$, 130),
    ('ru', 'На что гарантия не распространяется?', $faq$<p>Гарантия не покрывает повреждения из-за <strong>неправильной сборки</strong>, использования несовместимых деталей, несанкционированных изменений или обычного износа. Случайные повреждения, например при падениях, покрываются нашей программой замены после аварии.</p>$faq$, 140),
    ('ru', 'Что будет, если мой обод снимут с производства?', $faq$<p>Если гарантийная замена одобрена, но ваша модель обода больше не выпускается, мы бесплатно предложим вам <strong>самую новую аналогичную модель</strong>.</p>$faq$, 150),
    ('ru', 'Предусмотрена ли замена после аварии?', $faq$<p>Да. Для случайных повреждений, не покрываемых стандартной гарантией (например, после падения, прыжка или удара камнем), действует наша <strong>программа замены после аварии</strong>.</p>$faq$, 210),
    ('ru', 'Каковы условия замены после аварии?', $faq$<p>Эта программа действует <strong>3 года</strong> со дня покупки. Вы можете получить новый обод со <strong>скидкой 10%</strong>.</p>$faq$, 220),
    ('ru', 'Как подать гарантийную заявку?', $faq$<p>Подать заявку можно прямо на этой странице во вкладке <strong>«Гарантийная заявка»</strong>. Подготовьте номер заказа, фотографии и описание проблемы.</p>$faq$, 310),
    ('ru', 'Кто оплачивает доставку?', $faq$<p>Ответственность за оплату доставки зависит от времени подачи заявки:</p><ul><li><strong>В течение 30 дней после получения:</strong> доставку оплачиваем мы.</li><li><strong>По истечении 30 дней:</strong> доставку оплачивает покупатель.</li></ul>$faq$, 320),
    ('ru', 'Нужно ли возвращать поврежденный товар?', $faq$<p>В большинстве случаев <strong>нет</strong>. Обычно достаточно четких фотографий и видео повреждений. Если товар потребуется вернуть для проверки, мы оформим разрешение на возврат.</p>$faq$, 330),

    ('ar', 'ما مدة ضمان عجلاتكم؟', $faq$<p>يتوفر خياران للتغطية لجميع العجلات والجنوط المؤهلة:</p><ul><li><strong>الضمان القياسي:</strong> 5 سنوات من تاريخ الشراء، ومشمول تلقائيًا.</li><li><strong>الضمان مدى الحياة:</strong> يتوفر كترقية مقابل 100 USD لكل جنط.</li></ul>$faq$, 110),
    ('ar', 'ما الذي يغطيه الضمان؟', $faq$<p>يغطي الضمان <strong>عيوب التصنيع</strong> في المواد وجودة الصنع. إذا حدث عطل هيكلي بسبب عيب خلال فترة الضمان، فسنستبدل الجنط.</p>$faq$, 120),
    ('ar', 'هل يمكن نقل الضمان إلى شخص آخر؟', $faq$<p>لا. يسري الضمان على <strong>المشتري الأصلي</strong> فقط ولا يمكن نقله. يجب تقديم إثبات شراء صالح عند تقديم أي مطالبة بالضمان.</p>$faq$, 130),
    ('ar', 'ما الحالات التي لا يغطيها الضمان؟', $faq$<p>لا يغطي الضمان الأضرار الناتجة عن <strong>التجميع غير الصحيح</strong> أو استخدام قطع غير متوافقة أو إجراء تعديلات غير مصرح بها أو الاستهلاك المعتاد. وتغطي سياسة الاستبدال بعد الحوادث الأضرار العرضية، مثل أضرار السقوط.</p>$faq$, 140),
    ('ar', 'ماذا يحدث إذا توقف إنتاج الجنط الخاص بي؟', $faq$<p>إذا تمت الموافقة على الاستبدال بموجب الضمان، لكن طراز الجنط الخاص بك لم يعد يُنتج، فسنقدم لك <strong>أحدث طراز مكافئ</strong> من دون تكلفة إضافية.</p>$faq$, 150),
    ('ar', 'هل توفرون الاستبدال بعد الحوادث؟', $faq$<p>نعم. نوفر <strong>سياسة الاستبدال بعد الحوادث</strong> للأضرار العرضية، مثل السقوط أو القفز أو الاصطدام بالصخور، التي لا يغطيها الضمان القياسي.</p>$faq$, 210),
    ('ar', 'ما شروط الاستبدال بعد الحوادث؟', $faq$<p>تسري هذه التغطية لمدة <strong>3 سنوات</strong> من تاريخ الشراء. ويمكنك الحصول على جنط بديل مع <strong>خصم 10%</strong>.</p>$faq$, 220),
    ('ar', 'كيف أقدم مطالبة بالضمان؟', $faq$<p>يمكنك تقديم المطالبة مباشرةً من هذه الصفحة ضمن علامة التبويب <strong>«تقديم مطالبة بالضمان»</strong>. يُرجى تجهيز رقم الطلب والصور ووصف للمشكلة.</p>$faq$, 310),
    ('ar', 'من يتحمل تكاليف الشحن؟', $faq$<p>تتحدد مسؤولية تكاليف الشحن بحسب موعد تقديم المطالبة:</p><ul><li><strong>خلال 30 يومًا من الاستلام:</strong> نتحمل تكاليف الشحن.</li><li><strong>بعد مرور 30 يومًا:</strong> يتحمل العميل تكاليف الشحن.</li></ul>$faq$, 320),
    ('ar', 'هل يجب إعادة المنتج التالف؟', $faq$<p>في معظم الحالات، <strong>لا</strong>. نكتفي عادةً بصور ومقاطع فيديو واضحة للضرر. وإذا احتجنا إلى إعادة المنتج لفحصه، فسنصدر لك تصريح إرجاع.</p>$faq$, 330),

    ('nl', 'Hoe lang is de garantie op jullie wielen?', $faq$<p>Voor alle in aanmerking komende wielen en velgen zijn er twee garantieopties:</p><ul><li><strong>Standaardgarantie:</strong> 5 jaar vanaf de aankoopdatum, standaard inbegrepen.</li><li><strong>Levenslange garantie:</strong> als upgrade verkrijgbaar voor 100 USD per velg.</li></ul>$faq$, 110),
    ('nl', 'Wat valt er onder de garantie?', $faq$<p>De garantie dekt <strong>fabricagefouten</strong> in materiaal en vakmanschap. Als er tijdens de garantieperiode door een defect een structureel probleem ontstaat, vervangen we de velg.</p>$faq$, 120),
    ('nl', 'Is de garantie overdraagbaar?', $faq$<p>Nee. De garantie geldt alleen voor de <strong>oorspronkelijke koper</strong> en is niet overdraagbaar. Voor elke garantieclaim is een geldig aankoopbewijs vereist.</p>$faq$, 130),
    ('nl', 'Wat valt niet onder de garantie?', $faq$<p>De garantie dekt geen schade door <strong>onjuiste montage</strong>, het gebruik van incompatibele onderdelen, ongeoorloofde aanpassingen of normale slijtage. Onopzettelijke schade, zoals schade door een val, valt onder ons crashvervangingsbeleid.</p>$faq$, 140),
    ('nl', 'Wat gebeurt er als mijn velg niet meer wordt gemaakt?', $faq$<p>Als een vervanging onder garantie wordt goedgekeurd maar jouw velgmodel niet meer wordt gemaakt, bieden we je kosteloos het <strong>nieuwste gelijkwaardige model</strong> aan.</p>$faq$, 150),
    ('nl', 'Bieden jullie vervanging na een crash aan?', $faq$<p>Ja. Voor onopzettelijke schade, bijvoorbeeld door een val, sprong of steenslag, die niet onder de standaardgarantie valt, bieden we ons <strong>crashvervangingsbeleid</strong>.</p>$faq$, 210),
    ('nl', 'Wat zijn de voorwaarden voor vervanging na een crash?', $faq$<p>Deze dekking geldt <strong>3 jaar</strong> vanaf de aankoopdatum. Je kunt een vervangende velg krijgen met <strong>10% korting</strong>.</p>$faq$, 220),
    ('nl', 'Hoe dien ik een garantieclaim in?', $faq$<p>Je kunt de claim rechtstreeks op deze pagina indienen via het tabblad <strong>‘Garantie indienen’</strong>. Houd je bestelnummer, foto’s en een beschrijving van het probleem bij de hand.</p>$faq$, 310),
    ('nl', 'Wie betaalt de verzendkosten?', $faq$<p>Wie de verzendkosten betaalt, hangt af van het moment waarop de claim wordt ingediend:</p><ul><li><strong>Binnen 30 dagen na ontvangst:</strong> wij betalen de verzendkosten.</li><li><strong>Na 30 dagen:</strong> de klant betaalt de verzendkosten.</li></ul>$faq$, 320),
    ('nl', 'Moet ik het beschadigde product retourneren?', $faq$<p>In de meeste gevallen <strong>niet</strong>. Duidelijke foto’s en video’s van de schade zijn doorgaans voldoende. Als we het artikel voor inspectie moeten ontvangen, geven we een retourtoestemming af.</p>$faq$, 330),

    ('tr', 'Tekerleklerinizin garanti süresi ne kadar?', $faq$<p>Uygun jant ve tekerlekler için iki garanti seçeneği sunuyoruz:</p><ul><li><strong>Standart garanti:</strong> Satın alma tarihinden itibaren 5 yıl, varsayılan olarak dahildir.</li><li><strong>Ömür boyu garanti:</strong> Jant başına 100 USD karşılığında yükseltme olarak sunulur.</li></ul>$faq$, 110),
    ('tr', 'Garanti neleri kapsar?', $faq$<p>Garanti, malzeme ve işçilikteki <strong>üretim kusurlarını</strong> kapsar. Garanti süresi içinde bir kusur nedeniyle yapısal arıza oluşursa jantı değiştiririz.</p>$faq$, 120),
    ('tr', 'Garanti devredilebilir mi?', $faq$<p>Hayır. Garanti yalnızca <strong>ilk alıcı</strong> için geçerlidir ve devredilemez. Tüm garanti taleplerinde geçerli bir satın alma belgesi gerekir.</p>$faq$, 130),
    ('tr', 'Garanti neleri kapsamaz?', $faq$<p><strong>Yanlış montajdan</strong>, uyumsuz parça kullanımından, yetkisiz değişikliklerden veya normal aşınmadan kaynaklanan hasarlar garanti kapsamında değildir. Çarpışma gibi kazara oluşan hasarlar Kaza Sonrası Değişim Politikamız kapsamındadır.</p>$faq$, 140),
    ('tr', 'Jantımın üretimi durdurulursa ne olur?', $faq$<p>Garanti kapsamında değişim onaylanır ancak jant modeliniz artık üretilmiyorsa, ek ücret almadan size <strong>en yeni eşdeğer modeli</strong> sunarız.</p>$faq$, 150),
    ('tr', 'Kaza sonrası değişim hizmeti sunuyor musunuz?', $faq$<p>Evet. Standart garanti kapsamında olmayan düşme, atlama veya taşa çarpma gibi kazara oluşan hasarlar için <strong>Kaza Sonrası Değişim Politikası</strong> sunuyoruz.</p>$faq$, 210),
    ('tr', 'Kaza sonrası değişim koşulları nelerdir?', $faq$<p>Bu kapsam, satın alma tarihinden itibaren <strong>3 yıl</strong> geçerlidir. Yedek jantı <strong>%10 indirimle</strong> alabilirsiniz.</p>$faq$, 220),
    ('tr', 'Garanti talebini nasıl iletebilirim?', $faq$<p>Talebinizi bu sayfadaki <strong>“Garanti Talebi Gönder”</strong> sekmesinden doğrudan iletebilirsiniz. Sipariş numaranızı, fotoğrafları ve sorunun açıklamasını hazır bulundurun.</p>$faq$, 310),
    ('tr', 'Kargo ücretini kim karşılar?', $faq$<p>Kargo ücretini kimin karşılayacağı, talebin ne zaman iletildiğine bağlıdır:</p><ul><li><strong>Teslim aldıktan sonraki 30 gün içinde:</strong> Kargo ücretini biz karşılarız.</li><li><strong>30 günden sonra:</strong> Kargo ücretini müşteri karşılar.</li></ul>$faq$, 320),
    ('tr', 'Hasarlı ürünü geri göndermem gerekiyor mu?', $faq$<p>Çoğu durumda <strong>hayır</strong>. Genellikle hasarı gösteren net fotoğraf ve videolar yeterlidir. İnceleme için ürünü geri almamız gerekirse iade onayı veririz.</p>$faq$, 330),

    ('id', 'Berapa lama masa garansi roda Anda?', $faq$<p>Tersedia dua pilihan perlindungan untuk roda dan rim yang memenuhi syarat:</p><ul><li><strong>Garansi standar:</strong> 5 tahun sejak tanggal pembelian, sudah termasuk secara default.</li><li><strong>Garansi seumur hidup:</strong> tersedia sebagai peningkatan dengan biaya USD 100 per rim.</li></ul>$faq$, 110),
    ('id', 'Apa saja yang ditanggung garansi?', $faq$<p>Garansi mencakup <strong>cacat produksi</strong> pada bahan dan pengerjaan. Jika terjadi kerusakan struktural akibat cacat selama masa garansi, kami akan mengganti rim tersebut.</p>$faq$, 120),
    ('id', 'Apakah garansi dapat dialihkan?', $faq$<p>Tidak. Garansi hanya berlaku bagi <strong>pembeli pertama</strong> dan tidak dapat dialihkan. Bukti pembelian yang valid wajib disertakan untuk setiap klaim garansi.</p>$faq$, 130),
    ('id', 'Apa yang tidak ditanggung garansi?', $faq$<p>Garansi tidak mencakup kerusakan akibat <strong>perakitan yang tidak tepat</strong>, penggunaan komponen yang tidak kompatibel, modifikasi tanpa izin, atau keausan normal. Kerusakan akibat kecelakaan, seperti jatuh atau tabrakan, ditanggung oleh Kebijakan Penggantian Akibat Kecelakaan kami.</p>$faq$, 140),
    ('id', 'Bagaimana jika rim saya sudah tidak diproduksi?', $faq$<p>Jika penggantian dalam garansi disetujui tetapi model rim Anda sudah tidak diproduksi, kami akan menggantinya dengan <strong>model setara terbaru</strong> tanpa biaya tambahan.</p>$faq$, 150),
    ('id', 'Apakah Anda menyediakan penggantian akibat kecelakaan?', $faq$<p>Ya. Kami menyediakan <strong>Kebijakan Penggantian Akibat Kecelakaan</strong> untuk kerusakan tidak disengaja, seperti akibat jatuh, melompat, atau terbentur batu, yang tidak ditanggung oleh garansi standar.</p>$faq$, 210),
    ('id', 'Apa ketentuan penggantian akibat kecelakaan?', $faq$<p>Perlindungan ini berlaku selama <strong>3 tahun</strong> sejak tanggal pembelian. Anda dapat memperoleh rim pengganti dengan <strong>diskon 10%</strong>.</p>$faq$, 220),
    ('id', 'Bagaimana cara mengajukan klaim garansi?', $faq$<p>Anda dapat mengajukan klaim langsung di halaman ini melalui tab <strong>“Ajukan Garansi”</strong>. Siapkan nomor pesanan, foto, dan penjelasan masalahnya.</p>$faq$, 310),
    ('id', 'Siapa yang menanggung biaya pengiriman?', $faq$<p>Pihak yang menanggung biaya pengiriman bergantung pada waktu klaim diajukan:</p><ul><li><strong>Dalam 30 hari setelah barang diterima:</strong> kami menanggung biaya pengiriman.</li><li><strong>Setelah 30 hari:</strong> pelanggan menanggung biaya pengiriman.</li></ul>$faq$, 320),
    ('id', 'Apakah saya harus mengembalikan produk yang rusak?', $faq$<p>Dalam kebanyakan kasus, <strong>tidak</strong>. Biasanya foto dan video kerusakan yang jelas sudah cukup. Jika barang perlu dikembalikan untuk diperiksa, kami akan menerbitkan otorisasi pengembalian.</p>$faq$, 330),

    ('th', 'ล้อของคุณมีระยะเวลารับประกันเท่าใด?', $faq$<p>ล้อและขอบล้อที่เข้าเงื่อนไขมีตัวเลือกความคุ้มครอง 2 แบบ:</p><ul><li><strong>การรับประกันมาตรฐาน:</strong> 5 ปีนับจากวันที่ซื้อ รวมมาให้โดยอัตโนมัติ</li><li><strong>การรับประกันตลอดอายุการใช้งาน:</strong> เลือกอัปเกรดได้ในราคา 100 USD ต่อขอบล้อ</li></ul>$faq$, 110),
    ('th', 'การรับประกันครอบคลุมอะไรบ้าง?', $faq$<p>การรับประกันครอบคลุม<strong>ข้อบกพร่องจากการผลิต</strong>ของวัสดุและฝีมือการผลิต หากเกิดความเสียหายต่อโครงสร้างจากข้อบกพร่องภายในระยะรับประกัน เราจะเปลี่ยนขอบล้อให้</p>$faq$, 120),
    ('th', 'สามารถโอนการรับประกันได้หรือไม่?', $faq$<p>ไม่ได้ การรับประกันมีผลเฉพาะกับ<strong>ผู้ซื้อรายแรก</strong>และไม่สามารถโอนได้ ต้องแสดงหลักฐานการซื้อที่ถูกต้องเมื่อยื่นคำขอรับประกันทุกครั้ง</p>$faq$, 130),
    ('th', 'การรับประกันไม่ครอบคลุมกรณีใดบ้าง?', $faq$<p>การรับประกันไม่ครอบคลุมความเสียหายจาก<strong>การประกอบที่ไม่ถูกต้อง</strong> การใช้ชิ้นส่วนที่เข้ากันไม่ได้ การดัดแปลงโดยไม่ได้รับอนุญาต หรือการสึกหรอตามปกติ ความเสียหายจากอุบัติเหตุ เช่น การล้ม อยู่ภายใต้นโยบายเปลี่ยนสินค้ากรณีเกิดอุบัติเหตุของเรา</p>$faq$, 140),
    ('th', 'จะเกิดอะไรขึ้นหากขอบล้อของฉันเลิกผลิตแล้ว?', $faq$<p>หากอนุมัติการเปลี่ยนสินค้าตามการรับประกันแล้ว แต่ขอบล้อรุ่นนั้นเลิกผลิต เราจะเปลี่ยนเป็น<strong>รุ่นเทียบเท่าล่าสุด</strong>ให้โดยไม่มีค่าใช้จ่ายเพิ่มเติม</p>$faq$, 150),
    ('th', 'มีบริการเปลี่ยนสินค้าเมื่อเกิดอุบัติเหตุหรือไม่?', $faq$<p>มี เรามี<strong>นโยบายเปลี่ยนสินค้ากรณีเกิดอุบัติเหตุ</strong>สำหรับความเสียหายจากอุบัติเหตุ เช่น การล้ม การกระโดด หรือการกระแทกหิน ซึ่งไม่อยู่ในการรับประกันมาตรฐาน</p>$faq$, 210),
    ('th', 'เงื่อนไขการเปลี่ยนสินค้ากรณีเกิดอุบัติเหตุมีอะไรบ้าง?', $faq$<p>ความคุ้มครองนี้มีผลเป็นเวลา<strong>3 ปี</strong>นับจากวันที่ซื้อ คุณสามารถรับขอบล้อทดแทนโดย<strong>ได้ส่วนลด 10%</strong></p>$faq$, 220),
    ('th', 'ฉันจะยื่นคำขอรับประกันได้อย่างไร?', $faq$<p>คุณยื่นคำขอได้โดยตรงจากแท็บ<strong>“ยื่นคำขอรับประกัน”</strong>ในหน้านี้ โปรดเตรียมหมายเลขคำสั่งซื้อ รูปถ่าย และคำอธิบายปัญหาให้พร้อม</p>$faq$, 310),
    ('th', 'ใครเป็นผู้รับผิดชอบค่าจัดส่ง?', $faq$<p>ผู้รับผิดชอบค่าจัดส่งขึ้นอยู่กับเวลาที่ยื่นคำขอ:</p><ul><li><strong>ภายใน 30 วันหลังได้รับสินค้า:</strong> เรารับผิดชอบค่าจัดส่ง</li><li><strong>หลังจาก 30 วัน:</strong> ลูกค้ารับผิดชอบค่าจัดส่ง</li></ul>$faq$, 320),
    ('th', 'ต้องส่งสินค้าที่เสียหายคืนหรือไม่?', $faq$<p>ส่วนใหญ่แล้ว<strong>ไม่ต้อง</strong> โดยปกติเราต้องการเพียงรูปถ่ายและวิดีโอความเสียหายที่ชัดเจน หากจำเป็นต้องส่งสินค้ากลับมาตรวจสอบ เราจะออกใบอนุมัติการคืนสินค้าให้</p>$faq$, 330),

    ('sv', 'Hur lång garantitid har era hjul?', $faq$<p>Vi erbjuder två garantialternativ för alla hjul och fälgar som omfattas:</p><ul><li><strong>Standardgaranti:</strong> 5 år från inköpsdatumet, ingår som standard.</li><li><strong>Livstidsgaranti:</strong> finns som uppgradering för 100 USD per fälg.</li></ul>$faq$, 110),
    ('sv', 'Vad täcker garantin?', $faq$<p>Garantin täcker <strong>tillverkningsfel</strong> i material och utförande. Om ett fel orsakar ett strukturellt haveri under garantitiden byter vi ut fälgen.</p>$faq$, 120),
    ('sv', 'Kan garantin överlåtas?', $faq$<p>Nej. Garantin gäller endast den <strong>ursprungliga köparen</strong> och kan inte överlåtas. Ett giltigt köpbevis krävs för alla garantianspråk.</p>$faq$, 130),
    ('sv', 'Vad täcks inte av garantin?', $faq$<p>Garantin täcker inte skador som orsakas av <strong>felaktig montering</strong>, inkompatibla delar, obehöriga ändringar eller normalt slitage. Olycksskador, till exempel efter en krasch, omfattas av vår policy för olycksbyte.</p>$faq$, 140),
    ('sv', 'Vad händer om min fälg har utgått?', $faq$<p>Om ett garantiutbyte godkänns men din fälgmodell har utgått erbjuder vi dig den <strong>senaste motsvarande modellen</strong> utan extra kostnad.</p>$faq$, 150),
    ('sv', 'Erbjuder ni byte vid olycksskador?', $faq$<p>Ja. Vi erbjuder en <strong>policy för olycksbyte</strong> vid olycksskador som inte täcks av standardgarantin, till exempel krascher, hopp eller stenskott.</p>$faq$, 210),
    ('sv', 'Vilka villkor gäller för olycksbyte?', $faq$<p>Skyddet gäller i <strong>3 år</strong> från inköpsdatumet. Du kan få en ersättningsfälg med <strong>10 % rabatt</strong>.</p>$faq$, 220),
    ('sv', 'Hur gör jag en garantiansökan?', $faq$<p>Du kan skicka in ansökan direkt på den här sidan under fliken <strong>”Garantiansökan”</strong>. Ha ordernumret, foton och en beskrivning av problemet till hands.</p>$faq$, 310),
    ('sv', 'Vem står för fraktkostnaderna?', $faq$<p>Vem som står för frakten beror på när garantianspråket görs:</p><ul><li><strong>Inom 30 dagar efter mottagandet:</strong> vi står för fraktkostnaderna.</li><li><strong>Efter 30 dagar:</strong> kunden står för fraktkostnaderna.</li></ul>$faq$, 320),
    ('sv', 'Måste jag returnera den skadade produkten?', $faq$<p>I de flesta fall <strong>nej</strong>. Tydliga foton och videor av skadan räcker vanligtvis. Om vi behöver få tillbaka varan för inspektion utfärdar vi ett returgodkännande.</p>$faq$, 330),

    ('da', 'Hvor lang er garantiperioden for jeres hjul?', $faq$<p>Der er to garantimuligheder for alle hjul og fælge, der er dækket:</p><ul><li><strong>Standardgaranti:</strong> 5 år fra købsdatoen, inkluderet som standard.</li><li><strong>Livstidsgaranti:</strong> fås som en opgradering til 100 USD pr. fælg.</li></ul>$faq$, 110),
    ('da', 'Hvad dækker garantien?', $faq$<p>Garantien dækker <strong>produktionsfejl</strong> i materialer og udførelse. Hvis en fejl medfører et strukturelt svigt i garantiperioden, udskifter vi fælgen.</p>$faq$, 120),
    ('da', 'Kan garantien overdrages?', $faq$<p>Nej. Garantien gælder kun for den <strong>oprindelige køber</strong> og kan ikke overdrages. Der kræves gyldigt købsbevis ved alle garantikrav.</p>$faq$, 130),
    ('da', 'Hvad dækker garantien ikke?', $faq$<p>Garantien dækker ikke skader som følge af <strong>forkert montering</strong>, brug af inkompatible dele, uautoriserede ændringer eller normal slitage. Uheldsskader, f.eks. efter styrt, er dækket af vores politik for udskiftning efter uheld.</p>$faq$, 140),
    ('da', 'Hvad sker der, hvis min fælg udgår?', $faq$<p>Hvis en udskiftning under garantien godkendes, men din fælgmodel er udgået, tilbyder vi dig den <strong>nyeste tilsvarende model</strong> uden ekstra omkostninger.</p>$faq$, 150),
    ('da', 'Tilbyder I udskiftning efter uheld?', $faq$<p>Ja. Vi tilbyder en <strong>politik for udskiftning efter uheld</strong> ved hændelige skader, f.eks. styrt, spring eller stenslag, som ikke er dækket af standardgarantien.</p>$faq$, 210),
    ('da', 'Hvilke vilkår gælder for udskiftning efter uheld?', $faq$<p>Dækningen gælder i <strong>3 år</strong> fra købsdatoen. Du kan få en erstatningsfælg med <strong>10 % rabat</strong>.</p>$faq$, 220),
    ('da', 'Hvordan indsender jeg et garantikrav?', $faq$<p>Du kan indsende kravet direkte på denne side under fanen <strong>”Indsend garantikrav”</strong>. Hav ordrenummer, billeder og en beskrivelse af problemet klar.</p>$faq$, 310),
    ('da', 'Hvem betaler forsendelsesomkostningerne?', $faq$<p>Hvem der betaler forsendelsen, afhænger af, hvornår kravet indsendes:</p><ul><li><strong>Inden for 30 dage efter modtagelsen:</strong> Vi betaler forsendelsesomkostningerne.</li><li><strong>Efter 30 dage:</strong> Kunden betaler forsendelsesomkostningerne.</li></ul>$faq$, 320),
    ('da', 'Skal jeg returnere det beskadigede produkt?', $faq$<p>I de fleste tilfælde <strong>nej</strong>. Tydelige billeder og videoer af skaden er normalt tilstrækkeligt. Hvis vi har brug for at få varen retur til inspektion, udsteder vi en returgodkendelse.</p>$faq$, 330),

    ('fi', 'Kuinka pitkä pyörien takuu on?', $faq$<p>Kaikille takuun piiriin kuuluville kiekoille ja vanteille on kaksi takuuvaihtoehtoa:</p><ul><li><strong>Perustakuu:</strong> 5 vuotta ostopäivästä, sisältyy oletusarvoisesti.</li><li><strong>Elinikäinen takuu:</strong> saatavilla päivityksenä hintaan 100 USD vannetta kohti.</li></ul>$faq$, 110),
    ('fi', 'Mitä takuu kattaa?', $faq$<p>Takuu kattaa materiaalien ja työn <strong>valmistusvirheet</strong>. Jos virhe aiheuttaa rakenteellisen rikkoutumisen takuuaikana, vaihdamme vanteen.</p>$faq$, 120),
    ('fi', 'Voiko takuun siirtää toiselle omistajalle?', $faq$<p>Ei. Takuu koskee vain <strong>alkuperäistä ostajaa</strong>, eikä sitä voi siirtää. Kaikki takuuvaatimukset edellyttävät voimassa olevaa ostotositetta.</p>$faq$, 130),
    ('fi', 'Mitä takuu ei kata?', $faq$<p>Takuu ei kata vaurioita, jotka johtuvat <strong>virheellisestä kokoonpanosta</strong>, yhteensopimattomien osien käytöstä, luvattomista muutoksista tai normaalista kulumisesta. Onnettomuuksissa syntyneet vauriot, kuten kaatumisesta aiheutuneet vauriot, kuuluvat Crash Replacement -käytäntömme piiriin.</p>$faq$, 140),
    ('fi', 'Mitä tapahtuu, jos vannettani ei enää valmisteta?', $faq$<p>Jos takuuvaihto hyväksytään mutta vannemalliasi ei enää valmisteta, tarjoamme tilalle <strong>uusimman vastaavan mallin</strong> ilman lisämaksua.</p>$faq$, 150),
    ('fi', 'Tarjoatteko vaihtoa onnettomuusvaurioiden varalta?', $faq$<p>Kyllä. Tarjoamme <strong>Crash Replacement -käytännön</strong> vahingossa syntyneille vaurioille, joita perustakuu ei kata, kuten kaatumisen, hypyn tai kiveniskun aiheuttamille vaurioille.</p>$faq$, 210),
    ('fi', 'Mitkä ovat onnettomuuden jälkeisen vaihdon ehdot?', $faq$<p>Tämä turva on voimassa <strong>3 vuotta</strong> ostopäivästä. Voit saada korvaavan vanteen <strong>10 %:n alennuksella</strong>.</p>$faq$, 220),
    ('fi', 'Miten teen takuuvaatimuksen?', $faq$<p>Voit tehdä vaatimuksen suoraan tämän sivun <strong>”Takuuhakemus”</strong>-välilehdellä. Pidä tilausnumero, kuvat ja ongelman kuvaus valmiina.</p>$faq$, 310),
    ('fi', 'Kuka maksaa toimituskulut?', $faq$<p>Toimituskulujen maksaja riippuu siitä, milloin takuuvaatimus tehdään:</p><ul><li><strong>30 päivän kuluessa vastaanottamisesta:</strong> me maksamme toimituskulut.</li><li><strong>Yli 30 päivän kuluttua:</strong> asiakas maksaa toimituskulut.</li></ul>$faq$, 320),
    ('fi', 'Pitääkö vaurioitunut tuote palauttaa?', $faq$<p>Useimmissa tapauksissa <strong>ei</strong>. Yleensä selkeät kuvat ja videot vaurioista riittävät. Jos tuote täytyy palauttaa tarkastusta varten, annamme palautusluvan.</p>$faq$, 330),

    ('hi', 'आपके पहियों की वारंटी कितने समय की है?', $faq$<p>पात्र पहियों और रिम के लिए दो वारंटी विकल्प उपलब्ध हैं:</p><ul><li><strong>मानक वारंटी:</strong> खरीद की तारीख से 5 वर्ष, डिफ़ॉल्ट रूप से शामिल।</li><li><strong>आजीवन वारंटी:</strong> प्रति रिम USD 100 देकर अपग्रेड के रूप में उपलब्ध।</li></ul>$faq$, 110),
    ('hi', 'वारंटी में क्या-क्या शामिल है?', $faq$<p>वारंटी सामग्री और कारीगरी में <strong>निर्माण दोषों</strong> को कवर करती है। वारंटी अवधि के दौरान किसी दोष के कारण संरचनात्मक खराबी होने पर हम रिम बदल देंगे।</p>$faq$, 120),
    ('hi', 'क्या वारंटी किसी और को ट्रांसफ़र की जा सकती है?', $faq$<p>नहीं। वारंटी केवल <strong>मूल खरीदार</strong> पर लागू होती है और इसे ट्रांसफ़र नहीं किया जा सकता। हर वारंटी दावे के लिए खरीद का वैध प्रमाण देना आवश्यक है।</p>$faq$, 130),
    ('hi', 'वारंटी में क्या शामिल नहीं है?', $faq$<p><strong>गलत असेंबली</strong>, असंगत पुर्ज़ों के उपयोग, बिना अनुमति किए गए बदलाव या सामान्य टूट-फूट से होने वाला नुकसान वारंटी में शामिल नहीं है। दुर्घटना से हुआ नुकसान, जैसे गिरने से हुई क्षति, हमारी क्रैश रिप्लेसमेंट नीति में शामिल है।</p>$faq$, 140),
    ('hi', 'अगर मेरा रिम बनना बंद हो जाए तो क्या होगा?', $faq$<p>यदि वारंटी के तहत बदलने की मंज़ूरी मिल जाए, लेकिन आपके रिम का मॉडल बनना बंद हो चुका हो, तो हम बिना अतिरिक्त शुल्क के आपको <strong>नवीनतम समकक्ष मॉडल</strong> देंगे।</p>$faq$, 150),
    ('hi', 'क्या आप दुर्घटना के बाद रिप्लेसमेंट देते हैं?', $faq$<p>हाँ। मानक वारंटी में शामिल न होने वाले दुर्घटनाजन्य नुकसान, जैसे गिरना, छलाँग लगाना या पत्थर से टकराना, हमारी <strong>क्रैश रिप्लेसमेंट नीति</strong> में शामिल हैं।</p>$faq$, 210),
    ('hi', 'क्रैश रिप्लेसमेंट की शर्तें क्या हैं?', $faq$<p>यह कवरेज खरीद की तारीख से <strong>3 वर्ष</strong> तक मान्य है। आपको रिप्लेसमेंट रिम पर <strong>10% की छूट</strong> मिल सकती है।</p>$faq$, 220),
    ('hi', 'मैं वारंटी दावा कैसे जमा करूँ?', $faq$<p>आप इस पेज पर <strong>“वारंटी दावा जमा करें”</strong> टैब के ज़रिए सीधे दावा जमा कर सकते हैं। ऑर्डर नंबर, फ़ोटो और समस्या का विवरण तैयार रखें।</p>$faq$, 310),
    ('hi', 'शिपिंग का खर्च कौन उठाता है?', $faq$<p>शिपिंग के खर्च की ज़िम्मेदारी दावा जमा करने के समय पर निर्भर करती है:</p><ul><li><strong>सामान मिलने के 30 दिनों के भीतर:</strong> शिपिंग का खर्च हम उठाते हैं।</li><li><strong>30 दिनों के बाद:</strong> शिपिंग का खर्च ग्राहक उठाता है।</li></ul>$faq$, 320),
    ('hi', 'क्या मुझे क्षतिग्रस्त उत्पाद वापस भेजना होगा?', $faq$<p>अधिकांश मामलों में <strong>नहीं</strong>। आम तौर पर नुकसान की साफ़ तस्वीरें और वीडियो पर्याप्त होते हैं। जाँच के लिए उत्पाद वापस मँगाने की ज़रूरत होने पर हम वापसी की अनुमति जारी करेंगे।</p>$faq$, 330),

    ('ms', 'Berapakah tempoh waranti roda anda?', $faq$<p>Dua pilihan perlindungan disediakan untuk semua roda dan rim yang layak:</p><ul><li><strong>Waranti standard:</strong> 5 tahun dari tarikh pembelian, disertakan secara automatik.</li><li><strong>Waranti seumur hidup:</strong> tersedia sebagai naik taraf pada harga USD 100 bagi setiap rim.</li></ul>$faq$, 110),
    ('ms', 'Apakah yang dilindungi oleh waranti?', $faq$<p>Waranti melindungi <strong>kecacatan pembuatan</strong> pada bahan dan mutu kerja. Jika berlaku kegagalan struktur akibat kecacatan dalam tempoh waranti, kami akan menggantikan rim tersebut.</p>$faq$, 120),
    ('ms', 'Bolehkah waranti dipindahkan kepada pemilik lain?', $faq$<p>Tidak. Waranti hanya terpakai kepada <strong>pembeli asal</strong> dan tidak boleh dipindahkan. Bukti pembelian yang sah diperlukan bagi setiap tuntutan waranti.</p>$faq$, 130),
    ('ms', 'Apakah yang tidak dilindungi oleh waranti?', $faq$<p>Waranti tidak melindungi kerosakan akibat <strong>pemasangan yang tidak betul</strong>, penggunaan komponen yang tidak serasi, pengubahsuaian tanpa kebenaran atau haus dan lusuh biasa. Kerosakan tidak sengaja seperti terjatuh dilindungi oleh Polisi Penggantian Akibat Kemalangan kami.</p>$faq$, 140),
    ('ms', 'Apakah yang berlaku jika rim saya tidak lagi dikeluarkan?', $faq$<p>Jika penggantian waranti diluluskan tetapi model rim anda tidak lagi dikeluarkan, kami akan menawarkan <strong>model setara terkini</strong> tanpa kos tambahan.</p>$faq$, 150),
    ('ms', 'Adakah anda menawarkan penggantian akibat kemalangan?', $faq$<p>Ya. Kami menawarkan <strong>Polisi Penggantian Akibat Kemalangan</strong> untuk kerosakan tidak sengaja, seperti terjatuh, melompat atau terkena batu, yang tidak dilindungi oleh waranti standard.</p>$faq$, 210),
    ('ms', 'Apakah syarat penggantian akibat kemalangan?', $faq$<p>Perlindungan ini sah selama <strong>3 tahun</strong> dari tarikh pembelian. Anda boleh mendapatkan rim gantian dengan <strong>diskaun 10%</strong>.</p>$faq$, 220),
    ('ms', 'Bagaimanakah cara mengemukakan tuntutan waranti?', $faq$<p>Anda boleh mengemukakan tuntutan terus pada halaman ini melalui tab <strong>“Hantar Tuntutan Waranti”</strong>. Sediakan nombor pesanan, gambar dan penerangan masalah.</p>$faq$, 310),
    ('ms', 'Siapakah yang menanggung kos penghantaran?', $faq$<p>Tanggungjawab kos penghantaran bergantung pada masa tuntutan dibuat:</p><ul><li><strong>Dalam tempoh 30 hari selepas penerimaan:</strong> kami menanggung kos penghantaran.</li><li><strong>Selepas 30 hari:</strong> pelanggan menanggung kos penghantaran.</li></ul>$faq$, 320),
    ('ms', 'Adakah saya perlu memulangkan produk yang rosak?', $faq$<p>Dalam kebanyakan kes, <strong>tidak</strong>. Biasanya gambar dan video kerosakan yang jelas sudah memadai. Jika barang perlu dipulangkan untuk pemeriksaan, kami akan mengeluarkan kebenaran pemulangan.</p>$faq$, 330);

INSERT INTO faq_warranty_508_page_translations (locale, title, subtitle)
VALUES
    ('zh_cn', '保修常见问题', '关于保修范围、保修条款和申请流程的常见问题'),
    ('fr', 'FAQ sur la garantie', 'Questions sur la couverture et les demandes de garantie'),
    ('de', 'Häufige Fragen zur Garantie', 'Antworten zu Garantieumfang und Garantieansprüchen'),
    ('es', 'Preguntas frecuentes sobre la garantía', 'Dudas sobre la cobertura y las reclamaciones de garantía'),
    ('ja', '保証に関するよくある質問', '保証内容と保証請求について'),
    ('ko', '보증 FAQ', '보증 범위 및 보증 청구에 관한 자주 묻는 질문'),
    ('it', 'FAQ sulla garanzia', 'Domande sulla copertura e sulle richieste di garanzia'),
    ('pt', 'Perguntas frequentes sobre a garantia', 'Dúvidas sobre a cobertura e os pedidos de garantia'),
    ('ru', 'Частые вопросы о гарантии', 'Ответы об условиях гарантии и подаче претензий'),
    ('ar', 'الأسئلة الشائعة حول الضمان', 'إجابات حول التغطية وتقديم مطالبات الضمان'),
    ('nl', 'Veelgestelde vragen over garantie', 'Vragen over garantiedekking en garantieclaims'),
    ('tr', 'Garanti hakkında sık sorulan sorular', 'Garanti kapsamı ve talepleri hakkında yanıtlar'),
    ('id', 'FAQ garansi', 'Pertanyaan tentang cakupan dan klaim garansi'),
    ('th', 'คำถามที่พบบ่อยเกี่ยวกับการรับประกัน', 'คำถามเกี่ยวกับความคุ้มครองและการยื่นคำขอรับประกัน'),
    ('sv', 'Vanliga frågor om garanti', 'Frågor om garantivillkor och garantianspråk'),
    ('da', 'Ofte stillede spørgsmål om garanti', 'Spørgsmål om garantidækning og garantikrav'),
    ('fi', 'Usein kysyttyä takuusta', 'Kysymyksiä takuun kattavuudesta ja takuuvaatimuksista'),
    ('hi', 'वारंटी से जुड़े सामान्य प्रश्न', 'वारंटी कवरेज और दावा जमा करने से जुड़े प्रश्न'),
    ('ms', 'Soalan lazim waranti', 'Soalan tentang perlindungan dan tuntutan waranti');

WITH inserted_pages AS (
    INSERT INTO faq_pages (
        page_id,
        route_path,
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
        english_page.domain,
        localized.locale,
        localized.title,
        localized.subtitle,
        english_page.sort_order,
        english_page.status,
        NOW(),
        NOW()
    FROM faq_warranty_508_page_translations localized
    JOIN faq_pages english_page
      ON english_page.page_id = 'support-warranty'
     AND english_page.locale = 'en'
     AND english_page.deleted_at IS NULL
    WHERE NOT EXISTS (
        SELECT 1
        FROM faq_pages existing_page
        WHERE existing_page.page_id = english_page.page_id
          AND existing_page.locale = localized.locale
    )
    ON CONFLICT DO NOTHING
    RETURNING id
)
INSERT INTO faq_warranty_508_added_pages (id)
SELECT id FROM inserted_pages;

CREATE TABLE faq_warranty_508_original_localized_rows AS
SELECT
    localized_faq.id,
    localized_faq.page_id,
    localized_faq.locale,
    localized_faq.question,
    localized_faq.answer,
    localized_faq."order",
    localized_faq.updated_at,
    translated.question AS translated_question,
    translated.answer AS translated_answer
FROM faqs localized_faq
JOIN faqs english_faq
  ON english_faq.page_id = localized_faq.page_id
 AND english_faq.locale = 'en'
 AND english_faq."order" = localized_faq."order"
 AND english_faq.status = 'published'
 AND english_faq.deleted_at IS NULL
JOIN faq_warranty_508_translations translated
  ON translated.locale = localized_faq.locale
 AND translated.sort_order = localized_faq."order"
WHERE localized_faq.page_id = 'support-warranty'
  AND localized_faq.locale <> 'en'
  AND localized_faq.status = 'published'
  AND localized_faq.deleted_at IS NULL
  AND localized_faq.question = english_faq.question
  AND localized_faq.answer = english_faq.answer;

UPDATE faqs localized_faq
SET question = original.translated_question,
    answer = original.translated_answer,
    updated_at = NOW()
FROM faq_warranty_508_original_localized_rows original
WHERE localized_faq.id = original.id
  AND localized_faq.question = original.question
  AND localized_faq.answer = original.answer;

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
    FROM faq_warranty_508_translations translated
    JOIN faq_pages page
      ON page.page_id = 'support-warranty'
     AND page.locale = translated.locale
     AND page.deleted_at IS NULL
    WHERE NOT EXISTS (
        SELECT 1
        FROM faqs existing_faq
        WHERE existing_faq.deleted_at IS NULL
          AND existing_faq.page_id = page.page_id
          AND existing_faq.locale = translated.locale
          AND existing_faq."order" = translated.sort_order
    )
    RETURNING id
)
INSERT INTO faq_warranty_508_added_rows (id)
SELECT id FROM inserted_faqs;

CREATE TABLE faq_warranty_508_original_page_metadata AS
SELECT
    page.id,
    page.page_id,
    page.locale,
    page.title AS original_title,
    page.subtitle AS original_subtitle,
    localized.title AS translated_title,
    localized.subtitle AS translated_subtitle
FROM faq_pages page
JOIN faq_warranty_508_page_translations localized
  ON localized.locale = page.locale
JOIN faq_pages english_page
  ON english_page.page_id = page.page_id
 AND english_page.locale = 'en'
 AND english_page.deleted_at IS NULL
WHERE page.page_id = 'support-warranty'
  AND page.locale <> 'en'
  AND page.deleted_at IS NULL
  AND (page.title = english_page.title OR page.subtitle = english_page.subtitle);

UPDATE faq_pages page
SET title = CASE
        WHEN page.title = english_page.title THEN localized.title
        ELSE page.title
    END,
    subtitle = CASE
        WHEN page.subtitle = english_page.subtitle THEN localized.subtitle
        ELSE page.subtitle
    END,
    updated_at = NOW()
FROM faq_warranty_508_page_translations localized,
     faq_pages english_page
WHERE page.page_id = 'support-warranty'
  AND page.locale = localized.locale
  AND page.locale <> 'en'
  AND page.deleted_at IS NULL
  AND english_page.page_id = page.page_id
  AND english_page.locale = 'en'
  AND english_page.deleted_at IS NULL
  AND (page.title = english_page.title OR page.subtitle = english_page.subtitle);
