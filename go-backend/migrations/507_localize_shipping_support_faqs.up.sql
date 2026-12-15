-- Localize shipping support FAQs while preserving English and existing edits.

CREATE TABLE faq_shipping_507_added_rows (
    id BIGINT PRIMARY KEY
);

CREATE TABLE faq_shipping_507_added_pages (
    id BIGINT PRIMARY KEY
);

CREATE TABLE faq_shipping_507_translations (
    locale TEXT NOT NULL,
    question TEXT NOT NULL,
    answer TEXT NOT NULL,
    sort_order INTEGER NOT NULL,
    PRIMARY KEY (locale, sort_order)
);

CREATE TABLE faq_shipping_507_page_translations (
    locale TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    subtitle TEXT NOT NULL
);

INSERT INTO faq_shipping_507_translations (locale, question, answer, sort_order)
VALUES
    ('zh_cn', '配送需要多长时间？', $faq$<p>配送时间因目的地而异：</p><ul><li><strong>中国境内：</strong>3–5 个工作日</li><li><strong>亚太地区：</strong>7–14 个工作日</li><li><strong>欧洲：</strong>10–20 个工作日</li><li><strong>北美：</strong>10–20 个工作日</li><li><strong>其他地区：</strong>14–30 个工作日</li></ul><p>注意：定制编轮在发货前可能需要额外 3–7 天进行组装。</p>$faq$, 110),
    ('zh_cn', '订单处理需要多长时间？', $faq$<p>有库存商品通常会在 1–3 个工作日内处理。定制轮组需要额外 3–7 个工作日进行组装和质量检查，然后才会发货。</p>$faq$, 120),
    ('zh_cn', '可以选择加急配送吗？', $faq$<p>大多数目的地都提供加急配送。与标准配送相比，加急配送通常可缩短 50% 或更多的运输时间。请联系客户支持，咨询你所在地区的报价和服务情况。</p>$faq$, 130),
    ('zh_cn', '如何查询订单物流？', $faq$<p>订单发出后，我们会通过电子邮件发送物流单号和查询链接。你也可以登录网站账户，查看最新配送状态。如有物流查询问题，请联系客户支持。</p>$faq$, 210),
    ('zh_cn', '物流信息几天没有更新，正常吗？', $faq$<p>这种情况可能是正常的，国际包裹尤其如此。包裹在清关或转交给其他承运商时，物流信息可能会暂停更新。如果超过 7 天仍没有更新，请联系客户支持。</p>$faq$, 220),
    ('zh_cn', '你们提供国际配送吗？', $faq$<p>我们向全球大多数国家和地区配送。运费和配送时间因目的地而异。部分偏远地区的配送方式可能有限，或需要更长时间。</p>$faq$, 310),
    ('zh_cn', '我需要支付关税或进口税吗？', $faq$<p>根据你所在国家或地区的规定，包裹送达时可能需要支付关税、进口税或增值税。这些费用由当地海关部门确定，并由收件人承担。建议向当地海关咨询详情。</p>$faq$, 320),
    ('zh_cn', '国际包裹会附带哪些文件？', $faq$<p>所有国际包裹都会附带商业发票和装箱单。寄往某些目的地时，我们还可能提供原产地证书或其他所需文件。如需特定的清关文件，请在发货前告知我们。</p>$faq$, 330),
    ('zh_cn', '包裹在运输途中损坏了怎么办？', $faq$<p>如果包裹送达时已损坏，请立即拍摄包装和商品的照片。请在送达后 48 小时内，连同照片和订单号一起联系客户支持。我们会与承运商提交索赔，并为你安排换货或退款。</p>$faq$, 410),
    ('zh_cn', '包裹丢失了怎么办？', $faq$<p>如果物流长时间没有更新，或显示包裹已丢失，请联系客户支持。我们会向承运商调查；如果仍无法找到包裹，会为你安排重新发货或退款。</p>$faq$, 420),

    ('fr', 'Combien de temps prend la livraison ?', $faq$<p>Les délais de livraison varient selon la destination :</p><ul><li><strong>Chine continentale :</strong> 3 à 5 jours ouvrés</li><li><strong>Asie-Pacifique :</strong> 7 à 14 jours ouvrés</li><li><strong>Europe :</strong> 10 à 20 jours ouvrés</li><li><strong>Amérique du Nord :</strong> 10 à 20 jours ouvrés</li><li><strong>Autres régions :</strong> 14 à 30 jours ouvrés</li></ul><p>Remarque : le montage de roues personnalisées peut nécessiter 3 à 7 jours supplémentaires avant l’expédition.</p>$faq$, 110),
    ('fr', 'Quel est le délai de traitement d’une commande ?', $faq$<p>Les articles en stock sont généralement traités sous 1 à 3 jours ouvrés. Pour les montages de roues personnalisés, prévoyez 3 à 7 jours ouvrés supplémentaires pour l’assemblage et le contrôle qualité avant l’expédition.</p>$faq$, 120),
    ('fr', 'Puis-je choisir une livraison express ?', $faq$<p>Nous proposons des options de livraison express vers la plupart des destinations. Elles réduisent généralement le délai de livraison d’au moins 50 %. Contactez notre service client pour connaître les tarifs et les options disponibles dans votre région.</p>$faq$, 130),
    ('fr', 'Comment suivre ma commande ?', $faq$<p>Une fois votre commande expédiée, vous recevrez un e-mail contenant un numéro de suivi et un lien. Vous pouvez également vous connecter à votre compte sur notre site pour consulter le dernier statut de livraison. En cas de problème de suivi, contactez notre service client.</p>$faq$, 210),
    ('fr', 'Le suivi n’a pas été mis à jour depuis plusieurs jours. Est-ce normal ?', $faq$<p>Cela peut arriver, en particulier pour les envois internationaux. Les mises à jour peuvent être suspendues pendant le dédouanement ou lors du transfert du colis entre transporteurs. Si le suivi ne change pas pendant plus de 7 jours, contactez notre service client.</p>$faq$, 220),
    ('fr', 'Livrez-vous à l’international ?', $faq$<p>Nous livrons dans la plupart des pays du monde. Les frais et délais de livraison varient selon la destination. Les options peuvent être limitées ou les délais plus longs dans certaines régions éloignées.</p>$faq$, 310),
    ('fr', 'Devrai-je payer des droits de douane ou des taxes à l’importation ?', $faq$<p>Selon la réglementation de votre pays, des droits de douane, des taxes à l’importation ou la TVA peuvent être exigés à la livraison. Ces frais sont déterminés par les autorités douanières locales et restent à la charge du destinataire. Nous vous conseillons de vous renseigner auprès de votre bureau de douane local.</p>$faq$, 320),
    ('fr', 'Quels documents accompagnent les envois internationaux ?', $faq$<p>Tous les envois internationaux comprennent une facture commerciale et une liste de colisage. Pour certaines destinations, nous pouvons également fournir un certificat d’origine ou d’autres documents requis. Si vous avez besoin de documents spécifiques pour le dédouanement, informez-nous avant l’expédition.</p>$faq$, 330),
    ('fr', 'Que faire si mon colis est endommagé pendant le transport ?', $faq$<p>Si votre colis arrive endommagé, prenez immédiatement des photos de l’emballage et de son contenu. Contactez notre service client dans les 48 heures suivant la livraison et joignez les photos ainsi que votre numéro de commande. Nous déposerons une réclamation auprès du transporteur et organiserons un remplacement ou un remboursement.</p>$faq$, 410),
    ('fr', 'Que faire si mon colis est perdu ?', $faq$<p>Si le suivi reste sans mise à jour pendant une longue période ou indique que le colis est perdu, contactez notre service client. Nous mènerons une enquête auprès du transporteur et, si le colis reste introuvable, organiserons un nouvel envoi ou un remboursement.</p>$faq$, 420),

    ('de', 'Wie lange dauert der Versand?', $faq$<p>Die Lieferzeit hängt vom Zielort ab:</p><ul><li><strong>China (Festland):</strong> 3–5 Werktage</li><li><strong>Asien-Pazifik:</strong> 7–14 Werktage</li><li><strong>Europa:</strong> 10–20 Werktage</li><li><strong>Nordamerika:</strong> 10–20 Werktage</li><li><strong>Andere Regionen:</strong> 14–30 Werktage</li></ul><p>Hinweis: Für individuell aufgebaute Laufräder kommen vor dem Versand möglicherweise weitere 3–7 Tage für die Montage hinzu.</p>$faq$, 110),
    ('de', 'Wie lange dauert die Bearbeitung einer Bestellung?', $faq$<p>Lagernde Artikel werden normalerweise innerhalb von 1–3 Werktagen bearbeitet. Bei individuell aufgebauten Laufrädern kommen vor dem Versand weitere 3–7 Werktage für Montage und Qualitätsprüfung hinzu.</p>$faq$, 120),
    ('de', 'Kann ich Expressversand wählen?', $faq$<p>Für die meisten Zielorte bieten wir Expressversand an. Damit verkürzt sich die Lieferzeit in der Regel um mindestens 50 %. Bitte wenden Sie sich an unseren Kundenservice, um Preise und Verfügbarkeit für Ihren Standort zu erfragen.</p>$faq$, 130),
    ('de', 'Wie kann ich meine Bestellung verfolgen?', $faq$<p>Sobald Ihre Bestellung versandt wurde, erhalten Sie eine E-Mail mit einer Sendungsnummer und einem Link zur Sendungsverfolgung. Den aktuellen Versandstatus können Sie auch in Ihrem Kundenkonto auf unserer Website einsehen. Bei Problemen mit der Sendungsverfolgung wenden Sie sich bitte an unseren Kundenservice.</p>$faq$, 210),
    ('de', 'Seit mehreren Tagen gibt es keine Aktualisierung der Sendungsverfolgung. Ist das normal?', $faq$<p>Das kann vorkommen, besonders bei internationalen Sendungen. Während der Zollabfertigung oder bei der Übergabe zwischen Transportdienstleistern können Aktualisierungen ausbleiben. Wenn es länger als 7 Tage keine neue Meldung gibt, kontaktieren Sie bitte unseren Kundenservice.</p>$faq$, 220),
    ('de', 'Versenden Sie auch international?', $faq$<p>Wir versenden in die meisten Länder weltweit. Versandkosten und Lieferzeiten hängen vom Zielort ab. In einigen abgelegenen Regionen sind die Versandoptionen eingeschränkt oder die Lieferzeiten länger.</p>$faq$, 310),
    ('de', 'Muss ich Zollgebühren oder Einfuhrsteuern zahlen?', $faq$<p>Je nach den Vorschriften Ihres Landes können bei der Zustellung Zollgebühren, Einfuhrsteuern oder Mehrwertsteuer anfallen. Die örtliche Zollbehörde legt diese Abgaben fest, und sie sind vom Empfänger zu tragen. Weitere Informationen erhalten Sie bei Ihrem örtlichen Zollamt.</p>$faq$, 320),
    ('de', 'Welche Dokumente liegen internationalen Sendungen bei?', $faq$<p>Alle internationalen Sendungen enthalten eine Handelsrechnung und eine Packliste. Für bestimmte Zielorte legen wir möglicherweise auch ein Ursprungszeugnis oder andere erforderliche Unterlagen bei. Wenn Sie bestimmte Dokumente für die Zollabfertigung benötigen, teilen Sie uns dies bitte vor dem Versand mit.</p>$faq$, 330),
    ('de', 'Was kann ich tun, wenn mein Paket beim Versand beschädigt wurde?', $faq$<p>Wenn Ihr Paket beschädigt ankommt, fotografieren Sie bitte sofort die Verpackung und den Inhalt. Wenden Sie sich innerhalb von 48 Stunden nach der Zustellung mit den Fotos und Ihrer Bestellnummer an unseren Kundenservice. Wir reichen beim Transportdienstleister eine Schadensmeldung ein und organisieren einen Ersatz oder eine Rückerstattung.</p>$faq$, 410),
    ('de', 'Was kann ich tun, wenn mein Paket verloren gegangen ist?', $faq$<p>Wenn die Sendungsverfolgung längere Zeit keine Aktualisierung zeigt oder das Paket als verloren meldet, wenden Sie sich bitte an unseren Kundenservice. Wir klären den Fall mit dem Transportdienstleister und veranlassen einen Ersatzversand oder eine Rückerstattung, falls das Paket nicht gefunden werden kann.</p>$faq$, 420),

    ('es', '¿Cuánto tarda el envío?', $faq$<p>El plazo de entrega depende del destino:</p><ul><li><strong>China continental:</strong> entre 3 y 5 días laborables</li><li><strong>Asia-Pacífico:</strong> entre 7 y 14 días laborables</li><li><strong>Europa:</strong> entre 10 y 20 días laborables</li><li><strong>América del Norte:</strong> entre 10 y 20 días laborables</li><li><strong>Otras regiones:</strong> entre 14 y 30 días laborables</li></ul><p>Nota: el montaje de ruedas personalizadas puede requerir entre 3 y 7 días adicionales antes del envío.</p>$faq$, 110),
    ('es', '¿Cuánto tarda en procesarse un pedido?', $faq$<p>Los artículos en stock suelen procesarse en un plazo de 1 a 3 días laborables. Para las ruedas montadas a medida, hay que añadir entre 3 y 7 días laborables para el montaje y el control de calidad antes del envío.</p>$faq$, 120),
    ('es', '¿Puedo elegir el envío urgente?', $faq$<p>Ofrecemos opciones de envío urgente a la mayoría de los destinos. Por lo general, reducen el plazo de entrega en un 50 % o más. Contacta con nuestro equipo de atención para consultar precios y disponibilidad en tu zona.</p>$faq$, 130),
    ('es', '¿Cómo puedo hacer el seguimiento de mi pedido?', $faq$<p>Cuando enviemos tu pedido, recibirás un correo electrónico con el número de seguimiento y un enlace. También puedes iniciar sesión en tu cuenta de nuestro sitio web para consultar el estado más reciente del envío. Si tienes algún problema con el seguimiento, contacta con nuestro equipo de atención.</p>$faq$, 210),
    ('es', 'El seguimiento no se actualiza desde hace varios días. ¿Es normal?', $faq$<p>Puede ser normal, especialmente en los envíos internacionales. El seguimiento puede quedar en pausa durante el despacho de aduanas o cuando el paquete pasa de un transportista a otro. Si no hay novedades durante más de 7 días, contacta con nuestro equipo de atención.</p>$faq$, 220),
    ('es', '¿Hacen envíos internacionales?', $faq$<p>Enviamos a la mayoría de los países del mundo. Los gastos y los plazos de entrega varían según el destino. En algunas zonas remotas puede haber menos opciones de envío o plazos más largos.</p>$faq$, 310),
    ('es', '¿Tendré que pagar derechos de aduana o impuestos de importación?', $faq$<p>Según la normativa de tu país, es posible que debas pagar derechos de aduana, impuestos de importación o IVA al recibir el paquete. Las autoridades aduaneras locales determinan estos cargos y debe pagarlos el destinatario. Te recomendamos consultar con la oficina de aduanas de tu zona.</p>$faq$, 320),
    ('es', '¿Qué documentos se incluyen en los envíos internacionales?', $faq$<p>Todos los envíos internacionales incluyen una factura comercial y una lista de contenido. Para algunos destinos también podemos incluir un certificado de origen u otra documentación necesaria. Si necesitas documentos específicos para el despacho de aduanas, avísanos antes del envío.</p>$faq$, 330),
    ('es', '¿Qué hago si mi paquete llega dañado?', $faq$<p>Si el paquete llega dañado, fotografía de inmediato el embalaje y el contenido. Contacta con nuestro equipo de atención en las 48 horas siguientes a la entrega e incluye las fotos y el número de pedido. Presentaremos una reclamación al transportista y organizaremos un reemplazo o un reembolso.</p>$faq$, 410),
    ('es', '¿Qué hago si pierden mi paquete?', $faq$<p>Si el seguimiento no se actualiza durante un periodo prolongado o indica que el paquete se ha perdido, contacta con nuestro equipo de atención. Investigaremos el caso con el transportista y, si no se puede localizar el paquete, enviaremos otro o te reembolsaremos el importe.</p>$faq$, 420),

    ('ja', '配送にはどのくらいかかりますか？', $faq$<p>配送日数はお届け先によって異なります。</p><ul><li><strong>中国国内：</strong>3～5営業日</li><li><strong>アジア太平洋地域：</strong>7～14営業日</li><li><strong>ヨーロッパ：</strong>10～20営業日</li><li><strong>北米：</strong>10～20営業日</li><li><strong>その他の地域：</strong>14～30営業日</li></ul><p>注：カスタムホイールは、発送前の組み立てにさらに3～7日かかる場合があります。</p>$faq$, 110),
    ('ja', '注文の処理にはどのくらいかかりますか？', $faq$<p>在庫のある商品は通常1～3営業日で処理します。カスタムホイールの組み立てには、発送前の組み立てと品質検査のため、さらに3～7営業日かかります。</p>$faq$, 120),
    ('ja', '速達配送を選べますか？', $faq$<p>ほとんどのお届け先で速達配送をご利用いただけます。通常、標準配送より配達日数を50%以上短縮できます。お住まいの地域での料金と利用可否については、カスタマーサポートにお問い合わせください。</p>$faq$, 130),
    ('ja', '注文を追跡するにはどうすればよいですか？', $faq$<p>ご注文の商品を発送すると、追跡番号と追跡リンクを記載したメールをお送りします。当サイトのアカウントにログインして、最新の配送状況を確認することもできます。追跡に関する問題はカスタマーサポートにお問い合わせください。</p>$faq$, 210),
    ('ja', '追跡情報が数日間更新されません。通常のことですか？', $faq$<p>特に海外発送では、このようなことが起こる場合があります。通関手続き中や配送業者間で荷物を引き継ぐ際に、追跡情報の更新が止まることがあります。7日を超えて更新がない場合は、カスタマーサポートにご連絡ください。</p>$faq$, 220),
    ('ja', '海外への発送に対応していますか？', $faq$<p>世界のほとんどの国や地域へ発送しています。送料と配送日数はお届け先によって異なります。一部の遠隔地では、利用できる配送方法が限られたり、通常より時間がかかったりする場合があります。</p>$faq$, 310),
    ('ja', '関税や輸入税を支払う必要がありますか？', $faq$<p>お住まいの国の規則により、配達時に関税、輸入税、またはVATの支払いが必要になる場合があります。これらの費用は現地の税関当局が決定し、受取人の負担となります。詳しくは現地の税関にご確認ください。</p>$faq$, 320),
    ('ja', '海外発送にはどのような書類が同梱されますか？', $faq$<p>すべての海外発送には、商業送り状と梱包明細書が同梱されます。お届け先によっては、原産地証明書など必要な書類を追加する場合があります。通関に特定の書類が必要な場合は、発送前にお知らせください。</p>$faq$, 330),
    ('ja', '配送中に荷物が破損した場合はどうすればよいですか？', $faq$<p>荷物が破損して届いた場合は、梱包と中身の写真をすぐに撮影してください。配達から48時間以内に、写真と注文番号を添えてカスタマーサポートへご連絡ください。配送業者に補償を申請し、交換品の発送または返金を手配します。</p>$faq$, 410),
    ('ja', '荷物が紛失した場合はどうすればよいですか？', $faq$<p>追跡情報が長期間更新されない場合や、荷物が紛失したと表示される場合は、カスタマーサポートにご連絡ください。配送業者に調査を依頼し、荷物が見つからない場合は再発送または返金を手配します。</p>$faq$, 420),

    ('ko', '배송에는 얼마나 걸리나요?', $faq$<p>배송 기간은 목적지에 따라 다릅니다.</p><ul><li><strong>중국 내:</strong> 영업일 기준 3~5일</li><li><strong>아시아 태평양:</strong> 영업일 기준 7~14일</li><li><strong>유럽:</strong> 영업일 기준 10~20일</li><li><strong>북미:</strong> 영업일 기준 10~20일</li><li><strong>기타 지역:</strong> 영업일 기준 14~30일</li></ul><p>참고: 맞춤 휠 빌드는 발송 전 조립에 3~7일이 추가로 걸릴 수 있습니다.</p>$faq$, 110),
    ('ko', '주문 처리에는 얼마나 걸리나요?', $faq$<p>재고가 있는 상품은 일반적으로 영업일 기준 1~3일 내에 처리됩니다. 맞춤 휠 빌드는 발송 전 조립과 품질 검사를 위해 영업일 기준 3~7일이 추가로 필요합니다.</p>$faq$, 120),
    ('ko', '특급 배송을 선택할 수 있나요?', $faq$<p>대부분의 목적지에 특급 배송 옵션을 제공합니다. 일반적으로 배송 시간을 50% 이상 단축할 수 있습니다. 거주 지역의 요금과 이용 가능 여부는 고객 지원팀에 문의해 주세요.</p>$faq$, 130),
    ('ko', '주문을 어떻게 추적하나요?', $faq$<p>주문이 발송되면 운송장 번호와 추적 링크가 포함된 이메일을 보내드립니다. 웹사이트 계정에 로그인해 최신 배송 상태를 확인할 수도 있습니다. 추적에 문제가 있으면 고객 지원팀에 문의해 주세요.</p>$faq$, 210),
    ('ko', '배송 추적 정보가 며칠째 업데이트되지 않습니다. 정상인가요?', $faq$<p>특히 해외 배송에서는 이런 일이 발생할 수 있습니다. 통관 중이거나 택배사가 변경될 때 추적 정보 업데이트가 일시 중단될 수 있습니다. 7일 넘게 업데이트가 없으면 고객 지원팀에 문의해 주세요.</p>$faq$, 220),
    ('ko', '해외 배송도 가능한가요?', $faq$<p>전 세계 대부분의 국가로 배송합니다. 배송비와 배송 기간은 목적지에 따라 다릅니다. 일부 외딴 지역은 배송 옵션이 제한되거나 배송 기간이 더 길 수 있습니다.</p>$faq$, 310),
    ('ko', '관세나 수입세를 내야 하나요?', $faq$<p>거주 국가의 규정에 따라 배송 시 관세, 수입세 또는 부가가치세를 내야 할 수 있습니다. 해당 비용은 현지 세관 당국이 정하며 수취인이 부담합니다. 자세한 내용은 현지 세관에 문의해 주세요.</p>$faq$, 320),
    ('ko', '해외 배송에는 어떤 서류가 포함되나요?', $faq$<p>모든 해외 배송에는 상업 송장과 포장 명세서가 포함됩니다. 일부 목적지에는 원산지 증명서나 기타 필수 서류도 동봉할 수 있습니다. 통관에 필요한 특정 서류가 있다면 발송 전에 알려 주세요.</p>$faq$, 330),
    ('ko', '배송 중 상품이 파손되면 어떻게 해야 하나요?', $faq$<p>상품이 파손된 상태로 도착하면 포장과 내용물 사진을 바로 찍어 주세요. 배송 완료 후 48시간 이내에 사진과 주문 번호를 첨부해 고객 지원팀에 문의해 주세요. 배송업체에 보상을 청구하고 교환품 발송 또는 환불을 진행하겠습니다.</p>$faq$, 410),
    ('ko', '택배가 분실되면 어떻게 해야 하나요?', $faq$<p>추적 정보가 오랫동안 업데이트되지 않거나 택배가 분실된 것으로 표시되면 고객 지원팀에 문의해 주세요. 배송업체와 함께 조사하고, 택배를 찾지 못하면 재발송 또는 환불을 진행하겠습니다.</p>$faq$, 420),

    ('it', 'Quanto tempo richiede la spedizione?', $faq$<p>I tempi di consegna variano in base alla destinazione:</p><ul><li><strong>Cina continentale:</strong> 3–5 giorni lavorativi</li><li><strong>Asia-Pacifico:</strong> 7–14 giorni lavorativi</li><li><strong>Europa:</strong> 10–20 giorni lavorativi</li><li><strong>Nord America:</strong> 10–20 giorni lavorativi</li><li><strong>Altre regioni:</strong> 14–30 giorni lavorativi</li></ul><p>Nota: le ruote assemblate su misura possono richiedere altri 3–7 giorni per l’assemblaggio prima della spedizione.</p>$faq$, 110),
    ('it', 'Quanto tempo richiede l’elaborazione di un ordine?', $faq$<p>Gli articoli disponibili a magazzino vengono generalmente elaborati entro 1–3 giorni lavorativi. Per le ruote assemblate su misura occorrono altri 3–7 giorni lavorativi per l’assemblaggio e il controllo qualità prima della spedizione.</p>$faq$, 120),
    ('it', 'Posso scegliere la spedizione express?', $faq$<p>Offriamo opzioni di spedizione express per la maggior parte delle destinazioni. In genere riducono i tempi di consegna del 50% o più. Contatta il nostro servizio clienti per conoscere tariffe e disponibilità nella tua zona.</p>$faq$, 130),
    ('it', 'Come posso tracciare il mio ordine?', $faq$<p>Quando l’ordine viene spedito, riceverai un’e-mail con il numero di tracciamento e il relativo link. Puoi anche accedere al tuo account sul nostro sito per consultare lo stato di spedizione più recente. Per problemi con il tracciamento, contatta il nostro servizio clienti.</p>$faq$, 210),
    ('it', 'Il tracciamento non si aggiorna da diversi giorni. È normale?', $faq$<p>Può succedere, soprattutto con le spedizioni internazionali. Gli aggiornamenti possono interrompersi durante lo sdoganamento o quando il pacco passa da un corriere a un altro. Se non ci sono aggiornamenti da più di 7 giorni, contatta il nostro servizio clienti.</p>$faq$, 220),
    ('it', 'Effettuate spedizioni internazionali?', $faq$<p>Spediamo nella maggior parte dei Paesi del mondo. I costi e i tempi di consegna variano in base alla destinazione. In alcune zone remote le opzioni di spedizione possono essere limitate o i tempi più lunghi.</p>$faq$, 310),
    ('it', 'Dovrò pagare dazi doganali o tasse d’importazione?', $faq$<p>In base alle normative del tuo Paese, alla consegna potrebbero essere dovuti dazi doganali, tasse d’importazione o IVA. Gli importi sono stabiliti dalle autorità doganali locali e sono a carico del destinatario. Per maggiori informazioni, rivolgiti all’ufficio doganale locale.</p>$faq$, 320),
    ('it', 'Quali documenti sono inclusi nelle spedizioni internazionali?', $faq$<p>Tutte le spedizioni internazionali includono una fattura commerciale e una distinta d’imballaggio. Per alcune destinazioni possiamo aggiungere anche un certificato d’origine o altri documenti richiesti. Se ti servono documenti specifici per lo sdoganamento, comunicacelo prima della spedizione.</p>$faq$, 330),
    ('it', 'Cosa devo fare se il pacco arriva danneggiato?', $faq$<p>Se il pacco arriva danneggiato, fotografa subito l’imballaggio e il contenuto. Contatta il nostro servizio clienti entro 48 ore dalla consegna e allega le foto e il numero dell’ordine. Apriremo una richiesta di risarcimento con il corriere e organizzeremo una sostituzione o un rimborso.</p>$faq$, 410),
    ('it', 'Cosa devo fare se il pacco viene smarrito?', $faq$<p>Se il tracciamento non si aggiorna per un periodo prolungato o indica che il pacco è smarrito, contatta il nostro servizio clienti. Verificheremo la situazione con il corriere e, se non sarà possibile ritrovare il pacco, organizzeremo una nuova spedizione o un rimborso.</p>$faq$, 420),

    ('pt', 'Quanto tempo demora a entrega?', $faq$<p>O prazo de entrega varia de acordo com o destino:</p><ul><li><strong>China continental:</strong> de 3 a 5 dias úteis</li><li><strong>Ásia-Pacífico:</strong> de 7 a 14 dias úteis</li><li><strong>Europa:</strong> de 10 a 20 dias úteis</li><li><strong>América do Norte:</strong> de 10 a 20 dias úteis</li><li><strong>Outras regiões:</strong> de 14 a 30 dias úteis</li></ul><p>Nota: rodas montadas por encomenda podem exigir mais 3 a 7 dias para montagem antes do envio.</p>$faq$, 110),
    ('pt', 'Quanto tempo demora o processamento de um pedido?', $faq$<p>Os artigos em stock são normalmente processados em 1 a 3 dias úteis. Para rodas montadas por encomenda, acrescente mais 3 a 7 dias úteis para montagem e inspeção de qualidade antes do envio.</p>$faq$, 120),
    ('pt', 'Posso escolher o envio expresso?', $faq$<p>Oferecemos opções de envio expresso para a maioria dos destinos. Normalmente, reduzem o prazo de entrega em 50% ou mais. Contacte a nossa equipa de apoio para consultar preços e disponibilidade na sua região.</p>$faq$, 130),
    ('pt', 'Como posso acompanhar a minha encomenda?', $faq$<p>Quando a encomenda for enviada, receberá um e-mail com o número e o link de rastreamento. Também pode iniciar sessão na sua conta no nosso site para consultar o estado mais recente da entrega. Se tiver algum problema com o rastreamento, contacte a nossa equipa de apoio.</p>$faq$, 210),
    ('pt', 'O rastreamento não é atualizado há vários dias. É normal?', $faq$<p>Isto pode acontecer, sobretudo em envios internacionais. As atualizações podem ficar suspensas durante o desalfandegamento ou quando a encomenda é transferida entre transportadoras. Se não houver atualizações durante mais de 7 dias, contacte a nossa equipa de apoio.</p>$faq$, 220),
    ('pt', 'Fazem envios internacionais?', $faq$<p>Enviamos para a maioria dos países do mundo. Os custos e os prazos de entrega variam consoante o destino. Algumas zonas remotas podem ter opções de envio limitadas ou prazos de entrega mais longos.</p>$faq$, 310),
    ('pt', 'Terei de pagar direitos aduaneiros ou impostos de importação?', $faq$<p>De acordo com as regras do seu país, poderá ter de pagar direitos aduaneiros, impostos de importação ou IVA no momento da entrega. Estes encargos são definidos pelas autoridades aduaneiras locais e ficam a cargo do destinatário. Recomendamos que consulte a alfândega local para obter mais informações.</p>$faq$, 320),
    ('pt', 'Que documentos acompanham os envios internacionais?', $faq$<p>Todos os envios internacionais incluem uma fatura comercial e uma lista de embalagem. Para alguns destinos, também podemos incluir um certificado de origem ou outros documentos necessários. Se precisar de documentos específicos para o desalfandegamento, informe-nos antes do envio.</p>$faq$, 330),
    ('pt', 'O que devo fazer se a encomenda chegar danificada?', $faq$<p>Se a encomenda chegar danificada, fotografe imediatamente a embalagem e o conteúdo. Contacte a nossa equipa de apoio no prazo de 48 horas após a entrega e envie as fotografias e o número da encomenda. Apresentaremos uma reclamação à transportadora e trataremos da substituição ou do reembolso.</p>$faq$, 410),
    ('pt', 'O que devo fazer se a encomenda se perder?', $faq$<p>Se o rastreamento não for atualizado durante um período prolongado ou indicar que a encomenda se perdeu, contacte a nossa equipa de apoio. Investigaremos a situação com a transportadora e, se não for possível localizar a encomenda, enviaremos outra ou emitiremos um reembolso.</p>$faq$, 420),

    ('ru', 'Сколько времени занимает доставка?', $faq$<p>Сроки доставки зависят от места назначения:</p><ul><li><strong>Материковый Китай:</strong> 3–5 рабочих дней</li><li><strong>Азиатско-Тихоокеанский регион:</strong> 7–14 рабочих дней</li><li><strong>Европа:</strong> 10–20 рабочих дней</li><li><strong>Северная Америка:</strong> 10–20 рабочих дней</li><li><strong>Другие регионы:</strong> 14–30 рабочих дней</li></ul><p>Примечание: для сборки колес по индивидуальному заказу до отправки может потребоваться еще 3–7 дней.</p>$faq$, 110),
    ('ru', 'Сколько времени занимает обработка заказа?', $faq$<p>Товары в наличии обычно обрабатываются в течение 1–3 рабочих дней. Для колес, собранных по индивидуальному заказу, потребуется еще 3–7 рабочих дней на сборку и проверку качества до отправки.</p>$faq$, 120),
    ('ru', 'Можно ли выбрать экспресс-доставку?', $faq$<p>Для большинства направлений доступна экспресс-доставка. Обычно она сокращает срок доставки на 50% или более. Свяжитесь со службой поддержки, чтобы узнать стоимость и доступность в вашем регионе.</p>$faq$, 130),
    ('ru', 'Как отследить заказ?', $faq$<p>После отправки заказа мы пришлем вам электронное письмо с номером и ссылкой для отслеживания. Последний статус доставки также можно посмотреть в личном кабинете на нашем сайте. Если возникли проблемы с отслеживанием, обратитесь в службу поддержки.</p>$faq$, 210),
    ('ru', 'Статус отслеживания не обновлялся несколько дней. Это нормально?', $faq$<p>Такое возможно, особенно при международной доставке. Обновления могут приостанавливаться во время таможенного оформления или передачи посылки между перевозчиками. Если статус не меняется более 7 дней, обратитесь в службу поддержки.</p>$faq$, 220),
    ('ru', 'Вы доставляете за границу?', $faq$<p>Мы отправляем заказы в большинство стран мира. Стоимость и сроки доставки зависят от места назначения. В некоторые отдаленные районы варианты доставки могут быть ограничены, а сроки — увеличены.</p>$faq$, 310),
    ('ru', 'Нужно ли будет платить таможенные пошлины или налоги на импорт?', $faq$<p>В соответствии с правилами вашей страны при получении посылки может потребоваться оплатить таможенные пошлины, налоги на импорт или НДС. Эти сборы устанавливают местные таможенные органы, и их оплачивает получатель. Дополнительную информацию можно получить в местной таможенной службе.</p>$faq$, 320),
    ('ru', 'Какие документы прилагаются к международным отправлениям?', $faq$<p>К каждому международному отправлению прилагаются коммерческий счет и упаковочный лист. Для некоторых направлений мы также можем приложить сертификат происхождения или другие необходимые документы. Если для таможенного оформления нужны определенные документы, сообщите нам об этом до отправки.</p>$faq$, 330),
    ('ru', 'Что делать, если посылка повреждена при доставке?', $faq$<p>Если посылка пришла поврежденной, сразу сфотографируйте упаковку и содержимое. В течение 48 часов после получения свяжитесь со службой поддержки и приложите фотографии и номер заказа. Мы подадим перевозчику претензию и организуем замену товара или возврат средств.</p>$faq$, 410),
    ('ru', 'Что делать, если посылка потерялась?', $faq$<p>Если статус отправления долго не обновляется или показывает, что посылка потеряна, обратитесь в службу поддержки. Мы проведем проверку вместе с перевозчиком и, если посылку не удастся найти, отправим замену или вернем деньги.</p>$faq$, 420),

    ('ar', 'كم يستغرق الشحن؟', $faq$<p>تختلف مدة التوصيل حسب الوجهة:</p><ul><li><strong>الصين (البر الرئيسي):</strong> من 3 إلى 5 أيام عمل</li><li><strong>منطقة آسيا والمحيط الهادئ:</strong> من 7 إلى 14 يوم عمل</li><li><strong>أوروبا:</strong> من 10 إلى 20 يوم عمل</li><li><strong>أمريكا الشمالية:</strong> من 10 إلى 20 يوم عمل</li><li><strong>المناطق الأخرى:</strong> من 14 إلى 30 يوم عمل</li></ul><p>ملاحظة: قد يتطلب تجميع العجلات حسب الطلب من 3 إلى 7 أيام إضافية قبل الشحن.</p>$faq$, 110),
    ('ar', 'كم تستغرق معالجة الطلب؟', $faq$<p>تُعالج المنتجات المتوفرة في المخزون عادةً خلال يوم إلى 3 أيام عمل. ويتطلب تجميع العجلات حسب الطلب من 3 إلى 7 أيام عمل إضافية للتجميع وفحص الجودة قبل الشحن.</p>$faq$, 120),
    ('ar', 'هل يمكنني اختيار الشحن السريع؟', $faq$<p>نوفر خيارات الشحن السريع لمعظم الوجهات. وعادةً ما تقلل مدة التوصيل بنسبة 50% أو أكثر. يُرجى التواصل مع فريق الدعم لمعرفة الأسعار والتوفر في منطقتك.</p>$faq$, 130),
    ('ar', 'كيف يمكنني تتبع طلبي؟', $faq$<p>بعد شحن طلبك، سنرسل إليك رسالة بريد إلكتروني تتضمن رقم التتبع ورابطه. ويمكنك أيضًا تسجيل الدخول إلى حسابك على موقعنا للاطلاع على أحدث حالة للشحنة. إذا واجهت مشكلة في التتبع، يُرجى التواصل مع فريق الدعم.</p>$faq$, 210),
    ('ar', 'لم تتحدث معلومات التتبع منذ عدة أيام. هل هذا طبيعي؟', $faq$<p>قد يحدث ذلك، خاصةً في الشحنات الدولية. فقد تتوقف التحديثات أثناء التخليص الجمركي أو عند انتقال الطرد بين شركات الشحن. إذا لم يظهر أي تحديث لأكثر من 7 أيام، يُرجى التواصل مع فريق الدعم.</p>$faq$, 220),
    ('ar', 'هل تشحنون إلى دول أخرى؟', $faq$<p>نشحن إلى معظم دول العالم. وتختلف تكاليف الشحن ومدته حسب الوجهة. وقد تكون خيارات الشحن محدودة أو مدة التوصيل أطول لبعض المناطق النائية.</p>$faq$, 310),
    ('ar', 'هل سأدفع رسومًا جمركية أو ضرائب استيراد؟', $faq$<p>وفقًا للوائح بلدك، قد يُطلب منك عند التسليم دفع رسوم جمركية أو ضرائب استيراد أو ضريبة القيمة المضافة. تحدد سلطات الجمارك المحلية هذه الرسوم ويتحملها المستلم. ننصحك بالاستفسار من مكتب الجمارك المحلي لمزيد من المعلومات.</p>$faq$, 320),
    ('ar', 'ما المستندات المرفقة بالشحنات الدولية؟', $faq$<p>تتضمن جميع الشحنات الدولية فاتورة تجارية وقائمة تعبئة. وقد نرفق أيضًا شهادة منشأ أو مستندات أخرى مطلوبة لبعض الوجهات. إذا كنت تحتاج إلى مستندات محددة للتخليص الجمركي، فأبلغنا قبل الشحن.</p>$faq$, 330),
    ('ar', 'ماذا أفعل إذا تضرر الطرد أثناء الشحن؟', $faq$<p>إذا وصل الطرد تالفًا، فالتقط فورًا صورًا للعبوة ومحتوياتها. تواصل مع فريق الدعم خلال 48 ساعة من التسليم، وأرفق الصور ورقم الطلب. سنتقدم بمطالبة لدى شركة الشحن ونرتب إرسال بديل أو رد المبلغ.</p>$faq$, 410),
    ('ar', 'ماذا أفعل إذا فُقد الطرد؟', $faq$<p>إذا لم تُحدّث معلومات التتبع لفترة طويلة أو أشارت إلى فقدان الطرد، فتواصل مع فريق الدعم. سنتحقق من الأمر مع شركة الشحن، وإذا تعذر العثور على الطرد فسنرتب إرسال بديل أو رد المبلغ.</p>$faq$, 420),

    ('nl', 'Hoe lang duurt de verzending?', $faq$<p>De levertijd verschilt per bestemming:</p><ul><li><strong>China (vasteland):</strong> 3–5 werkdagen</li><li><strong>Azië-Pacific:</strong> 7–14 werkdagen</li><li><strong>Europa:</strong> 10–20 werkdagen</li><li><strong>Noord-Amerika:</strong> 10–20 werkdagen</li><li><strong>Andere regio’s:</strong> 14–30 werkdagen</li></ul><p>Let op: voor op maat gebouwde wielsets zijn vóór verzending mogelijk nog eens 3–7 dagen nodig voor de montage.</p>$faq$, 110),
    ('nl', 'Hoe lang duurt het verwerken van een bestelling?', $faq$<p>Artikelen op voorraad worden meestal binnen 1–3 werkdagen verwerkt. Voor op maat gebouwde wielsets zijn vóór verzending nog eens 3–7 werkdagen nodig voor de montage en kwaliteitscontrole.</p>$faq$, 120),
    ('nl', 'Kan ik kiezen voor expresverzending?', $faq$<p>We bieden voor de meeste bestemmingen expresverzending aan. Daarmee wordt de levertijd doorgaans met 50% of meer verkort. Neem contact op met onze klantenservice voor de tarieven en beschikbaarheid in jouw regio.</p>$faq$, 130),
    ('nl', 'Hoe kan ik mijn bestelling volgen?', $faq$<p>Zodra je bestelling is verzonden, ontvang je een e-mail met een trackingnummer en een link. Je kunt ook inloggen op je account op onze website om de meest recente verzendstatus te bekijken. Neem bij problemen met de tracking contact op met onze klantenservice.</p>$faq$, 210),
    ('nl', 'Mijn tracking is al enkele dagen niet bijgewerkt. Is dat normaal?', $faq$<p>Dat kan voorkomen, vooral bij internationale zendingen. Updates kunnen tijdelijk stoppen tijdens de douaneafhandeling of wanneer een pakket tussen vervoerders wordt overgedragen. Neem contact op met onze klantenservice als er langer dan 7 dagen geen update is.</p>$faq$, 220),
    ('nl', 'Verzenden jullie internationaal?', $faq$<p>We verzenden naar de meeste landen wereldwijd. De verzendkosten en levertijd verschillen per bestemming. Voor sommige afgelegen gebieden zijn de verzendopties beperkt of duurt de levering langer.</p>$faq$, 310),
    ('nl', 'Moet ik douanerechten of invoerbelasting betalen?', $faq$<p>Afhankelijk van de regels in jouw land moet je bij levering mogelijk douanerechten, invoerbelasting of btw betalen. De lokale douaneautoriteiten bepalen deze kosten en de ontvanger betaalt ze. Neem voor meer informatie contact op met je lokale douanekantoor.</p>$faq$, 320),
    ('nl', 'Welke documenten zitten bij internationale zendingen?', $faq$<p>Alle internationale zendingen bevatten een handelsfactuur en een paklijst. Voor bepaalde bestemmingen voegen we mogelijk ook een certificaat van oorsprong of andere vereiste documenten toe. Laat het ons vóór verzending weten als je specifieke documenten voor de douaneafhandeling nodig hebt.</p>$faq$, 330),
    ('nl', 'Wat moet ik doen als mijn pakket tijdens het verzenden beschadigd raakt?', $faq$<p>Maak direct foto’s van de verpakking en de inhoud als je pakket beschadigd aankomt. Neem binnen 48 uur na levering contact op met onze klantenservice en stuur de foto’s en je bestelnummer mee. We dienen een claim in bij de vervoerder en regelen een vervangend artikel of terugbetaling.</p>$faq$, 410),
    ('nl', 'Wat moet ik doen als mijn pakket zoekraakt?', $faq$<p>Neem contact op met onze klantenservice als de tracking langere tijd niet wordt bijgewerkt of aangeeft dat het pakket zoek is. We onderzoeken dit samen met de vervoerder en sturen een vervangend pakket of betalen je terug als het pakket niet wordt gevonden.</p>$faq$, 420),

    ('tr', 'Kargo ne kadar sürer?', $faq$<p>Teslimat süresi varış noktasına göre değişir:</p><ul><li><strong>Çin (ana kara):</strong> 3–5 iş günü</li><li><strong>Asya Pasifik:</strong> 7–14 iş günü</li><li><strong>Avrupa:</strong> 10–20 iş günü</li><li><strong>Kuzey Amerika:</strong> 10–20 iş günü</li><li><strong>Diğer bölgeler:</strong> 14–30 iş günü</li></ul><p>Not: Özel olarak hazırlanan jant setlerinin gönderimden önce montajı 3–7 gün daha sürebilir.</p>$faq$, 110),
    ('tr', 'Siparişin işleme alınması ne kadar sürer?', $faq$<p>Stokta bulunan ürünler genellikle 1–3 iş günü içinde işleme alınır. Özel olarak hazırlanan jant setlerinin gönderimden önce montajı ve kalite kontrolü için 3–7 iş günü daha gerekir.</p>$faq$, 120),
    ('tr', 'Ekspres kargo seçebilir miyim?', $faq$<p>Çoğu varış noktası için ekspres kargo seçenekleri sunuyoruz. Ekspres kargo teslimat süresini genellikle %50 veya daha fazla kısaltır. Bölgenizdeki fiyatları ve kullanılabilirliği öğrenmek için destek ekibimizle iletişime geçin.</p>$faq$, 130),
    ('tr', 'Siparişimi nasıl takip edebilirim?', $faq$<p>Siparişiniz gönderildiğinde takip numarasını ve bağlantısını içeren bir e-posta alırsınız. En güncel kargo durumunu görmek için web sitemizdeki hesabınıza da giriş yapabilirsiniz. Takiple ilgili sorun yaşarsanız destek ekibimizle iletişime geçin.</p>$faq$, 210),
    ('tr', 'Takip bilgilerim birkaç gündür güncellenmiyor. Bu normal mi?', $faq$<p>Özellikle uluslararası gönderilerde bu durum yaşanabilir. Gümrük işlemleri sırasında veya paket taşıyıcılar arasında aktarılırken takip güncellemeleri durabilir. 7 günden uzun süre güncelleme olmazsa destek ekibimizle iletişime geçin.</p>$faq$, 220),
    ('tr', 'Uluslararası gönderim yapıyor musunuz?', $faq$<p>Dünya genelindeki ülkelerin çoğuna gönderim yapıyoruz. Kargo ücreti ve teslimat süresi varış noktasına göre değişir. Bazı uzak bölgelere gönderim seçenekleri sınırlı olabilir veya teslimat daha uzun sürebilir.</p>$faq$, 310),
    ('tr', 'Gümrük vergisi veya ithalat vergisi ödemem gerekir mi?', $faq$<p>Ülkenizdeki mevzuata bağlı olarak teslimat sırasında gümrük vergisi, ithalat vergisi veya KDV ödemeniz gerekebilir. Bu ücretleri yerel gümrük idaresi belirler ve alıcı öder. Ayrıntılı bilgi için yerel gümrük ofisinize danışmanızı öneririz.</p>$faq$, 320),
    ('tr', 'Uluslararası gönderilere hangi belgeler eklenir?', $faq$<p>Tüm uluslararası gönderilere ticari fatura ve paket listesi eklenir. Bazı varış noktaları için menşe şahadetnamesi veya gerekli başka belgeleri de ekleyebiliriz. Gümrük işlemleri için belirli belgelere ihtiyacınız varsa lütfen gönderimden önce bize bildirin.</p>$faq$, 330),
    ('tr', 'Paketim kargo sırasında hasar görürse ne yapmalıyım?', $faq$<p>Paketiniz hasarlı ulaşırsa ambalajın ve içindekilerin hemen fotoğrafını çekin. Teslimattan sonraki 48 saat içinde fotoğraflar ve sipariş numaranızla destek ekibimize ulaşın. Taşıyıcıya tazminat talebinde bulunup değişim veya para iadesi ayarlayacağız.</p>$faq$, 410),
    ('tr', 'Paketim kaybolursa ne yapmalıyım?', $faq$<p>Takip bilgileri uzun süre güncellenmezse veya paketin kaybolduğunu gösterirse destek ekibimizle iletişime geçin. Taşıyıcıyla birlikte araştırma yapacağız. Paket bulunamazsa yeniden gönderim veya para iadesi ayarlayacağız.</p>$faq$, 420),

    ('id', 'Berapa lama waktu pengiriman?', $faq$<p>Lama pengiriman bergantung pada tujuan:</p><ul><li><strong>Tiongkok daratan:</strong> 3–5 hari kerja</li><li><strong>Asia Pasifik:</strong> 7–14 hari kerja</li><li><strong>Eropa:</strong> 10–20 hari kerja</li><li><strong>Amerika Utara:</strong> 10–20 hari kerja</li><li><strong>Wilayah lainnya:</strong> 14–30 hari kerja</li></ul><p>Catatan: Wheelset rakitan khusus mungkin memerlukan tambahan 3–7 hari untuk perakitan sebelum dikirim.</p>$faq$, 110),
    ('id', 'Berapa lama proses pesanan?', $faq$<p>Barang yang tersedia di stok biasanya diproses dalam 1–3 hari kerja. Wheelset rakitan khusus memerlukan tambahan 3–7 hari kerja untuk perakitan dan pemeriksaan kualitas sebelum dikirim.</p>$faq$, 120),
    ('id', 'Apakah saya bisa memilih pengiriman ekspres?', $faq$<p>Kami menyediakan opsi pengiriman ekspres ke sebagian besar tujuan. Biasanya, pengiriman ekspres memangkas waktu pengiriman hingga 50% atau lebih. Hubungi tim dukungan kami untuk mengetahui tarif dan ketersediaan di wilayah Anda.</p>$faq$, 130),
    ('id', 'Bagaimana cara melacak pesanan saya?', $faq$<p>Setelah pesanan dikirim, Anda akan menerima email berisi nomor dan tautan pelacakan. Anda juga dapat masuk ke akun di situs web kami untuk melihat status pengiriman terbaru. Jika ada masalah dengan pelacakan, silakan hubungi tim dukungan kami.</p>$faq$, 210),
    ('id', 'Informasi pelacakan tidak diperbarui selama beberapa hari. Apakah ini normal?', $faq$<p>Hal ini dapat terjadi, terutama pada pengiriman internasional. Pembaruan dapat terhenti sementara selama proses bea cukai atau saat paket berpindah antarperusahaan pengiriman. Jika tidak ada pembaruan selama lebih dari 7 hari, hubungi tim dukungan kami.</p>$faq$, 220),
    ('id', 'Apakah Anda melayani pengiriman internasional?', $faq$<p>Kami mengirim ke sebagian besar negara di seluruh dunia. Biaya dan waktu pengiriman berbeda-beda tergantung tujuan. Opsi pengiriman ke beberapa daerah terpencil mungkin terbatas atau memerlukan waktu lebih lama.</p>$faq$, 310),
    ('id', 'Apakah saya harus membayar bea cukai atau pajak impor?', $faq$<p>Sesuai peraturan di negara Anda, Anda mungkin perlu membayar bea cukai, pajak impor, atau PPN saat barang tiba. Biaya tersebut ditetapkan oleh otoritas bea cukai setempat dan menjadi tanggung jawab penerima. Hubungi kantor bea cukai setempat untuk mendapatkan informasi lebih lanjut.</p>$faq$, 320),
    ('id', 'Dokumen apa yang disertakan dalam pengiriman internasional?', $faq$<p>Semua pengiriman internasional dilengkapi faktur komersial dan daftar kemasan. Untuk tujuan tertentu, kami juga dapat menyertakan sertifikat asal atau dokumen lain yang diwajibkan. Jika Anda memerlukan dokumen khusus untuk proses bea cukai, beri tahu kami sebelum barang dikirim.</p>$faq$, 330),
    ('id', 'Apa yang harus saya lakukan jika paket rusak saat dikirim?', $faq$<p>Jika paket tiba dalam keadaan rusak, segera ambil foto kemasan dan isinya. Hubungi tim dukungan kami dalam waktu 48 jam setelah barang diterima, lalu sertakan foto dan nomor pesanan Anda. Kami akan mengajukan klaim kepada perusahaan pengiriman dan mengatur penggantian atau pengembalian dana.</p>$faq$, 410),
    ('id', 'Apa yang harus saya lakukan jika paket hilang?', $faq$<p>Hubungi tim dukungan kami jika informasi pelacakan tidak diperbarui dalam waktu lama atau menunjukkan bahwa paket hilang. Kami akan menyelidikinya bersama perusahaan pengiriman dan, jika paket tidak ditemukan, mengatur pengiriman ulang atau pengembalian dana.</p>$faq$, 420),

    ('th', 'การจัดส่งใช้เวลานานเท่าใด?', $faq$<p>ระยะเวลาจัดส่งขึ้นอยู่กับปลายทาง:</p><ul><li><strong>จีนแผ่นดินใหญ่:</strong> 3–5 วันทำการ</li><li><strong>เอเชียแปซิฟิก:</strong> 7–14 วันทำการ</li><li><strong>ยุโรป:</strong> 10–20 วันทำการ</li><li><strong>อเมริกาเหนือ:</strong> 10–20 วันทำการ</li><li><strong>ภูมิภาคอื่น ๆ:</strong> 14–30 วันทำการ</li></ul><p>หมายเหตุ: ชุดล้อที่ประกอบตามสั่งอาจต้องใช้เวลาเพิ่มอีก 3–7 วันในการประกอบก่อนจัดส่ง</p>$faq$, 110),
    ('th', 'การดำเนินการตามคำสั่งซื้อใช้เวลานานเท่าใด?', $faq$<p>สินค้าที่มีในสต็อกมักดำเนินการภายใน 1–3 วันทำการ ส่วนชุดล้อที่ประกอบตามสั่งต้องใช้เวลาเพิ่มอีก 3–7 วันทำการสำหรับการประกอบและตรวจสอบคุณภาพก่อนจัดส่ง</p>$faq$, 120),
    ('th', 'เลือกการจัดส่งด่วนได้หรือไม่?', $faq$<p>เรามีบริการจัดส่งด่วนสำหรับปลายทางส่วนใหญ่ โดยทั่วไปช่วยลดเวลาจัดส่งได้อย่างน้อย 50% โปรดติดต่อทีมสนับสนุนเพื่อสอบถามราคาและบริการที่มีในพื้นที่ของคุณ</p>$faq$, 130),
    ('th', 'ฉันจะติดตามคำสั่งซื้อได้อย่างไร?', $faq$<p>เมื่อจัดส่งคำสั่งซื้อแล้ว เราจะส่งอีเมลพร้อมหมายเลขติดตามและลิงก์ให้คุณ คุณยังสามารถเข้าสู่ระบบบัญชีบนเว็บไซต์เพื่อดูสถานะการจัดส่งล่าสุดได้ หากพบปัญหาในการติดตาม โปรดติดต่อทีมสนับสนุน</p>$faq$, 210),
    ('th', 'ข้อมูลติดตามไม่อัปเดตมาหลายวันแล้ว เป็นเรื่องปกติหรือไม่?', $faq$<p>เหตุการณ์นี้เกิดขึ้นได้ โดยเฉพาะกับการจัดส่งระหว่างประเทศ ข้อมูลอาจหยุดอัปเดตชั่วคราวระหว่างพิธีการศุลกากรหรือเมื่อพัสดุเปลี่ยนผู้ให้บริการขนส่ง หากไม่มีการอัปเดตเกิน 7 วัน โปรดติดต่อทีมสนับสนุน</p>$faq$, 220),
    ('th', 'มีบริการจัดส่งระหว่างประเทศหรือไม่?', $faq$<p>เราจัดส่งไปยังประเทศส่วนใหญ่ทั่วโลก ค่าจัดส่งและระยะเวลาขึ้นอยู่กับปลายทาง บางพื้นที่ห่างไกลอาจมีตัวเลือกการจัดส่งจำกัดหรือใช้เวลานานกว่า</p>$faq$, 310),
    ('th', 'ฉันต้องชำระอากรศุลกากรหรือภาษีนำเข้าหรือไม่?', $faq$<p>ตามข้อกำหนดของประเทศคุณ คุณอาจต้องชำระอากรศุลกากร ภาษีนำเข้า หรือ VAT เมื่อได้รับพัสดุ หน่วยงานศุลกากรในพื้นที่เป็นผู้กำหนดค่าใช้จ่ายเหล่านี้และผู้รับเป็นผู้รับผิดชอบ โปรดสอบถามสำนักงานศุลกากรในพื้นที่เพื่อดูข้อมูลเพิ่มเติม</p>$faq$, 320),
    ('th', 'การจัดส่งระหว่างประเทศมีเอกสารอะไรบ้าง?', $faq$<p>การจัดส่งระหว่างประเทศทุกครั้งมีใบกำกับสินค้าพาณิชย์และรายการบรรจุภัณฑ์ สำหรับบางปลายทาง เราอาจแนบหนังสือรับรองแหล่งกำเนิดสินค้าหรือเอกสารอื่นที่จำเป็นด้วย หากต้องใช้เอกสารเฉพาะสำหรับพิธีการศุลกากร โปรดแจ้งให้เราทราบก่อนจัดส่ง</p>$faq$, 330),
    ('th', 'ควรทำอย่างไรหากพัสดุเสียหายระหว่างการจัดส่ง?', $faq$<p>หากพัสดุมาถึงในสภาพเสียหาย ให้ถ่ายภาพบรรจุภัณฑ์และสิ่งของภายในทันที ติดต่อทีมสนับสนุนภายใน 48 ชั่วโมงหลังได้รับพัสดุ พร้อมส่งรูปภาพและหมายเลขคำสั่งซื้อ เราจะยื่นเรื่องเรียกร้องกับผู้ให้บริการขนส่งและจัดส่งสินค้าใหม่หรือคืนเงินให้</p>$faq$, 410),
    ('th', 'ควรทำอย่างไรหากพัสดุสูญหาย?', $faq$<p>โปรดติดต่อทีมสนับสนุนหากไม่มีการอัปเดตข้อมูลติดตามเป็นเวลานานหรือสถานะแจ้งว่าพัสดุสูญหาย เราจะตรวจสอบกับผู้ให้บริการขนส่ง และหากไม่พบพัสดุ เราจะจัดส่งสินค้าใหม่หรือคืนเงินให้</p>$faq$, 420),

    ('sv', 'Hur lång tid tar leveransen?', $faq$<p>Leveranstiden varierar beroende på destination:</p><ul><li><strong>Kinas fastland:</strong> 3–5 arbetsdagar</li><li><strong>Asien och Stillahavsområdet:</strong> 7–14 arbetsdagar</li><li><strong>Europa:</strong> 10–20 arbetsdagar</li><li><strong>Nordamerika:</strong> 10–20 arbetsdagar</li><li><strong>Övriga regioner:</strong> 14–30 arbetsdagar</li></ul><p>Obs! Specialbyggda hjul kan kräva ytterligare 3–7 dagar för montering före leverans.</p>$faq$, 110),
    ('sv', 'Hur lång tid tar det att behandla en beställning?', $faq$<p>Varor som finns i lager behandlas vanligtvis inom 1–3 arbetsdagar. Specialbyggda hjul kräver ytterligare 3–7 arbetsdagar för montering och kvalitetskontroll före leverans.</p>$faq$, 120),
    ('sv', 'Kan jag välja expressfrakt?', $faq$<p>Vi erbjuder expressfrakt till de flesta destinationer. Den minskar vanligtvis leveranstiden med minst 50 %. Kontakta vår kundsupport för att få information om priser och tillgänglighet där du bor.</p>$faq$, 130),
    ('sv', 'Hur spårar jag min beställning?', $faq$<p>När din beställning har skickats får du ett e-postmeddelande med ett spårningsnummer och en länk. Du kan också logga in på ditt konto på vår webbplats för att se den senaste leveransstatusen. Kontakta vår kundsupport om du får problem med spårningen.</p>$faq$, 210),
    ('sv', 'Spårningen har inte uppdaterats på flera dagar. Är det normalt?', $faq$<p>Det kan hända, särskilt vid internationella leveranser. Uppdateringar kan pausas under tullhanteringen eller när paketet överlämnas mellan transportörer. Kontakta vår kundsupport om statusen inte har uppdaterats på mer än 7 dagar.</p>$faq$, 220),
    ('sv', 'Skickar ni internationellt?', $faq$<p>Vi skickar till de flesta länder i världen. Fraktkostnad och leveranstid varierar beroende på destination. Vissa avlägsna områden kan ha begränsade fraktalternativ eller längre leveranstider.</p>$faq$, 310),
    ('sv', 'Behöver jag betala tull eller importskatt?', $faq$<p>Enligt reglerna i ditt land kan du behöva betala tull, importskatt eller moms när paketet levereras. Avgifterna fastställs av den lokala tullmyndigheten och betalas av mottagaren. Kontakta ditt lokala tullkontor för mer information.</p>$faq$, 320),
    ('sv', 'Vilka dokument följer med internationella försändelser?', $faq$<p>Alla internationella försändelser innehåller en handelsfaktura och en packlista. För vissa destinationer kan vi även bifoga ett ursprungsintyg eller andra dokument som krävs. Meddela oss före leveransen om du behöver särskilda dokument för tullhanteringen.</p>$faq$, 330),
    ('sv', 'Vad gör jag om paketet skadas under transporten?', $faq$<p>Om paketet anländer skadat ska du genast fotografera emballaget och innehållet. Kontakta vår kundsupport inom 48 timmar efter leveransen och bifoga bilderna och ditt ordernummer. Vi gör en skadeanmälan till transportören och ordnar en ersättningsvara eller återbetalning.</p>$faq$, 410),
    ('sv', 'Vad gör jag om paketet kommer bort?', $faq$<p>Kontakta vår kundsupport om spårningen inte uppdateras under en längre tid eller visar att paketet har kommit bort. Vi undersöker saken med transportören och ordnar en ny leverans eller återbetalning om paketet inte går att hitta.</p>$faq$, 420),

    ('da', 'Hvor lang tid tager leveringen?', $faq$<p>Leveringstiden afhænger af destinationen:</p><ul><li><strong>Kinas fastland:</strong> 3–5 hverdage</li><li><strong>Asien og Stillehavsområdet:</strong> 7–14 hverdage</li><li><strong>Europa:</strong> 10–20 hverdage</li><li><strong>Nordamerika:</strong> 10–20 hverdage</li><li><strong>Andre regioner:</strong> 14–30 hverdage</li></ul><p>Bemærk: Specialbyggede hjulsæt kan kræve yderligere 3–7 dage til samling før afsendelse.</p>$faq$, 110),
    ('da', 'Hvor lang tid tager det at behandle en ordre?', $faq$<p>Varer på lager behandles normalt inden for 1–3 hverdage. Specialbyggede hjulsæt kræver yderligere 3–7 hverdage til samling og kvalitetskontrol før afsendelse.</p>$faq$, 120),
    ('da', 'Kan jeg vælge ekspresforsendelse?', $faq$<p>Vi tilbyder ekspresforsendelse til de fleste destinationer. Den forkorter normalt leveringstiden med 50 % eller mere. Kontakt vores support for at høre om priser og muligheder i dit område.</p>$faq$, 130),
    ('da', 'Hvordan sporer jeg min ordre?', $faq$<p>Når din ordre er afsendt, modtager du en e-mail med et sporingsnummer og et link. Du kan også logge ind på din konto på vores hjemmeside og se den seneste leveringsstatus. Kontakt vores support, hvis du har problemer med sporingen.</p>$faq$, 210),
    ('da', 'Sporingen er ikke blevet opdateret i flere dage. Er det normalt?', $faq$<p>Det kan ske, især ved internationale forsendelser. Opdateringer kan udeblive under toldbehandlingen eller ved overdragelse mellem transportører. Kontakt vores support, hvis der ikke er kommet en opdatering i mere end 7 dage.</p>$faq$, 220),
    ('da', 'Sender I til udlandet?', $faq$<p>Vi sender til de fleste lande i verden. Fragtpriser og leveringstider varierer efter destination. Nogle afsidesliggende områder kan have færre leveringsmuligheder eller længere leveringstid.</p>$faq$, 310),
    ('da', 'Skal jeg betale told eller importafgifter?', $faq$<p>Afhængigt af reglerne i dit land kan du blive opkrævet told, importafgifter eller moms ved levering. Afgifterne fastsættes af de lokale toldmyndigheder og betales af modtageren. Kontakt dit lokale toldkontor for flere oplysninger.</p>$faq$, 320),
    ('da', 'Hvilke dokumenter følger med internationale forsendelser?', $faq$<p>Alle internationale forsendelser indeholder en handelsfaktura og en pakkeliste. Til visse destinationer kan vi også vedlægge et oprindelsescertifikat eller andre nødvendige dokumenter. Giv os besked før afsendelse, hvis du har brug for særlige dokumenter til toldbehandlingen.</p>$faq$, 330),
    ('da', 'Hvad gør jeg, hvis min pakke bliver beskadiget under transporten?', $faq$<p>Hvis pakken ankommer beskadiget, skal du straks tage billeder af emballagen og indholdet. Kontakt vores support inden for 48 timer efter leveringen, og vedhæft billederne og dit ordrenummer. Vi indgiver et krav til transportøren og arrangerer en erstatningsvare eller refundering.</p>$faq$, 410),
    ('da', 'Hvad gør jeg, hvis min pakke bliver væk?', $faq$<p>Kontakt vores support, hvis sporingen ikke opdateres i længere tid eller viser, at pakken er væk. Vi undersøger sagen med transportøren og sørger for en ny forsendelse eller refundering, hvis pakken ikke kan findes.</p>$faq$, 420),

    ('fi', 'Kuinka kauan toimitus kestää?', $faq$<p>Toimitusaika vaihtelee määränpään mukaan:</p><ul><li><strong>Manner-Kiina:</strong> 3–5 arkipäivää</li><li><strong>Aasian ja Tyynenmeren alue:</strong> 7–14 arkipäivää</li><li><strong>Eurooppa:</strong> 10–20 arkipäivää</li><li><strong>Pohjois-Amerikka:</strong> 10–20 arkipäivää</li><li><strong>Muut alueet:</strong> 14–30 arkipäivää</li></ul><p>Huomaa: mittatilaustyönä kootut kiekot voivat vaatia ennen lähetystä vielä 3–7 päivää kokoamiseen.</p>$faq$, 110),
    ('fi', 'Kuinka kauan tilauksen käsittely kestää?', $faq$<p>Varastossa olevat tuotteet käsitellään yleensä 1–3 arkipäivässä. Mittatilaustyönä kootut kiekot vaativat ennen lähetystä vielä 3–7 arkipäivää kokoamiseen ja laaduntarkastukseen.</p>$faq$, 120),
    ('fi', 'Voinko valita pikatoimituksen?', $faq$<p>Tarjoamme pikatoimitusvaihtoehtoja useimpiin kohteisiin. Ne lyhentävät toimitusaikaa yleensä vähintään 50 %. Ota yhteyttä asiakastukeen ja kysy alueesi hinnoista ja saatavuudesta.</p>$faq$, 130),
    ('fi', 'Miten voin seurata tilaustani?', $faq$<p>Kun tilauksesi on lähetetty, saat sähköpostitse seurantanumeron ja linkin. Voit myös kirjautua verkkosivustomme tilillesi ja tarkistaa toimituksen viimeisimmän tilan. Ota yhteyttä asiakastukeen, jos seurannassa on ongelmia.</p>$faq$, 210),
    ('fi', 'Seurantatiedot eivät ole päivittyneet useaan päivään. Onko se normaalia?', $faq$<p>Näin voi käydä etenkin kansainvälisissä lähetyksissä. Päivitykset voivat keskeytyä tullikäsittelyn aikana tai paketin siirtyessä kuljetusyhtiöltä toiselle. Ota yhteyttä asiakastukeen, jos päivityksiä ei ole tullut yli 7 päivään.</p>$faq$, 220),
    ('fi', 'Toimitatteko ulkomaille?', $faq$<p>Toimitamme useimpiin maihin ympäri maailmaa. Toimituskulut ja -ajat vaihtelevat määränpään mukaan. Joillakin syrjäisillä alueilla toimitusvaihtoehtoja voi olla vähemmän tai toimitus voi kestää kauemmin.</p>$faq$, 310),
    ('fi', 'Joudunko maksamaan tullimaksuja tai tuontiveroja?', $faq$<p>Maasi sääntöjen mukaan toimituksen yhteydessä voidaan periä tullimaksuja, tuontiveroja tai arvonlisäveroa. Paikallinen tulliviranomainen määrittää maksut, ja vastaanottaja vastaa niistä. Kysy lisätietoja paikallisesta tullitoimistosta.</p>$faq$, 320),
    ('fi', 'Mitä asiakirjoja kansainvälisiin lähetyksiin sisältyy?', $faq$<p>Kaikkiin kansainvälisiin lähetyksiin sisältyy kauppalasku ja pakkausluettelo. Joihinkin kohteisiin voimme liittää myös alkuperätodistuksen tai muita vaadittuja asiakirjoja. Ilmoita meille ennen lähetystä, jos tarvitset tiettyjä tulliasiakirjoja.</p>$faq$, 330),
    ('fi', 'Mitä teen, jos paketti vahingoittuu kuljetuksessa?', $faq$<p>Jos paketti saapuu vahingoittuneena, ota heti kuvat pakkauksesta ja sen sisällöstä. Ota yhteyttä asiakastukeen 48 tunnin kuluessa toimituksesta ja liitä mukaan kuvat sekä tilausnumerosi. Teemme kuljetusyhtiölle korvaushakemuksen ja järjestämme korvaavan tuotteen tai hyvityksen.</p>$faq$, 410),
    ('fi', 'Mitä teen, jos paketti katoaa?', $faq$<p>Ota yhteyttä asiakastukeen, jos seurantatiedot eivät päivity pitkään aikaan tai paketin ilmoitetaan kadonneen. Selvitämme asian kuljetusyhtiön kanssa ja järjestämme uuden lähetyksen tai hyvityksen, jos pakettia ei löydy.</p>$faq$, 420),

    ('hi', 'डिलीवरी में कितना समय लगता है?', $faq$<p>डिलीवरी का समय गंतव्य के अनुसार अलग-अलग होता है:</p><ul><li><strong>मुख्यभूमि चीन:</strong> 3–5 कार्यदिवस</li><li><strong>एशिया-प्रशांत:</strong> 7–14 कार्यदिवस</li><li><strong>यूरोप:</strong> 10–20 कार्यदिवस</li><li><strong>उत्तरी अमेरिका:</strong> 10–20 कार्यदिवस</li><li><strong>अन्य क्षेत्र:</strong> 14–30 कार्यदिवस</li></ul><p>ध्यान दें: कस्टम व्हीलसेट को शिपमेंट से पहले असेंबली के लिए 3–7 अतिरिक्त दिन लग सकते हैं।</p>$faq$, 110),
    ('hi', 'ऑर्डर प्रोसेस होने में कितना समय लगता है?', $faq$<p>स्टॉक में मौजूद सामान आम तौर पर 1–3 कार्यदिवस में प्रोसेस हो जाता है। कस्टम व्हीलसेट को शिपमेंट से पहले असेंबली और गुणवत्ता जाँच के लिए 3–7 अतिरिक्त कार्यदिवस लगते हैं।</p>$faq$, 120),
    ('hi', 'क्या मैं एक्सप्रेस शिपिंग चुन सकता हूँ?', $faq$<p>हम अधिकांश गंतव्यों के लिए एक्सप्रेस शिपिंग विकल्प देते हैं। इससे आम तौर पर डिलीवरी का समय 50% या उससे अधिक कम हो जाता है। आपके क्षेत्र में कीमत और उपलब्धता जानने के लिए सहायता टीम से संपर्क करें।</p>$faq$, 130),
    ('hi', 'मैं अपना ऑर्डर कैसे ट्रैक करूँ?', $faq$<p>ऑर्डर भेजे जाने के बाद आपको ट्रैकिंग नंबर और लिंक वाला ईमेल मिलेगा। आप हमारी वेबसाइट पर अपने खाते में लॉग इन करके शिपिंग की नवीनतम स्थिति भी देख सकते हैं। ट्रैकिंग में कोई समस्या हो तो सहायता टीम से संपर्क करें।</p>$faq$, 210),
    ('hi', 'कई दिनों से ट्रैकिंग अपडेट नहीं हुई है। क्या यह सामान्य है?', $faq$<p>ऐसा हो सकता है, खासकर अंतरराष्ट्रीय शिपमेंट में। कस्टम क्लीयरेंस के दौरान या पैकेज के एक कैरियर से दूसरे कैरियर को सौंपे जाने पर अपडेट रुक सकते हैं। 7 दिनों से अधिक समय तक अपडेट न मिले तो सहायता टीम से संपर्क करें।</p>$faq$, 220),
    ('hi', 'क्या आप अंतरराष्ट्रीय शिपिंग करते हैं?', $faq$<p>हम दुनिया के अधिकांश देशों में शिपिंग करते हैं। शिपिंग लागत और डिलीवरी का समय गंतव्य के अनुसार अलग-अलग होता है। कुछ दूरदराज़ इलाकों में शिपिंग विकल्प सीमित हो सकते हैं या डिलीवरी में अधिक समय लग सकता है।</p>$faq$, 310),
    ('hi', 'क्या मुझे कस्टम ड्यूटी या आयात कर देना होगा?', $faq$<p>आपके देश के नियमों के अनुसार डिलीवरी के समय कस्टम ड्यूटी, आयात कर या VAT देना पड़ सकता है। ये शुल्क स्थानीय कस्टम प्राधिकरण तय करते हैं और इनकी ज़िम्मेदारी प्राप्तकर्ता की होती है। अधिक जानकारी के लिए स्थानीय कस्टम कार्यालय से पूछें।</p>$faq$, 320),
    ('hi', 'अंतरराष्ट्रीय शिपमेंट के साथ कौन-से दस्तावेज़ आते हैं?', $faq$<p>सभी अंतरराष्ट्रीय शिपमेंट के साथ कमर्शियल इनवॉइस और पैकिंग लिस्ट होती है। कुछ गंतव्यों के लिए हम मूल प्रमाणपत्र या अन्य आवश्यक दस्तावेज़ भी शामिल कर सकते हैं। कस्टम क्लीयरेंस के लिए कोई खास दस्तावेज़ चाहिए तो शिपमेंट से पहले हमें बताएँ।</p>$faq$, 330),
    ('hi', 'शिपिंग के दौरान मेरा पैकेज क्षतिग्रस्त हो जाए तो क्या करूँ?', $faq$<p>यदि पैकेज क्षतिग्रस्त हालत में पहुँचे, तो पैकेजिंग और अंदर के सामान की तुरंत तस्वीरें लें। डिलीवरी के 48 घंटों के भीतर तस्वीरों और ऑर्डर नंबर के साथ सहायता टीम से संपर्क करें। हम कैरियर के पास दावा दर्ज करेंगे और प्रतिस्थापन या रिफंड की व्यवस्था करेंगे।</p>$faq$, 410),
    ('hi', 'मेरा पैकेज खो जाए तो क्या करूँ?', $faq$<p>यदि लंबे समय तक ट्रैकिंग अपडेट न हो या पैकेज खोया हुआ दिखे, तो सहायता टीम से संपर्क करें। हम कैरियर के साथ जाँच करेंगे और पैकेज न मिलने पर दोबारा भेजने या रिफंड की व्यवस्था करेंगे।</p>$faq$, 420),

    ('ms', 'Berapa lamakah penghantaran?', $faq$<p>Tempoh penghantaran bergantung pada destinasi:</p><ul><li><strong>Tanah besar China:</strong> 3–5 hari bekerja</li><li><strong>Asia Pasifik:</strong> 7–14 hari bekerja</li><li><strong>Eropah:</strong> 10–20 hari bekerja</li><li><strong>Amerika Utara:</strong> 10–20 hari bekerja</li><li><strong>Wilayah lain:</strong> 14–30 hari bekerja</li></ul><p>Nota: Pembinaan set roda tersuai mungkin memerlukan tambahan 3–7 hari untuk pemasangan sebelum penghantaran.</p>$faq$, 110),
    ('ms', 'Berapa lamakah masa pemprosesan pesanan?', $faq$<p>Barangan dalam stok biasanya diproses dalam 1–3 hari bekerja. Pembinaan set roda tersuai memerlukan tambahan 3–7 hari bekerja untuk pemasangan dan pemeriksaan kualiti sebelum penghantaran.</p>$faq$, 120),
    ('ms', 'Bolehkah saya memilih penghantaran ekspres?', $faq$<p>Kami menawarkan pilihan penghantaran ekspres ke kebanyakan destinasi. Biasanya, penghantaran ekspres memendekkan tempoh penghantaran sebanyak 50% atau lebih. Hubungi pasukan sokongan kami untuk mengetahui kadar dan ketersediaan di kawasan anda.</p>$faq$, 130),
    ('ms', 'Bagaimanakah cara menjejaki pesanan saya?', $faq$<p>Selepas pesanan dihantar, anda akan menerima e-mel yang mengandungi nombor dan pautan penjejakan. Anda juga boleh log masuk ke akaun di laman web kami untuk melihat status penghantaran terkini. Jika menghadapi masalah penjejakan, sila hubungi pasukan sokongan kami.</p>$faq$, 210),
    ('ms', 'Maklumat penjejakan tidak dikemas kini selama beberapa hari. Adakah ini perkara biasa?', $faq$<p>Keadaan ini boleh berlaku, terutamanya bagi penghantaran antarabangsa. Kemas kini mungkin terhenti semasa pelepasan kastam atau apabila bungkusan dipindahkan antara syarikat penghantaran. Hubungi pasukan sokongan kami jika tiada kemas kini selama lebih daripada 7 hari.</p>$faq$, 220),
    ('ms', 'Adakah anda membuat penghantaran antarabangsa?', $faq$<p>Kami menghantar ke kebanyakan negara di seluruh dunia. Kos dan tempoh penghantaran berbeza mengikut destinasi. Pilihan penghantaran ke sesetengah kawasan terpencil mungkin terhad atau mengambil masa lebih lama.</p>$faq$, 310),
    ('ms', 'Adakah saya perlu membayar duti kastam atau cukai import?', $faq$<p>Bergantung pada peraturan negara anda, anda mungkin perlu membayar duti kastam, cukai import atau VAT semasa penghantaran. Caj ini ditentukan oleh pihak berkuasa kastam tempatan dan perlu dibayar oleh penerima. Hubungi pejabat kastam tempatan untuk maklumat lanjut.</p>$faq$, 320),
    ('ms', 'Apakah dokumen yang disertakan dengan penghantaran antarabangsa?', $faq$<p>Semua penghantaran antarabangsa disertakan invois komersial dan senarai pembungkusan. Untuk destinasi tertentu, kami juga mungkin menyertakan sijil asal atau dokumen lain yang diperlukan. Jika anda memerlukan dokumen khusus untuk pelepasan kastam, maklumkan kepada kami sebelum penghantaran.</p>$faq$, 330),
    ('ms', 'Apakah yang perlu saya lakukan jika bungkusan rosak semasa penghantaran?', $faq$<p>Jika bungkusan tiba dalam keadaan rosak, ambil gambar bungkusan dan kandungannya dengan segera. Hubungi pasukan sokongan kami dalam masa 48 jam selepas penghantaran dan sertakan gambar serta nombor pesanan anda. Kami akan membuat tuntutan kepada syarikat penghantaran dan mengatur penggantian atau bayaran balik.</p>$faq$, 410),
    ('ms', 'Apakah yang perlu saya lakukan jika bungkusan hilang?', $faq$<p>Hubungi pasukan sokongan kami jika maklumat penjejakan tidak dikemas kini untuk tempoh yang lama atau menunjukkan bungkusan hilang. Kami akan menyiasat dengan syarikat penghantaran dan, jika bungkusan tidak dapat ditemui, mengatur penghantaran semula atau bayaran balik.</p>$faq$, 420);

INSERT INTO faq_shipping_507_page_translations (locale, title, subtitle)
VALUES
    ('zh_cn', '配送常见问题', '关于配送方式、配送时效和物流跟踪的常见问题'),
    ('fr', 'FAQ sur la livraison', 'Questions sur les options, les délais et le suivi de livraison'),
    ('de', 'Häufige Fragen zum Versand', 'Antworten zu Versandarten, Lieferzeiten und Sendungsverfolgung'),
    ('es', 'Preguntas frecuentes sobre envíos', 'Dudas sobre opciones de envío, plazos de entrega y seguimiento'),
    ('ja', '配送に関するよくある質問', '配送方法、所要日数、荷物の追跡について'),
    ('ko', '배송 FAQ', '배송 옵션, 소요 시간 및 추적에 관한 자주 묻는 질문'),
    ('it', 'FAQ sulle spedizioni', 'Domande sulle opzioni, sui tempi e sul tracciamento delle spedizioni'),
    ('pt', 'Perguntas frequentes sobre envios', 'Dúvidas sobre opções, prazos e rastreamento de envios'),
    ('ru', 'Частые вопросы о доставке', 'Ответы о способах и сроках доставки и отслеживании'),
    ('ar', 'الأسئلة الشائعة حول الشحن', 'إجابات عن خيارات الشحن ومدته وتتبع الطلبات'),
    ('nl', 'Veelgestelde vragen over verzending', 'Vragen over verzendopties, levertijden en het volgen van zendingen'),
    ('tr', 'Kargo hakkında sık sorulan sorular', 'Kargo seçenekleri, teslimat süreleri ve takip hakkında yanıtlar'),
    ('id', 'FAQ pengiriman', 'Pertanyaan tentang opsi pengiriman, waktu tiba, dan pelacakan'),
    ('th', 'คำถามที่พบบ่อยเกี่ยวกับการจัดส่ง', 'คำถามเกี่ยวกับตัวเลือก ระยะเวลา และการติดตามการจัดส่ง'),
    ('sv', 'Vanliga frågor om frakt', 'Frågor om fraktalternativ, leveranstider och spårning'),
    ('da', 'Ofte stillede spørgsmål om forsendelse', 'Spørgsmål om leveringsmuligheder, leveringstider og sporing'),
    ('fi', 'Usein kysyttyä toimituksista', 'Kysymyksiä toimitustavoista, toimitusajoista ja seurannasta'),
    ('hi', 'शिपिंग से जुड़े सामान्य प्रश्न', 'शिपिंग विकल्पों, डिलीवरी के समय और ट्रैकिंग से जुड़े प्रश्न'),
    ('ms', 'Soalan lazim penghantaran', 'Soalan tentang pilihan, tempoh dan penjejakan penghantaran');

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
    FROM faq_shipping_507_page_translations localized
    JOIN faq_pages english_page
      ON english_page.page_id = 'support-shipping'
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
INSERT INTO faq_shipping_507_added_pages (id)
SELECT id FROM inserted_pages;

CREATE TABLE faq_shipping_507_original_localized_rows AS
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
JOIN faq_shipping_507_translations translated
  ON translated.locale = localized_faq.locale
 AND translated.sort_order = localized_faq."order"
WHERE localized_faq.page_id = 'support-shipping'
  AND localized_faq.locale <> 'en'
  AND localized_faq.status = 'published'
  AND localized_faq.deleted_at IS NULL
  AND localized_faq.question = english_faq.question
  AND localized_faq.answer = english_faq.answer;

UPDATE faqs localized_faq
SET question = original.translated_question,
    answer = original.translated_answer,
    updated_at = NOW()
FROM faq_shipping_507_original_localized_rows original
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
    FROM faq_shipping_507_translations translated
    JOIN faq_pages page
      ON page.page_id = 'support-shipping'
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
INSERT INTO faq_shipping_507_added_rows (id)
SELECT id FROM inserted_faqs;

CREATE TABLE faq_shipping_507_original_page_metadata AS
SELECT
    page.id,
    page.page_id,
    page.locale,
    page.title AS original_title,
    page.subtitle AS original_subtitle,
    localized.title AS translated_title,
    localized.subtitle AS translated_subtitle
FROM faq_pages page
JOIN faq_shipping_507_page_translations localized
  ON localized.locale = page.locale
JOIN faq_pages english_page
  ON english_page.page_id = page.page_id
 AND english_page.locale = 'en'
 AND english_page.deleted_at IS NULL
WHERE page.page_id = 'support-shipping'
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
FROM faq_shipping_507_page_translations localized,
     faq_pages english_page
WHERE page.page_id = 'support-shipping'
  AND page.locale = localized.locale
  AND page.locale <> 'en'
  AND page.deleted_at IS NULL
  AND english_page.page_id = page.page_id
  AND english_page.locale = 'en'
  AND english_page.deleted_at IS NULL
  AND (page.title = english_page.title OR page.subtitle = english_page.subtitle);
