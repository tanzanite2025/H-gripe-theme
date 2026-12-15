-- Localize warranty-check FAQs using the current order-number lookup flow.

CREATE TABLE faq_warranty_check_509_added_rows (
    id BIGINT PRIMARY KEY
);

CREATE TABLE faq_warranty_check_509_added_pages (
    id BIGINT PRIMARY KEY
);

CREATE TABLE faq_warranty_check_509_translations (
    locale TEXT NOT NULL,
    question TEXT NOT NULL,
    answer TEXT NOT NULL,
    sort_order INTEGER NOT NULL,
    PRIMARY KEY (locale, sort_order)
);

CREATE TABLE faq_warranty_check_509_page_translations (
    locale TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    subtitle TEXT NOT NULL
);

INSERT INTO faq_warranty_check_509_translations (locale, question, answer, sort_order)
VALUES
    ('zh_cn', '在哪里可以找到我的订单号？', $faq$订单号通常可以在以下位置找到：
            <ul>
              <li><strong>订单确认邮件</strong>：订单详情中会列出订单号</li>
              <li><strong>账户订单</strong>：登录后打开订单历史</li>
              <li><strong>客服沟通记录</strong>：与该订单相关的消息中会包含订单号</li>
            </ul>
            请按订单中显示的内容准确输入订单号，例如 TZ202608230001。$faq$, 110),
    ('zh_cn', '为什么查询保修需要登录？', $faq$登录账户有助于我们：
            <ul>
              <li>核实你是产品的所有者</li>
              <li>将保修信息关联到你的账户</li>
              <li>在需要时提供个性化支持</li>
              <li>将你的保修记录保存在同一处</li>
            </ul>
            我们会妥善保护你的账户信息和隐私。$faq$, 120),
    ('zh_cn', '查询后可以看到哪些信息？', $faq$成功查询保修后，你可以看到：
            <ul>
              <li><strong>产品详情</strong>：名称、类型和规格</li>
              <li><strong>保修状态</strong>：有效或已过期</li>
              <li><strong>发货日期</strong>：产品发出的日期</li>
              <li><strong>保修期限</strong>：保障时长</li>
              <li><strong>到期日期</strong>：保修结束的日期</li>
              <li><strong>剩余时间</strong>：保修还剩余的天数或月数</li>
            </ul>$faq$, 130),
    ('zh_cn', '如果找不到订单号怎么办？', $faq$如果找不到订单号，请确认：
            <ul>
              <li>输入的订单号与订单中显示的内容完全一致</li>
              <li>订单已经发货；保修查询仅适用于已发货订单</li>
              <li>使用的是正确店铺账户中的订单号</li>
            </ul>
            如果问题仍然存在，请携带订单信息联系客服。$faq$, 210),
    ('zh_cn', '我刚买的商品却显示保修已过期，该怎么办？', $faq$如果保修状态似乎有误并显示已过期：
            <ol>
              <li>将购买日期与显示的发货日期进行核对</li>
              <li>确认你的产品规格模板所对应的保修期限</li>
              <li>携带订单确认信息和收据联系客服</li>
            </ol>
            我们会调查情况，并更正系统中的差异。$faq$, 220),
    ('zh_cn', '可以将保修转让给新所有者吗？', $faq$保修转让政策如下：
            <ul>
              <li>保修通常与原始购买者绑定</li>
              <li>如果是二手购买，请提供原始购买凭证联系我们</li>
              <li>提供适当文件后，可能可以办理转让</li>
            </ul>
            如需转让保修，请联系客服。$faq$, 230),

    ('fr', 'Où puis-je trouver mon numéro de commande ?', $faq$<p>Votre numéro de commande figure généralement aux endroits suivants :</p><ul><li><strong>E-mail de confirmation :</strong> indiqué dans les détails de la commande</li><li><strong>Commandes de votre compte :</strong> consultez l’historique de vos commandes après connexion</li><li><strong>Échanges avec le service client :</strong> mentionné dans les messages liés à la commande</li></ul><p>Saisissez le numéro exactement comme il apparaît sur la commande, par exemple TZ202608230001.</p>$faq$, 110),
    ('fr', 'Pourquoi dois-je me connecter pour consulter la garantie ?', $faq$<p>La connexion nous permet de :</p><ul><li>vérifier que vous êtes propriétaire du produit</li><li>associer les informations de garantie à votre compte</li><li>vous apporter une assistance personnalisée si nécessaire</li><li>conserver l’historique de vos garanties au même endroit</li></ul><p>Les informations de votre compte restent protégées et confidentielles.</p>$faq$, 120),
    ('fr', 'Quelles informations s’affichent après la vérification ?', $faq$<p>Une fois la vérification de garantie effectuée, vous verrez :</p><ul><li><strong>Détails du produit :</strong> nom, type et caractéristiques</li><li><strong>État de la garantie :</strong> valide ou expirée</li><li><strong>Date d’expédition :</strong> date d’envoi du produit</li><li><strong>Durée de garantie :</strong> période de couverture</li><li><strong>Date d’expiration :</strong> date de fin de la garantie</li><li><strong>Durée restante :</strong> nombre de jours ou de mois restants</li></ul>$faq$, 130),
    ('fr', 'Que faire si mon numéro de commande est introuvable ?', $faq$<p>Si votre numéro de commande est introuvable, vérifiez les points suivants :</p><ul><li>Le numéro est saisi exactement comme indiqué, sans erreur</li><li>La commande a déjà été expédiée ; la vérification de garantie concerne uniquement les commandes expédiées</li><li>Vous utilisez le numéro de commande associé au bon compte client</li></ul><p>Si le problème persiste, contactez notre service client avec les détails de votre commande.</p>$faq$, 210),
    ('fr', 'Ma garantie apparaît comme expirée alors que je viens d’acheter le produit. Que faire ?', $faq$<p>Si votre garantie semble indiquée à tort comme expirée :</p><ol><li>Comparez la date d’achat à la date d’expédition affichée</li><li>Vérifiez la durée de garantie correspondant au modèle de spécifications de votre produit</li><li>Contactez le service client avec votre confirmation de commande et votre reçu</li></ol><p>Nous vérifierons les informations et corrigerons toute anomalie dans notre système.</p>$faq$, 220),
    ('fr', 'Puis-je transférer la garantie à un nouveau propriétaire ?', $faq$<p>La politique de transfert de garantie est la suivante :</p><ul><li>La garantie est généralement liée à l’acheteur initial</li><li>Pour un achat d’occasion, contactez-nous avec une preuve de l’achat initial</li><li>Un transfert peut être possible avec les justificatifs appropriés</li></ul><p>Pour toute demande de transfert, veuillez contacter notre service client.</p>$faq$, 230),

    ('de', 'Wo finde ich meine Bestellnummer?', $faq$<p>Deine Bestellnummer findest du normalerweise an folgenden Stellen:</p><ul><li><strong>Bestellbestätigung per E-Mail:</strong> in den Bestelldetails</li><li><strong>Bestellungen im Kundenkonto:</strong> melde dich an und öffne deinen Bestellverlauf</li><li><strong>Nachrichten vom Kundenservice:</strong> in der Korrespondenz zu deiner Bestellung</li></ul><p>Gib die Bestellnummer genau wie in der Bestellung angezeigt ein, zum Beispiel TZ202608230001.</p>$faq$, 110),
    ('de', 'Warum muss ich mich anmelden, um die Garantie zu prüfen?', $faq$<p>Durch die Anmeldung können wir:</p><ul><li>deine Inhaberschaft des Produkts bestätigen</li><li>Garantieinformationen mit deinem Konto verknüpfen</li><li>bei Bedarf persönlichen Support anbieten</li><li>deinen Garantieverlauf an einem Ort speichern</li></ul><p>Deine Kontoinformationen bleiben sicher und vertraulich.</p>$faq$, 120),
    ('de', 'Welche Informationen werden nach der Prüfung angezeigt?', $faq$<p>Nach erfolgreicher Garantieprüfung siehst du:</p><ul><li><strong>Produktdetails:</strong> Name, Typ und technische Daten</li><li><strong>Garantiestatus:</strong> gültig oder abgelaufen</li><li><strong>Versanddatum:</strong> Datum, an dem das Produkt versandt wurde</li><li><strong>Garantiedauer:</strong> Länge des Garantiezeitraums</li><li><strong>Ablaufdatum:</strong> Ende der Garantie</li><li><strong>Verbleibende Zeit:</strong> verbleibende Tage oder Monate</li></ul>$faq$, 130),
    ('de', 'Was kann ich tun, wenn meine Bestellnummer nicht gefunden wird?', $faq$<p>Wenn deine Bestellnummer nicht gefunden wird, prüfe bitte Folgendes:</p><ul><li>Die Bestellnummer wurde genau wie angegeben und ohne Tippfehler eingegeben</li><li>Die Bestellung wurde bereits versandt; die Garantieprüfung ist nur für versandte Bestellungen verfügbar</li><li>Du verwendest die Bestellnummer des richtigen Kundenkontos</li></ul><p>Falls das Problem weiterhin besteht, wende dich mit den Bestelldaten an unseren Kundenservice.</p>$faq$, 210),
    ('de', 'Meine Garantie wird als abgelaufen angezeigt, obwohl ich das Produkt gerade gekauft habe. Was soll ich tun?', $faq$<p>Wenn deine Garantie fälschlicherweise als abgelaufen angezeigt wird:</p><ol><li>Vergleiche das Kaufdatum mit dem angezeigten Versanddatum</li><li>Prüfe die Garantiedauer für die Spezifikationsvorlage deines Produkts</li><li>Wende dich mit deiner Bestellbestätigung und dem Kaufbeleg an den Kundenservice</li></ol><p>Wir prüfen den Fall und korrigieren Abweichungen in unserem System.</p>$faq$, 220),
    ('de', 'Kann ich die Garantie auf einen neuen Eigentümer übertragen?', $faq$<p>Für die Übertragung der Garantie gilt:</p><ul><li>Die Garantie ist grundsätzlich an den Erstkäufer gebunden</li><li>Wende dich bei einem Gebrauchtkauf mit einem Nachweis des ursprünglichen Kaufs an uns</li><li>Mit den erforderlichen Unterlagen ist eine Übertragung möglicherweise möglich</li></ul><p>Bitte wende dich an unseren Kundenservice, wenn du die Garantie übertragen möchtest.</p>$faq$, 230),

    ('es', '¿Dónde puedo encontrar mi número de pedido?', $faq$<p>Normalmente puedes encontrar el número de pedido en estos lugares:</p><ul><li><strong>Correo de confirmación:</strong> aparece en los detalles del pedido</li><li><strong>Pedidos de tu cuenta:</strong> inicia sesión y abre el historial de pedidos</li><li><strong>Mensajes de atención al cliente:</strong> aparece en las conversaciones relacionadas con el pedido</li></ul><p>Escribe el número exactamente como aparece en el pedido, por ejemplo, TZ202608230001.</p>$faq$, 110),
    ('es', '¿Por qué tengo que iniciar sesión para consultar la garantía?', $faq$<p>Iniciar sesión nos ayuda a:</p><ul><li>verificar que eres el propietario del producto</li><li>vincular la información de garantía a tu cuenta</li><li>ofrecerte asistencia personalizada si la necesitas</li><li>guardar todo el historial de garantía en un mismo lugar</li></ul><p>Tu información de cuenta se mantiene segura y privada.</p>$faq$, 120),
    ('es', '¿Qué información veré después de la consulta?', $faq$<p>Cuando la consulta de garantía se complete correctamente, verás:</p><ul><li><strong>Detalles del producto:</strong> nombre, tipo y especificaciones</li><li><strong>Estado de la garantía:</strong> vigente o vencida</li><li><strong>Fecha de envío:</strong> cuándo se envió el producto</li><li><strong>Periodo de garantía:</strong> duración de la cobertura</li><li><strong>Fecha de vencimiento:</strong> cuándo termina la garantía</li><li><strong>Tiempo restante:</strong> días o meses que quedan de cobertura</li></ul>$faq$, 130),
    ('es', '¿Qué hago si no se encuentra mi número de pedido?', $faq$<p>Si no se encuentra tu número de pedido, comprueba lo siguiente:</p><ul><li>Que lo hayas escrito exactamente como aparece en el pedido, sin errores</li><li>Que el pedido ya se haya enviado; la consulta de garantía solo está disponible para pedidos enviados</li><li>Que estés usando el número de pedido de la cuenta correcta de la tienda</li></ul><p>Si el problema continúa, contacta con nuestro equipo de atención e incluye los datos del pedido.</p>$faq$, 210),
    ('es', 'La garantía aparece como vencida, pero acabo de comprar el producto. ¿Qué debo hacer?', $faq$<p>Si la garantía aparece vencida por error:</p><ol><li>Compara la fecha de compra con la fecha de envío que se muestra</li><li>Comprueba el periodo de garantía de la plantilla de especificaciones de tu producto</li><li>Contacta con atención al cliente e incluye la confirmación del pedido y el recibo</li></ol><p>Investigaremos el caso y corregiremos cualquier discrepancia en nuestro sistema.</p>$faq$, 220),
    ('es', '¿Puedo transferir la garantía a un nuevo propietario?', $faq$<p>La política de transferencia de la garantía es la siguiente:</p><ul><li>Por lo general, la garantía está vinculada al comprador original</li><li>Si compraste el producto de segunda mano, contacta con nosotros y aporta el comprobante de compra original</li><li>La transferencia puede ser posible si se presenta la documentación adecuada</li></ul><p>Contacta con nuestro equipo de atención para solicitar la transferencia de la garantía.</p>$faq$, 230),

    ('ja', '注文番号はどこで確認できますか？', $faq$<p>注文番号は通常、次の場所で確認できます。</p><ul><li><strong>注文確認メール：</strong>注文詳細に記載されています</li><li><strong>アカウントの注文履歴：</strong>ログインして注文履歴を開いてください</li><li><strong>カスタマーサポートとのやり取り：</strong>注文に関するメッセージに記載されています</li></ul><p>注文番号は表示どおり正確に入力してください。例：TZ202608230001</p>$faq$, 110),
    ('ja', '保証の確認にログインが必要なのはなぜですか？', $faq$<p>ログインすると、次のことができます。</p><ul><li>製品の所有者であることを確認する</li><li>保証情報をアカウントに紐付ける</li><li>必要に応じて個別のサポートを提供する</li><li>保証履歴を一か所で管理する</li></ul><p>アカウント情報は安全かつプライベートに保護されます。</p>$faq$, 120),
    ('ja', '確認後にどのような情報が表示されますか？', $faq$<p>保証の確認が完了すると、次の情報が表示されます。</p><ul><li><strong>製品情報：</strong>製品名、種類、仕様</li><li><strong>保証状況：</strong>有効または期限切れ</li><li><strong>発送日：</strong>製品を発送した日</li><li><strong>保証期間：</strong>保証の期間</li><li><strong>保証終了日：</strong>保証が終了する日</li><li><strong>残り期間：</strong>保証が残っている日数または月数</li></ul>$faq$, 130),
    ('ja', '注文番号が見つからない場合はどうすればよいですか？', $faq$<p>注文番号が見つからない場合は、次の点をご確認ください。</p><ul><li>注文に表示されている番号を誤字なく正確に入力している</li><li>注文がすでに発送されている。保証確認は発送済みの注文が対象です</li><li>正しいストアアカウントの注文番号を使用している</li></ul><p>問題が解決しない場合は、注文情報を添えてカスタマーサポートにお問い合わせください。</p>$faq$, 210),
    ('ja', '購入したばかりなのに保証が期限切れと表示されます。どうすればよいですか？', $faq$<p>保証が誤って期限切れと表示されている場合：</p><ol><li>購入日と表示されている発送日を照合する</li><li>製品の仕様テンプレートに設定された保証期間を確認する</li><li>注文確認メールと領収書を用意してサポートに連絡する</li></ol><p>状況を調査し、システム上の不一致を修正します。</p>$faq$, 220),
    ('ja', '保証を新しい所有者に譲渡できますか？', $faq$<p>保証の譲渡については、次のとおりです。</p><ul><li>通常、保証は最初の購入者に紐付いています</li><li>中古品を購入した場合は、最初の購入証明を添えてお問い合わせください</li><li>適切な書類があれば、譲渡できる場合があります</li></ul><p>保証の譲渡をご希望の場合は、カスタマーサポートにお問い合わせください。</p>$faq$, 230),

    ('ko', '주문 번호는 어디에서 확인할 수 있나요?', $faq$<p>주문 번호는 일반적으로 다음 위치에서 확인할 수 있습니다.</p><ul><li><strong>주문 확인 이메일:</strong> 주문 상세 정보에 표시됩니다</li><li><strong>계정 주문 내역:</strong> 로그인한 뒤 주문 내역을 여세요</li><li><strong>고객 지원 문의 기록:</strong> 해당 주문에 관한 메시지에 포함되어 있습니다</li></ul><p>주문에 표시된 번호를 정확히 입력해 주세요. 예: TZ202608230001</p>$faq$, 110),
    ('ko', '보증을 조회하려면 왜 로그인해야 하나요?', $faq$<p>로그인하면 다음을 확인하고 제공하는 데 도움이 됩니다.</p><ul><li>제품의 소유자인지 확인</li><li>보증 정보를 계정에 연결</li><li>필요한 경우 맞춤형 지원 제공</li><li>보증 내역을 한곳에 보관</li></ul><p>계정 정보는 안전하게 보호되며 비공개로 유지됩니다.</p>$faq$, 120),
    ('ko', '조회 후 어떤 정보를 확인할 수 있나요?', $faq$<p>보증 조회가 완료되면 다음 정보를 확인할 수 있습니다.</p><ul><li><strong>제품 상세 정보:</strong> 이름, 유형, 사양</li><li><strong>보증 상태:</strong> 유효 또는 만료</li><li><strong>발송일:</strong> 제품이 발송된 날짜</li><li><strong>보증 기간:</strong> 보장 기간</li><li><strong>만료일:</strong> 보증이 끝나는 날짜</li><li><strong>남은 기간:</strong> 보증이 남은 일수 또는 개월 수</li></ul>$faq$, 130),
    ('ko', '주문 번호를 찾을 수 없으면 어떻게 해야 하나요?', $faq$<p>주문 번호를 찾을 수 없다면 다음 사항을 확인해 주세요.</p><ul><li>오타 없이 주문에 표시된 번호를 정확히 입력했는지</li><li>주문이 이미 발송되었는지. 보증 조회는 발송된 주문만 가능합니다</li><li>올바른 스토어 계정의 주문 번호를 사용했는지</li></ul><p>문제가 계속되면 주문 정보와 함께 고객 지원팀에 문의해 주세요.</p>$faq$, 210),
    ('ko', '방금 구매했는데 보증이 만료된 것으로 표시됩니다. 어떻게 해야 하나요?', $faq$<p>보증이 잘못 만료된 것으로 표시되는 경우:</p><ol><li>구매일과 표시된 발송일을 비교합니다</li><li>제품 사양 템플릿에 설정된 보증 기간을 확인합니다</li><li>주문 확인서와 영수증을 준비해 고객 지원팀에 문의합니다</li></ol><p>내용을 확인하고 시스템의 불일치 사항을 수정하겠습니다.</p>$faq$, 220),
    ('ko', '보증을 새 소유자에게 양도할 수 있나요?', $faq$<p>보증 양도 정책은 다음과 같습니다.</p><ul><li>보증은 일반적으로 최초 구매자에게 연결됩니다</li><li>중고로 구매한 경우 최초 구매 증빙을 준비해 문의해 주세요</li><li>적절한 서류가 있으면 양도가 가능할 수 있습니다</li></ul><p>보증 양도를 요청하려면 고객 지원팀에 문의해 주세요.</p>$faq$, 230),

    ('it', 'Dove posso trovare il numero del mio ordine?', $faq$<p>Di solito puoi trovare il numero dell’ordine nei seguenti posti:</p><ul><li><strong>E-mail di conferma dell’ordine:</strong> è indicato nei dettagli dell’ordine</li><li><strong>Ordini del tuo account:</strong> accedi e apri la cronologia degli ordini</li><li><strong>Messaggi con il servizio clienti:</strong> è incluso nelle comunicazioni relative all’ordine</li></ul><p>Inserisci il numero esattamente come appare nell’ordine, ad esempio TZ202608230001.</p>$faq$, 110),
    ('it', 'Perché devo accedere per verificare la garanzia?', $faq$<p>Accedere ci aiuta a:</p><ul><li>verificare che tu sia il proprietario del prodotto</li><li>collegare le informazioni sulla garanzia al tuo account</li><li>offrirti assistenza personalizzata, se necessario</li><li>conservare la cronologia delle garanzie in un unico posto</li></ul><p>Le informazioni del tuo account restano sicure e riservate.</p>$faq$, 120),
    ('it', 'Quali informazioni vedrò dopo la verifica?', $faq$<p>Dopo aver verificato correttamente la garanzia, vedrai:</p><ul><li><strong>Dettagli del prodotto:</strong> nome, tipo e specifiche</li><li><strong>Stato della garanzia:</strong> valida o scaduta</li><li><strong>Data di spedizione:</strong> quando è stato spedito il prodotto</li><li><strong>Periodo di garanzia:</strong> durata della copertura</li><li><strong>Data di scadenza:</strong> quando termina la garanzia</li><li><strong>Tempo residuo:</strong> giorni o mesi di copertura rimanenti</li></ul>$faq$, 130),
    ('it', 'Cosa devo fare se il numero del mio ordine non viene trovato?', $faq$<p>Se il numero dell’ordine non viene trovato, verifica che:</p><ul><li>sia stato inserito esattamente come indicato, senza errori di battitura</li><li>l’ordine sia già stato spedito; la verifica della garanzia è disponibile solo per gli ordini spediti</li><li>tu stia usando il numero dell’ordine associato all’account corretto del negozio</li></ul><p>Se il problema persiste, contatta il nostro servizio clienti con i dettagli dell’ordine.</p>$faq$, 210),
    ('it', 'La garanzia risulta scaduta, ma ho appena acquistato il prodotto. Cosa devo fare?', $faq$<p>Se la garanzia risulta scaduta per errore:</p><ol><li>Confronta la data di acquisto con la data di spedizione visualizzata</li><li>Verifica il periodo di garanzia previsto dal modello delle specifiche del prodotto</li><li>Contatta il servizio clienti con la conferma dell’ordine e la ricevuta</li></ol><p>Esamineremo il caso e correggeremo eventuali discrepanze nel sistema.</p>$faq$, 220),
    ('it', 'Posso trasferire la garanzia a un nuovo proprietario?', $faq$<p>La politica di trasferimento della garanzia prevede che:</p><ul><li>la garanzia sia generalmente associata all’acquirente originale</li><li>per un acquisto di seconda mano, ci contatti con la prova dell’acquisto originale</li><li>il trasferimento possa essere possibile con la documentazione appropriata</li></ul><p>Contatta il nostro servizio clienti per richiedere il trasferimento della garanzia.</p>$faq$, 230),

    ('pt', 'Onde posso encontrar o número da minha encomenda?', $faq$<p>Normalmente, pode encontrar o número da encomenda nestes locais:</p><ul><li><strong>E-mail de confirmação:</strong> indicado nos detalhes da encomenda</li><li><strong>Encomendas da sua conta:</strong> inicie sessão e abra o histórico de encomendas</li><li><strong>Mensagens do apoio ao cliente:</strong> incluído nas mensagens sobre a encomenda</li></ul><p>Introduza o número exatamente como aparece na encomenda, por exemplo, TZ202608230001.</p>$faq$, 110),
    ('pt', 'Porque tenho de iniciar sessão para consultar a garantia?', $faq$<p>Iniciar sessão ajuda-nos a:</p><ul><li>confirmar que é o proprietário do produto</li><li>associar as informações da garantia à sua conta</li><li>prestar apoio personalizado, se necessário</li><li>manter o histórico da garantia num só lugar</li></ul><p>As informações da sua conta são mantidas em segurança e em privado.</p>$faq$, 120),
    ('pt', 'Que informações vou ver após a consulta?', $faq$<p>Após uma consulta de garantia bem-sucedida, verá:</p><ul><li><strong>Detalhes do produto:</strong> nome, tipo e especificações</li><li><strong>Estado da garantia:</strong> válida ou expirada</li><li><strong>Data de envio:</strong> quando o produto foi enviado</li><li><strong>Período de garantia:</strong> duração da cobertura</li><li><strong>Data de validade:</strong> quando termina a garantia</li><li><strong>Tempo restante:</strong> dias ou meses que faltam de cobertura</li></ul>$faq$, 130),
    ('pt', 'O que devo fazer se o número da encomenda não for encontrado?', $faq$<p>Se o número da encomenda não for encontrado, confirme que:</p><ul><li>introduziu o número exatamente como aparece na encomenda, sem erros</li><li>a encomenda já foi enviada; a consulta da garantia está disponível apenas para encomendas enviadas</li><li>está a usar o número da encomenda da conta correta da loja</li></ul><p>Se o problema persistir, contacte a nossa equipa de apoio com os detalhes da encomenda.</p>$faq$, 210),
    ('pt', 'A garantia aparece como expirada, mas acabei de comprar o produto. O que devo fazer?', $faq$<p>Se a garantia aparecer como expirada por engano:</p><ol><li>Compare a data de compra com a data de envio apresentada</li><li>Confirme o período de garantia definido no modelo de especificações do produto</li><li>Contacte o apoio ao cliente com a confirmação da encomenda e o recibo</li></ol><p>Iremos investigar e corrigir quaisquer divergências no nosso sistema.</p>$faq$, 220),
    ('pt', 'Posso transferir a garantia para um novo proprietário?', $faq$<p>A política de transferência da garantia é a seguinte:</p><ul><li>A garantia está normalmente associada ao comprador original</li><li>Se comprou o produto em segunda mão, contacte-nos com o comprovativo da compra original</li><li>A transferência poderá ser possível mediante a apresentação dos documentos adequados</li></ul><p>Contacte a nossa equipa de apoio para pedir a transferência da garantia.</p>$faq$, 230),

    ('ru', 'Где найти номер заказа?', $faq$<p>Номер заказа обычно можно найти в следующих местах:</p><ul><li><strong>Письмо с подтверждением заказа:</strong> указан в сведениях о заказе</li><li><strong>Заказы в личном кабинете:</strong> войдите в аккаунт и откройте историю заказов</li><li><strong>Переписка со службой поддержки:</strong> указан в сообщениях о заказе</li></ul><p>Введите номер точно так, как он указан в заказе, например TZ202608230001.</p>$faq$, 110),
    ('ru', 'Почему для проверки гарантии нужно войти в аккаунт?', $faq$<p>Вход в аккаунт помогает нам:</p><ul><li>подтвердить, что вы владелец товара</li><li>связать сведения о гарантии с вашим аккаунтом</li><li>при необходимости предоставить персональную поддержку</li><li>хранить историю гарантии в одном месте</li></ul><p>Данные вашего аккаунта надежно защищены и остаются конфиденциальными.</p>$faq$, 120),
    ('ru', 'Какие сведения отобразятся после проверки?', $faq$<p>После успешной проверки гарантии вы увидите:</p><ul><li><strong>Сведения о товаре:</strong> название, тип и характеристики</li><li><strong>Статус гарантии:</strong> действует или истекла</li><li><strong>Дата отправки:</strong> когда товар был отправлен</li><li><strong>Срок гарантии:</strong> продолжительность покрытия</li><li><strong>Дата окончания:</strong> когда заканчивается гарантия</li><li><strong>Оставшийся срок:</strong> оставшееся количество дней или месяцев</li></ul>$faq$, 130),
    ('ru', 'Что делать, если номер заказа не найден?', $faq$<p>Если номер заказа не найден, проверьте следующее:</p><ul><li>номер введен точно так, как указан в заказе, без опечаток</li><li>заказ уже отправлен; проверка гарантии доступна только для отправленных заказов</li><li>вы используете номер заказа из нужного аккаунта магазина</li></ul><p>Если проблема не исчезнет, обратитесь в службу поддержки и укажите сведения о заказе.</p>$faq$, 210),
    ('ru', 'Гарантия на недавно купленный товар указана как истекшая. Что делать?', $faq$<p>Если срок гарантии отображается неверно:</p><ol><li>Сравните дату покупки с указанной датой отправки</li><li>Проверьте срок гарантии, установленный в шаблоне характеристик товара</li><li>Обратитесь в службу поддержки с подтверждением заказа и чеком</li></ol><p>Мы разберемся в ситуации и исправим расхождения в системе.</p>$faq$, 220),
    ('ru', 'Можно ли передать гарантию новому владельцу?', $faq$<p>Правила передачи гарантии:</p><ul><li>Обычно гарантия привязана к первоначальному покупателю</li><li>Если товар приобретен с рук, обратитесь к нам с подтверждением первоначальной покупки</li><li>Передача может быть возможна при наличии необходимых документов</li></ul><p>Чтобы запросить передачу гарантии, свяжитесь со службой поддержки.</p>$faq$, 230),

    ('ar', 'أين يمكنني العثور على رقم طلبي؟', $faq$<p>يمكنك عادةً العثور على رقم الطلب في الأماكن التالية:</p><ul><li><strong>رسالة تأكيد الطلب:</strong> يظهر في تفاصيل الطلب</li><li><strong>طلبات الحساب:</strong> سجّل الدخول وافتح سجل الطلبات</li><li><strong>مراسلات الدعم:</strong> يرد في الرسائل المتعلقة بالطلب</li></ul><p>أدخل رقم الطلب كما يظهر تمامًا، مثل TZ202608230001.</p>$faq$, 110),
    ('ar', 'لماذا يجب تسجيل الدخول للتحقق من الضمان؟', $faq$<p>يساعدنا تسجيل الدخول على:</p><ul><li>التحقق من أنك مالك المنتج</li><li>ربط معلومات الضمان بحسابك</li><li>تقديم دعم مخصص عند الحاجة</li><li>حفظ سجل الضمان في مكان واحد</li></ul><p>نحافظ على أمان معلومات حسابك وخصوصيتها.</p>$faq$, 120),
    ('ar', 'ما المعلومات التي ستظهر بعد التحقق؟', $faq$<p>بعد إتمام التحقق من الضمان بنجاح، ستظهر لك المعلومات التالية:</p><ul><li><strong>تفاصيل المنتج:</strong> الاسم والنوع والمواصفات</li><li><strong>حالة الضمان:</strong> ساري أو منتهٍ</li><li><strong>تاريخ الشحن:</strong> موعد إرسال المنتج</li><li><strong>مدة الضمان:</strong> فترة التغطية</li><li><strong>تاريخ انتهاء الضمان:</strong> موعد انتهاء التغطية</li><li><strong>المدة المتبقية:</strong> الأيام أو الأشهر المتبقية من الضمان</li></ul>$faq$, 130),
    ('ar', 'ماذا أفعل إذا لم يتم العثور على رقم الطلب؟', $faq$<p>إذا لم يتم العثور على رقم الطلب، فتحقق مما يلي:</p><ul><li>إدخال الرقم كما يظهر في الطلب تمامًا ومن دون أخطاء</li><li>شحن الطلب بالفعل؛ فالتحقق من الضمان متاح للطلبات التي تم شحنها فقط</li><li>استخدام رقم الطلب المرتبط بحساب المتجر الصحيح</li></ul><p>إذا استمرت المشكلة، فتواصل مع فريق الدعم وأرسل تفاصيل الطلب.</p>$faq$, 210),
    ('ar', 'يظهر ضمان المنتج الذي اشتريته للتو منتهيًا. ماذا أفعل؟', $faq$<p>إذا ظهر الضمان منتهيًا عن طريق الخطأ:</p><ol><li>قارن تاريخ الشراء بتاريخ الشحن المعروض</li><li>تحقق من مدة الضمان المحددة في قالب مواصفات المنتج</li><li>تواصل مع الدعم وأرسل تأكيد الطلب والإيصال</li></ol><p>سنراجع الحالة ونصحح أي اختلاف في نظامنا.</p>$faq$, 220),
    ('ar', 'هل يمكنني نقل الضمان إلى مالك جديد؟', $faq$<p>تسري سياسة نقل الضمان على النحو التالي:</p><ul><li>يرتبط الضمان عادةً بالمشتري الأصلي</li><li>إذا اشتريت المنتج مستعملًا، فتواصل معنا مع إثبات الشراء الأصلي</li><li>قد يكون النقل ممكنًا عند تقديم المستندات المناسبة</li></ul><p>يُرجى التواصل مع فريق الدعم لطلب نقل الضمان.</p>$faq$, 230),

    ('nl', 'Waar kan ik mijn bestelnummer vinden?', $faq$<p>Je bestelnummer staat meestal op de volgende plekken:</p><ul><li><strong>Bevestigingsmail:</strong> vermeld bij de bestelgegevens</li><li><strong>Bestellingen in je account:</strong> log in en open je bestelgeschiedenis</li><li><strong>Berichten met de klantenservice:</strong> opgenomen in berichten over de bestelling</li></ul><p>Voer het bestelnummer precies in zoals het bij de bestelling staat, bijvoorbeeld TZ202608230001.</p>$faq$, 110),
    ('nl', 'Waarom moet ik inloggen om de garantie te controleren?', $faq$<p>Als je inlogt, kunnen we:</p><ul><li>controleren of jij de eigenaar van het product bent</li><li>garantiegegevens aan je account koppelen</li><li>zo nodig persoonlijke ondersteuning bieden</li><li>je garantiegeschiedenis op één plek bewaren</li></ul><p>Je accountgegevens blijven veilig en privé.</p>$faq$, 120),
    ('nl', 'Welke informatie zie ik na de controle?', $faq$<p>Na een geslaagde garantiecontrole zie je:</p><ul><li><strong>Productgegevens:</strong> naam, type en specificaties</li><li><strong>Garantiestatus:</strong> geldig of verlopen</li><li><strong>Verzenddatum:</strong> wanneer het product is verzonden</li><li><strong>Garantieperiode:</strong> hoelang de dekking geldt</li><li><strong>Vervaldatum:</strong> wanneer de garantie eindigt</li><li><strong>Resterende tijd:</strong> het aantal resterende dagen of maanden</li></ul>$faq$, 130),
    ('nl', 'Wat moet ik doen als mijn bestelnummer niet wordt gevonden?', $faq$<p>Controleer het volgende als je bestelnummer niet wordt gevonden:</p><ul><li>Je hebt het nummer foutloos ingevoerd, precies zoals het bij de bestelling staat</li><li>De bestelling is al verzonden; garantiecontrole is alleen beschikbaar voor verzonden bestellingen</li><li>Je gebruikt het bestelnummer van het juiste winkelaccount</li></ul><p>Neem contact op met onze klantenservice als het probleem blijft bestaan en vermeld je bestelgegevens.</p>$faq$, 210),
    ('nl', 'Mijn garantie wordt als verlopen weergegeven, maar ik heb het product net gekocht. Wat moet ik doen?', $faq$<p>Als de garantie onterecht als verlopen wordt weergegeven:</p><ol><li>Vergelijk de aankoopdatum met de weergegeven verzenddatum</li><li>Controleer de garantieperiode van de specificatiesjabloon voor je product</li><li>Neem contact op met de klantenservice en stuur je bestelbevestiging en aankoopbewijs mee</li></ol><p>We onderzoeken dit en corrigeren eventuele afwijkingen in ons systeem.</p>$faq$, 220),
    ('nl', 'Kan ik de garantie overdragen aan een nieuwe eigenaar?', $faq$<p>Voor het overdragen van garantie geldt het volgende:</p><ul><li>De garantie is doorgaans gekoppeld aan de oorspronkelijke koper</li><li>Neem bij een tweedehands aankoop contact met ons op en stuur bewijs van de oorspronkelijke aankoop mee</li><li>Overdracht is mogelijk als je de juiste documenten aanlevert</li></ul><p>Neem contact op met onze klantenservice om een garantieoverdracht aan te vragen.</p>$faq$, 230),

    ('tr', 'Sipariş numaramı nerede bulabilirim?', $faq$<p>Sipariş numaranızı genellikle şu yerlerde bulabilirsiniz:</p><ul><li><strong>Sipariş onay e-postası:</strong> sipariş ayrıntılarında yer alır</li><li><strong>Hesabınızdaki siparişler:</strong> giriş yapıp sipariş geçmişinizi açın</li><li><strong>Destek yazışmaları:</strong> siparişle ilgili mesajlarda bulunur</li></ul><p>Sipariş numarasını siparişte göründüğü şekilde aynen girin. Örnek: TZ202608230001.</p>$faq$, 110),
    ('tr', 'Garanti sorgulaması için neden giriş yapmam gerekiyor?', $faq$<p>Giriş yapmanız şunları yapmamıza yardımcı olur:</p><ul><li>ürünün sahibi olduğunuzu doğrulamak</li><li>garanti bilgilerini hesabınıza bağlamak</li><li>gerektiğinde size özel destek sunmak</li><li>garanti geçmişinizi tek bir yerde tutmak</li></ul><p>Hesap bilgileriniz güvenli ve gizli tutulur.</p>$faq$, 120),
    ('tr', 'Sorgulamadan sonra hangi bilgileri göreceğim?', $faq$<p>Garanti sorgulaması başarıyla tamamlandığında şunları görürsünüz:</p><ul><li><strong>Ürün ayrıntıları:</strong> ad, tür ve teknik özellikler</li><li><strong>Garanti durumu:</strong> geçerli veya süresi dolmuş</li><li><strong>Gönderim tarihi:</strong> ürünün gönderildiği tarih</li><li><strong>Garanti süresi:</strong> kapsamın uzunluğu</li><li><strong>Bitiş tarihi:</strong> garantinin sona ereceği tarih</li><li><strong>Kalan süre:</strong> garantide kalan gün veya ay sayısı</li></ul>$faq$, 130),
    ('tr', 'Sipariş numaram bulunamazsa ne yapmalıyım?', $faq$<p>Sipariş numaranız bulunamazsa şunları kontrol edin:</p><ul><li>Numarayı yazım hatası olmadan siparişte göründüğü şekilde girdiğinizi</li><li>Siparişin gönderildiğini; garanti sorgulaması yalnızca gönderilmiş siparişlerde yapılabilir</li><li>Doğru mağaza hesabındaki sipariş numarasını kullandığınızı</li></ul><p>Sorun devam ederse sipariş bilgileriyle destek ekibimizle iletişime geçin.</p>$faq$, 210),
    ('tr', 'Ürünü yeni aldım ama garantisi sona ermiş görünüyor. Ne yapmalıyım?', $faq$<p>Garantiniz yanlışlıkla sona ermiş görünüyorsa:</p><ol><li>Satın alma tarihini görüntülenen gönderim tarihiyle karşılaştırın</li><li>Ürününüzün teknik özellik şablonundaki garanti süresini doğrulayın</li><li>Sipariş onayınız ve makbuzunuzla destek ekibimize başvurun</li></ol><p>Durumu inceleyip sistemimizdeki tutarsızlıkları düzelteceğiz.</p>$faq$, 220),
    ('tr', 'Garantiyi yeni bir sahibine devredebilir miyim?', $faq$<p>Garanti devri politikası şöyledir:</p><ul><li>Garanti genellikle ilk alıcıya bağlıdır</li><li>Ürünü ikinci el aldıysanız ilk satın alma belgesiyle bize ulaşın</li><li>Uygun belgeler sunulduğunda devir mümkün olabilir</li></ul><p>Garanti devri talebi için destek ekibimizle iletişime geçin.</p>$faq$, 230),

    ('id', 'Di mana saya dapat menemukan nomor pesanan?', $faq$<p>Nomor pesanan biasanya dapat ditemukan di tempat berikut:</p><ul><li><strong>Email konfirmasi pesanan:</strong> tercantum di detail pesanan</li><li><strong>Pesanan di akun:</strong> masuk lalu buka riwayat pesanan</li><li><strong>Korespondensi dengan dukungan:</strong> tercantum dalam pesan terkait pesanan</li></ul><p>Masukkan nomor persis seperti yang tertera pada pesanan, misalnya TZ202608230001.</p>$faq$, 110),
    ('id', 'Mengapa saya harus masuk untuk memeriksa garansi?', $faq$<p>Dengan masuk, kami dapat:</p><ul><li>memverifikasi bahwa Anda pemilik produk</li><li>menghubungkan informasi garansi ke akun Anda</li><li>memberikan bantuan yang sesuai jika diperlukan</li><li>menyimpan riwayat garansi Anda di satu tempat</li></ul><p>Informasi akun Anda dijaga tetap aman dan pribadi.</p>$faq$, 120),
    ('id', 'Informasi apa yang akan saya lihat setelah pemeriksaan?', $faq$<p>Setelah pemeriksaan garansi berhasil, Anda akan melihat:</p><ul><li><strong>Detail produk:</strong> nama, jenis, dan spesifikasi</li><li><strong>Status garansi:</strong> berlaku atau kedaluwarsa</li><li><strong>Tanggal pengiriman:</strong> kapan produk dikirim</li><li><strong>Masa garansi:</strong> lamanya perlindungan</li><li><strong>Tanggal kedaluwarsa:</strong> kapan garansi berakhir</li><li><strong>Sisa masa garansi:</strong> jumlah hari atau bulan yang tersisa</li></ul>$faq$, 130),
    ('id', 'Apa yang harus saya lakukan jika nomor pesanan tidak ditemukan?', $faq$<p>Jika nomor pesanan tidak ditemukan, periksa hal berikut:</p><ul><li>Nomor telah dimasukkan persis seperti yang tertera pada pesanan tanpa salah ketik</li><li>Pesanan sudah dikirim; pemeriksaan garansi hanya tersedia untuk pesanan yang telah dikirim</li><li>Anda menggunakan nomor pesanan dari akun toko yang benar</li></ul><p>Jika masalah berlanjut, hubungi tim dukungan kami dengan detail pesanan Anda.</p>$faq$, 210),
    ('id', 'Garansi saya terlihat kedaluwarsa, padahal saya baru membeli produk. Apa yang harus saya lakukan?', $faq$<p>Jika garansi tampak kedaluwarsa secara keliru:</p><ol><li>Bandingkan tanggal pembelian dengan tanggal pengiriman yang ditampilkan</li><li>Periksa masa garansi pada templat spesifikasi produk Anda</li><li>Hubungi tim dukungan dengan konfirmasi pesanan dan bukti pembelian</li></ol><p>Kami akan menyelidiki dan memperbaiki ketidaksesuaian dalam sistem.</p>$faq$, 220),
    ('id', 'Apakah garansi dapat dialihkan kepada pemilik baru?', $faq$<p>Kebijakan pengalihan garansi:</p><ul><li>Garansi umumnya terkait dengan pembeli pertama</li><li>Untuk pembelian barang bekas, hubungi kami dengan bukti pembelian awal</li><li>Pengalihan mungkin dapat dilakukan dengan dokumen yang sesuai</li></ul><p>Hubungi tim dukungan kami untuk meminta pengalihan garansi.</p>$faq$, 230),

    ('th', 'ฉันจะหาหมายเลขคำสั่งซื้อได้จากที่ใด?', $faq$<p>โดยทั่วไปคุณสามารถดูหมายเลขคำสั่งซื้อได้จาก:</p><ul><li><strong>อีเมลยืนยันคำสั่งซื้อ:</strong> ระบุไว้ในรายละเอียดคำสั่งซื้อ</li><li><strong>คำสั่งซื้อในบัญชี:</strong> เข้าสู่ระบบแล้วเปิดประวัติคำสั่งซื้อ</li><li><strong>ข้อความติดต่อฝ่ายสนับสนุน:</strong> มีอยู่ในข้อความที่เกี่ยวข้องกับคำสั่งซื้อ</li></ul><p>กรอกหมายเลขให้ตรงกับที่แสดงในคำสั่งซื้อทุกประการ เช่น TZ202608230001</p>$faq$, 110),
    ('th', 'เหตุใดฉันต้องเข้าสู่ระบบเพื่อตรวจสอบการรับประกัน?', $faq$<p>การเข้าสู่ระบบช่วยให้เรา:</p><ul><li>ตรวจสอบว่าคุณเป็นเจ้าของสินค้า</li><li>เชื่อมโยงข้อมูลการรับประกันกับบัญชีของคุณ</li><li>ให้ความช่วยเหลือที่เหมาะกับคุณเมื่อจำเป็น</li><li>เก็บประวัติการรับประกันไว้ในที่เดียว</li></ul><p>เราดูแลข้อมูลบัญชีของคุณให้ปลอดภัยและเป็นส่วนตัว</p>$faq$, 120),
    ('th', 'หลังจากตรวจสอบแล้ว ฉันจะเห็นข้อมูลใดบ้าง?', $faq$<p>เมื่อตรวจสอบการรับประกันสำเร็จ คุณจะเห็น:</p><ul><li><strong>รายละเอียดสินค้า:</strong> ชื่อ ประเภท และข้อมูลจำเพาะ</li><li><strong>สถานะการรับประกัน:</strong> ยังมีผลหรือหมดอายุแล้ว</li><li><strong>วันที่จัดส่ง:</strong> วันที่ส่งสินค้า</li><li><strong>ระยะเวลารับประกัน:</strong> ระยะเวลาคุ้มครอง</li><li><strong>วันสิ้นสุดการรับประกัน:</strong> วันที่การรับประกันสิ้นสุด</li><li><strong>ระยะเวลาคงเหลือ:</strong> จำนวนวันที่หรือเดือนที่เหลือ</li></ul>$faq$, 130),
    ('th', 'หากไม่พบหมายเลขคำสั่งซื้อ ฉันควรทำอย่างไร?', $faq$<p>หากไม่พบหมายเลขคำสั่งซื้อ โปรดตรวจสอบว่า:</p><ul><li>กรอกหมายเลขตรงตามที่แสดงในคำสั่งซื้อโดยไม่มีคำผิด</li><li>คำสั่งซื้อจัดส่งแล้ว เนื่องจากตรวจสอบการรับประกันได้เฉพาะคำสั่งซื้อที่จัดส่งแล้ว</li><li>ใช้หมายเลขคำสั่งซื้อจากบัญชีร้านค้าที่ถูกต้อง</li></ul><p>หากยังพบปัญหา โปรดติดต่อทีมสนับสนุนพร้อมแจ้งรายละเอียดคำสั่งซื้อ</p>$faq$, 210),
    ('th', 'เพิ่งซื้อสินค้าแต่ระบบแสดงว่าการรับประกันหมดอายุแล้ว ควรทำอย่างไร?', $faq$<p>หากระบบแสดงว่าการรับประกันหมดอายุอย่างไม่ถูกต้อง:</p><ol><li>เปรียบเทียบวันที่ซื้อกับวันที่จัดส่งที่แสดง</li><li>ตรวจสอบระยะเวลารับประกันตามเทมเพลตข้อมูลจำเพาะของสินค้า</li><li>ติดต่อทีมสนับสนุนพร้อมแนบการยืนยันคำสั่งซื้อและใบเสร็จ</li></ol><p>เราจะตรวจสอบและแก้ไขข้อมูลที่คลาดเคลื่อนในระบบ</p>$faq$, 220),
    ('th', 'สามารถโอนการรับประกันให้เจ้าของใหม่ได้หรือไม่?', $faq$<p>นโยบายการโอนการรับประกันมีดังนี้:</p><ul><li>โดยทั่วไปการรับประกันจะผูกกับผู้ซื้อรายแรก</li><li>หากซื้อสินค้ามือสอง โปรดติดต่อเราพร้อมหลักฐานการซื้อครั้งแรก</li><li>อาจโอนได้เมื่อมีเอกสารที่เหมาะสม</li></ul><p>โปรดติดต่อทีมสนับสนุนเพื่อขอโอนการรับประกัน</p>$faq$, 230),

    ('sv', 'Var hittar jag mitt ordernummer?', $faq$<p>Du hittar vanligtvis ordernumret på följande ställen:</p><ul><li><strong>Orderbekräftelse via e-post:</strong> finns i orderuppgifterna</li><li><strong>Beställningar på ditt konto:</strong> logga in och öppna din orderhistorik</li><li><strong>Meddelanden med kundsupport:</strong> finns i meddelanden om beställningen</li></ul><p>Ange ordernumret exakt som det visas i beställningen, till exempel TZ202608230001.</p>$faq$, 110),
    ('sv', 'Varför måste jag logga in för att kontrollera garantin?', $faq$<p>När du loggar in kan vi:</p><ul><li>bekräfta att du äger produkten</li><li>koppla garantiinformationen till ditt konto</li><li>ge personlig support vid behov</li><li>samla din garantihistorik på ett ställe</li></ul><p>Din kontoinformation hålls säker och privat.</p>$faq$, 120),
    ('sv', 'Vilken information visas efter kontrollen?', $faq$<p>När garantikontrollen har slutförts visas:</p><ul><li><strong>Produktinformation:</strong> namn, typ och specifikationer</li><li><strong>Garantistatus:</strong> giltig eller utgången</li><li><strong>Leveransdatum:</strong> när produkten skickades</li><li><strong>Garantiperiod:</strong> hur länge skyddet gäller</li><li><strong>Utgångsdatum:</strong> när garantin upphör</li><li><strong>Återstående tid:</strong> antal dagar eller månader som återstår</li></ul>$faq$, 130),
    ('sv', 'Vad gör jag om mitt ordernummer inte hittas?', $faq$<p>Kontrollera följande om ordernumret inte hittas:</p><ul><li>Att numret har angetts exakt som det visas i beställningen, utan stavfel</li><li>Att beställningen har skickats; garantikontroll är endast tillgänglig för skickade beställningar</li><li>Att du använder ordernumret från rätt butikskonto</li></ul><p>Kontakta vår kundsupport med orderuppgifterna om problemet kvarstår.</p>$faq$, 210),
    ('sv', 'Garantin visas som utgången trots att jag nyss köpte produkten. Vad ska jag göra?', $faq$<p>Om garantin felaktigt visas som utgången:</p><ol><li>Jämför inköpsdatumet med det visade leveransdatumet</li><li>Kontrollera garantiperioden för produktens specifikationsmall</li><li>Kontakta kundsupport med orderbekräftelsen och kvittot</li></ol><p>Vi undersöker ärendet och rättar eventuella avvikelser i vårt system.</p>$faq$, 220),
    ('sv', 'Kan jag överlåta garantin till en ny ägare?', $faq$<p>Garantin överlåts enligt följande riktlinjer:</p><ul><li>Garantin är vanligtvis knuten till den ursprungliga köparen</li><li>Kontakta oss med bevis på det ursprungliga köpet om du har köpt produkten begagnad</li><li>Överlåtelse kan vara möjlig om rätt dokumentation finns</li></ul><p>Kontakta kundsupport om du vill begära en garantiöverlåtelse.</p>$faq$, 230),

    ('da', 'Hvor finder jeg mit ordrenummer?', $faq$<p>Du kan normalt finde ordrenummeret følgende steder:</p><ul><li><strong>Ordrebekræftelse via e-mail:</strong> står i ordreoplysningerne</li><li><strong>Ordrer på din konto:</strong> log ind, og åbn din ordrehistorik</li><li><strong>Beskeder med support:</strong> indgår i beskeder om ordren</li></ul><p>Indtast ordrenummeret præcis, som det står på ordren, f.eks. TZ202608230001.</p>$faq$, 110),
    ('da', 'Hvorfor skal jeg logge ind for at kontrollere garantien?', $faq$<p>Når du logger ind, kan vi:</p><ul><li>bekræfte, at du ejer produktet</li><li>knytte garantioplysningerne til din konto</li><li>give personlig support efter behov</li><li>samle din garantihistorik ét sted</li></ul><p>Dine kontooplysninger opbevares sikkert og privat.</p>$faq$, 120),
    ('da', 'Hvilke oplysninger kan jeg se efter kontrollen?', $faq$<p>Når garantikontrollen er gennemført, kan du se:</p><ul><li><strong>Produktoplysninger:</strong> navn, type og specifikationer</li><li><strong>Garantistatus:</strong> gyldig eller udløbet</li><li><strong>Afsendelsesdato:</strong> hvornår produktet blev afsendt</li><li><strong>Garantiperiode:</strong> hvor længe dækningen gælder</li><li><strong>Udløbsdato:</strong> hvornår garantien slutter</li><li><strong>Resterende tid:</strong> antal resterende dage eller måneder</li></ul>$faq$, 130),
    ('da', 'Hvad gør jeg, hvis mit ordrenummer ikke bliver fundet?', $faq$<p>Hvis ordrenummeret ikke bliver fundet, skal du kontrollere følgende:</p><ul><li>At nummeret er indtastet præcis som vist på ordren, uden tastefejl</li><li>At ordren allerede er afsendt; garantikontrol er kun tilgængelig for afsendte ordrer</li><li>At du bruger ordrenummeret fra den rigtige butikskonto</li></ul><p>Kontakt vores support med ordreoplysningerne, hvis problemet fortsætter.</p>$faq$, 210),
    ('da', 'Garantien vises som udløbet, selvom jeg lige har købt produktet. Hvad skal jeg gøre?', $faq$<p>Hvis garantien fejlagtigt vises som udløbet:</p><ol><li>Sammenlign købsdatoen med den viste afsendelsesdato</li><li>Kontrollér garantiperioden i produktets specifikationsskabelon</li><li>Kontakt support med ordrebekræftelsen og kvitteringen</li></ol><p>Vi undersøger sagen og retter eventuelle uoverensstemmelser i vores system.</p>$faq$, 220),
    ('da', 'Kan jeg overføre garantien til en ny ejer?', $faq$<p>Reglerne for overførsel af garantien er:</p><ul><li>Garantien er som regel knyttet til den oprindelige køber</li><li>Kontakt os med dokumentation for det oprindelige køb, hvis du har købt varen brugt</li><li>Overførsel kan være mulig med den rette dokumentation</li></ul><p>Kontakt vores support for at anmode om overførsel af garantien.</p>$faq$, 230),

    ('fi', 'Mistä löydän tilausnumeroni?', $faq$<p>Löydät tilausnumeron yleensä seuraavista paikoista:</p><ul><li><strong>Tilausvahvistussähköposti:</strong> numero on tilauksen tiedoissa</li><li><strong>Tilisi tilaukset:</strong> kirjaudu sisään ja avaa tilaushistoria</li><li><strong>Viestit asiakastuen kanssa:</strong> numero on tilausta koskevissa viesteissä</li></ul><p>Anna tilausnumero täsmälleen tilauksessa näkyvässä muodossa, esimerkiksi TZ202608230001.</p>$faq$, 110),
    ('fi', 'Miksi takuuta tarkistaessa pitää kirjautua sisään?', $faq$<p>Kirjautuminen auttaa meitä:</p><ul><li>varmistamaan, että omistat tuotteen</li><li>liittämään takuutiedot tiliisi</li><li>tarjoamaan tarvittaessa henkilökohtaista tukea</li><li>säilyttämään takuutietosi yhdessä paikassa</li></ul><p>Tilisi tiedot pidetään suojattuina ja yksityisinä.</p>$faq$, 120),
    ('fi', 'Mitä tietoja näen tarkistuksen jälkeen?', $faq$<p>Onnistuneen takuutarkistuksen jälkeen näet:</p><ul><li><strong>Tuotetiedot:</strong> nimi, tyyppi ja tekniset tiedot</li><li><strong>Takuun tila:</strong> voimassa tai päättynyt</li><li><strong>Lähetyspäivä:</strong> milloin tuote lähetettiin</li><li><strong>Takuuaika:</strong> suojan kesto</li><li><strong>Päättymispäivä:</strong> milloin takuu päättyy</li><li><strong>Jäljellä oleva aika:</strong> takuuta jäljellä olevien päivien tai kuukausien määrä</li></ul>$faq$, 130),
    ('fi', 'Mitä teen, jos tilausnumeroa ei löydy?', $faq$<p>Jos tilausnumeroa ei löydy, tarkista seuraavat asiat:</p><ul><li>Numero on annettu täsmälleen tilauksessa näkyvässä muodossa ilman kirjoitusvirheitä</li><li>Tilaus on jo lähetetty; takuutarkistus on käytettävissä vain lähetetyille tilauksille</li><li>Käytät oikean kauppatilin tilausnumeroa</li></ul><p>Jos ongelma jatkuu, ota yhteyttä asiakastukeen ja anna tilauksen tiedot.</p>$faq$, 210),
    ('fi', 'Takuu näkyy päättyneenä, vaikka ostin tuotteen juuri. Mitä teen?', $faq$<p>Jos takuu näkyy virheellisesti päättyneenä:</p><ol><li>Vertaa ostopäivää näytettyyn lähetyspäivään</li><li>Tarkista tuotteen teknisten tietojen malliin määritetty takuuaika</li><li>Ota yhteyttä asiakastukeen ja liitä mukaan tilausvahvistus ja kuitti</li></ol><p>Selvitämme asian ja korjaamme järjestelmässämme olevat ristiriidat.</p>$faq$, 220),
    ('fi', 'Voinko siirtää takuun uudelle omistajalle?', $faq$<p>Takuun siirtoa koskevat seuraavat ehdot:</p><ul><li>Takuu on yleensä sidottu alkuperäiseen ostajaan</li><li>Jos ostit tuotteen käytettynä, ota meihin yhteyttä ja liitä mukaan alkuperäinen ostotosite</li><li>Siirto voi olla mahdollinen, jos tarvittavat asiakirjat ovat kunnossa</li></ul><p>Ota yhteyttä asiakastukeen, jos haluat pyytää takuun siirtoa.</p>$faq$, 230),

    ('hi', 'मुझे अपना ऑर्डर नंबर कहाँ मिलेगा?', $faq$<p>आपको ऑर्डर नंबर आम तौर पर इन जगहों पर मिलेगा:</p><ul><li><strong>ऑर्डर पुष्टि ईमेल:</strong> ऑर्डर विवरण में दिया होता है</li><li><strong>आपके खाते के ऑर्डर:</strong> लॉग इन करके ऑर्डर इतिहास खोलें</li><li><strong>सहायता टीम के संदेश:</strong> ऑर्डर से जुड़े संदेशों में शामिल होता है</li></ul><p>नंबर को ऑर्डर में दिखाए गए रूप में ही दर्ज करें, जैसे TZ202608230001।</p>$faq$, 110),
    ('hi', 'वारंटी जाँचने के लिए मुझे लॉग इन क्यों करना होगा?', $faq$<p>लॉग इन करने से हमें:</p><ul><li>यह सत्यापित करने में मदद मिलती है कि उत्पाद आपका है</li><li>वारंटी जानकारी को आपके खाते से जोड़ने में मदद मिलती है</li><li>ज़रूरत पड़ने पर व्यक्तिगत सहायता देने में मदद मिलती है</li><li>आपकी वारंटी का इतिहास एक ही जगह रखने में मदद मिलती है</li></ul><p>आपके खाते की जानकारी सुरक्षित और निजी रखी जाती है।</p>$faq$, 120),
    ('hi', 'जाँच के बाद मुझे कौन-सी जानकारी दिखाई देगी?', $faq$<p>वारंटी की जाँच सफल होने पर आपको यह जानकारी दिखाई देगी:</p><ul><li><strong>उत्पाद विवरण:</strong> नाम, प्रकार और विनिर्देश</li><li><strong>वारंटी स्थिति:</strong> मान्य या समाप्त</li><li><strong>शिपिंग की तारीख:</strong> उत्पाद कब भेजा गया</li><li><strong>वारंटी अवधि:</strong> कवरेज कितने समय तक है</li><li><strong>समाप्ति की तारीख:</strong> वारंटी कब खत्म होगी</li><li><strong>बाकी समय:</strong> वारंटी के बचे हुए दिन या महीने</li></ul>$faq$, 130),
    ('hi', 'अगर मेरा ऑर्डर नंबर नहीं मिलता तो मुझे क्या करना चाहिए?', $faq$<p>अगर ऑर्डर नंबर नहीं मिलता, तो जाँचें कि:</p><ul><li>नंबर बिना किसी टाइपिंग गलती के ऑर्डर में दिखाए गए रूप में दर्ज किया गया है</li><li>ऑर्डर भेजा जा चुका है; वारंटी जाँच केवल भेजे गए ऑर्डर के लिए उपलब्ध है</li><li>आप सही स्टोर खाते का ऑर्डर नंबर इस्तेमाल कर रहे हैं</li></ul><p>समस्या बनी रहे तो ऑर्डर विवरण के साथ सहायता टीम से संपर्क करें।</p>$faq$, 210),
    ('hi', 'मैंने अभी उत्पाद खरीदा है, लेकिन वारंटी समाप्त दिखाई दे रही है। मुझे क्या करना चाहिए?', $faq$<p>अगर वारंटी गलती से समाप्त दिखाई दे रही है:</p><ol><li>खरीद की तारीख की तुलना दिखाई गई शिपिंग तारीख से करें</li><li>अपने उत्पाद के विनिर्देश टेम्पलेट में दी गई वारंटी अवधि जाँचें</li><li>ऑर्डर पुष्टि और रसीद के साथ सहायता टीम से संपर्क करें</li></ol><p>हम जाँच करेंगे और अपने सिस्टम में किसी भी अंतर को ठीक करेंगे।</p>$faq$, 220),
    ('hi', 'क्या मैं वारंटी नए मालिक को ट्रांसफ़र कर सकता हूँ?', $faq$<p>वारंटी ट्रांसफ़र की नीति:</p><ul><li>वारंटी आम तौर पर मूल खरीदार से जुड़ी होती है</li><li>पुराना उत्पाद खरीदा है तो मूल खरीद के प्रमाण के साथ हमसे संपर्क करें</li><li>उचित दस्तावेज़ होने पर ट्रांसफ़र संभव हो सकता है</li></ul><p>वारंटी ट्रांसफ़र का अनुरोध करने के लिए सहायता टीम से संपर्क करें।</p>$faq$, 230),

    ('ms', 'Di manakah saya boleh menemukan nombor pesanan?', $faq$<p>Nombor pesanan biasanya boleh ditemukan di tempat berikut:</p><ul><li><strong>E-mel pengesahan pesanan:</strong> disenaraikan dalam butiran pesanan</li><li><strong>Pesanan dalam akaun anda:</strong> log masuk dan buka sejarah pesanan</li><li><strong>Surat-menyurat dengan sokongan:</strong> disertakan dalam mesej tentang pesanan</li></ul><p>Masukkan nombor tepat seperti yang tertera pada pesanan, contohnya TZ202608230001.</p>$faq$, 110),
    ('ms', 'Mengapakah saya perlu log masuk untuk menyemak waranti?', $faq$<p>Log masuk membantu kami:</p><ul><li>mengesahkan bahawa anda pemilik produk</li><li>mengaitkan maklumat waranti dengan akaun anda</li><li>memberikan sokongan yang diperibadikan jika perlu</li><li>menyimpan sejarah waranti anda di satu tempat</li></ul><p>Maklumat akaun anda disimpan dengan selamat dan sulit.</p>$faq$, 120),
    ('ms', 'Apakah maklumat yang akan saya lihat selepas semakan?', $faq$<p>Selepas semakan waranti berjaya, anda akan melihat:</p><ul><li><strong>Butiran produk:</strong> nama, jenis dan spesifikasi</li><li><strong>Status waranti:</strong> sah atau tamat tempoh</li><li><strong>Tarikh penghantaran:</strong> tarikh produk dihantar</li><li><strong>Tempoh waranti:</strong> tempoh perlindungan</li><li><strong>Tarikh tamat:</strong> tarikh waranti berakhir</li><li><strong>Baki tempoh:</strong> bilangan hari atau bulan yang masih tinggal</li></ul>$faq$, 130),
    ('ms', 'Apakah yang perlu saya lakukan jika nombor pesanan tidak ditemukan?', $faq$<p>Jika nombor pesanan tidak ditemukan, sila semak perkara berikut:</p><ul><li>Nombor dimasukkan tepat seperti yang tertera pada pesanan tanpa kesilapan</li><li>Pesanan telah dihantar; semakan waranti hanya tersedia untuk pesanan yang telah dihantar</li><li>Anda menggunakan nombor pesanan daripada akaun kedai yang betul</li></ul><p>Jika masalah berterusan, hubungi pasukan sokongan kami dengan butiran pesanan anda.</p>$faq$, 210),
    ('ms', 'Waranti saya kelihatan tamat tempoh walaupun saya baru membeli produk. Apakah yang perlu saya lakukan?', $faq$<p>Jika waranti tersalah dipaparkan sebagai tamat tempoh:</p><ol><li>Bandingkan tarikh pembelian dengan tarikh penghantaran yang dipaparkan</li><li>Semak tempoh waranti dalam templat spesifikasi produk anda</li><li>Hubungi sokongan dengan pengesahan pesanan dan resit anda</li></ol><p>Kami akan menyiasat dan membetulkan sebarang percanggahan dalam sistem.</p>$faq$, 220),
    ('ms', 'Bolehkah saya memindahkan waranti kepada pemilik baharu?', $faq$<p>Dasar pemindahan waranti adalah seperti berikut:</p><ul><li>Waranti biasanya terikat kepada pembeli asal</li><li>Jika anda membeli barangan terpakai, hubungi kami dengan bukti pembelian asal</li><li>Pemindahan mungkin boleh dilakukan dengan dokumen yang sesuai</li></ul><p>Hubungi pasukan sokongan kami untuk meminta pemindahan waranti.</p>$faq$, 230);

INSERT INTO faq_warranty_check_509_page_translations (locale, title, subtitle)
VALUES
    ('zh_cn', '保修查询常见问题', '关于产品保修查询、订单号和保修状态的常见问题'),
    ('fr', 'FAQ sur la vérification de garantie', 'Questions sur la vérification de votre garantie, les numéros de commande et l’état de la couverture'),
    ('de', 'Häufige Fragen zur Garantieprüfung', 'Antworten zur Prüfung der Produktgarantie, zu Bestellnummern und zum Garantiestatus'),
    ('es', 'Preguntas frecuentes sobre la consulta de garantía', 'Dudas sobre cómo consultar la garantía del producto, los números de pedido y el estado de la cobertura'),
    ('ja', '保証確認に関するよくある質問', '製品保証の確認、注文番号、保証状況について'),
    ('ko', '보증 조회 FAQ', '제품 보증 조회, 주문 번호 및 보증 상태에 관한 자주 묻는 질문'),
    ('it', 'FAQ sulla verifica della garanzia', 'Domande sulla verifica della garanzia, sui numeri d’ordine e sullo stato della copertura'),
    ('pt', 'Perguntas frequentes sobre a consulta da garantia', 'Dúvidas sobre como consultar a garantia, os números de encomenda e o estado da cobertura'),
    ('ru', 'Частые вопросы о проверке гарантии', 'Ответы о проверке гарантии товара, номерах заказов и статусе покрытия'),
    ('ar', 'الأسئلة الشائعة حول التحقق من الضمان', 'إجابات عن التحقق من ضمان المنتج وأرقام الطلبات وحالة التغطية'),
    ('nl', 'Veelgestelde vragen over garantiecontrole', 'Vragen over het controleren van de productgarantie, bestelnummers en garantiestatus'),
    ('tr', 'Garanti sorgulama hakkında sık sorulan sorular', 'Ürün garantisini, sipariş numaralarını ve garanti durumunu kontrol etme hakkında yanıtlar'),
    ('id', 'FAQ pemeriksaan garansi', 'Pertanyaan tentang pemeriksaan garansi produk, nomor pesanan, dan status garansi'),
    ('th', 'คำถามที่พบบ่อยเกี่ยวกับการตรวจสอบการรับประกัน', 'คำถามเกี่ยวกับการตรวจสอบการรับประกันสินค้า หมายเลขคำสั่งซื้อ และสถานะความคุ้มครอง'),
    ('sv', 'Vanliga frågor om garantikontroll', 'Frågor om att kontrollera produktgaranti, ordernummer och garantistatus'),
    ('da', 'Ofte stillede spørgsmål om garantitjek', 'Spørgsmål om kontrol af produktgaranti, ordrenumre og garantistatus'),
    ('fi', 'Usein kysyttyä takuun tarkistamisesta', 'Kysymyksiä tuotetakuun, tilausnumeron ja takuun tilan tarkistamisesta'),
    ('hi', 'वारंटी जाँच से जुड़े सामान्य प्रश्न', 'उत्पाद वारंटी, ऑर्डर नंबर और वारंटी स्थिति की जाँच से जुड़े प्रश्न'),
    ('ms', 'Soalan lazim semakan waranti', 'Soalan tentang semakan waranti produk, nombor pesanan dan status waranti');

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
    FROM faq_warranty_check_509_page_translations localized
    JOIN faq_pages english_page
      ON english_page.page_id = 'support-warranty-check'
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
INSERT INTO faq_warranty_check_509_added_pages (id)
SELECT id FROM inserted_pages;

CREATE TABLE faq_warranty_check_509_original_localized_rows AS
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
JOIN faq_warranty_check_509_translations translated
  ON translated.locale = localized_faq.locale
 AND translated.sort_order = localized_faq."order"
WHERE localized_faq.page_id = 'support-warranty-check'
  AND localized_faq.locale <> 'en'
  AND localized_faq.status = 'published'
  AND localized_faq.deleted_at IS NULL
  AND localized_faq.question = english_faq.question
  AND localized_faq.answer = english_faq.answer;

UPDATE faqs localized_faq
SET question = original.translated_question,
    answer = original.translated_answer,
    updated_at = NOW()
FROM faq_warranty_check_509_original_localized_rows original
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
    FROM faq_warranty_check_509_translations translated
    JOIN faq_pages page
      ON page.page_id = 'support-warranty-check'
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
INSERT INTO faq_warranty_check_509_added_rows (id)
SELECT id FROM inserted_faqs;

CREATE TABLE faq_warranty_check_509_original_page_metadata AS
SELECT
    page.id,
    page.page_id,
    page.locale,
    page.title AS original_title,
    page.subtitle AS original_subtitle,
    localized.title AS translated_title,
    localized.subtitle AS translated_subtitle
FROM faq_pages page
JOIN faq_warranty_check_509_page_translations localized
  ON localized.locale = page.locale
JOIN faq_pages english_page
  ON english_page.page_id = page.page_id
 AND english_page.locale = 'en'
 AND english_page.deleted_at IS NULL
WHERE page.page_id = 'support-warranty-check'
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
FROM faq_warranty_check_509_page_translations localized,
     faq_pages english_page
WHERE page.page_id = 'support-warranty-check'
  AND page.locale = localized.locale
  AND page.locale <> 'en'
  AND page.deleted_at IS NULL
  AND english_page.page_id = page.page_id
  AND english_page.locale = 'en'
  AND english_page.deleted_at IS NULL
  AND (page.title = english_page.title OR page.subtitle = english_page.subtitle);
