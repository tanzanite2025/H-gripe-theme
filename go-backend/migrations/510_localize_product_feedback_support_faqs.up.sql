-- Localize product-feedback support FAQs while preserving existing edits.

CREATE TABLE faq_product_feedback_510_added_rows (
    id BIGINT PRIMARY KEY
);

CREATE TABLE faq_product_feedback_510_added_pages (
    id BIGINT PRIMARY KEY
);

CREATE TABLE faq_product_feedback_510_translations (
    locale TEXT NOT NULL,
    question TEXT NOT NULL,
    answer TEXT NOT NULL,
    sort_order INTEGER NOT NULL,
    PRIMARY KEY (locale, sort_order)
);

CREATE TABLE faq_product_feedback_510_page_translations (
    locale TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    subtitle TEXT NOT NULL
);

INSERT INTO faq_product_feedback_510_translations (locale, question, answer, sort_order)
VALUES
    ('zh_cn', '如何提交产品反馈？', $faq$<p>你可以通过以下几种方式提交反馈：</p><ul><li>使用本页面上的反馈表单</li><li>直接给客户支持发送电子邮件</li><li>在订单中留下评价</li><li>通过 WhatsApp 联系我们</li></ul><p>我们会阅读并考虑所有反馈，以改进产品。</p>$faq$, 110),
    ('zh_cn', '你们希望收到哪些类型的反馈？', $faq$<p>我们欢迎各种反馈，包括：</p><ul><li>产品性能和耐用性</li><li>组装质量和表面处理</li><li>新产品或新功能的建议</li><li>你遇到的问题或故障</li><li>与其他产品的比较</li></ul>$faq$, 120),
    ('zh_cn', '提交反馈后会收到回复吗？', $faq$<p>我们会阅读所有反馈，但不一定会逐一回复。如果你的反馈需要后续跟进，或包含具体问题，我们的团队会通过电子邮件联系你。</p>$faq$, 130),
    ('zh_cn', '如何留下产品评价？', $faq$<p>收到订单后，你可以通过以下方式留下评价：</p><ul><li>点击订单确认邮件中的评价链接</li><li>登录账户并打开订单历史</li><li>访问产品页面并点击“撰写评价”</li></ul>$faq$, 210),
    ('zh_cn', '可以编辑或删除我的评价吗？', $faq$<p>可以。登录账户并打开订单历史，找到包含该商品的订单，然后点击“编辑评价”或“删除评价”即可。</p>$faq$, 220),

    ('fr', 'Comment puis-je envoyer un avis sur un produit ?', $faq$<p>Vous pouvez nous faire part de vos commentaires de plusieurs façons :</p><ul><li>Utilisez le formulaire de cette page</li><li>Écrivez directement à notre service client</li><li>Laissez un avis sur votre commande</li><li>Contactez-nous sur WhatsApp</li></ul><p>Nous lisons tous les commentaires et en tenons compte pour améliorer nos produits.</p>$faq$, 110),
    ('fr', 'Quels types de commentaires recherchez-vous ?', $faq$<p>Tous les commentaires sont les bienvenus, notamment sur :</p><ul><li>les performances et la durabilité des produits</li><li>la qualité de fabrication et les finitions</li><li>les idées de nouveaux produits ou fonctionnalités</li><li>les problèmes ou difficultés rencontrés</li><li>les comparaisons avec d’autres produits</li></ul>$faq$, 120),
    ('fr', 'Recevrai-je une réponse à mon commentaire ?', $faq$<p>Nous lisons tous les commentaires, mais nous ne pouvons pas répondre individuellement à chaque envoi. Si votre commentaire nécessite un suivi ou contient une question précise, notre équipe vous contactera par e-mail.</p>$faq$, 130),
    ('fr', 'Comment puis-je laisser un avis sur un produit ?', $faq$<p>Après avoir reçu votre commande, vous pouvez laisser un avis de plusieurs façons :</p><ul><li>Cliquez sur le lien d’avis dans l’e-mail de confirmation de commande</li><li>Connectez-vous à votre compte et consultez l’historique de vos commandes</li><li>Rendez-vous sur la page du produit et cliquez sur « Rédiger un avis »</li></ul>$faq$, 210),
    ('fr', 'Puis-je modifier ou supprimer mon avis ?', $faq$<p>Oui. Connectez-vous à votre compte et consultez l’historique de vos commandes. Repérez la commande contenant le produit évalué, puis cliquez sur « Modifier l’avis » ou « Supprimer l’avis ».</p>$faq$, 220),

    ('de', 'Wie kann ich Produktfeedback einreichen?', $faq$<p>Du kannst uns auf verschiedenen Wegen Feedback geben:</p><ul><li>Nutze das Feedbackformular auf dieser Seite</li><li>Schreibe direkt eine E-Mail an unseren Kundenservice</li><li>Hinterlasse eine Bewertung zu deiner Bestellung</li><li>Kontaktiere uns über WhatsApp</li></ul><p>Wir lesen jedes Feedback und berücksichtigen es, um unsere Produkte zu verbessern.</p>$faq$, 110),
    ('de', 'Welche Art von Feedback wünschen Sie sich?', $faq$<p>Wir freuen uns über jedes Feedback, zum Beispiel zu:</p><ul><li>Leistung und Haltbarkeit der Produkte</li><li>Montagequalität und Oberflächenbeschaffenheit</li><li>Vorschlägen für neue Produkte oder Funktionen</li><li>Problemen oder Schwierigkeiten, auf die du gestoßen bist</li><li>Vergleichen mit anderen Produkten</li></ul>$faq$, 120),
    ('de', 'Erhalte ich eine Antwort auf mein Feedback?', $faq$<p>Wir lesen jedes Feedback, können aber möglicherweise nicht auf jede Einsendung einzeln antworten. Wenn dein Feedback eine Rückfrage erfordert oder eine konkrete Frage enthält, meldet sich unser Team per E-Mail bei dir.</p>$faq$, 130),
    ('de', 'Wie kann ich eine Produktbewertung abgeben?', $faq$<p>Nach Erhalt deiner Bestellung kannst du auf verschiedene Weise eine Bewertung abgeben:</p><ul><li>Klicke auf den Bewertungslink in der Bestellbestätigung per E-Mail</li><li>Melde dich in deinem Konto an und öffne deinen Bestellverlauf</li><li>Rufe die Produktseite auf und klicke auf „Bewertung schreiben“</li></ul>$faq$, 210),
    ('de', 'Kann ich meine Bewertung bearbeiten oder löschen?', $faq$<p>Ja. Melde dich in deinem Konto an und öffne deinen Bestellverlauf. Suche die Bestellung mit dem bewerteten Produkt und klicke auf „Bewertung bearbeiten“ oder „Bewertung löschen“.</p>$faq$, 220),

    ('es', '¿Cómo puedo enviar comentarios sobre un producto?', $faq$<p>Puedes enviarnos tus comentarios por varios medios:</p><ul><li>Usa el formulario de comentarios de esta página</li><li>Escribe directamente a nuestro equipo de atención</li><li>Deja una reseña en tu pedido</li><li>Contáctanos por WhatsApp</li></ul><p>Leemos y tenemos en cuenta todos los comentarios para mejorar nuestros productos.</p>$faq$, 110),
    ('es', '¿Qué tipo de comentarios buscan?', $faq$<p>Aceptamos todo tipo de comentarios, por ejemplo, sobre:</p><ul><li>el rendimiento y la durabilidad del producto</li><li>la calidad del montaje y el acabado</li><li>ideas para nuevos productos o funciones</li><li>problemas o dificultades que hayas encontrado</li><li>comparaciones con otros productos</li></ul>$faq$, 120),
    ('es', '¿Recibiré una respuesta a mis comentarios?', $faq$<p>Leemos todos los comentarios, aunque quizá no respondamos individualmente a cada envío. Si necesitamos hacer un seguimiento o nos planteas una pregunta concreta, nuestro equipo se pondrá en contacto contigo por correo electrónico.</p>$faq$, 130),
    ('es', '¿Cómo puedo dejar una reseña de un producto?', $faq$<p>Después de recibir tu pedido, puedes dejar una reseña de estas formas:</p><ul><li>Haz clic en el enlace para reseñas del correo de confirmación del pedido</li><li>Inicia sesión en tu cuenta y abre el historial de pedidos</li><li>Visita la página del producto y haz clic en «Escribir una reseña»</li></ul>$faq$, 210),
    ('es', '¿Puedo editar o eliminar mi reseña?', $faq$<p>Sí. Inicia sesión en tu cuenta y abre el historial de pedidos. Busca el pedido que contiene el producto reseñado y haz clic en «Editar reseña» o «Eliminar reseña».</p>$faq$, 220),

    ('ja', '製品についてのフィードバックはどのように送ればよいですか？', $faq$<p>フィードバックは次の方法でお寄せいただけます。</p><ul><li>このページのフィードバックフォームを利用する</li><li>カスタマーサポートに直接メールする</li><li>注文についてレビューを投稿する</li><li>WhatsAppで問い合わせる</li></ul><p>製品改善のため、いただいたフィードバックにはすべて目を通し、参考にしています。</p>$faq$, 110),
    ('ja', 'どのようなフィードバックを求めていますか？', $faq$<p>以下を含め、あらゆるご意見を歓迎します。</p><ul><li>製品の性能や耐久性</li><li>組み立て品質や仕上がり</li><li>新製品や新機能の提案</li><li>使用中に発生した問題や不具合</li><li>他製品との比較</li></ul>$faq$, 120),
    ('ja', 'フィードバックに返信はありますか？', $faq$<p>すべてのフィードバックを確認していますが、個別に返信できない場合があります。追加の確認が必要な場合や具体的な質問が含まれている場合は、担当チームからメールでご連絡します。</p>$faq$, 130),
    ('ja', '製品レビューを投稿するにはどうすればよいですか？', $faq$<p>注文品を受け取った後、次の方法でレビューを投稿できます。</p><ul><li>注文確認メールに記載されたレビューリンクをクリックする</li><li>アカウントにログインして注文履歴を開く</li><li>製品ページを開き、「レビューを書く」をクリックする</li></ul>$faq$, 210),
    ('ja', '投稿したレビューを編集または削除できますか？', $faq$<p>はい。アカウントにログインして注文履歴を開き、レビューした製品を含む注文を見つけて、「レビューを編集」または「レビューを削除」をクリックしてください。</p>$faq$, 220),

    ('ko', '제품에 대한 의견을 어떻게 제출하나요?', $faq$<p>다음 여러 방법으로 의견을 제출할 수 있습니다.</p><ul><li>이 페이지의 의견 양식 이용</li><li>고객 지원팀에 직접 이메일 보내기</li><li>주문에 상품 리뷰 남기기</li><li>WhatsApp으로 문의하기</li></ul><p>제품 개선을 위해 모든 의견을 읽고 검토합니다.</p>$faq$, 110),
    ('ko', '어떤 종류의 의견을 받고 싶으신가요?', $faq$<p>다음 내용을 비롯해 모든 종류의 의견을 환영합니다.</p><ul><li>제품 성능과 내구성</li><li>조립 품질과 마감</li><li>신제품 또는 기능 제안</li><li>사용 중 겪은 문제나 불편</li><li>다른 제품과의 비교</li></ul>$faq$, 120),
    ('ko', '의견을 보내면 답변을 받을 수 있나요?', $faq$<p>모든 의견을 읽지만 각각에 개별적으로 답변드리지 못할 수도 있습니다. 추가 확인이 필요하거나 구체적인 질문이 포함된 경우 이메일로 연락드리겠습니다.</p>$faq$, 130),
    ('ko', '제품 리뷰는 어떻게 작성하나요?', $faq$<p>주문 상품을 받은 뒤 다음 방법으로 리뷰를 작성할 수 있습니다.</p><ul><li>주문 확인 이메일의 리뷰 링크 클릭</li><li>계정에 로그인한 뒤 주문 내역 열기</li><li>제품 페이지에서 ‘리뷰 작성’ 클릭</li></ul>$faq$, 210),
    ('ko', '작성한 리뷰를 수정하거나 삭제할 수 있나요?', $faq$<p>네. 계정에 로그인해 주문 내역을 열고 리뷰한 제품이 포함된 주문을 찾은 다음 ‘리뷰 수정’ 또는 ‘리뷰 삭제’를 클릭하세요.</p>$faq$, 220),

    ('it', 'Come posso inviare un feedback su un prodotto?', $faq$<p>Puoi inviare il tuo feedback tramite diversi canali:</p><ul><li>Usa il modulo di feedback presente in questa pagina</li><li>Scrivi direttamente al nostro servizio clienti</li><li>Lascia una recensione sul tuo ordine</li><li>Contattaci tramite WhatsApp</li></ul><p>Leggiamo e prendiamo in considerazione tutti i feedback per migliorare i nostri prodotti.</p>$faq$, 110),
    ('it', 'Che tipo di feedback vi interessa?', $faq$<p>Accogliamo qualsiasi tipo di feedback, ad esempio su:</p><ul><li>prestazioni e durata dei prodotti</li><li>qualità dell’assemblaggio e finiture</li><li>suggerimenti per nuovi prodotti o funzionalità</li><li>problemi o difficoltà riscontrati</li><li>confronti con altri prodotti</li></ul>$faq$, 120),
    ('it', 'Riceverò una risposta al mio feedback?', $faq$<p>Leggiamo tutti i feedback, ma potremmo non riuscire a rispondere individualmente a ogni invio. Se il tuo feedback richiede un approfondimento o contiene una domanda specifica, il nostro team ti contatterà via e-mail.</p>$faq$, 130),
    ('it', 'Come posso lasciare una recensione su un prodotto?', $faq$<p>Dopo aver ricevuto l’ordine, puoi lasciare una recensione in questi modi:</p><ul><li>Fai clic sul link per le recensioni nell’e-mail di conferma dell’ordine</li><li>Accedi al tuo account e apri la cronologia degli ordini</li><li>Visita la pagina del prodotto e fai clic su «Scrivi una recensione»</li></ul>$faq$, 210),
    ('it', 'Posso modificare o eliminare la mia recensione?', $faq$<p>Sì. Accedi al tuo account e apri la cronologia degli ordini. Trova l’ordine che contiene il prodotto recensito e fai clic su «Modifica recensione» o «Elimina recensione».</p>$faq$, 220),

    ('pt', 'Como posso enviar comentários sobre um produto?', $faq$<p>Pode enviar os seus comentários através de vários canais:</p><ul><li>Utilize o formulário de comentários nesta página</li><li>Envie um e-mail diretamente à nossa equipa de apoio</li><li>Deixe uma avaliação na sua encomenda</li><li>Contacte-nos pelo WhatsApp</li></ul><p>Lemos e consideramos todos os comentários para melhorar os nossos produtos.</p>$faq$, 110),
    ('pt', 'Que tipo de comentários procuram?', $faq$<p>Aceitamos todo o tipo de comentários, incluindo sobre:</p><ul><li>desempenho e durabilidade dos produtos</li><li>qualidade de montagem e acabamento</li><li>sugestões para novos produtos ou funcionalidades</li><li>problemas ou dificuldades que tenha encontrado</li><li>comparações com outros produtos</li></ul>$faq$, 120),
    ('pt', 'Vou receber uma resposta aos meus comentários?', $faq$<p>Lemos todos os comentários, mas talvez não consigamos responder individualmente a cada envio. Se o seu comentário exigir um acompanhamento ou incluir uma pergunta específica, a nossa equipa entrará em contacto consigo por e-mail.</p>$faq$, 130),
    ('pt', 'Como posso deixar uma avaliação de um produto?', $faq$<p>Depois de receber a encomenda, pode deixar uma avaliação destas formas:</p><ul><li>Clique no link de avaliação no e-mail de confirmação da encomenda</li><li>Inicie sessão na sua conta e abra o histórico de encomendas</li><li>Aceda à página do produto e clique em «Escrever uma avaliação»</li></ul>$faq$, 210),
    ('pt', 'Posso editar ou eliminar a minha avaliação?', $faq$<p>Sim. Inicie sessão na sua conta e abra o histórico de encomendas. Encontre a encomenda que contém o produto avaliado e clique em «Editar avaliação» ou «Eliminar avaliação».</p>$faq$, 220),

    ('ru', 'Как отправить отзыв о товаре?', $faq$<p>Вы можете отправить отзыв несколькими способами:</p><ul><li>воспользоваться формой обратной связи на этой странице</li><li>написать напрямую в службу поддержки</li><li>оставить отзыв к заказу</li><li>связаться с нами через WhatsApp</li></ul><p>Мы читаем все отзывы и учитываем их при улучшении товаров.</p>$faq$, 110),
    ('ru', 'Какие отзывы вас интересуют?', $faq$<p>Мы будем рады любым отзывам, в том числе о следующем:</p><ul><li>характеристики и долговечность товара</li><li>качество сборки и отделки</li><li>идеи новых товаров или функций</li><li>возникшие проблемы или сложности</li><li>сравнение с другими товарами</li></ul>$faq$, 120),
    ('ru', 'Получит ли мой отзыв ответ?', $faq$<p>Мы читаем все отзывы, но не всегда можем ответить на каждый из них отдельно. Если потребуется уточнение или в отзыве содержится конкретный вопрос, наша команда свяжется с вами по электронной почте.</p>$faq$, 130),
    ('ru', 'Как оставить отзыв о товаре?', $faq$<p>После получения заказа вы можете оставить отзыв одним из следующих способов:</p><ul><li>нажать ссылку для отзыва в письме с подтверждением заказа</li><li>войти в аккаунт и открыть историю заказов</li><li>перейти на страницу товара и нажать «Написать отзыв»</li></ul>$faq$, 210),
    ('ru', 'Можно ли изменить или удалить мой отзыв?', $faq$<p>Да. Войдите в аккаунт и откройте историю заказов. Найдите заказ с товаром, на который вы оставили отзыв, и нажмите «Изменить отзыв» или «Удалить отзыв».</p>$faq$, 220),

    ('ar', 'كيف يمكنني إرسال ملاحظات حول منتج؟', $faq$<p>يمكنك إرسال ملاحظاتك عبر عدة قنوات:</p><ul><li>استخدم نموذج الملاحظات في هذه الصفحة</li><li>أرسل رسالة مباشرة إلى فريق الدعم</li><li>اكتب تقييمًا ضمن طلبك</li><li>تواصل معنا عبر WhatsApp</li></ul><p>نقرأ جميع الملاحظات ونأخذها في الاعتبار لتحسين منتجاتنا.</p>$faq$, 110),
    ('ar', 'ما أنواع الملاحظات التي ترغبون في تلقيها؟', $faq$<p>نرحب بجميع أنواع الملاحظات، ومنها:</p><ul><li>أداء المنتج ومتانته</li><li>جودة التجميع والتشطيب</li><li>اقتراحات لمنتجات أو ميزات جديدة</li><li>المشكلات أو الصعوبات التي واجهتها</li><li>مقارنة المنتج بمنتجات أخرى</li></ul>$faq$, 120),
    ('ar', 'هل سأحصل على رد على ملاحظاتي؟', $faq$<p>نقرأ جميع الملاحظات، لكن قد لا نتمكن من الرد على كل مشاركة على حدة. إذا كانت ملاحظاتك تتطلب متابعة أو تتضمن سؤالًا محددًا، فسيتواصل معك فريقنا عبر البريد الإلكتروني.</p>$faq$, 130),
    ('ar', 'كيف يمكنني كتابة تقييم لمنتج؟', $faq$<p>بعد استلام طلبك، يمكنك كتابة تقييم بإحدى الطرق التالية:</p><ul><li>انقر على رابط التقييم في رسالة تأكيد الطلب</li><li>سجّل الدخول إلى حسابك وافتح سجل الطلبات</li><li>انتقل إلى صفحة المنتج وانقر على «اكتب تقييمًا»</li></ul>$faq$, 210),
    ('ar', 'هل يمكنني تعديل تقييمي أو حذفه؟', $faq$<p>نعم. سجّل الدخول إلى حسابك وافتح سجل الطلبات. ابحث عن الطلب الذي يتضمن المنتج الذي قيّمته، ثم انقر على «تعديل التقييم» أو «حذف التقييم».</p>$faq$, 220),

    ('nl', 'Hoe kan ik feedback over een product geven?', $faq$<p>Je kunt op verschillende manieren feedback geven:</p><ul><li>Gebruik het feedbackformulier op deze pagina</li><li>E-mail onze klantenservice rechtstreeks</li><li>Schrijf een beoordeling bij je bestelling</li><li>Neem contact met ons op via WhatsApp</li></ul><p>We lezen alle feedback en nemen die mee om onze producten te verbeteren.</p>$faq$, 110),
    ('nl', 'Wat voor feedback ontvangen jullie graag?', $faq$<p>We ontvangen graag alle soorten feedback, bijvoorbeeld over:</p><ul><li>productprestaties en duurzaamheid</li><li>bouwkwaliteit en afwerking</li><li>ideeën voor nieuwe producten of functies</li><li>problemen of moeilijkheden die je hebt ervaren</li><li>vergelijkingen met andere producten</li></ul>$faq$, 120),
    ('nl', 'Krijg ik een reactie op mijn feedback?', $faq$<p>We lezen alle feedback, maar kunnen mogelijk niet op elke inzending afzonderlijk reageren. Als we ergens op moeten terugkomen of als je een specifieke vraag stelt, neemt ons team per e-mail contact met je op.</p>$faq$, 130),
    ('nl', 'Hoe kan ik een productbeoordeling achterlaten?', $faq$<p>Na ontvangst van je bestelling kun je op deze manieren een beoordeling achterlaten:</p><ul><li> Klik op de beoordelingslink in de e-mail met de bestelbevestiging</li><li>Log in op je account en open je bestelgeschiedenis</li><li>Ga naar de productpagina en klik op ‘Een beoordeling schrijven’</li></ul>$faq$, 210),
    ('nl', 'Kan ik mijn beoordeling aanpassen of verwijderen?', $faq$<p>Ja. Log in op je account en open je bestelgeschiedenis. Zoek de bestelling met het beoordeelde product en klik op ‘Beoordeling aanpassen’ of ‘Beoordeling verwijderen’.</p>$faq$, 220),

    ('tr', 'Bir ürün hakkında nasıl geri bildirim gönderebilirim?', $faq$<p>Geri bildiriminizi birkaç farklı yolla iletebilirsiniz:</p><ul><li>Bu sayfadaki geri bildirim formunu kullanın</li><li>Destek ekibimize doğrudan e-posta gönderin</li><li>Siparişiniz için ürün yorumu bırakın</li><li>WhatsApp üzerinden bize ulaşın</li></ul><p>Ürünlerimizi geliştirmek için tüm geri bildirimleri okuyor ve değerlendiriyoruz.</p>$faq$, 110),
    ('tr', 'Ne tür geri bildirimler almak istiyorsunuz?', $faq$<p>Aşağıdakiler dâhil her türlü geri bildirimi memnuniyetle karşılıyoruz:</p><ul><li>ürün performansı ve dayanıklılığı</li><li>işçilik ve yüzey kalitesi</li><li>yeni ürün veya özellik önerileri</li><li>karşılaştığınız sorunlar veya problemler</li><li>diğer ürünlerle karşılaştırmalar</li></ul>$faq$, 120),
    ('tr', 'Geri bildirime yanıt alacak mıyım?', $faq$<p>Tüm geri bildirimleri okuyoruz ancak her gönderime ayrı ayrı yanıt veremeyebiliriz. Geri bildiriminiz takip gerektiriyorsa veya belirli bir soru içeriyorsa ekibimiz size e-posta ile ulaşır.</p>$faq$, 130),
    ('tr', 'Bir ürün için nasıl yorum bırakabilirim?', $faq$<p>Siparişinizi teslim aldıktan sonra şu yollarla yorum bırakabilirsiniz:</p><ul><li>Sipariş onay e-postasındaki yorum bağlantısına tıklayın</li><li>Hesabınıza giriş yapıp sipariş geçmişinizi açın</li><li>Ürün sayfasına gidip “Yorum Yaz” seçeneğine tıklayın</li></ul>$faq$, 210),
    ('tr', 'Yorumumu düzenleyebilir veya silebilir miyim?', $faq$<p>Evet. Hesabınıza giriş yapıp sipariş geçmişinizi açın. Yorum yaptığınız ürünü içeren siparişi bulun ve “Yorumu Düzenle” veya “Yorumu Sil” seçeneğine tıklayın.</p>$faq$, 220),

    ('id', 'Bagaimana cara mengirim masukan tentang produk?', $faq$<p>Anda dapat menyampaikan masukan melalui beberapa cara:</p><ul><li>Gunakan formulir masukan di halaman ini</li><li>Kirim email langsung ke tim dukungan kami</li><li>Tulis ulasan pada pesanan Anda</li><li>Hubungi kami melalui WhatsApp</li></ul><p>Kami membaca dan mempertimbangkan semua masukan untuk meningkatkan produk.</p>$faq$, 110),
    ('id', 'Masukan seperti apa yang Anda harapkan?', $faq$<p>Kami menerima semua jenis masukan, termasuk tentang:</p><ul><li>kinerja dan daya tahan produk</li><li>kualitas rakitan dan hasil akhir</li><li>saran produk atau fitur baru</li><li>masalah atau kendala yang Anda alami</li><li>perbandingan dengan produk lain</li></ul>$faq$, 120),
    ('id', 'Apakah saya akan mendapat balasan atas masukan saya?', $faq$<p>Kami membaca semua masukan, tetapi mungkin tidak dapat membalas setiap kiriman satu per satu. Jika masukan Anda memerlukan tindak lanjut atau berisi pertanyaan khusus, tim kami akan menghubungi Anda melalui email.</p>$faq$, 130),
    ('id', 'Bagaimana cara menulis ulasan produk?', $faq$<p>Setelah menerima pesanan, Anda dapat menulis ulasan dengan cara berikut:</p><ul><li>Klik tautan ulasan di email konfirmasi pesanan</li><li>Masuk ke akun Anda lalu buka riwayat pesanan</li><li>Kunjungi halaman produk dan klik “Tulis Ulasan”</li></ul>$faq$, 210),
    ('id', 'Bisakah saya mengedit atau menghapus ulasan?', $faq$<p>Bisa. Masuk ke akun Anda lalu buka riwayat pesanan. Temukan pesanan yang berisi produk yang Anda ulas, lalu klik “Edit Ulasan” atau “Hapus Ulasan”.</p>$faq$, 220),

    ('th', 'ฉันจะส่งความคิดเห็นเกี่ยวกับสินค้าได้อย่างไร?', $faq$<p>คุณส่งความคิดเห็นได้หลายช่องทาง:</p><ul><li>ใช้แบบฟอร์มแสดงความคิดเห็นในหน้านี้</li><li>ส่งอีเมลถึงทีมสนับสนุนโดยตรง</li><li>เขียนรีวิวในคำสั่งซื้อของคุณ</li><li>ติดต่อเราทาง WhatsApp</li></ul><p>เราอ่านและนำความคิดเห็นทั้งหมดไปพิจารณาเพื่อปรับปรุงสินค้า</p>$faq$, 110),
    ('th', 'ต้องการรับความคิดเห็นประเภทใดบ้าง?', $faq$<p>เรายินดีรับฟังความคิดเห็นทุกประเภท รวมถึง:</p><ul><li>ประสิทธิภาพและความทนทานของสินค้า</li><li>คุณภาพการประกอบและงานตกแต่ง</li><li>ข้อเสนอแนะเกี่ยวกับสินค้าใหม่หรือฟีเจอร์ใหม่</li><li>ปัญหาหรือข้อขัดข้องที่คุณพบ</li><li>การเปรียบเทียบกับสินค้าอื่น</li></ul>$faq$, 120),
    ('th', 'ฉันจะได้รับการตอบกลับความคิดเห็นหรือไม่?', $faq$<p>เราอ่านความคิดเห็นทั้งหมด แต่อาจไม่สามารถตอบกลับทุกข้อความเป็นรายบุคคลได้ หากต้องติดตามเพิ่มเติมหรือความคิดเห็นของคุณมีคำถามเฉพาะ ทีมงานจะติดต่อกลับทางอีเมล</p>$faq$, 130),
    ('th', 'ฉันจะเขียนรีวิวสินค้าได้อย่างไร?', $faq$<p>หลังได้รับคำสั่งซื้อแล้ว คุณเขียนรีวิวได้ด้วยวิธีต่อไปนี้:</p><ul><li>คลิกลิงก์เขียนรีวิวในอีเมลยืนยันคำสั่งซื้อ</li><li>เข้าสู่ระบบบัญชีแล้วเปิดประวัติคำสั่งซื้อ</li><li>ไปที่หน้าสินค้าแล้วคลิก “เขียนรีวิว”</li></ul>$faq$, 210),
    ('th', 'ฉันแก้ไขหรือลบรีวิวได้หรือไม่?', $faq$<p>ได้ เข้าสู่ระบบบัญชีแล้วเปิดประวัติคำสั่งซื้อ ค้นหาคำสั่งซื้อที่มีสินค้าที่คุณรีวิว แล้วคลิก “แก้ไขรีวิว” หรือ “ลบรีวิว”</p>$faq$, 220),

    ('sv', 'Hur kan jag skicka feedback om en produkt?', $faq$<p>Du kan skicka feedback på flera sätt:</p><ul><li>Använd feedbackformuläret på den här sidan</li><li>Mejla vår kundsupport direkt</li><li>Lämna ett omdöme på din beställning</li><li>Kontakta oss via WhatsApp</li></ul><p>Vi läser och tar hänsyn till all feedback för att förbättra våra produkter.</p>$faq$, 110),
    ('sv', 'Vilken typ av feedback vill ni ha?', $faq$<p>Vi välkomnar alla typer av feedback, bland annat om:</p><ul><li>produkternas prestanda och hållbarhet</li><li>byggkvalitet och finish</li><li>förslag på nya produkter eller funktioner</li><li>problem eller svårigheter du har stött på</li><li>jämförelser med andra produkter</li></ul>$faq$, 120),
    ('sv', 'Får jag svar på min feedback?', $faq$<p>Vi läser all feedback, men kan kanske inte svara på varje inlägg individuellt. Om din feedback behöver följas upp eller innehåller en specifik fråga kontaktar vårt team dig via e-post.</p>$faq$, 130),
    ('sv', 'Hur lämnar jag ett produktomdöme?', $faq$<p>När du har fått din beställning kan du lämna ett omdöme på följande sätt:</p><ul><li>Klicka på omdömeslänken i orderbekräftelsen via e-post</li><li>Logga in på ditt konto och öppna orderhistoriken</li><li>Gå till produktsidan och klicka på ”Skriv ett omdöme”</li></ul>$faq$, 210),
    ('sv', 'Kan jag redigera eller ta bort mitt omdöme?', $faq$<p>Ja. Logga in på ditt konto och öppna orderhistoriken. Leta upp beställningen med produkten du recenserade och klicka på ”Redigera omdöme” eller ”Ta bort omdöme”.</p>$faq$, 220),

    ('da', 'Hvordan kan jeg sende feedback om et produkt?', $faq$<p>Du kan sende feedback på flere måder:</p><ul><li>Brug feedbackformularen på denne side</li><li>Send en e-mail direkte til vores support</li><li>Skriv en anmeldelse på din ordre</li><li>Kontakt os via WhatsApp</li></ul><p>Vi læser og overvejer al feedback for at forbedre vores produkter.</p>$faq$, 110),
    ('da', 'Hvilken type feedback ønsker I?', $faq$<p>Vi modtager gerne alle typer feedback, herunder om:</p><ul><li>produkternes ydeevne og holdbarhed</li><li>byggekvalitet og finish</li><li>forslag til nye produkter eller funktioner</li><li>problemer eller udfordringer, du har oplevet</li><li>sammenligninger med andre produkter</li></ul>$faq$, 120),
    ('da', 'Får jeg svar på min feedback?', $faq$<p>Vi læser al feedback, men kan muligvis ikke svare individuelt på hver indsendelse. Hvis din feedback kræver opfølgning eller indeholder et konkret spørgsmål, kontakter vores team dig via e-mail.</p>$faq$, 130),
    ('da', 'Hvordan skriver jeg en produktanmeldelse?', $faq$<p>Når du har modtaget din ordre, kan du skrive en anmeldelse på følgende måder:</p><ul><li>Klik på anmeldelseslinket i ordrebekræftelsen via e-mail</li><li>Log ind på din konto, og åbn din ordrehistorik</li><li>Gå til produktsiden, og klik på ”Skriv en anmeldelse”</li></ul>$faq$, 210),
    ('da', 'Kan jeg redigere eller slette min anmeldelse?', $faq$<p>Ja. Log ind på din konto, og åbn din ordrehistorik. Find ordren med det anmeldte produkt, og klik på ”Rediger anmeldelse” eller ”Slet anmeldelse”.</p>$faq$, 220),

    ('fi', 'Miten voin lähettää palautetta tuotteesta?', $faq$<p>Voit lähettää palautetta usealla tavalla:</p><ul><li>Käytä tällä sivulla olevaa palautelomaketta</li><li>Lähetä sähköpostia suoraan asiakastukeen</li><li>Kirjoita arvostelu tilauksestasi</li><li>Ota yhteyttä WhatsAppin kautta</li></ul><p>Luemme ja hyödynnämme kaiken palautteen tuotteidemme parantamiseksi.</p>$faq$, 110),
    ('fi', 'Millainen palaute on tervetullutta?', $faq$<p>Otamme mielellämme vastaan kaikenlaista palautetta, esimerkiksi seuraavista aiheista:</p><ul><li>tuotteen suorituskyky ja kestävyys</li><li>rakennuslaatu ja viimeistely</li><li>ehdotukset uusista tuotteista tai ominaisuuksista</li><li>kohtaamasi ongelmat tai pulmat</li><li>vertailut muihin tuotteisiin</li></ul>$faq$, 120),
    ('fi', 'Saanko palautteeseeni vastauksen?', $faq$<p>Luemme kaiken palautteen, mutta emme välttämättä voi vastata jokaiseen viestiin erikseen. Jos palautteesi vaatii jatkotoimia tai sisältää tietyn kysymyksen, tiimimme ottaa sinuun yhteyttä sähköpostitse.</p>$faq$, 130),
    ('fi', 'Miten voin kirjoittaa tuotearvostelun?', $faq$<p>Kun olet vastaanottanut tilauksesi, voit kirjoittaa arvostelun seuraavilla tavoilla:</p><ul><li>Napsauta tilausvahvistussähköpostissa olevaa arvostelulinkkiä</li><li>Kirjaudu sisään tilillesi ja avaa tilaushistoriasi</li><li>Siirry tuotesivulle ja napsauta ”Kirjoita arvostelu”</li></ul>$faq$, 210),
    ('fi', 'Voinko muokata arvosteluani tai poistaa sen?', $faq$<p>Kyllä. Kirjaudu sisään tilillesi ja avaa tilaushistoriasi. Etsi tilaus, joka sisältää arvostelemasi tuotteen, ja napsauta ”Muokkaa arvostelua” tai ”Poista arvostelu”.</p>$faq$, 220),

    ('hi', 'मैं किसी उत्पाद के बारे में फ़ीडबैक कैसे भेजूँ?', $faq$<p>आप कई तरीकों से फ़ीडबैक भेज सकते हैं:</p><ul><li>इस पेज पर दिया गया फ़ीडबैक फ़ॉर्म इस्तेमाल करें</li><li>हमारी सहायता टीम को सीधे ईमेल करें</li><li>अपने ऑर्डर पर समीक्षा लिखें</li><li>WhatsApp के ज़रिए हमसे संपर्क करें</li></ul><p>उत्पादों को बेहतर बनाने के लिए हम सभी फ़ीडबैक पढ़ते और उन पर विचार करते हैं।</p>$faq$, 110),
    ('hi', 'आप किस तरह का फ़ीडबैक चाहते हैं?', $faq$<p>हम हर तरह के फ़ीडबैक का स्वागत करते हैं, जिनमें शामिल हैं:</p><ul><li>उत्पाद का प्रदर्शन और टिकाऊपन</li><li>बनावट की गुणवत्ता और फ़िनिश</li><li>नए उत्पादों या सुविधाओं के सुझाव</li><li>आपको आई समस्याएँ या दिक्कतें</li><li>दूसरे उत्पादों के साथ तुलना</li></ul>$faq$, 120),
    ('hi', 'क्या मुझे अपने फ़ीडबैक का जवाब मिलेगा?', $faq$<p>हम सभी फ़ीडबैक पढ़ते हैं, लेकिन हर सुझाव का अलग-अलग जवाब देना संभव नहीं हो सकता। अगर आपके फ़ीडबैक पर आगे बात करनी हो या उसमें कोई खास सवाल हो, तो हमारी टीम आपको ईमेल से संपर्क करेगी।</p>$faq$, 130),
    ('hi', 'मैं किसी उत्पाद की समीक्षा कैसे लिखूँ?', $faq$<p>ऑर्डर मिलने के बाद आप इन तरीकों से समीक्षा लिख सकते हैं:</p><ul><li>ऑर्डर पुष्टि ईमेल में दिए गए समीक्षा लिंक पर क्लिक करें</li><li>अपने खाते में लॉग इन करके ऑर्डर इतिहास खोलें</li><li>उत्पाद पेज पर जाकर “समीक्षा लिखें” पर क्लिक करें</li></ul>$faq$, 210),
    ('hi', 'क्या मैं अपनी समीक्षा संपादित या हटा सकता हूँ?', $faq$<p>हाँ। अपने खाते में लॉग इन करके ऑर्डर इतिहास खोलें। जिस ऑर्डर में समीक्षा किया गया उत्पाद है, उसे ढूँढ़ें और “समीक्षा संपादित करें” या “समीक्षा हटाएँ” पर क्लिक करें।</p>$faq$, 220),

    ('ms', 'Bagaimanakah cara menghantar maklum balas tentang produk?', $faq$<p>Anda boleh menghantar maklum balas melalui beberapa saluran:</p><ul><li>Gunakan borang maklum balas pada halaman ini</li><li>E-mel terus kepada pasukan sokongan kami</li><li>Tulis ulasan pada pesanan anda</li><li>Hubungi kami melalui WhatsApp</li></ul><p>Kami membaca dan mempertimbangkan semua maklum balas untuk menambah baik produk kami.</p>$faq$, 110),
    ('ms', 'Apakah jenis maklum balas yang anda inginkan?', $faq$<p>Kami mengalu-alukan semua jenis maklum balas, termasuk tentang:</p><ul><li>prestasi dan ketahanan produk</li><li>kualiti binaan dan kemasan</li><li>cadangan untuk produk atau ciri baharu</li><li>isu atau masalah yang anda hadapi</li><li>perbandingan dengan produk lain</li></ul>$faq$, 120),
    ('ms', 'Adakah saya akan menerima balasan kepada maklum balas saya?', $faq$<p>Kami membaca semua maklum balas, tetapi mungkin tidak dapat membalas setiap kiriman secara individu. Jika maklum balas anda memerlukan susulan atau mengandungi soalan khusus, pasukan kami akan menghubungi anda melalui e-mel.</p>$faq$, 130),
    ('ms', 'Bagaimanakah cara menulis ulasan produk?', $faq$<p>Selepas menerima pesanan, anda boleh menulis ulasan dengan cara berikut:</p><ul><li>Klik pautan ulasan dalam e-mel pengesahan pesanan</li><li>Log masuk ke akaun anda dan buka sejarah pesanan</li><li>Lawati halaman produk dan klik “Tulis Ulasan”</li></ul>$faq$, 210),
    ('ms', 'Bolehkah saya mengedit atau memadam ulasan saya?', $faq$<p>Boleh. Log masuk ke akaun anda dan buka sejarah pesanan. Cari pesanan yang mengandungi produk yang anda ulas, kemudian klik “Edit Ulasan” atau “Padam Ulasan”.</p>$faq$, 220);

INSERT INTO faq_product_feedback_510_page_translations (locale, title, subtitle)
VALUES
    ('zh_cn', '产品反馈常见问题', '关于分享产品意见、评价和建议的常见问题'),
    ('fr', 'FAQ sur les commentaires produits', 'Questions sur le partage d’avis et de suggestions'),
    ('de', 'Häufige Fragen zu Produktfeedback', 'Fragen zu Feedback, Bewertungen und Vorschlägen'),
    ('es', 'Preguntas frecuentes sobre comentarios de productos', 'Preguntas sobre cómo compartir opiniones y sugerencias'),
    ('ja', '製品フィードバックに関するよくある質問', '製品へのご意見、レビュー、提案について'),
    ('ko', '제품 의견 FAQ', '제품 의견, 리뷰 및 제안에 관한 자주 묻는 질문'),
    ('it', 'FAQ sui feedback sui prodotti', 'Domande su commenti, recensioni e suggerimenti'),
    ('pt', 'Perguntas frequentes sobre feedback de produtos', 'Dúvidas sobre como partilhar opiniões e sugestões'),
    ('ru', 'Частые вопросы об отзывах о товарах', 'Ответы о том, как поделиться отзывами и предложениями'),
    ('ar', 'الأسئلة الشائعة حول ملاحظات المنتجات', 'إجابات عن مشاركة الآراء والاقتراحات'),
    ('nl', 'Veelgestelde vragen over productfeedback', 'Vragen over het delen van feedback en suggesties'),
    ('tr', 'Ürün geri bildirimleri hakkında sık sorulan sorular', 'Görüş ve önerilerin paylaşılması hakkında yanıtlar'),
    ('id', 'FAQ masukan produk', 'Pertanyaan tentang cara menyampaikan masukan dan saran'),
    ('th', 'คำถามที่พบบ่อยเกี่ยวกับความคิดเห็นเกี่ยวกับสินค้า', 'คำถามเกี่ยวกับการส่งความคิดเห็นและข้อเสนอแนะ'),
    ('sv', 'Vanliga frågor om produktfeedback', 'Frågor om att dela feedback och förslag'),
    ('da', 'Ofte stillede spørgsmål om produktfeedback', 'Spørgsmål om at dele feedback og forslag'),
    ('fi', 'Usein kysyttyä tuotepalautteesta', 'Kysymyksiä palautteen ja ehdotusten antamisesta'),
    ('hi', 'उत्पाद फ़ीडबैक से जुड़े सामान्य प्रश्न', 'फ़ीडबैक और सुझाव साझा करने से जुड़े प्रश्न'),
    ('ms', 'Soalan lazim maklum balas produk', 'Soalan tentang perkongsian maklum balas dan cadangan');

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
    FROM faq_product_feedback_510_page_translations localized
    JOIN faq_pages english_page
      ON english_page.page_id = 'support-product-feedback'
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
INSERT INTO faq_product_feedback_510_added_pages (id)
SELECT id FROM inserted_pages;

CREATE TABLE faq_product_feedback_510_original_localized_rows AS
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
JOIN faq_product_feedback_510_translations translated
  ON translated.locale = localized_faq.locale
 AND translated.sort_order = localized_faq."order"
WHERE localized_faq.page_id = 'support-product-feedback'
  AND localized_faq.locale <> 'en'
  AND localized_faq.status = 'published'
  AND localized_faq.deleted_at IS NULL
  AND localized_faq.question = english_faq.question
  AND localized_faq.answer = english_faq.answer;

UPDATE faqs localized_faq
SET question = original.translated_question,
    answer = original.translated_answer,
    updated_at = NOW()
FROM faq_product_feedback_510_original_localized_rows original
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
    FROM faq_product_feedback_510_translations translated
    JOIN faq_pages page
      ON page.page_id = 'support-product-feedback'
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
INSERT INTO faq_product_feedback_510_added_rows (id)
SELECT id FROM inserted_faqs;

CREATE TABLE faq_product_feedback_510_original_page_metadata AS
SELECT
    page.id,
    page.page_id,
    page.locale,
    page.title AS original_title,
    page.subtitle AS original_subtitle,
    localized.title AS translated_title,
    localized.subtitle AS translated_subtitle
FROM faq_pages page
JOIN faq_product_feedback_510_page_translations localized
  ON localized.locale = page.locale
JOIN faq_pages english_page
  ON english_page.page_id = page.page_id
 AND english_page.locale = 'en'
 AND english_page.deleted_at IS NULL
WHERE page.page_id = 'support-product-feedback'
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
FROM faq_product_feedback_510_page_translations localized,
     faq_pages english_page
WHERE page.page_id = 'support-product-feedback'
  AND page.locale = localized.locale
  AND page.locale <> 'en'
  AND page.deleted_at IS NULL
  AND english_page.page_id = page.page_id
  AND english_page.locale = 'en'
  AND english_page.deleted_at IS NULL
  AND (page.title = english_page.title OR page.subtitle = english_page.subtitle);
