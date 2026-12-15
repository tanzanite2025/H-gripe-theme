import type { PageFaqData } from '~/data/faq/types'

export const tireRimWidthCompatibilityFaqContentByLocale: Readonly<Record<string, PageFaqData>> = {
  ar: {
    pageId: 'guides-tireguides-tire-rim-width-compatibility',
    routePath: '/tools/tire-rim-width-compatibility-engine',
    title: "الأسئلة الشائعة حول اختيار عرض الإطارات والجنوط",
    subtitle: "أسئلة حول المقاسات والنطاقات الطبيعية والعرض الأمثل والمحاكاة",
    items: [
      {
        id: 'tire-rim-width-faq-80',
        question: "هل يمكن تركيب إطار بعرض 28 مم على جنط Hookless بعرض داخلي 25 مم؟",
        answer: "<p>يوضح جدول Schwalbe ETRTO 05/2024 المعروض هنا إطارات بعرض 28 مم مع جنوط عرضها الداخلي 16–23 مم؛ لذا فإن تركيب 28 مم على 25 مم خارج النطاق. يبدأ عمود 25 مم من عرض إطار 29 مم. هذا المرجع لا يعتمد كل الطرازات؛ تحقق قبل التركيب من متطلبات Hookless الخاصة بالإطار والجنط المحددين.</p>",
      },
      {
        id: 'tire-rim-width-faq-90',
        question: "ما العرض الداخلي الأمثل لإطارات الطريق 28C في هذه الحاسبة؟",
        answer: "<p>تختار الحاسبة الحالية عرضًا داخليًا 21 مم لإطار 28C. وبحسب التقدير المعروض، 3 مم لكل جدار، يعادل ذلك عرضًا خارجيًا بنحو 27 مم؛ ويبقى عرض الإطار المدخل 28 مم. يظهر نطاق ISO الطبيعي منفصلًا وهو 15–23 مم. هذه القيمة توصية الصفحة، وليست أفضلية عالمية تحددها ISO ولا اعتمادًا لكل المنتجات.</p>",
      },
      {
        id: 'tire-rim-width-faq-100',
        question: "إلى أي مدى يؤثر العرض الداخلي للجنط في عرض الإطار الفعلي؟",
        answer: "<p>قد يؤدي تغيير العرض الداخلي إلى تغيير العرض المقاس للإطار نفسه، لكن لا توجد قاعدة عامة بزيادة 0.4 مم لكل 1 مم من العرض الداخلي. تؤثر بنية الإطار والجنط الذي يستخدمه المصنع للقياس في النتيجة. تحافظ هذه الحاسبة على العرض الذي اخترته ولا تحول 28C أو 35C تلقائيًا إلى عرض أكبر. عند أهمية الخلوص الفعلي أو الأبعاد الهوائية، راجع قياسات المنتج أو قِس الإطار بعد تركيبه.</p>",
      },
      {
        id: 'tire-rim-width-faq-110',
        question: "كيف أختار المقاس إذا كنت أعرف عرض الإطار أو العرض الداخلي للجنط فقط؟",
        answer: "<p>إذا كنت تعرف الإطار، فاختر عرضه ونظام الجنط لعرض العرض الداخلي الموصى به ونطاق التوافق الطبيعي القياسي. وإذا كنت تعرف الجنط، فاختر إطارًا حسب العرض الداخلي ثم أدخل العرض والنظام. يحدد التطبيق الاستخدام تلقائيًا بحسب المقاس.</p>",
      },
      {
        id: 'tire-rim-width-faq-120',
        question: "ما معنى 25C و35C والمقاسات بالبوصة في أداة اختيار العرض؟",
        answer: "<p>تتعامل هذه الصفحة مع 25C على أنه عرض 25 مم ومع 35C على أنه 35 مم، من دون زيادة العرض المحدد. تعرض الأداة المقابلات بالملليمتر والبوصة، وتجري الحسابات بالملليمتر. تختار الأداة العرض فقط؛ ويجب أن يتطابق أيضًا قطر مقعد الحافة في الإطار والجنط. تساوي العرض لا يجعل الأقطار المختلفة قابلة للتبادل.</p>",
      },
      {
        id: 'tire-rim-width-faq-130',
        question: "ما الفرق بين العرض الداخلي والخارجي للجنط، ولماذا يُقدّر سمك كل جدار بنحو 3 مم؟",
        answer: "<p>العرض الداخلي هو المسافة بين السطحين الداخليين للجنط، والخارجي هو المسافة بين السطحين الخارجيين. تقدّر هذه الصفحة كل جدار بنحو 3 مم، لذا يكون العرض الخارجي التقديري = العرض الداخلي + 6 مم. فالعرض الداخلي 19 مم يعطي عرضًا خارجيًا تقديريًا بنحو 25 مم. هذا تقدير لشرح التوافق الهوائي للإطارات الضيقة؛ لمعرفة السمك والعرض الحقيقيين استخدم مواصفات الجنط أو قِسه.</p>",
      },
      {
        id: 'tire-rim-width-faq-140',
        question: "هل أستخدم نطاق التوافق الطبيعي القياسي أم العرض الأمثل؟",
        answer: "<p>تحقق أولًا من نطاق التركيب الطبيعي وبطاقة المعايير لمعرفة ما إذا كان التوافق ضمن نطاق العرض ISO المعروض. ثم راجع قيمة العرض المثلى الوحيدة التي توصي بها هذه الصفحة. يصف النطاق القياسي تركيبات اسمية ممكنة، ولا يعني تساوي الدعم أو الشكل في كل مقاس. قارن القيمة المثلى بالنطاق أيضًا وتحقق من متطلبات المنتج المحدد؛ فجدول العرض وحده لا يضمن بقاء الإطار مثبتًا.</p>",
      },
      {
        id: 'tire-rim-width-faq-150',
        question: "كيف يعمل التوافق الهوائي بنسبة 105% للإطارات حتى 30C؟",
        answer: "<p>تطبق هذه الصفحة نسبة 105% على الإطارات حتى 30C شاملًا. عند معرفة الجنط: عرض الإطار المستهدف = العرض الخارجي التقديري للجنط × 1.05. وعند معرفة الإطار: العرض الخارجي المستهدف للجنط = عرض الإطار ÷ 1.05؛ اطرح سمك الجدارين للحصول على العرض الداخلي المستهدف. تختار النتيجة أقرب مقاس صحيح ولا تغيّر عرض الإطار المدخل. تعرض هذه الطريقة الهوائية منفصلة عن نطاق التوافق الطبيعي ISO.</p>",
      },
      {
        id: 'tire-rim-width-faq-160',
        question: "كيف تُوصى الإطارات الأعرض من 30C، ولماذا قد لا تتوفر قيمة مثلى؟",
        answer: "<p>لا تستخدم الإطارات الأعرض من 30C معامل 1.05. يحدد المقاس تلقائيًا مسار gravel أو mountain أو Plus أو fat/الثلج، وتُستخدم معلومات توافق العرض المتاحة لهذا الاستخدام لاختيار توصية. إذا لم تكفِ المعلومات لتوصية واحدة، يبقى النطاق الطبيعي ظاهرًا ولا تتوفر قيمة مثلى. لا يُعرض رقم عشوائي من النطاق على أنه الأفضل؛ وعدم توفر توصية لا يعني وحده استحالة التركيب.</p>",
      },
      {
        id: 'tire-rim-width-faq-170',
        question: "كيف أختار بين الجنط ذي الخطاف وHookless؟ وهل تغيّر الأنبوبة نظام الجنط؟",
        answer: "<p>اختر بنية الجنط الفعلية: يحتوي HOOKED على خطافات للحافة، بينما لا يحتوي HOOKLESS عليها. يعرض زر علامة الاستفهام بجوار نظام الجنط صورًا توضيحية. لا تغيّر الأنبوبة بنية الجنط ولا تجعل إطارًا غير معتمد مناسبًا لجنط Hookless. وإلى جانب العرض، تحقق من اعتماد طراز الإطار المحدد لهذا النظام.</p>",
      },
      {
        id: 'tire-rim-width-faq-180',
        question: "لماذا جداول DT Swiss وSchwalbe منفصلة عن نتائج الحساب؟",
        answer: "<p>تعرض علامات التبويب تركيبات العرض المنشورة من كل مصدر ضمن نطاقها وسياقها. يصف النطاق الواسع تركيبات ممكنة، وليس مقاسًا مثاليًا لكل حجم. تستمد علامة الحساب نطاقها الطبيعي وقيمتها المثلى الواحدة من نتائج الحساب الحالية، ولا تعيد حسابها من جداول المراجع المعروضة. لا يؤدي تبديل علامة المرجع إلى تغيير التوصية.</p>",
      },
      {
        id: 'tire-rim-width-faq-190',
        question: "ما فائدة مخطط التوافق في علامة المحاكاة؟",
        answer: "<p>تعرض المحاكاة المقطع العرضي وحالة التوافق للعرض الداخلي للجنط وعرض الإطار ونظام الجنط التي تختارها. جرّب تركيبات مختلفة لمعاينة شكل الإطار والدعم الجانبي وعدم التوافق. يحافظ المخطط على المقاسات التي اخترتها ولا يستبدلها بتوصية. استخدم علامة الحساب لمعرفة العرض الأمثل والنطاق الطبيعي. المحاكاة توضيحية ولا تغني عن التحقق من المنتجات المحددة.</p>",
      },
    ],
  },
  da: {
    pageId: 'guides-tireguides-tire-rim-width-compatibility',
    routePath: '/tools/tire-rim-width-compatibility-engine',
    title: "Ofte stillede spørgsmål om valg af dæk- og fælgbredde",
    subtitle: "Spørgsmål om størrelser, normale intervaller, bedste bredde og simulering",
    items: [
      {
        id: 'tire-rim-width-faq-80',
        question: "Kan jeg montere et dæk på 28 mm på en hookless-fælg med 25 mm indvendig bredde?",
        answer: "<p>Schwalbes ETRTO-breddetabel 05/2024, der vises her, angiver dæk på 28 mm til fælge med 16–23 mm indvendig bredde. 28 mm på 25 mm ligger derfor uden for intervallet. I kolonnen for 25 mm begynder dækbredden ved 29 mm. Referencen godkender ikke alle modeller; kontrollér kravene til hookless fra producenterne af det præcise dæk og den præcise fælg før montering.</p>",
      },
      {
        id: 'tire-rim-width-faq-90',
        question: "Hvilken indvendig fælgbredde er bedst til 28C-landevejsdæk i denne beregner?",
        answer: "<p>Den aktuelle beregner vælger 21 mm indvendig bredde til et 28C-dæk. Med det viste skøn på 3 mm pr. fælgside svarer det til cirka 27 mm udvendigt; den indtastede dækbredde forbliver 28 mm. Det normale ISO-interval på 15–23 mm vises separat. Værdien er sidens anbefaling, ikke et universelt ISO-optimum eller en godkendelse af alle produkter.</p>",
      },
      {
        id: 'tire-rim-width-faq-100',
        question: "Hvor meget påvirker fælgens indvendige bredde dækkets faktiske bredde?",
        answer: "<p>En ændring af den indvendige bredde kan ændre den målte bredde på det samme dæk, men der findes ingen universel regel om 0,4 mm større dækbredde for hver millimeter indvendig fælgbredde. Dækkets konstruktion og producentens målefælg påvirker resultatet. Beregneren beholder den valgte dækbredde og gør ikke automatisk 28C eller 35C bredere. Brug produktmål eller mål det monterede dæk, når faktisk frigang eller aerodynamiske mål er vigtige.</p>",
      },
      {
        id: 'tire-rim-width-faq-110',
        question: "Hvordan vælger jeg en størrelse, hvis jeg kun kender dækbredden eller fælgens indvendige bredde?",
        answer: "<p>Hvis du kender dækket, vælger du bredden og fælgtypen for at se den anbefalede indvendige fælgbredde og det normale standardinterval. Hvis du kender fælgen, vælger du et dæk ud fra den indvendige bredde og angiver bredden og systemet. Anvendelsen bestemmes automatisk ud fra størrelsen.</p>",
      },
      {
        id: 'tire-rim-width-faq-120',
        question: "Hvad betyder 25C, 35C og tommemål i breddevælgeren?",
        answer: "<p>På denne side betyder 25C en dækbredde på 25 mm, og 35C betyder 35 mm, uden at den valgte bredde øges. Vælgeren viser tilsvarende millimeter- og tommemål, men beregner i millimeter. Værktøjet vælger kun bredden: dækkets og fælgens BSD-diameter skal også passe sammen. Samme bredde gør ikke forskellige diametre udskiftelige.</p>",
      },
      {
        id: 'tire-rim-width-faq-130',
        question: "Hvad er forskellen på fælgens indvendige og udvendige bredde, og hvorfor anslås hver fælgside til cirka 3 mm?",
        answer: "<p>Den indvendige bredde er afstanden mellem fælgens indersider, mens den udvendige bredde måles mellem ydersiderne. Denne side anslår hver fælgside til cirka 3 mm, så anslået udvendig bredde = indvendig bredde + 6 mm. En indvendig bredde på 19 mm giver altså cirka 25 mm udvendigt. Anslaget forklarer den aerodynamiske kombination med smalle dæk; brug fælgens specifikation eller mål den faktiske vægtykkelse og udvendige bredde.</p>",
      },
      {
        id: 'tire-rim-width-faq-140',
        question: "Skal jeg bruge det normale standardinterval eller den bedste bredde?",
        answer: "<p>Kontrollér først det normale monteringsinterval og standardkortet for at se, om kombinationen ligger inden for det viste ISO-breddeinterval. Se derefter den ene bedste bredde, som denne side anbefaler. Et standardinterval beskriver mulige nominelle kombinationer, ikke ens støtte eller form ved alle størrelser. Sammenlign også den bedste værdi med intervallet, og kontrollér kravene til det præcise produkt; en breddetabel garanterer ikke i sig selv, at dækket bliver siddende.</p>",
      },
      {
        id: 'tire-rim-width-faq-150',
        question: "Hvordan fungerer den aerodynamiske 105 %-tilpasning for dæk op til 30C?",
        answer: "<p>Denne side anvender 105 % kun på dæk op til og med 30C. Hvis fælgen kendes: måldækbredde = anslået udvendig fælgbredde × 1,05. Hvis dækket kendes: målfælgens udvendige bredde = dækbredde ÷ 1,05; træk begge fælgvægge fra for at få den indvendige målbredde. Resultatet vælger nærmeste hele størrelse og ændrer ikke den indtastede dækbredde. Den aerodynamiske metode vises separat fra det normale ISO-interval.</p>",
      },
      {
        id: 'tire-rim-width-faq-160',
        question: "Hvordan anbefales dæk over 30C, og hvorfor mangler der nogle gange en bedste værdi?",
        answer: "<p>Dæk over 30C bruger ikke faktoren 1,05. Størrelsen vælger automatisk gravel-, mountain-, Plus- eller fat/sne-tilpasning, som bruger de tilgængelige breddeoplysninger for anvendelsen til at vælge en anbefaling. Hvis oplysningerne ikke kan understøtte én anbefaling, vises normalintervallet stadig, mens bedste værdi ikke er tilgængelig. Et vilkårligt tal fra intervallet præsenteres ikke som bedst; en manglende anbefaling betyder ikke i sig selv, at montering er umulig.</p>",
      },
      {
        id: 'tire-rim-width-faq-170',
        question: "Hvordan vælger jeg hooked eller hookless, og ændrer en slange fælgtypen?",
        answer: "<p>Vælg fælgens faktiske konstruktion: HOOKED har vulstkroge, mens HOOKLESS ikke har. Spørgsmålstegnet ved fælgtypen åbner forklarende billeder. En slange ændrer ikke fælgens konstruktion og gør ikke et ikke-godkendt dæk egnet til hookless. Kontrollér ud over bredden, at den præcise dækmodel er godkendt til systemet.</p>",
      },
      {
        id: 'tire-rim-width-faq-180',
        question: "Hvorfor er DT Swiss- og Schwalbe-tabellerne adskilt fra beregningsresultaterne?",
        answer: "<p>Fanerne viser de breddekombinationer, som hver kilde har offentliggjort, med deres omfang og kontekst. Et bredt interval beskriver mulige kombinationer, ikke en optimal værdi for alle størrelser. Beregningsfanen henter normalintervallet og den ene bedste værdi fra de eksisterende beregningsresultater og genberegner dem ikke ud fra referencetabellerne. Et skift af referencetabel ændrer ikke anbefalingen.</p>",
      },
      {
        id: 'tire-rim-width-faq-190',
        question: "Hvad bruges kombinationsdiagrammet i simuleringsfanen til?",
        answer: "<p>Simuleringen viser tværsnit og pasform for den valgte indvendige fælgbredde, dækbredde og fælgtype. Prøv forskellige kombinationer for at se dækform, sidestøtte og uoverensstemmelser. Diagrammet beholder de valgte mål i stedet for at erstatte dem med en anbefaling. Brug beregningsfanen til bedste bredde og normalinterval. Simuleringen er illustrativ og erstatter ikke kontrol af de præcise produkter.</p>",
      },
    ],
  },
  de: {
    pageId: 'guides-tireguides-tire-rim-width-compatibility',
    routePath: '/tools/tire-rim-width-compatibility-engine',
    title: "FAQ zur Auswahl von Reifen- und Felgenbreiten",
    subtitle: "Fragen zu Größen, normalen Montagebereichen, optimalen Breiten und Simulation",
    items: [
      {
        id: 'tire-rim-width-faq-80',
        question: "Kann ich einen 28-mm-Reifen auf einer 25-mm-Hookless-Felge montieren?",
        answer: "<p>Die hier gezeigte Schwalbe-ETRTO-Breitentabelle 05/2024 ordnet 28-mm-Reifen Felgen mit 16–23 mm Innenbreite zu. 28 mm auf 25 mm liegt somit außerhalb dieses Bereichs. In der Spalte für 25 mm beginnt die Reifenbreite bei 29 mm. Diese Referenz ist keine Freigabe für jedes Modell. Prüfen Sie vor der Montage die Hookless-Vorgaben der Hersteller des genauen Reifens und der Felge.</p>",
      },
      {
        id: 'tire-rim-width-faq-90',
        question: "Welche Felgeninnenbreite ist in diesem Rechner für 28C-Straßenreifen optimal?",
        answer: "<p>Der aktuelle Rechner wählt für einen 28C-Reifen 21 mm Innenbreite. Mit der angezeigten Schätzung von 3 mm je Felgenwand ergibt das etwa 27 mm Außenbreite; die eingegebene Reifenbreite bleibt 28 mm. Der normale ISO-Breitenbereich wird separat mit 15–23 mm angezeigt. Der Einzelwert ist die Empfehlung dieser Seite, kein universelles ISO-Optimum und keine Freigabe für jedes Produkt.</p>",
      },
      {
        id: 'tire-rim-width-faq-100',
        question: "Wie stark beeinflusst die Felgeninnenbreite die tatsächliche Reifenbreite?",
        answer: "<p>Eine andere Felgeninnenbreite kann die gemessene Breite desselben Reifens verändern. Es gibt jedoch keine allgemeingültige Zunahme von 0,4 mm je zusätzlichem Millimeter Innenbreite. Reifenaufbau und Messfelge des Herstellers beeinflussen das Ergebnis. Dieser Rechner lässt die gewählte Reifenbreite unverändert und macht aus 28C oder 35C nicht automatisch einen breiteren Reifen. Für tatsächliche Freiräume oder Aerodynamik verwenden Sie Produktmesswerte oder messen Sie den montierten Reifen.</p>",
      },
      {
        id: 'tire-rim-width-faq-110',
        question: "Wie wähle ich eine Größe aus, wenn ich nur die Reifenbreite oder die Felgeninnenbreite kenne?",
        answer: "<p>Ist der Reifen bekannt, wählen Sie seine Breite und das Felgensystem, um die empfohlene Felgeninnenbreite und den normalen Standardbereich zu sehen. Ist die Felge bekannt, wählen Sie einen Reifen nach Felgeninnenbreite und geben Sie Innenbreite und Felgensystem ein. Die Anwendung wird automatisch anhand der Größe erkannt.</p>",
      },
      {
        id: 'tire-rim-width-faq-120',
        question: "Was bedeuten 25C, 35C und Zollgrößen im Breiten-Auswahltool?",
        answer: "<p>Auf dieser Seite stehen 25C für 25 mm Reifenbreite und 35C für 35 mm, ohne die gewählte Breite zu erhöhen. Das Auswahltool zeigt die entsprechenden Millimeter- und Zollwerte an; gerechnet wird in Millimetern. Es behandelt nur die Breite: Reifen und Felge müssen auch denselben Wulstsitzdurchmesser haben. Gleiche Breite macht unterschiedliche Durchmesser nicht austauschbar.</p>",
      },
      {
        id: 'tire-rim-width-faq-130',
        question: "Wie unterscheiden sich Felgeninnen- und Felgenaußenbreite, und warum werden etwa 3 mm je Felgenwand angesetzt?",
        answer: "<p>Die Innenbreite ist der Abstand zwischen den inneren Felgenflächen, die Außenbreite der Abstand zwischen den äußeren Flächen. Diese Seite schätzt jede Felgenwand mit etwa 3 mm, daher gilt geschätzte Außenbreite = Innenbreite + 6 mm. Bei 19 mm innen ergibt das etwa 25 mm außen. Die Schätzung erklärt die Aerodynamik schmaler Reifen; für die tatsächliche Wandstärke und Außenbreite verwenden Sie die Felgenspezifikation oder messen Sie nach.</p>",
      },
      {
        id: 'tire-rim-width-faq-140',
        question: "Soll ich den normalen Standardbereich oder die optimale Breite verwenden?",
        answer: "<p>Prüfen Sie zuerst den normalen Montagebereich und die Normenkarte, um festzustellen, ob die Kombination innerhalb des angezeigten ISO-Breitenbereichs liegt. Sehen Sie danach die einzelne optimale Breite an, die diese Seite empfiehlt. Ein Standardbereich beschreibt mögliche Nennmaßkombinationen und garantiert nicht bei jeder Größe dieselbe Abstützung oder Reifenform. Vergleichen Sie den Optimalwert ebenfalls mit dem normalen Bereich und prüfen Sie die Anforderungen des genauen Produkts; eine Breitentabelle allein garantiert nicht, dass der Reifen sicher sitzt.</p>",
      },
      {
        id: 'tire-rim-width-faq-150',
        question: "Wie funktioniert die aerodynamische 105-%-Zuordnung bei Reifen bis 30C?",
        answer: "<p>Diese Seite verwendet den Faktor 105 % nur für Reifen bis einschließlich 30C. Bei bekannter Felge gilt Zielreifenbreite = geschätzte Felgenaußenbreite × 1,05. Bei bekanntem Reifen gilt Zielfelgenaußenbreite = Reifenbreite ÷ 1,05; ziehen Sie beide Felgenwände ab, um die Zielinnenbreite zu erhalten. Das Ergebnis wählt die nächste ganze Größe und ändert die eingegebene Reifenbreite nicht. Diese aerodynamische Auswahl wird getrennt vom normalen ISO-Montagebereich angezeigt.</p>",
      },
      {
        id: 'tire-rim-width-faq-160',
        question: "Wie werden Reifen über 30C empfohlen, und warum ist manchmal kein Optimalwert verfügbar?",
        answer: "<p>Reifen über 30C verwenden den Faktor 1,05 nicht. Die Größe wählt automatisch den Abgleich für Gravel, MTB, Plus oder Fat/Schnee. Die verfügbaren Breiteninformationen für diese Anwendung liefern eine Empfehlung. Reichen die Daten nicht für einen einzelnen Vorschlag, bleibt der normale Bereich sichtbar und der Optimalwert entfällt. Eine beliebige Zahl aus dem Bereich wird nicht als optimal ausgegeben; ein fehlender Vorschlag bedeutet für sich genommen nicht, dass die Montage unmöglich ist.</p>",
      },
      {
        id: 'tire-rim-width-faq-170',
        question: "Wie wähle ich Hooked oder Hookless, und ändert ein Schlauch das Felgensystem?",
        answer: "<p>Wählen Sie die tatsächliche Felgenstruktur: HOOKED hat Felgenhaken, HOOKLESS nicht. Die Fragezeichen-Schaltfläche neben dem Felgensystem zeigt erklärende Bilder. Ein Schlauch verändert die Felgenstruktur nicht und macht einen nicht freigegebenen Reifen nicht für Hookless-Felgen geeignet. Prüfen Sie zusätzlich zu den Breitenangaben, ob das genaue Reifenmodell für das Felgensystem zugelassen ist.</p>",
      },
      {
        id: 'tire-rim-width-faq-180',
        question: "Warum sind die Tabellen von DT Swiss und Schwalbe von den Berechnungsergebnissen getrennt?",
        answer: "<p>Diese Registerkarten zeigen die von den jeweiligen Quellen veröffentlichten Breitenkombinationen mit deren Geltungsbereich und Kontext. Ein breiter Bereich beschreibt mögliche Kombinationen, nicht für jede Größe eine optimale Lösung. Die Berechnung verwendet für normalen Bereich und Einzel-Empfehlung die vorhandenen Berechnungsergebnisse und berechnet sie nicht anhand der angezeigten Referenztabellen neu. Ein Wechsel der Referenztabelle ändert die Empfehlung nicht.</p>",
      },
      {
        id: 'tire-rim-width-faq-190',
        question: "Wozu dient die Zuordnungsgrafik im Simulations-Tab?",
        answer: "<p>Die Simulation zeigt Querschnitt und Passform für die ausgewählte Felgeninnenbreite, Reifenbreite und das Felgensystem. Probieren Sie Kombinationen aus, um Reifenform, Seitenhalt und Abweichungen zu prüfen. Die Grafik behält Ihre ausgewählten Größen bei und ersetzt sie nicht durch eine Empfehlung. Für optimale Einzelbreite und normalen Bereich nutzen Sie den Berechnungs-Tab. Die Simulation dient der Veranschaulichung und ersetzt nicht die Prüfung der genauen Produkte.</p>",
      },
    ],
  },
  en: {
    pageId: 'guides-tireguides-tire-rim-width-compatibility',
    routePath: '/tools/tire-rim-width-compatibility-engine',
    title: "Tire and Rim Width Selection FAQs",
    subtitle: "Questions about size selection, standard normal fitment ranges, best widths, and simulation",
    items: [
      {
        id: 'tire-rim-width-faq-80',
        question: "Can I install a 28 mm tire on a 25 mm hookless rim?",
        answer: "<p>The Schwalbe 05/2024 ETRTO width chart shown on this page lists 28 mm tires for 16–23 mm inner rims, so 28 mm on 25 mm is outside that chart. Its 25 mm column starts at 29 mm tire width. This reference does not approve every tire or rim model: check the exact manufacturers’ hookless compatibility requirements before fitting.</p>",
      },
      {
        id: 'tire-rim-width-faq-90',
        question: "What inner rim width is best for 28C road tires in this calculator?",
        answer: "<p>The current calculator selects 21 mm inner width for a 28C tire. With the displayed estimate of 3 mm per rim wall, that corresponds to about 27 mm outer width; the entered tire width stays 28 mm. The ISO normal width range is shown separately as 15–23 mm. The selected value is this page’s recommendation, rather than an ISO-defined universal optimum or approval for every product.</p>",
      },
      {
        id: 'tire-rim-width-faq-100',
        question: "How much does inner rim width affect actual tire width?",
        answer: "<p>A change in rim inner width can change the measured width of the same tire, but there is no universal 0.4 mm increase for every 1 mm of inner width. Tire construction and the manufacturer’s measuring rim affect the result. This calculator keeps your selected tire width unchanged; it does not turn 28C or 35C into a larger width automatically. Use product measurements or measure the fitted tire when actual clearance or aerodynamic dimensions matter.</p>",
      },
      {
        id: 'tire-rim-width-faq-110',
        question: "How do I choose a size when I know only the tire width or the rim inner width?",
        answer: "<p>For a known tire, select its width and the rim system to see the best rim inner width and the standard normal fitment range. For a known rim, switch to choosing a tire by rim inner width, then select the inner width and rim system to see the best tire width and the standard normal fitment range. The application is identified automatically from the size.</p>",
      },
      {
        id: 'tire-rim-width-faq-120',
        question: "What do 25C, 35C, and inch sizes mean in the width selector?",
        answer: "<p>This page uses 25C as a 25 mm tire width and 35C as a 35 mm tire width, without increasing the selected tire width. The selector shows corresponding millimeter and inch values, and calculations use millimeters. This selector covers width only: the tire and rim bead-seat diameters must also match. Equal width does not make different diameters interchangeable.</p>",
      },
      {
        id: 'tire-rim-width-faq-130',
        question: "How do rim inner and outer widths differ, and why is each wall estimated at about 3 mm?",
        answer: "<p>Inner width is the distance between the inside faces of the rim; outer width is the distance between its outside faces. This page estimates each wall at about 3 mm, so estimated outer width = inner width + 6 mm. A 19 mm inner width therefore gives an estimated 25 mm outer width. This estimate explains narrow-tire aerodynamic matching; use the actual rim specification or measurement for its real wall thickness and outer width.</p>",
      },
      {
        id: 'tire-rim-width-faq-140',
        question: "Should I use the standard normal fitment range or the best width?",
        answer: "<p>First check the normal fitment range and standards reference card to see whether the pairing falls within the listed ISO width range. Then check the best width for the single size recommended by this page. A standard range describes possible nominal size combinations, rather than equal support or shape at every size. Compare the best value with the normal range as well, and check the exact product requirements; a width table alone cannot guarantee that a tire will stay seated.</p>",
      },
      {
        id: 'tire-rim-width-faq-150',
        question: "How does the 105% aerodynamic matching work for tires up to 30C?",
        answer: "<p>This page applies its 105% matching only to tires up to and including 30C. For a known rim, target tire width = estimated rim outer width × 1.05. For a known tire, target rim outer width = tire width ÷ 1.05; subtract both walls to obtain the target inner width. The result selects the nearest integer size and does not alter the input tire width. This aerodynamic selection method is displayed separately from the ISO normal fitment range.</p>",
      },
      {
        id: 'tire-rim-width-faq-160',
        question: "How are tires wider than 30C recommended, and why is a best value sometimes unavailable?",
        answer: "<p>Tires wider than 30C do not use the 1.05 factor. Their size automatically selects the gravel, mountain, Plus, or fat/snow matching path, which uses the available width fitment information for that application to select one recommendation. When that information cannot support a single recommendation, the normal fitment range remains visible and the best value is unavailable. An arbitrary number in the range is not presented as best, and an unavailable recommendation does not by itself mean installation is impossible.</p>",
      },
      {
        id: 'tire-rim-width-faq-170',
        question: "How do I choose hooked or hookless, and does adding a tube change the rim system?",
        answer: "<p>Select the actual rim structure: HOOKED has bead hooks, while HOOKLESS does not. The question-mark button beside the rim system opens images explaining the difference. Adding an inner tube does not change the rim structure or make an unapproved tire suitable for a hookless rim. In addition to checking widths, verify that the exact tire model is approved for that rim system.</p>",
      },
      {
        id: 'tire-rim-width-faq-180',
        question: "Why are the DT Swiss and Schwalbe tables separate from the calculation results?",
        answer: "<p>These tabs display the width combinations published by each source for comparison with their scope and context. A broad range describes possible combinations, rather than an optimum at every size. The calculation tab obtains its normal range and single best value from the existing calculation results; it does not recalculate from either displayed reference table. Switching reference tabs does not change the recommendation.</p>",
      },
      {
        id: 'tire-rim-width-faq-190',
        question: "What is the pairing diagram in the simulation tab for?",
        answer: "<p>The simulation shows the cross-section and fitment status for the rim inner width, tire width, and rim system you select. Try different pairings to inspect tire shape, lateral support, and mismatches. The diagram keeps your selected sizes instead of replacing them with a recommendation. Use the calculation tab for the single best width and standard normal range. The simulation is illustrative and does not replace checks for the exact products.</p>",
      },
    ],
  },
  es: {
    pageId: 'guides-tireguides-tire-rim-width-compatibility',
    routePath: '/tools/tire-rim-width-compatibility-engine',
    title: "Preguntas frecuentes sobre la selección de ancho de neumáticos y llantas",
    subtitle: "Preguntas sobre medidas, rangos normales, anchos óptimos y simulación",
    items: [
      {
        id: 'tire-rim-width-faq-80',
        question: "¿Puedo montar un neumático de 28 mm en una llanta hookless de 25 mm de ancho interno?",
        answer: "<p>La tabla ETRTO de anchos Schwalbe 05/2024 mostrada aquí asigna neumáticos de 28 mm a llantas de 16–23 mm internos, así que 28 mm en 25 mm queda fuera de ese rango. En la columna de 25 mm, el neumático empieza en 29 mm. Esta referencia no aprueba todos los modelos: antes de montar, comprueba los requisitos hookless de los fabricantes del neumático y la llanta exactos.</p>",
      },
      {
        id: 'tire-rim-width-faq-90',
        question: "¿Qué ancho interno es óptimo para neumáticos de carretera 28C en esta calculadora?",
        answer: "<p>La calculadora actual selecciona 21 mm internos para un neumático 28C. Con la estimación indicada de 3 mm por pared, equivalen a unos 27 mm externos; el ancho introducido del neumático sigue siendo 28 mm. El rango normal ISO se muestra por separado como 15–23 mm. El valor elegido es la recomendación de esta página, no un óptimo universal definido por ISO ni una aprobación para todos los productos.</p>",
      },
      {
        id: 'tire-rim-width-faq-100',
        question: "¿Cuánto afecta el ancho interno de la llanta al ancho real del neumático?",
        answer: "<p>Un cambio en el ancho interno puede modificar el ancho medido del mismo neumático, pero no existe una regla universal de 0,4 mm más por cada milímetro de ancho interno. Influyen la construcción del neumático y la llanta de medición del fabricante. Esta calculadora mantiene el ancho seleccionado y no convierte automáticamente un 28C o 35C en uno más ancho. Para conocer el espacio real o las dimensiones aerodinámicas, consulta las medidas del producto o mide el neumático montado.</p>",
      },
      {
        id: 'tire-rim-width-faq-110',
        question: "¿Cómo elijo una medida si solo conozco el ancho del neumático o el ancho interno de la llanta?",
        answer: "<p>Si conoces el neumático, selecciona su ancho y el sistema de llanta para ver el ancho interno recomendado y el rango normal estándar. Si conoces la llanta, elige un neumático por ancho interno e indica ese ancho y el sistema. La aplicación se identifica automáticamente según la medida.</p>",
      },
      {
        id: 'tire-rim-width-faq-120',
        question: "¿Qué significan 25C, 35C y las medidas en pulgadas en el selector de ancho?",
        answer: "<p>Esta página interpreta 25C como 25 mm de ancho y 35C como 35 mm, sin aumentar el ancho seleccionado. El selector muestra equivalencias en milímetros y pulgadas, pero calcula en milímetros. Solo selecciona el ancho: también deben coincidir los diámetros de asiento del neumático y la llanta. Tener el mismo ancho no hace intercambiables diámetros distintos.</p>",
      },
      {
        id: 'tire-rim-width-faq-130',
        question: "¿En qué se diferencian el ancho interno y el externo de la llanta y por qué se estiman unos 3 mm por pared?",
        answer: "<p>El ancho interno es la distancia entre las caras interiores de la llanta y el externo, entre sus caras exteriores. Esta página estima unos 3 mm por pared, así que el ancho externo estimado = ancho interno + 6 mm. Una llanta de 19 mm internos da unos 25 mm externos. Esta estimación explica la combinación aerodinámica con neumáticos estrechos; consulta la especificación o mide la llanta para conocer el grosor y ancho externos reales.</p>",
      },
      {
        id: 'tire-rim-width-faq-140',
        question: "¿Debo usar el rango normal estándar o el ancho óptimo?",
        answer: "<p>Primero consulta el rango de montaje normal y la tarjeta de normas para comprobar si la combinación está dentro del rango ISO indicado. Después mira el único ancho óptimo recomendado por esta página. El rango estándar describe combinaciones nominales posibles, no una forma o un apoyo iguales en todos los tamaños. Compara también el valor óptimo con el rango y verifica los requisitos del producto exacto; una tabla de anchos no garantiza por sí sola que el neumático quede asentado.</p>",
      },
      {
        id: 'tire-rim-width-faq-150',
        question: "¿Cómo funciona la combinación aerodinámica del 105 % para neumáticos de hasta 30C?",
        answer: "<p>Esta página aplica el 105 % solo a neumáticos de hasta 30C, incluido. Si conoces la llanta: ancho objetivo del neumático = ancho externo estimado de la llanta × 1,05. Si conoces el neumático: ancho externo objetivo de la llanta = ancho del neumático ÷ 1,05; resta las dos paredes para obtener el ancho interno objetivo. Se elige la medida entera más cercana y no se cambia el ancho introducido. Este método aerodinámico aparece separado del rango normal ISO.</p>",
      },
      {
        id: 'tire-rim-width-faq-160',
        question: "¿Cómo se recomiendan los neumáticos de más de 30C y por qué a veces no hay un valor óptimo?",
        answer: "<p>Los neumáticos de más de 30C no usan el factor 1,05. La medida selecciona automáticamente la ruta de gravel, montaña, Plus o fat/nieve, que utiliza la información disponible para esa aplicación y propone una opción. Si los datos no permiten recomendar una sola medida, se mantiene visible el rango normal y el valor óptimo queda sin determinar. No se presenta cualquier número del rango como óptimo; que no haya recomendación no significa por sí solo que la instalación sea imposible.</p>",
      },
      {
        id: 'tire-rim-width-faq-170',
        question: "¿Cómo elijo entre llanta con gancho o hookless? ¿Añadir una cámara cambia el sistema?",
        answer: "<p>Selecciona la estructura real de la llanta: HOOKED tiene ganchos de talón y HOOKLESS no. El botón con el signo de interrogación junto al sistema muestra imágenes explicativas. Añadir una cámara no cambia la estructura ni hace apto para hookless un neumático no aprobado. Además de comprobar los anchos, verifica que el modelo exacto esté autorizado para ese sistema.</p>",
      },
      {
        id: 'tire-rim-width-faq-180',
        question: "¿Por qué las tablas de DT Swiss y Schwalbe están separadas de los resultados del cálculo?",
        answer: "<p>Estas pestañas muestran las combinaciones de ancho publicadas por cada fuente, con su alcance y contexto. Un rango amplio describe combinaciones posibles, no un óptimo para cada medida. La pestaña de cálculo obtiene el rango normal y su único valor óptimo de los resultados de cálculo existentes, sin recalcularlos a partir de las tablas de referencia. Cambiar de pestaña de referencia no modifica la recomendación.</p>",
      },
      {
        id: 'tire-rim-width-faq-190',
        question: "¿Para qué sirve el diagrama de combinación de la pestaña de simulación?",
        answer: "<p>La simulación muestra la sección y el ajuste para el ancho interno de llanta, el ancho del neumático y el sistema que selecciones. Prueba distintas combinaciones para observar la forma, el apoyo lateral y los desajustes. El diagrama conserva las medidas elegidas en vez de sustituirlas por una recomendación. Usa la pestaña de cálculo para consultar el ancho óptimo y el rango normal. La simulación es ilustrativa y no sustituye la comprobación de los productos exactos.</p>",
      },
    ],
  },
  fi: {
    pageId: 'guides-tireguides-tire-rim-width-compatibility',
    routePath: '/tools/tire-rim-width-compatibility-engine',
    title: "Usein kysyttyä renkaan ja vanteen leveydestä",
    subtitle: "Kysymyksiä koosta, normaaleista sovitusalueista, parhaasta leveydestä ja simuloinnista",
    items: [
      {
        id: 'tire-rim-width-faq-80',
        question: "Voinko asentaa 28 mm renkaan hookless-vanteelle, jonka sisäleveys on 25 mm?",
        answer: "<p>Tällä sivulla näkyvä Schwalben ETRTO-leveystaulukko 05/2024 yhdistää 28 mm renkaat vanteisiin, joiden sisäleveys on 16–23 mm. Siksi 28 mm rengas 25 mm vanteella jää taulukon ulkopuolelle. 25 mm:n sarakkeessa rengasleveys alkaa 29 mm:stä. Viite ei hyväksy kaikkia malleja; tarkista ennen asennusta juuri kyseisen renkaan ja vanteen valmistajien hookless-vaatimukset.</p>",
      },
      {
        id: 'tire-rim-width-faq-90',
        question: "Mikä vanteen sisäleveys on tässä laskurissa paras 28C-maantierenkaille?",
        answer: "<p>Nykyinen laskuri valitsee 28C-renkaalle 21 mm sisäleveyden. Näytetyllä 3 mm:n seinämäarviolla se vastaa noin 27 mm:n ulkoleveyttä; annettu rengasleveys pysyy 28 mm:nä. Normaali ISO-leveysalue 15–23 mm näytetään erikseen. Arvo on tämän sivun suositus, ei ISO:n määrittämä yleinen optimi eikä hyväksyntä kaikille tuotteille.</p>",
      },
      {
        id: 'tire-rim-width-faq-100',
        question: "Kuinka paljon vanteen sisäleveys vaikuttaa renkaan todelliseen leveyteen?",
        answer: "<p>Sisäleveyden muutos voi muuttaa saman renkaan mitattua leveyttä, mutta yleispätevää sääntöä 0,4 mm:n kasvusta jokaista sisäleveyden millimetriä kohti ei ole. Renkaan rakenne ja valmistajan mittausvanne vaikuttavat tulokseen. Laskuri säilyttää valitun rengasleveyden eikä muuta 28C- tai 35C-rengasta automaattisesti leveämmäksi. Kun todellinen välys tai aerodynaamiset mitat ovat tärkeitä, käytä tuotemittauksia tai mittaa asennettu rengas.</p>",
      },
      {
        id: 'tire-rim-width-faq-110',
        question: "Miten valitsen koon, jos tiedän vain renkaan leveyden tai vanteen sisäleveyden?",
        answer: "<p>Jos tiedät renkaan, valitse sen leveys ja vannetyyppi nähdäksesi suositellun vanteen sisäleveyden ja normaalin standardialueen. Jos tiedät vanteen, valitse rengas sisäleveyden perusteella ja anna leveys sekä vannetyyppi. Käyttötarkoitus tunnistetaan automaattisesti koon perusteella.</p>",
      },
      {
        id: 'tire-rim-width-faq-120',
        question: "Mitä 25C, 35C ja tuumakoot tarkoittavat leveysvalitsimessa?",
        answer: "<p>Tällä sivulla 25C tarkoittaa 25 mm:n rengasleveyttä ja 35C 35 mm:n leveyttä; valittua leveyttä ei suurenneta. Valitsin näyttää vastaavat millimetri- ja tuuma-arvot, mutta laskenta tehdään millimetreinä. Työkalu valitsee vain leveyden: myös renkaan ja vanteen bead seat -halkaisijoiden on vastattava toisiaan. Sama leveys ei tee eri halkaisijoista yhteensopivia.</p>",
      },
      {
        id: 'tire-rim-width-faq-130',
        question: "Mitä eroa on vanteen sisä- ja ulkoleveydellä, ja miksi seinämän arvioidaan olevan noin 3 mm kummallakin puolella?",
        answer: "<p>Sisäleveys mitataan vanteen sisäpintojen välistä ja ulkoleveys ulkopintojen välistä. Tällä sivulla kummankin seinämän paksuudeksi arvioidaan noin 3 mm, joten arvioitu ulkoleveys = sisäleveys + 6 mm. Sisäleveys 19 mm tarkoittaa siis noin 25 mm:n ulkoleveyttä. Arvio selittää kapean renkaan aerodynaamista yhteensopivuutta; todellinen seinämän paksuus ja ulkoleveys selviävät vanteen tiedoista tai mittaamalla.</p>",
      },
      {
        id: 'tire-rim-width-faq-140',
        question: "Käytänkö normaalia standardiyhteensopivuusaluetta vai parasta leveyttä?",
        answer: "<p>Tarkista ensin normaali asennusalue ja standardikortti nähdäksesi, kuuluuko yhdistelmä näytettyyn ISO-leveysalueeseen. Katso sen jälkeen tämän sivun suosittelema yksittäinen paras leveys. Standardialue kuvaa mahdollisia nimellismittoja, ei samaa tukea tai muotoa kaikissa kokoluokissa. Vertaa myös parasta arvoa alueeseen ja tarkista tarkan tuotteen vaatimukset; leveystaulukko ei yksin takaa, että rengas pysyy paikallaan.</p>",
      },
      {
        id: 'tire-rim-width-faq-150',
        question: "Miten 105 prosentin aerodynaaminen sovitus toimii enintään 30C-renkailla?",
        answer: "<p>Tämä sivu käyttää 105 %:n kerrointa vain enintään 30C-renkaille, 30C mukaan lukien. Kun vanne tunnetaan: tavoiterengasleveys = vanteen arvioitu ulkoleveys × 1,05. Kun rengas tunnetaan: vanteen tavoiteulkoleveys = renkaan leveys ÷ 1,05; vähennä molemmat seinämät saadaksesi tavoitesisäleveyden. Tulos valitsee lähimmän kokonaislukukoon eikä muuta annettua rengasleveyttä. Aerodynaaminen menetelmä näytetään erillään normaalista ISO-alueesta.</p>",
      },
      {
        id: 'tire-rim-width-faq-160',
        question: "Miten yli 30C-renkaita suositellaan, ja miksi parasta arvoa ei aina ole saatavilla?",
        answer: "<p>Yli 30C-renkaissa ei käytetä kerrointa 1,05. Koko valitsee automaattisesti gravel-, mountain-, Plus- tai fat/lumisovituspolun, joka käyttää kyseisen käyttötarkoituksen saatavilla olevia leveystietoja suositukseen. Jos tiedot eivät riitä yhteen suositukseen, normaali alue jää näkyviin eikä paras arvo ole saatavilla. Alueen mielivaltaista lukua ei esitetä parhaana; suosituksen puuttuminen ei itsessään tarkoita, ettei asennus onnistu.</p>",
      },
      {
        id: 'tire-rim-width-faq-170',
        question: "Miten valitsen hooked- tai hookless-vanteen, ja muuttaako sisärengas vannetyyppiä?",
        answer: "<p>Valitse vanteen todellinen rakenne: HOOKED-vanteessa on rengaskoukut, HOOKLESS-vanteessa ei. Vannetyypin vieressä oleva kysymysmerkki avaa selittävät kuvat. Sisärengas ei muuta vanteen rakennetta eikä tee hookless-vanteelle hyväksymättömästä renkaasta sopivaa. Tarkista leveyden lisäksi, että tarkka rengasmalli on hyväksytty kyseiselle järjestelmälle.</p>",
      },
      {
        id: 'tire-rim-width-faq-180',
        question: "Miksi DT Swissin ja Schwalben taulukot ovat erillään laskentatuloksista?",
        answer: "<p>Välilehdillä näytetään kunkin lähteen julkaisemat leveysyhdistelmät niiden soveltamisalan ja kontekstin mukaan. Laaja alue kuvaa mahdollisia yhdistelmiä, ei jokaisen koon optimaalista arvoa. Laskentavälilehti saa normaalialueen ja yhden parhaan arvon nykyisistä laskentatuloksista eikä laske niitä uudelleen viitetaulukoista. Viitevälilehden vaihtaminen ei muuta suositusta.</p>",
      },
      {
        id: 'tire-rim-width-faq-190',
        question: "Mihin simulointivälilehden yhdistelmäkaaviota käytetään?",
        answer: "<p>Simulointi näyttää poikkileikkauksen ja sopivuustilan valitulle vanteen sisäleveydelle, renkaan leveydelle ja vannetyypille. Kokeile eri yhdistelmiä nähdäksesi renkaan muodon, sivuttaistuen ja yhteensopimattomuudet. Kaavio säilyttää valitut koot eikä korvaa niitä suosituksella. Käytä laskentavälilehteä parhaan leveyden ja normaalialueen tarkistamiseen. Simulointi on havainnollistava eikä korvaa tarkkojen tuotteiden tarkistamista.</p>",
      },
    ],
  },
  fr: {
    pageId: 'guides-tireguides-tire-rim-width-compatibility',
    routePath: '/tools/tire-rim-width-compatibility-engine',
    title: "FAQ sur le choix des largeurs de pneus et de jantes",
    subtitle: "Questions sur les dimensions, les plages normales, les largeurs optimales et la simulation",
    items: [
      {
        id: 'tire-rim-width-faq-80',
        question: "Puis-je monter un pneu de 28 mm sur une jante sans crochets de 25 mm de largeur interne ?",
        answer: "<p>Le tableau de largeurs ETRTO Schwalbe 05/2024 affiché ici associe les pneus de 28 mm aux jantes de 16 à 23 mm internes ; 28 mm sur 25 mm est donc hors de cette plage. Dans la colonne de 25 mm, le pneu commence à 29 mm. Cette référence n’approuve pas tous les modèles : avant le montage, vérifiez les exigences de compatibilité sans crochets des fabricants du pneu et de la jante exacts.</p>",
      },
      {
        id: 'tire-rim-width-faq-90',
        question: "Quelle largeur interne est optimale pour un pneu route 28C dans ce calculateur ?",
        answer: "<p>Le calculateur sélectionne actuellement une largeur interne de 21 mm pour un pneu 28C. Avec l’estimation affichée de 3 mm par paroi, cela correspond à environ 27 mm externes ; la largeur saisie du pneu reste 28 mm. La plage ISO normale est indiquée séparément, de 15 à 23 mm. Cette valeur est la recommandation de cette page, pas un optimum universel défini par l’ISO ni une approbation pour tous les produits.</p>",
      },
      {
        id: 'tire-rim-width-faq-100',
        question: "Dans quelle mesure la largeur interne de la jante modifie-t-elle la largeur réelle du pneu ?",
        answer: "<p>Une variation de largeur interne peut modifier la largeur mesurée d’un même pneu, mais il n’existe pas de règle universelle de 0,4 mm de plus pour chaque millimètre de largeur interne. La construction du pneu et la jante de mesure du fabricant influencent le résultat. Ce calculateur conserve la largeur choisie et ne transforme pas automatiquement un 28C ou un 35C en largeur supérieure. Pour vérifier le dégagement ou les dimensions aérodynamiques réelles, consultez les mesures du produit ou mesurez le pneu monté.</p>",
      },
      {
        id: 'tire-rim-width-faq-110',
        question: "Comment choisir une taille si je connais seulement la largeur du pneu ou la largeur interne de la jante ?",
        answer: "<p>Si vous connaissez le pneu, sélectionnez sa largeur et le système de jante pour voir la largeur interne de jante recommandée et la plage normale standard. Si vous connaissez la jante, choisissez un pneu à partir de la largeur interne, puis indiquez cette largeur et le système de jante. L’application est déterminée automatiquement selon la taille.</p>",
      },
      {
        id: 'tire-rim-width-faq-120',
        question: "Que signifient 25C, 35C et les tailles en pouces dans le sélecteur de largeur ?",
        answer: "<p>Sur cette page, 25C correspond à une largeur de pneu de 25 mm et 35C à 35 mm, sans augmenter la largeur choisie. Le sélecteur affiche les équivalences en millimètres et en pouces, mais les calculs utilisent les millimètres. Il ne traite que la largeur : les diamètres d’assise du pneu et de la jante doivent aussi correspondre. Une largeur identique ne rend pas des diamètres différents interchangeables.</p>",
      },
      {
        id: 'tire-rim-width-faq-130',
        question: "Quelle différence entre la largeur interne et externe d’une jante, et pourquoi compter environ 3 mm par paroi ?",
        answer: "<p>La largeur interne est mesurée entre les faces intérieures de la jante, et la largeur externe entre ses faces extérieures. Cette page estime chaque paroi à environ 3 mm, soit une largeur externe estimée égale à la largeur interne plus 6 mm. Une jante de 19 mm interne donne donc environ 25 mm externe. Cette estimation explique l’association aérodynamique avec les pneus étroits ; pour l’épaisseur et la largeur réelles, utilisez les spécifications ou une mesure de la jante.</p>",
      },
      {
        id: 'tire-rim-width-faq-140',
        question: "Dois-je utiliser la plage normale standard ou la largeur optimale ?",
        answer: "<p>Consultez d’abord la plage de montage normale et la carte des normes pour vérifier si l’association se trouve dans la plage ISO indiquée. Consultez ensuite la largeur optimale unique recommandée par cette page. Une plage standard décrit des combinaisons nominales possibles, sans garantir le même soutien ou la même forme à chaque taille. Comparez aussi la valeur optimale à la plage et vérifiez les exigences du produit exact ; un tableau de largeurs ne garantit pas à lui seul que le pneu restera en place.</p>",
      },
      {
        id: 'tire-rim-width-faq-150',
        question: "Comment fonctionne l’association aérodynamique à 105 % pour les pneus jusqu’à 30C ?",
        answer: "<p>Cette page applique le facteur 105 % uniquement aux pneus jusqu’à 30C inclus. Pour une jante connue, largeur cible du pneu = largeur externe estimée de la jante × 1,05. Pour un pneu connu, largeur externe cible de la jante = largeur du pneu ÷ 1,05 ; retranchez les deux parois pour obtenir la largeur interne cible. Le résultat choisit la taille entière la plus proche sans modifier la largeur saisie du pneu. Cette méthode aérodynamique est affichée séparément de la plage ISO normale.</p>",
      },
      {
        id: 'tire-rim-width-faq-160',
        question: "Comment les pneus de plus de 30C sont-ils recommandés, et pourquoi la valeur optimale peut-elle manquer ?",
        answer: "<p>Les pneus de plus de 30C n’utilisent pas le facteur 1,05. Leur taille sélectionne automatiquement la méthode gravel, VTT, Plus ou fat/neige, qui s’appuie sur les données de largeur disponibles pour proposer une valeur. Si les données ne permettent pas une recommandation unique, la plage normale reste affichée et la valeur optimale est indisponible. Une valeur arbitraire de la plage n’est pas présentée comme optimale ; l’absence de recommandation ne signifie pas à elle seule que le montage est impossible.</p>",
      },
      {
        id: 'tire-rim-width-faq-170',
        question: "Comment choisir entre jante à crochets et sans crochets ? L’ajout d’une chambre change-t-il le système ?",
        answer: "<p>Sélectionnez la structure réelle de la jante : HOOKED possède des crochets de talon et HOOKLESS n’en possède pas. Le bouton avec un point d’interrogation près du système de jante affiche des images explicatives. Ajouter une chambre ne change pas la structure et ne rend pas compatible avec une jante sans crochets un pneu qui ne l’est pas. En plus des largeurs, vérifiez l’homologation du modèle exact pour ce système.</p>",
      },
      {
        id: 'tire-rim-width-faq-180',
        question: "Pourquoi les tableaux DT Swiss et Schwalbe sont-ils séparés des résultats du calcul ?",
        answer: "<p>Ces onglets affichent les associations de largeur publiées par chaque source, selon leur périmètre et leur contexte. Une plage large présente des combinaisons possibles, pas une valeur optimale pour chaque taille. L’onglet de calcul obtient sa plage normale et son unique valeur optimale à partir des résultats du calcul existant ; il ne recalcule pas ces valeurs à partir des tableaux de référence. Changer d’onglet de référence ne modifie pas la recommandation.</p>",
      },
      {
        id: 'tire-rim-width-faq-190',
        question: "À quoi sert le schéma d’association dans l’onglet de simulation ?",
        answer: "<p>La simulation montre la coupe et l’état d’ajustement correspondant à la largeur interne de jante, à la largeur de pneu et au système sélectionnés. Essayez différentes associations pour observer la forme du pneu, le soutien latéral et les incompatibilités. Le schéma conserve les tailles choisies au lieu de les remplacer par une recommandation. Utilisez l’onglet de calcul pour la largeur optimale et la plage normale. La simulation est illustrative et ne remplace pas la vérification des produits exacts.</p>",
      },
    ],
  },
  hi: {
    pageId: 'guides-tireguides-tire-rim-width-compatibility',
    routePath: '/tools/tire-rim-width-compatibility-engine',
    title: "टायर और रिम की चौड़ाई चुनने से जुड़े सामान्य प्रश्न",
    subtitle: "आकार, सामान्य सीमा, सर्वोत्तम चौड़ाई और सिमुलेशन से जुड़े प्रश्न",
    items: [
      {
        id: 'tire-rim-width-faq-80',
        question: "क्या 25 mm अंदरूनी चौड़ाई वाले hookless रिम पर 28 mm टायर लगा सकता हूँ?",
        answer: "<p>यहाँ दिखाई गई Schwalbe 05/2024 ETRTO चौड़ाई तालिका 28 mm टायर को 16–23 mm अंदरूनी चौड़ाई वाले रिम से जोड़ती है, इसलिए 25 mm रिम पर 28 mm टायर उस सीमा से बाहर है। 25 mm वाले कॉलम में टायर चौड़ाई 29 mm से शुरू होती है। यह संदर्भ हर मॉडल को अनुमोदित नहीं करता; लगाने से पहले सटीक टायर और रिम निर्माताओं की hookless आवश्यकताएँ जाँचें।</p>",
      },
      {
        id: 'tire-rim-width-faq-90',
        question: "इस कैलकुलेटर में 28C रोड टायर के लिए कौन सी रिम अंदरूनी चौड़ाई सर्वोत्तम है?",
        answer: "<p>मौजूदा कैलकुलेटर 28C टायर के लिए 21 mm अंदरूनी चौड़ाई चुनता है। हर रिम दीवार के 3 mm अनुमान से यह लगभग 27 mm बाहरी चौड़ाई होती है; दर्ज टायर चौड़ाई 28 mm ही रहती है। सामान्य ISO चौड़ाई सीमा 15–23 mm अलग से दिखाई जाती है। यह इस पेज की सिफारिश है, ISO द्वारा तय सार्वभौमिक सर्वोत्तम मान या हर उत्पाद की स्वीकृति नहीं।</p>",
      },
      {
        id: 'tire-rim-width-faq-100',
        question: "रिम अंदरूनी चौड़ाई वास्तविक टायर चौड़ाई को कितना प्रभावित करती है?",
        answer: "<p>अंदरूनी चौड़ाई बदलने से उसी टायर की मापी हुई चौड़ाई बदल सकती है, लेकिन अंदरूनी चौड़ाई के हर 1 mm पर टायर 0.4 mm बढ़े, ऐसा कोई सार्वभौमिक नियम नहीं है। टायर की बनावट और निर्माता का माप रिम परिणाम को प्रभावित करते हैं। यह कैलकुलेटर चुनी हुई टायर चौड़ाई बनाए रखता है और 28C या 35C को अपने-आप बड़ा नहीं करता। वास्तविक खाली जगह या वायुगतिकीय माप के लिए उत्पाद के माप देखें या लगे हुए टायर को मापें।</p>",
      },
      {
        id: 'tire-rim-width-faq-110',
        question: "अगर मुझे केवल टायर की चौड़ाई या रिम की अंदरूनी चौड़ाई पता है, तो आकार कैसे चुनूँ?",
        answer: "<p>यदि टायर पता है, तो उसकी चौड़ाई और रिम सिस्टम चुनकर सुझाई गई रिम इनर चौड़ाई और सामान्य मानक फिटमेंट रेंज देखें। यदि रिम पता है, तो रिम इनर चौड़ाई के आधार पर टायर चुनें और चौड़ाई व सिस्टम दर्ज करें। आकार के आधार पर उपयोग अपने-आप पहचाना जाता है।</p>",
      },
      {
        id: 'tire-rim-width-faq-120',
        question: "चौड़ाई चयनकर्ता में 25C, 35C और इंच वाले आकारों का क्या अर्थ है?",
        answer: "<p>यह पेज 25C को 25 mm और 35C को 35 mm टायर चौड़ाई मानता है, चुनी हुई चौड़ाई को बढ़ाता नहीं है। चयनकर्ता मिलीमीटर और इंच के संगत मान दिखाता है, लेकिन गणना मिलीमीटर में होती है। यह चयनकर्ता केवल चौड़ाई चुनता है: टायर और रिम के बीड-सीट व्यास भी मेल खाने चाहिए। समान चौड़ाई होने से अलग व्यास वाले आकार परस्पर उपयोग योग्य नहीं होते।</p>",
      },
      {
        id: 'tire-rim-width-faq-130',
        question: "रिम की अंदरूनी और बाहरी चौड़ाई में क्या अंतर है, और हर दीवार लगभग 3 mm क्यों मानी जाती है?",
        answer: "<p>अंदरूनी चौड़ाई रिम की भीतरी सतहों के बीच की दूरी है और बाहरी चौड़ाई बाहरी सतहों के बीच की दूरी। यह पेज रिम की हर दीवार लगभग 3 mm मानता है, इसलिए अनुमानित बाहरी चौड़ाई = अंदरूनी चौड़ाई + 6 mm। 19 mm अंदरूनी चौड़ाई से लगभग 25 mm बाहरी चौड़ाई मिलती है। यह संकीर्ण टायर के वायुगतिकीय मिलान को समझाने का अनुमान है; असली दीवार मोटाई और बाहरी चौड़ाई के लिए रिम विनिर्देश देखें या मापें।</p>",
      },
      {
        id: 'tire-rim-width-faq-140',
        question: "क्या मुझे सामान्य मानक फिटमेंट रेंज या सर्वोत्तम चौड़ाई का उपयोग करना चाहिए?",
        answer: "<p>पहले सामान्य फिटमेंट रेंज और मानक कार्ड देखें कि संयोजन दिखाई गई ISO चौड़ाई सीमा में है या नहीं। फिर इस पेज की सुझाई गई एक सर्वोत्तम चौड़ाई देखें। मानक सीमा संभावित नाममात्र आकार संयोजन बताती है, हर आकार में समान सहारा या आकार नहीं। सर्वोत्तम मान की सीमा से तुलना करें और सटीक उत्पाद की आवश्यकताएँ भी जाँचें; चौड़ाई तालिका अकेले यह गारंटी नहीं देती कि टायर रिम पर बना रहेगा।</p>",
      },
      {
        id: 'tire-rim-width-faq-150',
        question: "30C तक के टायरों के लिए 105% वायुगतिकीय मिलान कैसे काम करता है?",
        answer: "<p>यह पेज 105% केवल 30C तक और 30C सहित के टायरों पर लागू करता है। रिम ज्ञात हो तो लक्ष्य टायर चौड़ाई = अनुमानित रिम बाहरी चौड़ाई × 1.05। टायर ज्ञात हो तो लक्ष्य रिम बाहरी चौड़ाई = टायर चौड़ाई ÷ 1.05; लक्ष्य अंदरूनी चौड़ाई पाने के लिए दोनों दीवारें घटाएँ। परिणाम निकटतम पूर्णांक आकार चुनता है और दर्ज टायर चौड़ाई नहीं बदलता। यह वायुगतिकीय तरीका सामान्य ISO फिटमेंट रेंज से अलग दिखाया जाता है।</p>",
      },
      {
        id: 'tire-rim-width-faq-160',
        question: "30C से चौड़े टायरों की सिफारिश कैसे होती है और कभी सर्वोत्तम मान क्यों उपलब्ध नहीं होता?",
        answer: "<p>30C से चौड़े टायरों पर 1.05 गुणक लागू नहीं होता। आकार अपने-आप gravel, mountain, Plus या fat/snow मिलान मार्ग चुनता है और उस उपयोग के उपलब्ध चौड़ाई डेटा से एक सुझाव निकालता है। यदि डेटा एक ही सुझाव के लिए पर्याप्त न हो, तो सामान्य सीमा दिखाई देती रहती है और सर्वोत्तम मान उपलब्ध नहीं होता। सीमा का कोई मनमाना अंक सर्वोत्तम नहीं बताया जाता; सुझाव न होना अपने-आप में यह नहीं बताता कि टायर लगाया नहीं जा सकता।</p>",
      },
      {
        id: 'tire-rim-width-faq-170',
        question: "Hooked या hookless कैसे चुनूँ, और क्या ट्यूब लगाने से रिम सिस्टम बदलता है?",
        answer: "<p>रिम की वास्तविक बनावट चुनें: HOOKED में बीड हुक होते हैं और HOOKLESS में नहीं। रिम सिस्टम के पास प्रश्न चिह्न बटन अंतर समझाने वाली छवियाँ खोलता है। ट्यूब लगाने से रिम की बनावट नहीं बदलती और hookless के लिए अस्वीकृत टायर स्वीकृत नहीं हो जाता। चौड़ाई के अलावा यह भी जाँचें कि सटीक टायर मॉडल उस सिस्टम के लिए अनुमोदित है।</p>",
      },
      {
        id: 'tire-rim-width-faq-180',
        question: "DT Swiss और Schwalbe की तालिकाएँ गणना के परिणामों से अलग क्यों हैं?",
        answer: "<p>ये टैब हर स्रोत द्वारा प्रकाशित चौड़ाई संयोजन उनके दायरे और संदर्भ सहित दिखाते हैं। बड़ी सीमा संभावित संयोजन बताती है, हर आकार का सर्वोत्तम मान नहीं। गणना टैब सामान्य सीमा और एक सर्वोत्तम मान मौजूदा गणना परिणामों से लेता है; यह दिखाए गए संदर्भ तालिकाओं से दोबारा गणना नहीं करता। संदर्भ टैब बदलने से सिफारिश नहीं बदलती।</p>",
      },
      {
        id: 'tire-rim-width-faq-190',
        question: "सिमुलेशन टैब में मिलान आरेख किस काम आता है?",
        answer: "<p>सिमुलेशन चुनी हुई रिम अंदरूनी चौड़ाई, टायर चौड़ाई और रिम सिस्टम का अनुप्रस्थ काट तथा फिटमेंट स्थिति दिखाता है। अलग संयोजन आजमाकर टायर का आकार, पार्श्व सहारा और बेमेल देखें। आरेख चुने हुए आकार बनाए रखता है, उन्हें सुझाव से नहीं बदलता। सर्वोत्तम चौड़ाई और सामान्य सीमा के लिए गणना टैब देखें। सिमुलेशन केवल उदाहरण है और सटीक उत्पाद जाँच का विकल्प नहीं है।</p>",
      },
    ],
  },
  id: {
    pageId: 'guides-tireguides-tire-rim-width-compatibility',
    routePath: '/tools/tire-rim-width-compatibility-engine',
    title: "FAQ pemilihan lebar ban dan pelek",
    subtitle: "Pertanyaan tentang ukuran, rentang normal, lebar terbaik, dan simulasi",
    items: [
      {
        id: 'tire-rim-width-faq-80',
        question: "Dapatkah saya memasang ban 28 mm pada pelek hookless dengan lebar internal 25 mm?",
        answer: "<p>Tabel lebar ETRTO Schwalbe 05/2024 yang ditampilkan di halaman ini mencantumkan ban 28 mm untuk pelek internal 16–23 mm, jadi kombinasi ban 28 mm dan pelek 25 mm berada di luar rentang tersebut. Kolom 25 mm dimulai dari lebar ban 29 mm. Referensi ini tidak menyetujui semua model; sebelum memasang, periksa persyaratan hookless dari produsen ban dan pelek yang tepat.</p>",
      },
      {
        id: 'tire-rim-width-faq-90',
        question: "Berapa lebar internal pelek terbaik untuk ban road 28C di kalkulator ini?",
        answer: "<p>Kalkulator saat ini memilih lebar internal 21 mm untuk ban 28C. Dengan perkiraan 3 mm pada tiap dinding pelek, lebarnya setara dengan sekitar 27 mm eksternal; lebar ban yang dimasukkan tetap 28 mm. Rentang normal ISO 15–23 mm ditampilkan terpisah. Nilai ini adalah rekomendasi halaman, bukan nilai optimal universal dari ISO atau persetujuan untuk semua produk.</p>",
      },
      {
        id: 'tire-rim-width-faq-100',
        question: "Seberapa besar lebar internal pelek memengaruhi lebar ban sebenarnya?",
        answer: "<p>Perubahan lebar internal dapat mengubah lebar terukur dari ban yang sama, tetapi tidak ada aturan universal bahwa setiap tambahan 1 mm lebar internal menambah 0,4 mm lebar ban. Konstruksi ban dan pelek ukur yang digunakan produsen memengaruhi hasil. Kalkulator mempertahankan lebar ban yang dipilih dan tidak otomatis memperbesar 28C atau 35C. Untuk memastikan jarak aktual atau dimensi aerodinamis, gunakan data ukuran produk atau ukur ban setelah terpasang.</p>",
      },
      {
        id: 'tire-rim-width-faq-110',
        question: "Bagaimana memilih ukuran jika saya hanya mengetahui lebar ban atau lebar internal pelek?",
        answer: "<p>Jika mengetahui bannya, pilih lebar ban dan sistem pelek untuk melihat lebar internal pelek yang direkomendasikan serta rentang kecocokan normal standar. Jika mengetahui peleknya, pilih ban berdasarkan lebar internal lalu masukkan lebar dan sistem tersebut. Aplikasi ditentukan otomatis berdasarkan ukuran.</p>",
      },
      {
        id: 'tire-rim-width-faq-120',
        question: "Apa arti 25C, 35C, dan ukuran inci pada pemilih lebar?",
        answer: "<p>Halaman ini menggunakan 25C sebagai lebar ban 25 mm dan 35C sebagai 35 mm, tanpa memperbesar lebar yang dipilih. Pemilih menampilkan padanan milimeter dan inci, tetapi perhitungan memakai milimeter. Pemilih ini hanya menentukan lebar: diameter bead-seat ban dan pelek juga harus cocok. Lebar yang sama tidak membuat diameter berbeda dapat saling ditukar.</p>",
      },
      {
        id: 'tire-rim-width-faq-130',
        question: "Apa perbedaan lebar internal dan eksternal pelek, dan mengapa tiap dinding diperkirakan sekitar 3 mm?",
        answer: "<p>Lebar internal adalah jarak antara sisi dalam pelek, sedangkan lebar eksternal adalah jarak antara sisi luarnya. Halaman ini memperkirakan tiap dinding sekitar 3 mm, sehingga lebar eksternal perkiraan = lebar internal + 6 mm. Lebar internal 19 mm berarti sekitar 25 mm eksternal. Ini perkiraan untuk menjelaskan pencocokan aerodinamis ban sempit; gunakan spesifikasi atau pengukuran pelek untuk mengetahui ketebalan dinding dan lebar eksternal sebenarnya.</p>",
      },
      {
        id: 'tire-rim-width-faq-140',
        question: "Sebaiknya gunakan rentang kecocokan normal standar atau lebar terbaik?",
        answer: "<p>Periksa dahulu rentang pemasangan normal dan kartu standar untuk memastikan pasangan masuk dalam rentang lebar ISO yang ditampilkan. Setelah itu lihat satu lebar terbaik yang direkomendasikan halaman ini. Rentang standar menjelaskan kombinasi ukuran nominal yang mungkin, bukan dukungan atau bentuk yang sama pada semua ukuran. Bandingkan nilai terbaik dengan rentang tersebut dan periksa persyaratan produk yang tepat; tabel lebar saja tidak menjamin ban akan tetap duduk pada pelek.</p>",
      },
      {
        id: 'tire-rim-width-faq-150',
        question: "Bagaimana pencocokan aerodinamis 105% bekerja untuk ban hingga 30C?",
        answer: "<p>Halaman ini menerapkan 105% hanya pada ban hingga dan termasuk 30C. Jika pelek diketahui: lebar ban target = lebar eksternal pelek perkiraan × 1,05. Jika ban diketahui: lebar eksternal pelek target = lebar ban ÷ 1,05; kurangi kedua dinding untuk memperoleh lebar internal target. Hasilnya memilih ukuran bilangan bulat terdekat dan tidak mengubah lebar ban yang dimasukkan. Metode aerodinamis ini ditampilkan terpisah dari rentang normal ISO.</p>",
      },
      {
        id: 'tire-rim-width-faq-160',
        question: "Bagaimana rekomendasi ban di atas 30C dibuat dan mengapa nilai terbaik kadang tidak tersedia?",
        answer: "<p>Ban di atas 30C tidak memakai faktor 1,05. Ukurannya otomatis memilih jalur gravel, mountain, Plus, atau fat/salju, yang menggunakan informasi kecocokan lebar yang tersedia untuk aplikasi tersebut. Jika informasi tidak mendukung satu rekomendasi, rentang normal tetap terlihat dan nilai terbaik tidak tersedia. Angka sembarang dari rentang tidak disajikan sebagai yang terbaik; rekomendasi yang tidak tersedia tidak dengan sendirinya berarti ban tidak dapat dipasang.</p>",
      },
      {
        id: 'tire-rim-width-faq-170',
        question: "Bagaimana memilih hooked atau hookless, dan apakah menambahkan ban dalam mengubah sistem pelek?",
        answer: "<p>Pilih struktur pelek yang sebenarnya: HOOKED memiliki kait bead, sedangkan HOOKLESS tidak. Tombol tanda tanya di samping sistem pelek membuka gambar penjelasan. Ban dalam tidak mengubah struktur pelek dan tidak membuat ban yang belum disetujui menjadi cocok untuk pelek hookless. Selain memeriksa lebar, pastikan model ban yang tepat disetujui untuk sistem tersebut.</p>",
      },
      {
        id: 'tire-rim-width-faq-180',
        question: "Mengapa tabel DT Swiss dan Schwalbe dipisahkan dari hasil perhitungan?",
        answer: "<p>Tab ini menampilkan kombinasi lebar yang diterbitkan setiap sumber sesuai cakupan dan konteksnya. Rentang yang luas menjelaskan kombinasi yang mungkin, bukan nilai optimal untuk setiap ukuran. Tab perhitungan mengambil rentang normal dan satu nilai terbaik dari hasil kalkulasi yang ada; tab ini tidak menghitung ulang dari tabel referensi. Berpindah tab referensi tidak mengubah rekomendasi.</p>",
      },
      {
        id: 'tire-rim-width-faq-190',
        question: "Untuk apa diagram pasangan pada tab simulasi?",
        answer: "<p>Simulasi menunjukkan penampang dan kondisi kecocokan untuk lebar internal pelek, lebar ban, dan sistem pelek yang dipilih. Coba pasangan berbeda untuk melihat bentuk ban, dukungan lateral, dan ketidakcocokan. Diagram mempertahankan ukuran pilihan Anda dan tidak menggantinya dengan rekomendasi. Gunakan tab perhitungan untuk melihat satu lebar terbaik dan rentang normal. Simulasi hanya ilustrasi dan tidak menggantikan pemeriksaan produk yang tepat.</p>",
      },
    ],
  },
  it: {
    pageId: 'guides-tireguides-tire-rim-width-compatibility',
    routePath: '/tools/tire-rim-width-compatibility-engine',
    title: "FAQ sulla scelta della larghezza di pneumatici e cerchi",
    subtitle: "Domande su misure, intervalli normali, larghezze ottimali e simulazione",
    items: [
      {
        id: 'tire-rim-width-faq-80',
        question: "Posso montare un pneumatico da 28 mm su un cerchio hookless con larghezza interna di 25 mm?",
        answer: "<p>La tabella ETRTO Schwalbe 05/2024 mostrata qui associa i pneumatici da 28 mm ai cerchi con larghezza interna di 16–23 mm, quindi 28 mm su 25 mm è fuori intervallo. Nella colonna da 25 mm la larghezza del pneumatico parte da 29 mm. Questa tabella non approva ogni modello: prima del montaggio verifica i requisiti hookless dei produttori del pneumatico e del cerchio esatti.</p>",
      },
      {
        id: 'tire-rim-width-faq-90',
        question: "Qual è la larghezza interna ottimale per pneumatici da strada 28C in questo calcolatore?",
        answer: "<p>Il calcolatore attuale seleziona 21 mm interni per un pneumatico 28C. Con la stima visualizzata di 3 mm per parete, corrispondono a circa 27 mm esterni; la larghezza inserita del pneumatico resta 28 mm. L’intervallo ISO normale è mostrato separatamente come 15–23 mm. Il valore è la raccomandazione di questa pagina, non un ottimo universale ISO né un’approvazione per ogni prodotto.</p>",
      },
      {
        id: 'tire-rim-width-faq-100',
        question: "Quanto influisce la larghezza interna del cerchio sulla larghezza effettiva del pneumatico?",
        answer: "<p>Una variazione della larghezza interna può modificare la larghezza misurata dello stesso pneumatico, ma non esiste una regola universale di 0,4 mm in più per ogni millimetro di larghezza interna. Influiscono la costruzione del pneumatico e il cerchio di misurazione del produttore. Questo calcolatore mantiene invariata la larghezza selezionata e non trasforma automaticamente 28C o 35C in una misura più larga. Per il passaggio reale o le dimensioni aerodinamiche, consulta le misure del prodotto o misura il pneumatico montato.</p>",
      },
      {
        id: 'tire-rim-width-faq-110',
        question: "Come scelgo una misura se conosco solo la larghezza del pneumatico o quella interna del cerchio?",
        answer: "<p>Se conosci il pneumatico, seleziona la sua larghezza e il sistema del cerchio per vedere la larghezza interna consigliata e l’intervallo normale standard. Se conosci il cerchio, scegli il pneumatico in base alla larghezza interna e inserisci larghezza e sistema. L’applicazione viene identificata automaticamente in base alla misura.</p>",
      },
      {
        id: 'tire-rim-width-faq-120',
        question: "Che cosa significano 25C, 35C e le misure in pollici nel selettore di larghezza?",
        answer: "<p>Questa pagina considera 25C come una larghezza di 25 mm e 35C come 35 mm, senza aumentare la larghezza selezionata. Il selettore mostra le equivalenze in millimetri e pollici, ma i calcoli usano i millimetri. Il selettore riguarda solo la larghezza: devono corrispondere anche i diametri di calettamento del pneumatico e del cerchio. La stessa larghezza non rende intercambiabili diametri diversi.</p>",
      },
      {
        id: 'tire-rim-width-faq-130',
        question: "Qual è la differenza tra larghezza interna ed esterna del cerchio e perché si stimano circa 3 mm per parete?",
        answer: "<p>La larghezza interna è la distanza tra le facce interne del cerchio, quella esterna tra le facce esterne. Questa pagina stima circa 3 mm per ciascuna parete: larghezza esterna stimata = larghezza interna + 6 mm. Un cerchio interno da 19 mm corrisponde quindi a circa 25 mm esterni. È una stima per spiegare l’abbinamento aerodinamico con pneumatici stretti; per spessore e larghezza reali, usa le specifiche o misura il cerchio.</p>",
      },
      {
        id: 'tire-rim-width-faq-140',
        question: "Devo usare l’intervallo normale standard o la larghezza ottimale?",
        answer: "<p>Controlla prima l’intervallo di montaggio normale e la scheda delle norme per verificare che l’abbinamento rientri nell’intervallo ISO mostrato. Poi consulta l’unica larghezza ottimale consigliata da questa pagina. Un intervallo standard descrive possibili combinazioni nominali, non garantisce lo stesso sostegno o profilo a ogni misura. Confronta anche il valore ottimale con l’intervallo e verifica i requisiti del prodotto esatto; una tabella delle larghezze non garantisce da sola che il pneumatico resti in sede.</p>",
      },
      {
        id: 'tire-rim-width-faq-150',
        question: "Come funziona l’abbinamento aerodinamico al 105% per pneumatici fino a 30C?",
        answer: "<p>Questa pagina applica il 105% solo ai pneumatici fino a 30C compreso. Se conosci il cerchio: larghezza obiettivo del pneumatico = larghezza esterna stimata del cerchio × 1,05. Se conosci il pneumatico: larghezza esterna obiettivo del cerchio = larghezza del pneumatico ÷ 1,05; sottrai entrambe le pareti per ottenere la larghezza interna obiettivo. Il risultato seleziona la misura intera più vicina senza modificare la larghezza inserita. Questo metodo aerodinamico è mostrato separatamente dall’intervallo ISO normale.</p>",
      },
      {
        id: 'tire-rim-width-faq-160',
        question: "Come vengono consigliati i pneumatici oltre 30C e perché a volte manca un valore ottimale?",
        answer: "<p>I pneumatici oltre 30C non usano il fattore 1,05. La misura seleziona automaticamente il percorso gravel, mountain, Plus o fat/neve, che usa le informazioni di compatibilità disponibili per quell’applicazione per proporre una misura. Se i dati non supportano una raccomandazione unica, l’intervallo normale resta visibile e il valore ottimale non è disponibile. Non si indica come ottimale un numero arbitrario dell’intervallo; l’assenza di una raccomandazione non significa di per sé che il montaggio sia impossibile.</p>",
      },
      {
        id: 'tire-rim-width-faq-170',
        question: "Come scelgo tra cerchio hooked e hookless? Una camera d’aria cambia il sistema del cerchio?",
        answer: "<p>Seleziona la struttura effettiva del cerchio: HOOKED ha i ganci per il tallone, HOOKLESS ne è privo. Il pulsante con il punto interrogativo accanto al sistema mostra immagini esplicative. Aggiungere una camera non cambia la struttura né rende adatto a un cerchio hookless un pneumatico non approvato. Oltre alle larghezze, verifica che il modello esatto sia approvato per quel sistema.</p>",
      },
      {
        id: 'tire-rim-width-faq-180',
        question: "Perché le tabelle DT Swiss e Schwalbe sono separate dai risultati del calcolo?",
        answer: "<p>Queste schede mostrano le combinazioni di larghezza pubblicate da ciascuna fonte, con il relativo ambito e contesto. Un intervallo ampio descrive combinazioni possibili, non un valore ottimale per ogni misura. La scheda di calcolo ricava l’intervallo normale e l’unico valore ottimale dai risultati di calcolo esistenti, senza ricalcolarli dalle tabelle di riferimento. Cambiare scheda di riferimento non modifica la raccomandazione.</p>",
      },
      {
        id: 'tire-rim-width-faq-190',
        question: "A cosa serve il diagramma di abbinamento nella scheda di simulazione?",
        answer: "<p>La simulazione mostra la sezione e lo stato di montaggio per larghezza interna del cerchio, larghezza del pneumatico e sistema selezionati. Prova diversi abbinamenti per osservare forma del pneumatico, sostegno laterale e incompatibilità. Il diagramma mantiene le misure scelte invece di sostituirle con una raccomandazione. Usa la scheda di calcolo per la larghezza ottimale e l’intervallo normale. La simulazione è illustrativa e non sostituisce la verifica dei prodotti esatti.</p>",
      },
    ],
  },
  ja: {
    pageId: 'guides-tireguides-tire-rim-width-compatibility',
    routePath: '/tools/tire-rim-width-compatibility-engine',
    title: "タイヤとリムの幅選択に関するよくある質問",
    subtitle: "サイズ、標準範囲、最適幅、シミュレーションについて",
    items: [
      {
        id: 'tire-rim-width-faq-80',
        question: "内幅25 mmのフックレスリムに幅28 mmのタイヤを装着できますか？",
        answer: "<p>このページに表示されるSchwalbe 05/2024 ETRTO幅表では、幅28 mmのタイヤは内幅16～23 mmのリムに対応します。そのため28 mmタイヤと25 mm内幅の組み合わせは表の範囲外です。内幅25 mmの列はタイヤ幅29 mmから始まります。この参考表はすべてのモデルを承認するものではありません。装着前に該当タイヤとリムのメーカーが定めるフックレス要件を確認してください。</p>",
      },
      {
        id: 'tire-rim-width-faq-90',
        question: "この計算機では28Cロードタイヤに最適なリム内幅はいくつですか？",
        answer: "<p>現在の計算機は28Cタイヤに内幅21 mmを選びます。リム壁を片側3 mmとする表示上の推定では外幅約27 mmに相当し、入力したタイヤ幅は28 mmのままです。ISO通常幅範囲の15～23 mmは別に表示されます。この値は本ページの推奨であり、ISOが定める普遍的な最適値でも、すべての製品への承認でもありません。</p>",
      },
      {
        id: 'tire-rim-width-faq-100',
        question: "リム内幅はタイヤの実測幅にどれくらい影響しますか？",
        answer: "<p>リム内幅を変えると同じタイヤの実測幅が変化することがありますが、内幅が1 mm増えるごとにタイヤ幅が0.4 mm増えるという普遍的な規則はありません。タイヤの構造やメーカーが測定に使うリムが結果に影響します。この計算機は選択したタイヤ幅を保ち、28Cや35Cを自動的に広い幅へ変更しません。実際のクリアランスや空力寸法が重要な場合は、製品の測定値を確認するか装着後に測定してください。</p>",
      },
      {
        id: 'tire-rim-width-faq-110',
        question: "タイヤ幅またはリム内幅だけが分かっている場合、サイズをどう選べばよいですか？",
        answer: "<p>タイヤが分かっている場合は、その幅とリムシステムを選ぶと、推奨リム内幅と標準適合範囲が表示されます。リムが分かっている場合は、リム内幅からタイヤを選ぶ方法に切り替え、内幅とシステムを選択してください。用途はサイズに応じて自動判定されます。</p>",
      },
      {
        id: 'tire-rim-width-faq-120',
        question: "幅選択ツールで25C、35C、インチ表記は何を意味しますか？",
        answer: "<p>このページでは25Cを幅25 mm、35Cを幅35 mmとして扱い、選択した幅を増やしません。ミリとインチの換算値を併記しますが、計算はミリで行います。このツールが選ぶのは幅だけです。タイヤとリムのビードシート径も一致する必要があり、幅が同じでも直径が異なるものは互換ではありません。</p>",
      },
      {
        id: 'tire-rim-width-faq-130',
        question: "リム内幅と外幅はどう違いますか？ なぜリム壁を片側約3 mmと見積もるのですか？",
        answer: "<p>内幅はリム内側の面と面の距離、外幅は外側の面と面の距離です。このページではリム壁を片側約3 mmと見積もるため、推定外幅 = 内幅 + 6 mm です。内幅19 mmなら外幅は約25 mmになります。これは細いタイヤの空力的な組み合わせを説明するための推定です。実際の壁厚と外幅はリムの仕様または実測値で確認してください。</p>",
      },
      {
        id: 'tire-rim-width-faq-140',
        question: "標準適合範囲と最適幅のどちらを使えばよいですか？",
        answer: "<p>まず通常適合範囲と規格カードを見て、その組み合わせが表示されたISO幅の範囲内か確認します。次に、このページが推奨する単一の最適幅を確認してください。標準範囲は公称サイズの組み合わせを示すもので、どのサイズでも同じ支持力や形状になるという意味ではありません。最適値も範囲と照らし、具体的な製品要件を確認してください。幅の表だけではタイヤが外れないことを保証できません。</p>",
      },
      {
        id: 'tire-rim-width-faq-150',
        question: "30C以下のタイヤに対する105%の空力マッチングはどのように計算しますか？",
        answer: "<p>このページでは30C以下（30Cを含む）のタイヤだけに105%を適用します。リムが既知の場合、目標タイヤ幅 = 推定リム外幅 × 1.05 です。タイヤが既知の場合、目標リム外幅 = タイヤ幅 ÷ 1.05 とし、リム壁の両側分を引いて目標内幅を求めます。最も近い整数サイズを選び、入力したタイヤ幅は変更しません。この空力選定はISO通常適合範囲とは別に表示されます。</p>",
      },
      {
        id: 'tire-rim-width-faq-160',
        question: "30Cを超えるタイヤはどう推奨されますか？ 最適値が表示されない場合があるのはなぜですか？",
        answer: "<p>30Cを超えるタイヤには1.05の係数を使いません。サイズに応じてGravel、Mountain、Plus、Fat/Snowの判定経路を自動選択し、その用途で利用できる幅の適合情報から推奨値を選びます。単一の推奨を出せる情報がない場合は通常適合範囲を表示したまま、最適値は表示しません。範囲内の任意の数値を最適とはしません。推奨値がないことだけで装着不能とは判断できません。</p>",
      },
      {
        id: 'tire-rim-width-faq-170',
        question: "フック付きとフックレスはどう選びますか？ チューブを入れるとリムシステムは変わりますか？",
        answer: "<p>実際のリム構造を選んでください。HOOKEDにはビードフックがあり、HOOKLESSにはありません。リムシステム横の「？」ボタンで違いを画像で確認できます。チューブを入れてもリム構造は変わらず、フックレス未承認のタイヤが使えるようにもなりません。幅だけでなく、正確なタイヤモデルがそのリムシステムで承認されているか確認してください。</p>",
      },
      {
        id: 'tire-rim-width-faq-180',
        question: "DT SwissとSchwalbeの表が計算結果と分かれているのはなぜですか？",
        answer: "<p>各タブは、それぞれの出典が公表する幅の組み合わせを適用範囲と文脈とともに表示します。広い範囲は可能な組み合わせを示し、各サイズでの最適値を示すものではありません。計算タブの通常範囲と単一の最適値は既存の計算結果に基づき、表示中の参考表から再計算しません。参考タブを切り替えても推奨は変わりません。</p>",
      },
      {
        id: 'tire-rim-width-faq-190',
        question: "シミュレーションタブの組み合わせ図は何に使いますか？",
        answer: "<p>選択したリム内幅、タイヤ幅、リムシステムでの断面と適合状態を表示します。異なる組み合わせを試し、タイヤ形状、横方向の支持、不適合を確認できます。図は選択したサイズを保持し、推奨値に置き換えません。単一の最適幅と標準範囲は計算タブで確認してください。図は説明用であり、具体的な製品の確認に代わるものではありません。</p>",
      },
    ],
  },
  ko: {
    pageId: 'guides-tireguides-tire-rim-width-compatibility',
    routePath: '/tools/tire-rim-width-compatibility-engine',
    title: "타이어 및 림 폭 선택 FAQ",
    subtitle: "크기, 표준 장착 범위, 최적 폭과 시뮬레이션에 관한 질문",
    items: [
      {
        id: 'tire-rim-width-faq-80',
        question: "내폭 25 mm 후크리스 림에 28 mm 타이어를 장착할 수 있나요?",
        answer: "<p>이 페이지에 표시된 Schwalbe 05/2024 ETRTO 폭 표는 28 mm 타이어를 내폭 16–23 mm 림에 배정하므로 28 mm 타이어와 25 mm 림 조합은 표 범위를 벗어납니다. 25 mm 열은 29 mm 타이어 폭부터 시작합니다. 이 참고 자료가 모든 모델을 승인하는 것은 아닙니다. 장착 전에 정확한 타이어와 림 제조사의 후크리스 호환 요구 사항을 확인하세요.</p>",
      },
      {
        id: 'tire-rim-width-faq-90',
        question: "이 계산기에서 28C 로드 타이어에 가장 적합한 림 내폭은 얼마인가요?",
        answer: "<p>현재 계산기는 28C 타이어에 내폭 21 mm를 선택합니다. 림 벽을 한쪽당 3 mm로 보는 추정치에서는 외폭 약 27 mm에 해당하며, 입력한 타이어 폭은 28 mm로 유지됩니다. ISO 정상 폭 범위 15–23 mm는 별도로 표시됩니다. 선택값은 이 페이지의 권장치이지 ISO가 정한 보편적인 최적값이나 모든 제품에 대한 승인값은 아닙니다.</p>",
      },
      {
        id: 'tire-rim-width-faq-100',
        question: "림 내폭은 실제 타이어 폭에 얼마나 영향을 주나요?",
        answer: "<p>림 내폭을 바꾸면 같은 타이어의 실측 폭이 달라질 수 있지만, 내폭이 1 mm 늘 때마다 폭이 0.4 mm 늘어난다는 보편적 규칙은 없습니다. 타이어 구조와 제조사가 측정에 사용한 림이 결과에 영향을 줍니다. 이 계산기는 선택한 타이어 폭을 유지하며 28C나 35C를 자동으로 더 넓게 바꾸지 않습니다. 실제 간격이나 공기역학 치수가 중요하면 제품 측정값을 보거나 장착된 타이어를 측정하세요.</p>",
      },
      {
        id: 'tire-rim-width-faq-110',
        question: "타이어 폭이나 림 내폭만 알고 있을 때 크기를 어떻게 선택하나요?",
        answer: "<p>타이어를 알고 있다면 타이어 폭과 림 시스템을 선택해 권장 림 내폭과 표준 정상 장착 범위를 확인하세요. 림을 알고 있다면 림 내폭 기준으로 타이어를 선택하고 내폭과 림 시스템을 입력하세요. 용도는 크기에 따라 자동으로 판단됩니다.</p>",
      },
      {
        id: 'tire-rim-width-faq-120',
        question: "폭 선택기에서 25C, 35C와 인치 표기는 무엇을 뜻하나요?",
        answer: "<p>이 페이지에서는 25C를 25 mm 폭, 35C를 35 mm 폭으로 계산하며 선택한 폭을 더 크게 바꾸지 않습니다. 선택기는 mm와 인치 환산값을 함께 보여 주지만 계산은 mm로 합니다. 이 선택기는 폭만 다룹니다. 타이어와 림의 비드 시트 직경도 일치해야 하며, 폭이 같아도 직경이 다르면 호환되지 않습니다.</p>",
      },
      {
        id: 'tire-rim-width-faq-130',
        question: "림 내폭과 외폭은 어떻게 다르며 림 벽을 한쪽당 약 3 mm로 보는 이유는 무엇인가요?",
        answer: "<p>내폭은 림 안쪽 면 사이의 거리이고 외폭은 바깥쪽 면 사이의 거리입니다. 이 페이지는 림 벽을 한쪽당 약 3 mm로 추정하므로 추정 외폭 = 내폭 + 6 mm입니다. 내폭 19 mm는 외폭 약 25 mm에 해당합니다. 이 값은 좁은 타이어의 공기역학적 조합을 설명하는 추정치입니다. 실제 벽 두께와 외폭은 림 사양이나 실측값을 사용하세요.</p>",
      },
      {
        id: 'tire-rim-width-faq-140',
        question: "표준 정상 장착 범위와 최적 폭 중 무엇을 사용해야 하나요?",
        answer: "<p>먼저 정상 장착 범위와 표준 참고 카드를 확인해 조합이 표시된 ISO 폭 범위 안에 있는지 보세요. 그런 다음 이 페이지가 권장하는 단일 최적 폭을 확인하세요. 표준 범위는 가능한 공칭 크기 조합을 나타내며 모든 크기에서 지지력이나 형상이 같다는 뜻은 아닙니다. 최적값도 정상 범위와 비교하고 정확한 제품 요구 사항을 확인하세요. 폭 표만으로 타이어가 림에 계속 안착한다고 보장할 수 없습니다.</p>",
      },
      {
        id: 'tire-rim-width-faq-150',
        question: "30C 이하 타이어의 105% 공기역학 매칭은 어떻게 계산하나요?",
        answer: "<p>이 페이지는 30C를 포함해 30C 이하 타이어에만 105%를 적용합니다. 림을 알고 있다면 목표 타이어 폭 = 추정 림 외폭 × 1.05입니다. 타이어를 알고 있다면 목표 림 외폭 = 타이어 폭 ÷ 1.05이며, 림 벽 양쪽 두께를 빼 목표 내폭을 구합니다. 가장 가까운 정수 크기를 선택하고 입력한 타이어 폭은 바꾸지 않습니다. 이 공기역학 선택은 ISO 정상 장착 범위와 별도로 표시됩니다.</p>",
      },
      {
        id: 'tire-rim-width-faq-160',
        question: "30C보다 넓은 타이어는 어떻게 추천하며 최적값이 표시되지 않는 경우는 왜 있나요?",
        answer: "<p>30C보다 넓은 타이어에는 1.05 계수를 사용하지 않습니다. 크기에 따라 그래블, 산악, Plus 또는 팻/스노우 매칭 경로가 자동 선택되고, 해당 용도에 사용할 수 있는 폭 적합 정보로 추천값을 정합니다. 정보가 단일 추천을 뒷받침하지 못하면 정상 범위는 계속 표시되고 최적값은 제공되지 않습니다. 범위 안의 임의 값이 최적값으로 제시되지는 않으며, 추천값이 없다고 해서 장착이 불가능하다는 뜻은 아닙니다.</p>",
      },
      {
        id: 'tire-rim-width-faq-170',
        question: "후크드와 후크리스는 어떻게 선택하나요? 튜브를 넣으면 림 시스템이 바뀌나요?",
        answer: "<p>실제 림 구조를 선택하세요. HOOKED에는 비드 후크가 있고 HOOKLESS에는 없습니다. 림 시스템 옆 물음표 버튼에서 구조 이미지를 볼 수 있습니다. 튜브를 넣어도 림 구조는 바뀌지 않으며 후크리스 미승인 타이어가 적합해지는 것도 아닙니다. 폭과 함께 정확한 타이어 모델이 해당 림 시스템에 승인되었는지 확인하세요.</p>",
      },
      {
        id: 'tire-rim-width-faq-180',
        question: "DT Swiss 및 Schwalbe 표가 계산 결과와 분리된 이유는 무엇인가요?",
        answer: "<p>각 탭은 출처별로 공개된 폭 조합을 범위와 맥락에 따라 보여 줍니다. 넓은 범위는 가능한 조합이지 모든 크기의 최적값이 아닙니다. 계산 탭의 정상 범위와 단일 최적값은 기존 계산 결과에서 가져오며, 표시된 참고 표로 다시 계산하지 않습니다. 참고 탭을 바꿔도 추천은 바뀌지 않습니다.</p>",
      },
      {
        id: 'tire-rim-width-faq-190',
        question: "시뮬레이션 탭의 조합 그림은 어떤 용도인가요?",
        answer: "<p>시뮬레이션은 선택한 림 내폭, 타이어 폭, 림 시스템의 단면과 장착 상태를 보여 줍니다. 조합을 바꾸며 타이어 형상, 측면 지지와 불일치를 살펴볼 수 있습니다. 그림은 선택한 크기를 유지하며 추천값으로 바꾸지 않습니다. 단일 최적 폭과 정상 범위는 계산 탭에서 확인하세요. 시뮬레이션은 설명용이며 정확한 제품 확인을 대신하지 않습니다.</p>",
      },
    ],
  },
  ms: {
    pageId: 'guides-tireguides-tire-rim-width-compatibility',
    routePath: '/tools/tire-rim-width-compatibility-engine',
    title: "Soalan lazim pemilihan lebar tayar dan rim",
    subtitle: "Soalan tentang saiz, julat normal, lebar terbaik dan simulasi",
    items: [
      {
        id: 'tire-rim-width-faq-80',
        question: "Bolehkah saya memasang tayar 28 mm pada rim hookless dengan lebar dalaman 25 mm?",
        answer: "<p>Jadual lebar ETRTO Schwalbe 05/2024 yang dipaparkan di sini menyenaraikan tayar 28 mm untuk rim dalaman 16–23 mm, jadi gabungan 28 mm pada 25 mm berada di luar julat itu. Dalam lajur 25 mm, lebar tayar bermula pada 29 mm. Rujukan ini tidak meluluskan semua model; sebelum memasang, semak keperluan hookless pengeluar bagi tayar dan rim yang tepat.</p>",
      },
      {
        id: 'tire-rim-width-faq-90',
        question: "Apakah lebar dalaman rim terbaik untuk tayar jalan raya 28C dalam kalkulator ini?",
        answer: "<p>Kalkulator semasa memilih lebar dalaman 21 mm untuk tayar 28C. Dengan anggaran 3 mm bagi setiap dinding rim, nilainya bersamaan kira-kira 27 mm luaran; lebar tayar yang dimasukkan kekal 28 mm. Julat lebar normal ISO 15–23 mm dipaparkan secara berasingan. Nilai ini ialah cadangan halaman, bukannya optimum universal ISO atau kelulusan bagi semua produk.</p>",
      },
      {
        id: 'tire-rim-width-faq-100',
        question: "Sejauh manakah lebar dalaman rim mempengaruhi lebar sebenar tayar?",
        answer: "<p>Perubahan lebar dalaman boleh mengubah lebar terukur tayar yang sama, tetapi tiada peraturan sejagat bahawa setiap tambahan 1 mm lebar dalaman menambah 0.4 mm lebar tayar. Binaan tayar dan rim pengukuran pengeluar mempengaruhi hasil. Kalkulator ini mengekalkan lebar tayar pilihan dan tidak membesarkan 28C atau 35C secara automatik. Untuk ruang sebenar atau ukuran aerodinamik, gunakan ukuran produk atau ukur tayar selepas dipasang.</p>",
      },
      {
        id: 'tire-rim-width-faq-110',
        question: "Bagaimanakah saya memilih saiz jika hanya mengetahui lebar tayar atau lebar dalaman rim?",
        answer: "<p>Jika anda mengetahui tayar, pilih lebarnya dan sistem rim untuk melihat lebar dalaman rim yang disyorkan serta julat padanan normal standard. Jika mengetahui rim, pilih tayar berdasarkan lebar dalaman lalu pilih lebar dan sistem itu. Penggunaan dikenal pasti secara automatik berdasarkan saiz.</p>",
      },
      {
        id: 'tire-rim-width-faq-120',
        question: "Apakah maksud 25C, 35C dan ukuran inci dalam pemilih lebar?",
        answer: "<p>Halaman ini mentafsir 25C sebagai lebar tayar 25 mm dan 35C sebagai 35 mm tanpa menambah lebar yang dipilih. Pemilih memaparkan nilai setara dalam milimeter dan inci, tetapi pengiraan menggunakan milimeter. Pemilih ini hanya memilih lebar: diameter tempat duduk bead tayar dan rim juga mesti sepadan. Lebar yang sama tidak menjadikan diameter berbeza boleh saling ditukar.</p>",
      },
      {
        id: 'tire-rim-width-faq-130',
        question: "Apakah perbezaan antara lebar dalaman dan luaran rim, dan mengapa setiap dinding dianggarkan kira-kira 3 mm?",
        answer: "<p>Lebar dalaman ialah jarak antara permukaan dalam rim, manakala lebar luaran ialah jarak antara permukaan luarnya. Halaman ini menganggarkan setiap dinding kira-kira 3 mm, jadi lebar luaran anggaran = lebar dalaman + 6 mm. Lebar dalaman 19 mm memberikan lebar luaran anggaran 25 mm. Anggaran ini menerangkan padanan aerodinamik untuk tayar sempit; gunakan spesifikasi atau ukuran rim untuk ketebalan dinding dan lebar luaran sebenar.</p>",
      },
      {
        id: 'tire-rim-width-faq-140',
        question: "Patutkah saya menggunakan julat padanan normal standard atau lebar terbaik?",
        answer: "<p>Semak dahulu julat pemasangan normal dan kad standard untuk memastikan padanan berada dalam julat lebar ISO yang dipaparkan. Kemudian lihat satu lebar terbaik yang disyorkan halaman ini. Julat standard menerangkan gabungan saiz nominal yang mungkin, bukan sokongan atau bentuk yang sama bagi setiap saiz. Bandingkan nilai terbaik dengan julat itu dan semak keperluan produk tepat; jadual lebar sahaja tidak menjamin tayar kekal terpasang.</p>",
      },
      {
        id: 'tire-rim-width-faq-150',
        question: "Bagaimanakah padanan aerodinamik 105% berfungsi untuk tayar sehingga 30C?",
        answer: "<p>Halaman ini menggunakan 105% hanya untuk tayar sehingga dan termasuk 30C. Jika rim diketahui: lebar tayar sasaran = lebar luaran rim anggaran × 1.05. Jika tayar diketahui: lebar luaran rim sasaran = lebar tayar ÷ 1.05; tolak kedua-dua dinding untuk mendapatkan lebar dalaman sasaran. Hasilnya memilih saiz nombor bulat terdekat dan tidak mengubah lebar tayar yang dimasukkan. Kaedah aerodinamik ini dipaparkan berasingan daripada julat normal ISO.</p>",
      },
      {
        id: 'tire-rim-width-faq-160',
        question: "Bagaimanakah tayar melebihi 30C disyorkan dan mengapa nilai terbaik kadangkala tiada?",
        answer: "<p>Tayar melebihi 30C tidak menggunakan faktor 1.05. Saiznya memilih secara automatik laluan padanan gravel, mountain, Plus atau fat/salji, yang menggunakan maklumat padanan lebar yang tersedia untuk aplikasi itu bagi memilih satu cadangan. Jika maklumat tidak menyokong satu cadangan, julat normal kekal dipaparkan dan nilai terbaik tidak tersedia. Nombor rawak daripada julat tidak dipersembahkan sebagai yang terbaik; ketiadaan cadangan tidak semestinya bermakna pemasangan mustahil.</p>",
      },
      {
        id: 'tire-rim-width-faq-170',
        question: "Bagaimanakah memilih hooked atau hookless, dan adakah tiub dalam mengubah sistem rim?",
        answer: "<p>Pilih struktur sebenar rim: HOOKED mempunyai cangkuk bead, manakala HOOKLESS tiada. Butang tanda soal di sebelah sistem rim membuka imej penerangan. Tiub dalam tidak mengubah struktur rim dan tidak menjadikan tayar yang belum diluluskan sesuai untuk hookless. Selain menyemak lebar, pastikan model tayar yang tepat diluluskan untuk sistem itu.</p>",
      },
      {
        id: 'tire-rim-width-faq-180',
        question: "Mengapakah jadual DT Swiss dan Schwalbe diasingkan daripada hasil pengiraan?",
        answer: "<p>Tab ini memaparkan gabungan lebar yang diterbitkan oleh setiap sumber mengikut skop dan konteksnya. Julat yang luas menerangkan gabungan yang mungkin, bukannya nilai optimum bagi setiap saiz. Tab pengiraan mengambil julat normal dan satu nilai terbaik daripada hasil pengiraan sedia ada; ia tidak mengira semula daripada jadual rujukan. Menukar tab rujukan tidak mengubah cadangan.</p>",
      },
      {
        id: 'tire-rim-width-faq-190',
        question: "Apakah kegunaan rajah padanan pada tab simulasi?",
        answer: "<p>Simulasi menunjukkan keratan rentas dan keadaan padanan bagi lebar dalaman rim, lebar tayar dan sistem rim yang dipilih. Cuba gabungan berbeza untuk melihat bentuk tayar, sokongan sisi dan ketidakpadanan. Rajah mengekalkan saiz yang dipilih dan tidak menggantikannya dengan cadangan. Gunakan tab pengiraan untuk lebar terbaik dan julat normal. Simulasi hanya ilustrasi dan bukan pengganti semakan produk yang tepat.</p>",
      },
    ],
  },
  nl: {
    pageId: 'guides-tireguides-tire-rim-width-compatibility',
    routePath: '/tools/tire-rim-width-compatibility-engine',
    title: "Veelgestelde vragen over de keuze van band- en velgbreedte",
    subtitle: "Vragen over maten, normale bereiken, optimale breedtes en simulatie",
    items: [
      {
        id: 'tire-rim-width-faq-80',
        question: "Kan ik een band van 28 mm monteren op een hookless velg met 25 mm interne breedte?",
        answer: "<p>De hier getoonde Schwalbe-ETRTO-breedtetabel 05/2024 koppelt banden van 28 mm aan velgen met 16–23 mm interne breedte. 28 mm op 25 mm valt dus buiten dat bereik. In de kolom voor 25 mm begint de bandbreedte bij 29 mm. Deze referentie keurt niet elk model goed. Controleer vóór montage de hookless-eisen van de fabrikanten van de exacte band en velg.</p>",
      },
      {
        id: 'tire-rim-width-faq-90',
        question: "Welke interne velgbreedte is in deze calculator optimaal voor 28C-racebanden?",
        answer: "<p>De huidige calculator kiest 21 mm interne breedte voor een 28C-band. Met de getoonde schatting van 3 mm per velgwand komt dat overeen met ongeveer 27 mm buitenbreedte; de ingevoerde bandbreedte blijft 28 mm. Het normale ISO-bereik wordt apart weergegeven als 15–23 mm. De waarde is de aanbeveling van deze pagina, geen universeel ISO-optimum of goedkeuring voor elk product.</p>",
      },
      {
        id: 'tire-rim-width-faq-100',
        question: "Hoeveel invloed heeft de interne velgbreedte op de werkelijke bandbreedte?",
        answer: "<p>Een andere interne velgbreedte kan de gemeten breedte van dezelfde band veranderen, maar er is geen universele toename van 0,4 mm per millimeter interne breedte. De bandconstructie en de meetvelg van de fabrikant beïnvloeden het resultaat. Deze calculator houdt de gekozen bandbreedte ongewijzigd en maakt van 28C of 35C niet automatisch een bredere maat. Gebruik productmetingen of meet de gemonteerde band als de werkelijke ruimte of aerodynamische maten belangrijk zijn.</p>",
      },
      {
        id: 'tire-rim-width-faq-110',
        question: "Hoe kies ik een maat als ik alleen de bandbreedte of de interne velgbreedte ken?",
        answer: "<p>Als je de band kent, selecteer je de breedte en het velgsysteem om de aanbevolen interne velgbreedte en het normale standaardbereik te zien. Als je de velg kent, kies je een band op basis van de interne breedte en selecteer je die breedte en het systeem. De toepassing wordt automatisch aan de hand van de maat bepaald.</p>",
      },
      {
        id: 'tire-rim-width-faq-120',
        question: "Wat betekenen 25C, 35C en inchmaten in de breedteselector?",
        answer: "<p>Deze pagina behandelt 25C als een bandbreedte van 25 mm en 35C als 35 mm, zonder de gekozen breedte te vergroten. De selector toont omgerekende waarden in millimeters en inches, maar rekent in millimeters. De selector kiest alleen de breedte: ook de hieldiameters van band en velg moeten overeenkomen. Dezelfde breedte maakt verschillende diameters niet uitwisselbaar.</p>",
      },
      {
        id: 'tire-rim-width-faq-130',
        question: "Wat is het verschil tussen interne en externe velgbreedte, en waarom wordt per velgwand ongeveer 3 mm gerekend?",
        answer: "<p>De interne breedte is de afstand tussen de binnenvlakken van de velg; de externe breedte is de afstand tussen de buitenvlakken. Deze pagina schat elke velgwand op ongeveer 3 mm, dus geschatte buitenbreedte = binnenbreedte + 6 mm. Een interne breedte van 19 mm geeft zo ongeveer 25 mm buitenbreedte. De schatting verklaart de aerodynamische combinatie met smalle banden. Gebruik de velgspecificatie of een meting voor de werkelijke wanddikte en buitenbreedte.</p>",
      },
      {
        id: 'tire-rim-width-faq-140',
        question: "Moet ik het normale standaardbereik of de optimale breedte gebruiken?",
        answer: "<p>Controleer eerst het normale montagebereik en de normenkaart om te zien of de combinatie binnen het weergegeven ISO-bereik valt. Bekijk daarna de ene optimale breedte die deze pagina aanbeveelt. Een standaardbereik beschrijft mogelijke nominale combinaties, niet dezelfde steun of vorm bij elke maat. Vergelijk de optimale waarde ook met het bereik en controleer de eisen van het exacte product; een breedtetabel garandeert op zichzelf niet dat de band blijft zitten.</p>",
      },
      {
        id: 'tire-rim-width-faq-150',
        question: "Hoe werkt de aerodynamische 105%-combinatie voor banden tot en met 30C?",
        answer: "<p>Deze pagina past 105% alleen toe op banden tot en met 30C. Bij een bekende velg geldt: doelbandbreedte = geschatte externe velgbreedte × 1,05. Bij een bekende band geldt: doel-externe velgbreedte = bandbreedte ÷ 1,05; trek beide velgwanden af voor de doel-interne breedte. Het resultaat kiest de dichtstbijzijnde hele maat en verandert de ingevoerde bandbreedte niet. Deze aerodynamische methode staat los van het normale ISO-bereik.</p>",
      },
      {
        id: 'tire-rim-width-faq-160',
        question: "Hoe worden banden breder dan 30C aanbevolen en waarom is er soms geen optimale waarde?",
        answer: "<p>Banden breder dan 30C gebruiken de factor 1,05 niet. De maat kiest automatisch het gravel-, mountain-, Plus- of fat/sneeuwtraject, dat de beschikbare breedtegegevens voor die toepassing gebruikt om één optie aan te bevelen. Als de gegevens geen enkelvoudige aanbeveling ondersteunen, blijft het normale bereik zichtbaar en is er geen optimale waarde. Een willekeurig getal uit het bereik wordt niet als optimaal gepresenteerd; het ontbreken van een aanbeveling betekent op zichzelf niet dat montage onmogelijk is.</p>",
      },
      {
        id: 'tire-rim-width-faq-170',
        question: "Hoe kies ik hooked of hookless, en verandert een binnenband het velgsysteem?",
        answer: "<p>Selecteer de werkelijke velgconstructie: HOOKED heeft bandhaken en HOOKLESS niet. De vraagtekenknop naast het velgsysteem toont afbeeldingen met uitleg. Een binnenband verandert de velgconstructie niet en maakt een niet-goedgekeurde band niet geschikt voor een hookless velg. Controleer naast de breedtes of het exacte bandmodel voor dat systeem is goedgekeurd.</p>",
      },
      {
        id: 'tire-rim-width-faq-180',
        question: "Waarom staan de tabellen van DT Swiss en Schwalbe los van de berekeningsresultaten?",
        answer: "<p>Deze tabbladen tonen breedtecombinaties die door elke bron zijn gepubliceerd, met hun toepassingsgebied en context. Een breed bereik beschrijft mogelijke combinaties, geen optimale waarde voor elke maat. Het berekeningstabblad haalt het normale bereik en de ene optimale waarde uit de bestaande berekeningsresultaten en rekent die niet opnieuw uit op basis van de referentietabellen. Wisselen van referentietabblad verandert de aanbeveling niet.</p>",
      },
      {
        id: 'tire-rim-width-faq-190',
        question: "Waarvoor dient het combinatieschema op het simulatietabblad?",
        answer: "<p>De simulatie toont de doorsnede en pasvorm voor de gekozen interne velgbreedte, bandbreedte en het velgsysteem. Probeer verschillende combinaties om bandvorm, zijdelingse steun en afwijkingen te bekijken. Het schema houdt je gekozen maten aan en vervangt ze niet door een aanbeveling. Gebruik het berekeningstabblad voor de optimale breedte en het normale bereik. De simulatie is illustratief en vervangt de controle van de exacte producten niet.</p>",
      },
    ],
  },
  pt: {
    pageId: 'guides-tireguides-tire-rim-width-compatibility',
    routePath: '/tools/tire-rim-width-compatibility-engine',
    title: "Perguntas frequentes sobre a escolha de larguras de pneus e aros",
    subtitle: "Dúvidas sobre medidas, faixas normais, larguras ideais e simulação",
    items: [
      {
        id: 'tire-rim-width-faq-80',
        question: "Posso montar um pneu de 28 mm em um aro hookless com largura interna de 25 mm?",
        answer: "<p>A tabela de largura ETRTO Schwalbe 05/2024 exibida nesta página associa pneus de 28 mm a aros com 16–23 mm internos; portanto, 28 mm em 25 mm fica fora da faixa. Na coluna de 25 mm, a largura do pneu começa em 29 mm. Essa referência não aprova todos os modelos: antes da montagem, verifique os requisitos hookless dos fabricantes do pneu e do aro exatos.</p>",
      },
      {
        id: 'tire-rim-width-faq-90',
        question: "Qual largura interna é ideal para pneus de estrada 28C neste calculador?",
        answer: "<p>O calculador atual seleciona 21 mm internos para um pneu 28C. Com a estimativa exibida de 3 mm por parede, isso corresponde a cerca de 27 mm externos; a largura informada do pneu permanece 28 mm. A faixa ISO normal é mostrada separadamente como 15–23 mm. O valor selecionado é a recomendação desta página, não um ideal universal definido pela ISO nem uma aprovação para todos os produtos.</p>",
      },
      {
        id: 'tire-rim-width-faq-100',
        question: "Quanto a largura interna do aro afeta a largura real do pneu?",
        answer: "<p>Uma mudança na largura interna pode alterar a largura medida do mesmo pneu, mas não existe uma regra universal de aumento de 0,4 mm para cada milímetro de largura interna. A construção do pneu e o aro de medição usado pelo fabricante afetam o resultado. Este calculador mantém a largura escolhida e não transforma automaticamente 28C ou 35C em uma largura maior. Para verificar espaço real ou dimensões aerodinâmicas, consulte as medidas do produto ou meça o pneu montado.</p>",
      },
      {
        id: 'tire-rim-width-faq-110',
        question: "Como escolho uma medida se conheço apenas a largura do pneu ou a largura interna do aro?",
        answer: "<p>Se conhece o pneu, selecione a largura e o sistema do aro para ver a largura interna recomendada e o intervalo normal padrão. Se conhece o aro, escolha um pneu pela largura interna e selecione essa largura e o sistema. A aplicação é identificada automaticamente pela medida.</p>",
      },
      {
        id: 'tire-rim-width-faq-120',
        question: "O que significam 25C, 35C e as medidas em polegadas no seletor de largura?",
        answer: "<p>Nesta página, 25C corresponde a 25 mm de largura e 35C a 35 mm, sem aumentar a largura escolhida. O seletor mostra as equivalências em milímetros e polegadas, mas os cálculos usam milímetros. O seletor trata apenas da largura: os diâmetros de assentamento do pneu e do aro também precisam corresponder. Larguras iguais não tornam diâmetros diferentes intercambiáveis.</p>",
      },
      {
        id: 'tire-rim-width-faq-130',
        question: "Qual é a diferença entre a largura interna e externa do aro e por que se estimam cerca de 3 mm por parede?",
        answer: "<p>A largura interna é a distância entre as faces internas do aro; a externa é a distância entre as faces externas. Esta página estima cerca de 3 mm para cada parede, portanto largura externa estimada = largura interna + 6 mm. Um aro com 19 mm internos dá cerca de 25 mm externos. A estimativa explica o pareamento aerodinâmico de pneus estreitos; use a especificação ou medição do aro para saber a espessura e a largura externas reais.</p>",
      },
      {
        id: 'tire-rim-width-faq-140',
        question: "Devo usar o intervalo normal padrão ou a largura ideal?",
        answer: "<p>Primeiro consulte o intervalo normal de montagem e o cartão de normas para verificar se o conjunto está dentro da faixa ISO apresentada. Depois veja a largura ideal única recomendada nesta página. Uma faixa padrão descreve combinações nominais possíveis, não garante o mesmo apoio ou formato em todas as medidas. Compare também o valor ideal com a faixa e verifique os requisitos do produto exato; uma tabela de larguras não garante por si só que o pneu permanecerá assentado.</p>",
      },
      {
        id: 'tire-rim-width-faq-150',
        question: "Como funciona o pareamento aerodinâmico de 105% para pneus até 30C?",
        answer: "<p>Esta página aplica 105% somente a pneus até 30C, inclusive. Para um aro conhecido: largura-alvo do pneu = largura externa estimada do aro × 1,05. Para um pneu conhecido: largura externa-alvo do aro = largura do pneu ÷ 1,05; subtraia as duas paredes para obter a largura interna-alvo. O resultado escolhe a medida inteira mais próxima e não altera a largura informada do pneu. Este método aerodinâmico é exibido separadamente do intervalo normal ISO.</p>",
      },
      {
        id: 'tire-rim-width-faq-160',
        question: "Como são recomendados pneus acima de 30C e por que às vezes não há um valor ideal?",
        answer: "<p>Pneus acima de 30C não usam o fator 1,05. A medida seleciona automaticamente o percurso gravel, mountain, Plus ou fat/neve, que usa os dados de compatibilidade disponíveis para recomendar uma opção. Quando os dados não permitem uma recomendação única, o intervalo normal continua visível e o valor ideal fica indisponível. Não se apresenta um número arbitrário do intervalo como ideal; a falta de recomendação, por si só, não significa que a montagem seja impossível.</p>",
      },
      {
        id: 'tire-rim-width-faq-170',
        question: "Como escolho entre aro hooked e hookless? Colocar uma câmara muda o sistema do aro?",
        answer: "<p>Selecione a estrutura real do aro: HOOKED tem ganchos para o talão e HOOKLESS não tem. O botão de interrogação ao lado do sistema do aro abre imagens explicativas. Colocar uma câmara não altera a estrutura nem torna adequado para hookless um pneu sem aprovação. Além das larguras, verifique se o modelo exato do pneu foi aprovado para esse sistema.</p>",
      },
      {
        id: 'tire-rim-width-faq-180',
        question: "Por que as tabelas da DT Swiss e da Schwalbe ficam separadas dos resultados do cálculo?",
        answer: "<p>Essas abas exibem combinações de largura publicadas por cada fonte, com seu escopo e contexto. Uma faixa ampla descreve combinações possíveis, não um valor ideal para cada medida. A aba de cálculo obtém o intervalo normal e o valor ideal único dos resultados de cálculo existentes; não recalcula a partir das tabelas de referência exibidas. Mudar a aba de referência não altera a recomendação.</p>",
      },
      {
        id: 'tire-rim-width-faq-190',
        question: "Para que serve o diagrama de combinação na aba de simulação?",
        answer: "<p>A simulação mostra a seção transversal e a situação de montagem para a largura interna do aro, a largura do pneu e o sistema selecionados. Teste combinações para observar o formato do pneu, o apoio lateral e incompatibilidades. O diagrama mantém as medidas escolhidas em vez de substituí-las por uma recomendação. Use a aba de cálculo para consultar a largura ideal e o intervalo normal. A simulação é ilustrativa e não substitui a verificação dos produtos exatos.</p>",
      },
    ],
  },
  ru: {
    pageId: 'guides-tireguides-tire-rim-width-compatibility',
    routePath: '/tools/tire-rim-width-compatibility-engine',
    title: "Частые вопросы о выборе ширины шин и ободов",
    subtitle: "Вопросы о размерах, нормальных диапазонах, оптимальной ширине и симуляции",
    items: [
      {
        id: 'tire-rim-width-faq-80',
        question: "Можно ли установить шину шириной 28 мм на обод Hookless с внутренней шириной 25 мм?",
        answer: "<p>В показанной здесь таблице ширины Schwalbe ETRTO 05/2024 шины 28 мм указаны для ободов с внутренней шириной 16–23 мм, поэтому сочетание 28 мм и 25 мм выходит за этот диапазон. В столбце 25 мм шины начинаются с ширины 29 мм. Эта справочная таблица не подтверждает совместимость всех моделей. Перед установкой проверьте требования Hookless производителей конкретной шины и обода.</p>",
      },
      {
        id: 'tire-rim-width-faq-90',
        question: "Какая внутренняя ширина обода оптимальна для шоссейных шин 28C в этом калькуляторе?",
        answer: "<p>Сейчас калькулятор выбирает внутреннюю ширину 21 мм для шины 28C. При отображаемой оценке 3 мм на каждую стенку это соответствует примерно 27 мм внешней ширины; введённая ширина шины остаётся 28 мм. Нормальный диапазон ISO 15–23 мм показан отдельно. Это рекомендация страницы, а не универсальный оптимум ISO и не одобрение для каждого изделия.</p>",
      },
      {
        id: 'tire-rim-width-faq-100',
        question: "Насколько внутренняя ширина обода влияет на фактическую ширину шины?",
        answer: "<p>Изменение внутренней ширины может изменить измеренную ширину той же шины, но универсального правила «плюс 0,4 мм на каждый миллиметр внутренней ширины» нет. На результат влияют конструкция шины и измерительный обод производителя. Калькулятор сохраняет выбранную ширину и не увеличивает автоматически 28C или 35C. Для фактического зазора или аэродинамических размеров используйте данные изделия или измерьте установленную шину.</p>",
      },
      {
        id: 'tire-rim-width-faq-110',
        question: "Как выбрать размер, если известна только ширина шины или внутренняя ширина обода?",
        answer: "<p>Если известна шина, выберите её ширину и систему обода, чтобы увидеть рекомендуемую внутреннюю ширину обода и стандартный диапазон нормальной совместимости. Если известен обод, выберите шину по внутренней ширине и укажите ширину и систему. Применение определяется автоматически по размеру.</p>",
      },
      {
        id: 'tire-rim-width-faq-120',
        question: "Что означают 25C, 35C и размеры в дюймах в селекторе ширины?",
        answer: "<p>На этой странице 25C означает ширину шины 25 мм, а 35C — 35 мм; выбранная ширина не увеличивается. Селектор показывает значения в миллиметрах и дюймах, а расчёты выполняются в миллиметрах. Здесь выбирается только ширина: диаметры посадочных полок шины и обода также должны совпадать. Одинаковая ширина не делает разные диаметры взаимозаменяемыми.</p>",
      },
      {
        id: 'tire-rim-width-faq-130',
        question: "Чем отличаются внутренняя и внешняя ширина обода и почему для каждой стенки оценивают около 3 мм?",
        answer: "<p>Внутренняя ширина — расстояние между внутренними поверхностями обода, внешняя — между наружными. На этой странице толщину каждой стенки оценивают примерно в 3 мм, поэтому внешняя ширина приблизительно равна внутренней плюс 6 мм. При внутренней ширине 19 мм внешняя оценивается примерно в 25 мм. Это оценка для объяснения аэродинамического подбора узкой шины; фактическую толщину стенок и внешнюю ширину смотрите в спецификации обода или измерьте.</p>",
      },
      {
        id: 'tire-rim-width-faq-140',
        question: "Использовать стандартный диапазон нормальной совместимости или оптимальную ширину?",
        answer: "<p>Сначала проверьте диапазон нормальной установки и карточку стандартов, чтобы понять, входит ли сочетание в указанный диапазон ISO. Затем посмотрите единственную оптимальную ширину, рекомендованную этой страницей. Стандартный диапазон описывает возможные номинальные сочетания, а не одинаковую поддержку или форму при любом размере. Сравните оптимальное значение с диапазоном и проверьте требования конкретного изделия; одна таблица ширины не гарантирует, что шина останется на ободе.</p>",
      },
      {
        id: 'tire-rim-width-faq-150',
        question: "Как работает аэродинамический подбор 105% для шин шириной до 30C?",
        answer: "<p>На этой странице коэффициент 105% применяется только к шинам до 30C включительно. Если известен обод: целевая ширина шины = оценочная внешняя ширина обода × 1,05. Если известна шина: целевая внешняя ширина обода = ширина шины ÷ 1,05; вычтите толщину обеих стенок, чтобы получить целевую внутреннюю ширину. Выбирается ближайший целый размер, введённая ширина шины не меняется. Этот аэродинамический метод показан отдельно от нормального диапазона ISO.</p>",
      },
      {
        id: 'tire-rim-width-faq-160',
        question: "Как рекомендуются шины шире 30C и почему оптимальное значение иногда недоступно?",
        answer: "<p>Для шин шире 30C коэффициент 1,05 не используется. Размер автоматически выбирает подбор для gravel, mountain, Plus или fat/снега; рекомендация строится по доступным данным о совместимости ширины для этого применения. Если данных недостаточно для единственного варианта, нормальный диапазон остаётся видимым, а оптимальное значение не показывается. Произвольное число из диапазона не объявляется оптимальным; отсутствие рекомендации само по себе не означает невозможность установки.</p>",
      },
      {
        id: 'tire-rim-width-faq-170',
        question: "Как выбрать Hooked или Hookless? Меняет ли камера систему обода?",
        answer: "<p>Выберите фактическую конструкцию обода: у HOOKED есть зацепы для борта, у HOOKLESS их нет. Кнопка со знаком вопроса рядом с системой обода открывает поясняющие изображения. Камера не меняет конструкцию обода и не делает неподходящую для hookless шину разрешённой. Помимо ширины проверьте, что конкретная модель шины одобрена для этой системы.</p>",
      },
      {
        id: 'tire-rim-width-faq-180',
        question: "Почему таблицы DT Swiss и Schwalbe отделены от результатов расчёта?",
        answer: "<p>На этих вкладках показаны опубликованные источниками сочетания ширины с учётом их области применения и контекста. Широкий диапазон описывает возможные сочетания, а не оптимум для каждого размера. Вкладка расчёта берёт нормальный диапазон и единственное оптимальное значение из существующих результатов расчёта и не пересчитывает их по справочным таблицам. Переключение справочной вкладки не меняет рекомендацию.</p>",
      },
      {
        id: 'tire-rim-width-faq-190',
        question: "Для чего нужна схема сочетания на вкладке симуляции?",
        answer: "<p>Симуляция показывает сечение и состояние установки для выбранной внутренней ширины обода, ширины шины и системы обода. Пробуйте сочетания, чтобы оценить форму шины, боковую поддержку и несовпадения. Схема сохраняет выбранные размеры, а не заменяет их рекомендацией. Для единственной оптимальной ширины и нормального диапазона используйте вкладку расчёта. Симуляция иллюстративна и не заменяет проверку конкретных изделий.</p>",
      },
    ],
  },
  sv: {
    pageId: 'guides-tireguides-tire-rim-width-compatibility',
    routePath: '/tools/tire-rim-width-compatibility-engine',
    title: "Vanliga frågor om val av däck- och fälgbredd",
    subtitle: "Frågor om storlekar, normala intervall, bästa bredd och simulering",
    items: [
      {
        id: 'tire-rim-width-faq-80',
        question: "Kan jag montera ett 28 mm däck på en hookless-fälg med 25 mm innerbredd?",
        answer: "<p>Schwalbes ETRTO-breddtabell 05/2024 som visas här listar 28 mm däck för fälgar med 16–23 mm innerbredd. 28 mm på 25 mm ligger därför utanför tabellen. I kolumnen för 25 mm börjar däckbredden vid 29 mm. Referensen godkänner inte alla modeller; kontrollera kraven för hookless från tillverkarna av det exakta däcket och fälgen före montering.</p>",
      },
      {
        id: 'tire-rim-width-faq-90',
        question: "Vilken innerbredd är bäst för 28C-landsvägsdäck i den här kalkylatorn?",
        answer: "<p>Den aktuella kalkylatorn väljer 21 mm innerbredd för ett 28C-däck. Med uppskattningen på 3 mm per fälgvägg motsvarar det cirka 27 mm ytterbredd; den angivna däckbredden förblir 28 mm. Normalt ISO-intervall på 15–23 mm visas separat. Värdet är sidans rekommendation, inte ett universellt ISO-optimum eller ett godkännande för alla produkter.</p>",
      },
      {
        id: 'tire-rim-width-faq-100',
        question: "Hur mycket påverkar fälgens innerbredd däckets verkliga bredd?",
        answer: "<p>En annan innerbredd kan ändra den uppmätta bredden på samma däck, men det finns ingen universell ökning på 0,4 mm för varje millimeter innerbredd. Däckets konstruktion och tillverkarens mätfälg påverkar resultatet. Kalkylatorn behåller den valda däckbredden och gör inte automatiskt 28C eller 35C bredare. Använd produktmått eller mät det monterade däcket när verkligt utrymme eller aerodynamiska mått är viktiga.</p>",
      },
      {
        id: 'tire-rim-width-faq-110',
        question: "Hur väljer jag storlek om jag bara känner till däckbredden eller fälgens innerbredd?",
        answer: "<p>Om du känner till däcket väljer du dess bredd och fälgsystem för att se rekommenderad innerbredd och normalt standardintervall. Om du känner till fälgen väljer du däck utifrån innerbredd och anger bredd och system. Användningsområdet identifieras automatiskt från storleken.</p>",
      },
      {
        id: 'tire-rim-width-faq-120',
        question: "Vad betyder 25C, 35C och tumstorlekar i breddväljaren?",
        answer: "<p>På den här sidan betyder 25C 25 mm däckbredd och 35C 35 mm, utan att den valda bredden ökas. Väljaren visar motsvarande millimeter och tum, men beräkningarna använder millimeter. Verktyget väljer bara bredd: däckets och fälgens sätesdiametrar måste också stämma. Samma bredd gör inte olika diametrar utbytbara.</p>",
      },
      {
        id: 'tire-rim-width-faq-130',
        question: "Vad är skillnaden mellan fälgens inner- och ytterbredd, och varför uppskattas varje fälgvägg till cirka 3 mm?",
        answer: "<p>Innerbredden är avståndet mellan fälgens insidor och ytterbredden mellan utsidorna. Den här sidan uppskattar varje fälgvägg till cirka 3 mm, så uppskattad ytterbredd = innerbredd + 6 mm. En innerbredd på 19 mm ger alltså cirka 25 mm ytterbredd. Uppskattningen förklarar aerodynamisk matchning med smala däck; använd fälgens specifikation eller mät den för verklig väggtjocklek och ytterbredd.</p>",
      },
      {
        id: 'tire-rim-width-faq-140',
        question: "Ska jag använda det normala standardintervallet eller den bästa bredden?",
        answer: "<p>Kontrollera först normalt passningsintervall och standardkortet för att se om kombinationen ligger inom det visade ISO-intervallet. Kontrollera sedan den enda bästa bredd som sidan rekommenderar. Ett standardintervall beskriver möjliga nominella kombinationer, inte samma stöd eller form vid alla storlekar. Jämför även bästa värdet med intervallet och kontrollera kraven för den exakta produkten; en breddtabell garanterar inte ensam att däcket sitter kvar.</p>",
      },
      {
        id: 'tire-rim-width-faq-150',
        question: "Hur fungerar den aerodynamiska 105-procentsmatchningen för däck upp till 30C?",
        answer: "<p>Den här sidan använder 105 % endast för däck upp till och med 30C. Om fälgen är känd: måldäckbredd = uppskattad ytterbredd × 1,05. Om däcket är känt: målfälgens ytterbredd = däckbredd ÷ 1,05; dra av båda fälgväggarna för att få målinnerbredden. Resultatet väljer närmaste heltalsstorlek och ändrar inte den angivna däckbredden. Den aerodynamiska metoden visas separat från normalt ISO-intervall.</p>",
      },
      {
        id: 'tire-rim-width-faq-160',
        question: "Hur rekommenderas däck bredare än 30C och varför saknas ibland ett bästa värde?",
        answer: "<p>Däck bredare än 30C använder inte faktorn 1,05. Storleken väljer automatiskt gravel-, mountain-, Plus- eller fat/snömatchning, som använder tillgängliga bredddata för tillämpningen för att ta fram en rekommendation. Om underlaget inte stöder en enda rekommendation visas normalintervallet ändå, men bästa värde saknas. Ett godtyckligt tal i intervallet anges inte som bäst; en saknad rekommendation betyder inte i sig att montering är omöjlig.</p>",
      },
      {
        id: 'tire-rim-width-faq-170',
        question: "Hur väljer jag hooked eller hookless, och ändrar en slang fälgsystemet?",
        answer: "<p>Välj fälgens faktiska konstruktion: HOOKED har vulst krokar, HOOKLESS saknar dem. Frågeteckenknappen bredvid fälgsystemet visar förklarande bilder. En slang ändrar inte fälgens konstruktion och gör inte ett icke godkänt däck lämpligt för hookless. Kontrollera, utöver bredden, att den exakta däckmodellen är godkänd för systemet.</p>",
      },
      {
        id: 'tire-rim-width-faq-180',
        question: "Varför är DT Swiss- och Schwalbe-tabellerna separerade från beräkningsresultaten?",
        answer: "<p>Flikarna visar breddkombinationer som respektive källa publicerat, med deras omfattning och sammanhang. Ett brett intervall beskriver möjliga kombinationer, inte ett optimalt värde för varje storlek. Beräkningsfliken hämtar normalintervallet och det enda bästa värdet från befintliga beräkningsresultat och räknar inte om dem från referenstabellerna. Att byta referensflik ändrar inte rekommendationen.</p>",
      },
      {
        id: 'tire-rim-width-faq-190',
        question: "Vad är kombinationsdiagrammet på simuleringsfliken till för?",
        answer: "<p>Simuleringen visar tvärsnitt och passform för vald fälginnerbredd, däckbredd och fälgsystem. Prova olika kombinationer för att se däckform, sidostöd och avvikelser. Diagrammet behåller dina valda storlekar i stället för att ersätta dem med en rekommendation. Använd beräkningsfliken för bästa bredd och normalintervall. Simuleringen är illustrativ och ersätter inte kontroll av de exakta produkterna.</p>",
      },
    ],
  },
  th: {
    pageId: 'guides-tireguides-tire-rim-width-compatibility',
    routePath: '/tools/tire-rim-width-compatibility-engine',
    title: "คำถามที่พบบ่อยเกี่ยวกับการเลือกความกว้างยางและขอบล้อ",
    subtitle: "คำถามเกี่ยวกับขนาด ช่วงปกติ ความกว้างที่เหมาะสม และการจำลอง",
    items: [
      {
        id: 'tire-rim-width-faq-80',
        question: "ติดตั้งยางกว้าง 28 mm บนขอบล้อ hookless ที่มีความกว้างด้านใน 25 mm ได้หรือไม่?",
        answer: "<p>ตารางความกว้าง Schwalbe 05/2024 ETRTO ที่แสดงในหน้านี้ระบุยาง 28 mm กับขอบล้อที่มีความกว้างด้านใน 16–23 mm ดังนั้นคู่ 28 mm กับ 25 mm จึงอยู่นอกช่วง ในคอลัมน์ 25 mm ความกว้างยางเริ่มที่ 29 mm ข้อมูลอ้างอิงนี้ไม่ได้อนุมัติทุกรุ่น ก่อนติดตั้งให้ตรวจข้อกำหนด hookless ของผู้ผลิตยางและขอบล้อรุ่นนั้นโดยตรง</p>",
      },
      {
        id: 'tire-rim-width-faq-90',
        question: "ในเครื่องคำนวณนี้ ความกว้างด้านในเท่าใดเหมาะที่สุดสำหรับยางถนน 28C?",
        answer: "<p>เครื่องคำนวณปัจจุบันเลือกความกว้างด้านใน 21 mm สำหรับยาง 28C เมื่อใช้ค่าประมาณผนังขอบล้อด้านละ 3 mm จะเท่ากับความกว้างด้านนอกประมาณ 27 mm โดยความกว้างยางที่กรอกยังคงเป็น 28 mm ช่วงความกว้างปกติ ISO 15–23 mm แสดงแยกต่างหาก ค่านี้เป็นคำแนะนำของหน้านี้ ไม่ใช่ค่าที่เหมาะที่สุดสากลตาม ISO หรือการรับรองสำหรับผลิตภัณฑ์ทุกชิ้น</p>",
      },
      {
        id: 'tire-rim-width-faq-100',
        question: "ความกว้างด้านในของขอบล้อส่งผลต่อความกว้างจริงของยางมากเพียงใด?",
        answer: "<p>การเปลี่ยนความกว้างด้านในอาจเปลี่ยนความกว้างที่วัดได้ของยางเส้นเดิม แต่ไม่มีกฎสากลว่าความกว้างด้านในเพิ่มทุก 1 mm แล้วความกว้างยางจะเพิ่ม 0.4 mm โครงสร้างยางและขอบล้อที่ผู้ผลิตใช้วัดมีผลต่อค่า เครื่องคำนวณนี้คงความกว้างยางที่เลือกไว้ ไม่เพิ่มความกว้าง 28C หรือ 35C โดยอัตโนมัติ หากต้องการระยะห่างจริงหรือมิติด้านอากาศพลศาสตร์ ให้ใช้ข้อมูลวัดของผลิตภัณฑ์หรือวัดยางหลังติดตั้ง</p>",
      },
      {
        id: 'tire-rim-width-faq-110',
        question: "ควรเลือกขนาดอย่างไรเมื่อทราบเพียงความกว้างยางหรือความกว้างด้านในของขอบล้อ?",
        answer: "<p>หากทราบยาง ให้เลือกความกว้างยางและระบบขอบล้อเพื่อดูความกว้างด้านในของขอบล้อที่แนะนำและช่วงการติดตั้งปกติตามมาตรฐาน หากทราบขอบล้อ ให้เลือกยางตามความกว้างด้านใน แล้วเลือกความกว้างและระบบนั้น ระบบการใช้งานจะถูกกำหนดอัตโนมัติตามขนาด</p>",
      },
      {
        id: 'tire-rim-width-faq-120',
        question: "25C, 35C และขนาดนิ้วในตัวเลือกความกว้างหมายถึงอะไร?",
        answer: "<p>หน้านี้ใช้ 25C เป็นความกว้างยาง 25 mm และ 35C เป็น 35 mm โดยไม่เพิ่มความกว้างที่เลือก ตัวเลือกแสดงค่าเทียบเป็นมิลลิเมตรและนิ้ว แต่คำนวณด้วยมิลลิเมตร เครื่องมือนี้เลือกเฉพาะความกว้าง เส้นผ่านศูนย์กลางบ่าขอบยางของยางและขอบล้อต้องตรงกันด้วย ความกว้างเท่ากันไม่ได้ทำให้เส้นผ่านศูนย์กลางต่างกันใช้แทนกันได้</p>",
      },
      {
        id: 'tire-rim-width-faq-130',
        question: "ความกว้างด้านในและด้านนอกของขอบล้อต่างกันอย่างไร และเหตุใดจึงประเมินผนังแต่ละด้านราว 3 mm?",
        answer: "<p>ความกว้างด้านในคือระยะระหว่างผิวด้านในของขอบล้อ ส่วนความกว้างด้านนอกคือระยะระหว่างผิวด้านนอก หน้านี้ประเมินผนังขอบล้อด้านละประมาณ 3 mm จึงได้ความกว้างด้านนอกโดยประมาณ = ความกว้างด้านใน + 6 mm ขอบล้อที่มีความกว้างด้านใน 19 mm จึงกว้างด้านนอกประมาณ 25 mm ค่านี้เป็นการประมาณเพื่ออธิบายการจับคู่ด้านอากาศพลศาสตร์ของยางแคบ หากต้องการความหนาผนังและความกว้างจริง ให้ดูสเปกหรือวัดขอบล้อ</p>",
      },
      {
        id: 'tire-rim-width-faq-140',
        question: "ควรใช้ช่วงการติดตั้งปกติตามมาตรฐานหรือความกว้างที่เหมาะที่สุด?",
        answer: "<p>ตรวจช่วงติดตั้งปกติและบัตรมาตรฐานก่อน เพื่อดูว่าคู่ขนาดอยู่ในช่วงความกว้าง ISO ที่แสดงหรือไม่ จากนั้นดูความกว้างเหมาะที่สุดค่าเดียวที่หน้านี้แนะนำ ช่วงมาตรฐานแสดงคู่ขนาดนามที่เป็นไปได้ ไม่ได้หมายความว่าจะรองรับหรือมีรูปทรงเหมือนกันทุกขนาด เปรียบเทียบค่าที่เหมาะที่สุดกับช่วงดังกล่าวและตรวจข้อกำหนดของผลิตภัณฑ์จริง ตารางความกว้างเพียงอย่างเดียวรับรองไม่ได้ว่ายางจะอยู่บนขอบล้อ</p>",
      },
      {
        id: 'tire-rim-width-faq-150',
        question: "การจับคู่ด้านอากาศพลศาสตร์ 105% สำหรับยางไม่เกิน 30C คำนวณอย่างไร?",
        answer: "<p>หน้านี้ใช้ค่า 105% เฉพาะกับยางไม่เกิน 30C โดยรวม 30C ด้วย หากทราบขอบล้อ: ความกว้างยางเป้าหมาย = ความกว้างด้านนอกโดยประมาณของขอบล้อ × 1.05 หากทราบยาง: ความกว้างด้านนอกเป้าหมายของขอบล้อ = ความกว้างยาง ÷ 1.05 แล้วหักผนังทั้งสองด้านเพื่อหาความกว้างด้านในเป้าหมาย ผลลัพธ์เลือกขนาดจำนวนเต็มที่ใกล้ที่สุดและไม่เปลี่ยนความกว้างยางที่กรอก วิธีเลือกด้านอากาศพลศาสตร์นี้แสดงแยกจากช่วงติดตั้งปกติ ISO</p>",
      },
      {
        id: 'tire-rim-width-faq-160',
        question: "ยางที่กว้างกว่า 30C แนะนำอย่างไร และเหตุใดบางครั้งจึงไม่มีค่าที่เหมาะที่สุด?",
        answer: "<p>ยางที่กว้างกว่า 30C ไม่ใช้ตัวคูณ 1.05 ระบบจะเลือกเส้นทางจับคู่ gravel, mountain, Plus หรือ fat/หิมะตามขนาด และใช้ข้อมูลความกว้างที่มีสำหรับการใช้งานนั้นเพื่อแนะนำหนึ่งค่า หากข้อมูลไม่รองรับคำแนะนำค่าเดียว ช่วงปกติยังแสดงอยู่แต่ไม่มีค่าที่เหมาะที่สุด ระบบจะไม่เลือกตัวเลขใด ๆ ในช่วงมาเรียกว่าเหมาะที่สุด และการไม่มีคำแนะนำไม่ได้หมายความว่าติดตั้งไม่ได้เสมอไป</p>",
      },
      {
        id: 'tire-rim-width-faq-170',
        question: "ควรเลือก hooked หรือ hookless อย่างไร และการใส่ยางในเปลี่ยนระบบขอบล้อหรือไม่?",
        answer: "<p>เลือกระบบตามโครงสร้างจริงของขอบล้อ: HOOKED มีตะขอเกี่ยวขอบยาง ส่วน HOOKLESS ไม่มี ปุ่มเครื่องหมายคำถามข้างระบบขอบล้อเปิดภาพอธิบาย การใส่ยางในไม่เปลี่ยนโครงสร้างขอบล้อและไม่ได้ทำให้ยางที่ไม่รับรองใช้กับ hookless ได้ นอกจากตรวจความกว้างแล้ว ให้ตรวจว่ารุ่นยางนั้นได้รับอนุมัติสำหรับระบบขอบล้อนี้หรือไม่</p>",
      },
      {
        id: 'tire-rim-width-faq-180',
        question: "เหตุใดตาราง DT Swiss และ Schwalbe จึงแยกจากผลการคำนวณ?",
        answer: "<p>แท็บเหล่านี้แสดงคู่ความกว้างที่แต่ละแหล่งเผยแพร่ตามขอบเขตและบริบทของแหล่งนั้น ช่วงกว้างแสดงคู่ขนาดที่เป็นไปได้ ไม่ใช่ค่าที่เหมาะที่สุดสำหรับทุกขนาด แท็บคำนวณใช้ช่วงปกติและค่าที่เหมาะที่สุดค่าเดียวจากผลคำนวณที่มีอยู่ ไม่ได้คำนวณใหม่จากตารางอ้างอิงที่แสดง การเปลี่ยนแท็บอ้างอิงไม่เปลี่ยนคำแนะนำ</p>",
      },
      {
        id: 'tire-rim-width-faq-190',
        question: "แผนภาพการจับคู่ในแท็บจำลองมีไว้เพื่ออะไร?",
        answer: "<p>การจำลองแสดงหน้าตัดและสถานะการติดตั้งตามความกว้างด้านในของขอบล้อ ความกว้างยาง และระบบขอบล้อที่เลือก ลองจับคู่หลายแบบเพื่อดูรูปทรงยาง การรองรับด้านข้าง และจุดที่ไม่เข้ากัน แผนภาพคงขนาดที่เลือกไว้และไม่แทนที่ด้วยคำแนะนำ หากต้องการความกว้างเหมาะที่สุดและช่วงปกติ ให้ใช้แท็บคำนวณ ภาพจำลองเป็นเพียงภาพประกอบและไม่แทนการตรวจสอบผลิตภัณฑ์จริง</p>",
      },
    ],
  },
  tr: {
    pageId: 'guides-tireguides-tire-rim-width-compatibility',
    routePath: '/tools/tire-rim-width-compatibility-engine',
    title: "Lastik ve jant genişliği seçimi hakkında sık sorulan sorular",
    subtitle: "Ölçüler, normal aralıklar, en uygun genişlikler ve simülasyon hakkında sorular",
    items: [
      {
        id: 'tire-rim-width-faq-80',
        question: "25 mm iç genişlikli hookless janta 28 mm lastik takabilir miyim?",
        answer: "<p>Bu sayfada gösterilen Schwalbe 05/2024 ETRTO genişlik tablosu 28 mm lastikleri 16–23 mm iç genişlikteki jantlarla eşleştirir; dolayısıyla 28 mm lastik ve 25 mm iç genişlik tablodaki aralığın dışındadır. 25 mm sütunu 29 mm lastik genişliğinden başlar. Bu referans tüm modelleri onaylamaz. Takmadan önce kesin lastik ve jant üreticilerinin hookless gerekliliklerini kontrol edin.</p>",
      },
      {
        id: 'tire-rim-width-faq-90',
        question: "Bu hesaplayıcıda 28C yol lastikleri için en uygun jant iç genişliği nedir?",
        answer: "<p>Mevcut hesaplayıcı 28C lastik için 21 mm iç genişlik seçer. Her jant duvarı için gösterilen 3 mm tahminle bu yaklaşık 27 mm dış genişliğe karşılık gelir; girilen lastik genişliği 28 mm kalır. Normal ISO genişlik aralığı 15–23 mm olarak ayrıca gösterilir. Bu değer sayfanın önerisidir; ISO tarafından belirlenmiş evrensel bir optimum veya her ürün için onay değildir.</p>",
      },
      {
        id: 'tire-rim-width-faq-100',
        question: "Jant iç genişliği gerçek lastik genişliğini ne kadar etkiler?",
        answer: "<p>Jant iç genişliğindeki değişim aynı lastiğin ölçülen genişliğini değiştirebilir; ancak her 1 mm iç genişlik artışında lastiğin 0,4 mm genişlediğine dair evrensel bir kural yoktur. Lastik yapısı ve üreticinin ölçüm jantı sonucu etkiler. Bu hesaplayıcı seçtiğiniz lastik genişliğini korur ve 28C veya 35C değerini otomatik olarak büyütmez. Gerçek boşluk veya aerodinamik ölçüler önemliyse ürün ölçülerini kullanın ya da takılı lastiği ölçün.</p>",
      },
      {
        id: 'tire-rim-width-faq-110',
        question: "Yalnızca lastik genişliğini veya jant iç genişliğini biliyorsam ölçüyü nasıl seçerim?",
        answer: "<p>Lastiği biliyorsanız genişliğini ve jant sistemini seçerek önerilen jant iç genişliğini ve standart normal uyum aralığını görün. Jantı biliyorsanız iç genişliğe göre lastik seçimini açıp iç genişliği ve sistemi seçin. Uygulama, ölçüye göre otomatik belirlenir.</p>",
      },
      {
        id: 'tire-rim-width-faq-120',
        question: "Genişlik seçicide 25C, 35C ve inç ölçüleri ne anlama gelir?",
        answer: "<p>Bu sayfa 25C değerini 25 mm, 35C değerini 35 mm lastik genişliği olarak ele alır ve seçilen genişliği artırmaz. Seçici milimetre ve inç karşılıklarını gösterir, hesaplamaları milimetreyle yapar. Yalnızca genişlik seçilir: lastik ve jantın bead-seat çapları da eşleşmelidir. Genişliğin aynı olması farklı çapları uyumlu hâle getirmez.</p>",
      },
      {
        id: 'tire-rim-width-faq-130',
        question: "Jant iç ve dış genişliği arasındaki fark nedir ve neden her jant duvarı yaklaşık 3 mm kabul edilir?",
        answer: "<p>İç genişlik jantın iç yüzleri arasındaki, dış genişlik ise dış yüzleri arasındaki mesafedir. Bu sayfa her duvarı yaklaşık 3 mm kabul eder; tahmini dış genişlik = iç genişlik + 6 mm olur. 19 mm iç genişlik yaklaşık 25 mm dış genişlik verir. Bu tahmin dar lastiklerin aerodinamik eşleşmesini açıklar. Gerçek duvar kalınlığı ve dış genişlik için jant özelliklerini kullanın veya ölçün.</p>",
      },
      {
        id: 'tire-rim-width-faq-140',
        question: "Standart normal uyum aralığını mı yoksa en uygun genişliği mi kullanmalıyım?",
        answer: "<p>Önce normal uyum aralığını ve standart kartını kontrol ederek eşleşmenin gösterilen ISO genişlik aralığında olup olmadığına bakın. Ardından bu sayfanın önerdiği tek en uygun genişliği inceleyin. Standart aralık olası nominal eşleşmeleri açıklar; her ölçüde destek ve şeklin aynı olacağını göstermez. En uygun değeri de aralıkla karşılaştırın ve kesin ürün gerekliliklerini kontrol edin. Genişlik tablosu tek başına lastiğin yerinde kalacağını garanti etmez.</p>",
      },
      {
        id: 'tire-rim-width-faq-150',
        question: "30C ve altındaki lastikler için %105 aerodinamik eşleşme nasıl çalışır?",
        answer: "<p>Bu sayfa %105 katsayısını yalnızca 30C ve altındaki lastiklere uygular; 30C dahildir. Jant biliniyorsa hedef lastik genişliği = tahmini jant dış genişliği × 1,05 olur. Lastik biliniyorsa hedef jant dış genişliği = lastik genişliği ÷ 1,05; hedef iç genişlik için iki jant duvarını çıkarın. Sonuç en yakın tam sayı ölçüsünü seçer ve girilen lastik genişliğini değiştirmez. Bu aerodinamik seçim, normal ISO uyum aralığından ayrı gösterilir.</p>",
      },
      {
        id: 'tire-rim-width-faq-160',
        question: "30C üzerindeki lastikler nasıl önerilir ve en uygun değer neden bazen bulunmaz?",
        answer: "<p>30C üzerindeki lastiklerde 1,05 katsayısı kullanılmaz. Ölçü otomatik olarak gravel, mountain, Plus veya fat/kar eşleştirme yolunu seçer ve o uygulama için mevcut genişlik uyum bilgileriyle bir öneri oluşturur. Bilgiler tek bir öneriyi desteklemiyorsa normal aralık görünür kalır ve en uygun değer sunulmaz. Aralıktaki rastgele bir sayı en iyi olarak gösterilmez; öneri olmaması tek başına montajın imkânsız olduğu anlamına gelmez.</p>",
      },
      {
        id: 'tire-rim-width-faq-170',
        question: "Hooked veya hookless nasıl seçilir? İç lastik takmak jant sistemini değiştirir mi?",
        answer: "<p>Jantın gerçek yapısını seçin: HOOKED sistemde bead kancaları vardır, HOOKLESS sistemde yoktur. Jant sistemi yanındaki soru işareti düğmesi açıklayıcı görseller açar. İç lastik takmak jant yapısını değiştirmez veya onaylanmamış bir lastiği hookless için uygun hâle getirmez. Genişliklerin yanında kesin lastik modelinin bu sistem için onaylı olduğunu da doğrulayın.</p>",
      },
      {
        id: 'tire-rim-width-faq-180',
        question: "DT Swiss ve Schwalbe tabloları neden hesaplama sonuçlarından ayrı?",
        answer: "<p>Bu sekmeler, kaynakların yayımladığı genişlik eşleşmelerini kapsam ve bağlamlarıyla gösterir. Geniş bir aralık olası eşleşmeleri anlatır, her ölçü için en uygun değeri değil. Hesaplama sekmesi normal aralığı ve tek en uygun değeri mevcut hesaplama sonuçlarından alır; gösterilen referans tablolarından yeniden hesaplamaz. Referans sekmesini değiştirmek öneriyi etkilemez.</p>",
      },
      {
        id: 'tire-rim-width-faq-190',
        question: "Simülasyon sekmesindeki eşleşme diyagramı ne işe yarar?",
        answer: "<p>Simülasyon, seçtiğiniz jant iç genişliği, lastik genişliği ve jant sistemi için kesiti ve uyum durumunu gösterir. Lastik şeklini, yanal desteği ve uyumsuzlukları görmek için farklı eşleşmeleri deneyin. Diyagram seçtiğiniz ölçüleri korur, onları öneriyle değiştirmez. Tek en uygun genişlik ve normal aralık için hesaplama sekmesini kullanın. Simülasyon açıklama amaçlıdır ve kesin ürün kontrolünün yerini tutmaz.</p>",
      },
    ],
  },
  zh_cn: {
    pageId: 'guides-tireguides-tire-rim-width-compatibility',
    routePath: '/tools/tire-rim-width-compatibility-engine',
    title: "外胎与车圈宽度选择 FAQ",
    subtitle: "了解尺寸选择、标准正常配合范围、最佳宽度与模拟图示",
    items: [
      {
        id: 'tire-rim-width-faq-80',
        question: "28C 外胎能装在 25 mm 内宽的无钩车圈上吗？",
        answer: "<p>本页展示的 Schwalbe 05/2024 ETRTO 对照表将 28 mm 外胎对应到 16–23 mm 内宽，因此 28／25 mm 不在该表范围内；25 mm 内宽列从 29 mm 胎宽开始。这个参考表不能替每个型号作安装批准，装配前仍须核对具体外胎与车圈制造商的无钩兼容要求。</p>",
      },
      {
        id: 'tire-rim-width-faq-90',
        question: "28C 公路外胎在这个计算器中推荐多大的车圈内宽？",
        answer: "<p>当前计算器为 28C 外胎选出 21 mm 内宽。按页面显示的每侧约 3 mm 圈壁估算，对应约 27 mm 外宽，输入的胎宽仍为 28 mm；ISO 正常宽度范围另列为 15–23 mm。单一选值是本页推荐，不是 ISO 规定的通用最佳尺寸，也不代表所有具体型号都获准配合。</p>",
      },
      {
        id: 'tire-rim-width-faq-100',
        question: "车圈内宽会让同一条外胎的实测宽度改变多少？",
        answer: "<p>更换车圈内宽可能改变同一条外胎的实测宽度，但不存在对所有外胎都成立的“内宽每增加 1 mm，胎宽固定增加 0.4 mm”。胎体结构和制造商标定尺寸所用的测量车圈都会影响结果。本计算器保留你选定的胎宽，不会自动把 28C 或 35C 改成更大的数值；判断实际间隙或气动尺寸时，应查产品实测资料或测量装配后的外胎。</p>",
      },
      {
        id: 'tire-rim-width-faq-110',
        question: "只知道外胎尺寸，或者只知道车圈内宽，应该怎么选？",
        answer: "<p>已知外胎时，选择外胎宽度和车圈系统，查看对应的最佳车圈内宽与标准正常配合范围。已知车圈内宽时，切换到按内宽选外胎，选择内宽和车圈系统，查看对应的最佳胎宽与标准正常配合范围。用途会随尺寸自动判断，无需再手动选择。</p>",
      },
      {
        id: 'tire-rim-width-faq-120',
        question: "25C、35C 和英寸规格在选择器里是什么意思？",
        answer: "<p>本页将 25C 按 25 mm 胎宽、35C 按 35 mm 胎宽计算，不再额外放大成另一种胎宽。选择器同时列出毫米和英寸对应值，选中后按毫米统一计算。这里只选择宽度；外胎与车圈的胎圈座直径还必须一致，不能因为宽度相同就把不同直径的规格互换。</p>",
      },
      {
        id: 'tire-rim-width-faq-130',
        question: "车圈内宽和外宽有什么区别，为什么结果会提到每侧约 3 mm？",
        answer: "<p>内宽是车圈内侧两边之间的宽度，外宽是车圈外侧两边之间的宽度。本页按每侧约 3 mm 估算圈壁，所以估算外宽 = 内宽 + 6 mm；例如 19 mm 内宽对应约 25 mm 外宽。这是用于解释窄胎气动匹配的估算，实际圈壁厚度和外宽应以具体车圈资料或测量为准，不能把估算值当作实测值。</p>",
      },
      {
        id: 'tire-rim-width-faq-140',
        question: "标准正常配合范围和最佳宽度，应该看哪一个？",
        answer: "<p>先看“正常配合范围与标准参考”卡片，确认尺寸组合是否在列出的 ISO 宽度范围内；再看“最佳宽度”，了解本页针对该尺寸给出的单一推荐。标准范围回答哪些名义尺寸可以配合，不表示范围内每个尺寸的支撑或轮廓效果都一样。最佳值也要与正常范围对照，具体型号仍需满足制造商要求，不能仅凭宽度表承诺不会脱胎。</p>",
      },
      {
        id: 'tire-rim-width-faq-150',
        question: "30C 及以下的 105% 气动匹配怎样计算？",
        answer: "<p>本页的 105% 匹配仅用于 30C 及以下，包含 30C。已知车圈时，目标胎宽 = 估算车圈外宽 × 1.05；已知外胎时，目标车圈外宽 = 胎宽 ÷ 1.05，再扣除两侧圈壁得到目标内宽。结果选取最接近目标的整数规格，输入胎宽本身保持不变。这个气动选值方法与 ISO 正常配合范围分开显示。</p>",
      },
      {
        id: 'tire-rim-width-faq-160',
        question: "超过 30C 的宽胎怎么推荐，为什么有时没有最佳值？",
        answer: "<p>超过 30C 后不再套用 1.05。页面根据尺寸自动进入砾石、山地、Plus 或雪地宽胎对应的匹配路径，结合该用途的宽度配合资料给出单一推荐。当前资料不足以支持单一推荐时，会保留正常配合范围并说明暂无最佳值，不把范围中任意一个数字当作最佳，也不把暂无推荐等同于无法安装。</p>",
      },
      {
        id: 'tire-rim-width-faq-170',
        question: "有钩和无钩应该怎样选择？装内胎能把无钩变成有钩吗？",
        answer: "<p>按实际车圈结构选择：HOOKED 是有钩，HOOKLESS 是无钩。点击车圈系统旁的问号可以查看两种结构的图片说明。装入内胎不会改变车圈结构，也不会让未获准用于无钩车圈的外胎自动变得适用。宽度计算之外，还应核对该外胎型号是否获准用于对应车圈系统。</p>",
      },
      {
        id: 'tire-rim-width-faq-180',
        question: "DT Swiss 和 Schwalbe 参考表为什么与计算结果分开？",
        answer: "<p>这两个页签展示各自发布的宽度组合资料，用来对照其来源和适用范围。宽范围描述可能的尺寸组合，不代表每个组合都是最佳。计算页的正常范围和单一最佳值来自现有计算结果，不通过 DT Swiss 或 Schwalbe 展示表重新计算，也不会因切换参考页签而改变推荐。</p>",
      },
      {
        id: 'tire-rim-width-faq-190',
        question: "模拟页的搭配图有什么用途？",
        answer: "<p>模拟页展示你自己选择的车圈内宽、外胎宽度和车圈系统所形成的截面与配合状态。可以尝试不同搭配，观察胎形、侧向支撑和不匹配情况；图示始终保留你选定的尺寸，不会偷偷替换成推荐尺寸。要查单一最佳宽度与标准正常范围，请查看计算页；模拟图是示意，不能代替具体型号的安装核对。</p>",
      },
    ],
  },
}
