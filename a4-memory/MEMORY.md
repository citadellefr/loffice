# Mémoire du projet (export a4)

Vue générée par a4 — ne pas éditer (outils remember / forget, `a4 mem`, panneau Mémoire).

## convention

### corpus/
- **m256** 📌 loffice: compilations, analyses and tests go through the forge machine (human's request, 06/12/2026), launched from the root of the repo or worktree, never from dart/. forge falls back to the poste on its own if it doesn't answer within 5 s. - Go: `forge run --avec corpus/files -- nix shell nixpkgs#go nixpkgs#gcc -c sh -c 'GOWORK=off go vet ./pkg && GOWORK=off go test -race -short ./pkg'`. - `--avec corpus/files` sends the git-ignored corpus. Without it, the corpus tests are skipped ("no corpus"). corpus/ must be a real directory, not a symlink. - Dart: `forge run -- nix shell nixpkgs#flutter -c sh -c 'cd dart && flutter pub get && flutter analyze && flutter test test/x_test.dart'`. The Dart tests read ../testdata. - Limit: 5 GB of RAM per forge job. - Tests stay targeted to the affected packages and run only once (m200). The a4 test guard refuses `go test ./...` even through forge. check: lines follow the same form. — _orchestra_

## piège

### (général)
- **m263** (dormante : jamais utile, 0/8) forge exécute un par un les runs lancés depuis le même répertoire : plusieurs jobs run d'une même tâche s'attendent au lieu d'avancer en parallèle. Mieux vaut un seul job qui lance ses parties en parallèle. — _ag1, t76_
- **m302** Banc Chromium piloté par CDP : un raccourci avec modifiers=2 seul ne fait rien sans accessibilité, il faut envoyer un vrai rawKeyDown/keyUp de Control autour de la touche. — _ag1, t90_
- **m304** (dormante : jamais utile, 0/8) Quand forge est injoignable, `forge run` exécute en local via systemd-run, qui remplace les `${VAR}` des arguments de la commande par l'environnement du poste (vide) et `$$` par `$` : dans un script passé à `sh -c`, écrire `$VAR` sans accolades (un `-fuzz "^${target}\$"` devient `-fuzz "^$"` et « réussit » sans rien fuzzer). — _ag3, t98_
- **m333** Sonde du corpus (shared/sonde-corpus_probe_test.go.txt) : forum-mso-en4-134670.xlsx dépasse le délai de 30 s par classeur et manque au passage complet ; le relancer seul avec PROBE_ONLY et PROBE_TIMEOUT=8m. — _ag3, t96_

### .github/workflows/ci.yml
- **m308** (dormante : jamais utile, 0/8) CI loffice (setup-go check-latest) : govulncheck v1.1.4 et le fuzz dépendent du dernier patch Go 1.26.x (le 1.26.8 de nixpkgs donne 8 vulnérabilités stdlib atteignables et un faux « context deadline exceeded » en fin de -fuzztime, golang/go#75804, corrigé en 1.26.12). Pour jouer les jobs go, bench et fuzz hors de GitHub, lancer depuis la racine d'une copie de loffice `sh ci-go.sh lint|race|tests|bench|fuzz1|fuzz2` (script du dossier shared du système loffice), qui force GOTOOLCHAIN au dernier patch. — _ag3, t98_

### dart/
- **m2** (à_revérifier) Flutter et Dart ne sont pas dans le PATH de cette machine : préfixer toute commande flutter ou dart, dart format et analyze compris, par `nix shell nixpkgs#flutter -c`. — _orchestra_

### dart/analysis_options.yaml
- **m6** (à_revérifier) dart format ne lit formatter.page_width (200) de dart/analysis_options.yaml qu'après `flutter pub get` (sinon largeur 80, sans message) : formater avec la version de Flutter de la CI (3.47.4, job flutter de .github/workflows/ci.yml) par `cd dart && flutter pub get && dart format lib test`. Relancer ensuite flutter analyze, car à 200 il peut laisser des `if` sans accolades sur plusieurs lignes (curly_braces_in_flow_control_structures). — _ag1, t1_

### dart/lib/src/excel/editor.dart
- **m284** (dormante : jamais utile, 0/8) Web xlsx, sémantique activée : un texte injecté sans touche avant que le champ de cellule existe est perdu par le navigateur (rien n'arrive à l'application) ; un clavier à touche morte est juste. Ne pas prendre l'échec d'un robot pour un défaut. — _ag1, t88_

### dart/lib/src/text/composition.dart
- **m283** (à_revérifier) trame regroupe l'annulation par l'horloge réelle (moins de 800 ms, session.dart `edit`), sauf pour un accent composé ou une saisie par méthode d'entrée, que les éditeurs docx et pptx de loffice gardent en un seul pas quel que soit le délai (dart/lib/src/text/composition.dart). Pour les autres frappes, le résultat de Ctrl+Z d'un test ou d'un banc navigateur varie donc avec la charge : un test qui veut deux pas doit attendre plus de 800 ms (850 ms dans dart/test/composed_undo_test.dart). — _ag1, t88_
- **m301** (à_revérifier) Flutter web avec accessibilité activée : le champ de l'arbre sémantique (SemanticsTextEditingStrategy du moteur 3.47) n'écoute pas les événements de composition, les valeurs reçues ont composing = -1..-1. loffice relit la plage dans la page (page_field_web.dart, Composition.read) ; un test widget le simule avec pageComposing. — _ag1, t90_

### dart/lib/src/text/edited_text.dart
- **m266** (à_revérifier) Flutter web : le moteur choisit son champ de saisie une seule fois (HybridTextEditing.strategy est late final), au premier usage. Si la sémantique est activée après, c'est toujours le TEXTAREA.flt-text-editing qui saisit ; un nœud champ de texte annoncé focalisé lui vole alors le focus et coupe les accents composés. — _ag1, t77_
- **m267** (à_revérifier) Flutter web avec sémantique : la frappe va au champ de l'arbre d'accessibilité, donc un éditeur qui dessine son texte lui-même doit l'exposer par EditedTextSemantics (dart/lib/src/text/edited_text.dart), sinon les lettres sont perdues. Un nœud champ de texte sans isEnabled = true est disabled dans le DOM et ne reçoit ni focus ni frappe. — _ag1, t77_

### dart/test/number_format_test.dart
- **m329** (à_revérifier) dart/ : les tests qui lisent testdata par dart:io ne tournent pas avec --platform chrome ; pour vérifier le web, copie temporaire du test avec le JSON embarqué, Chromium pris dans /nix/store via CHROME_EXECUTABLE. — _ag1, t94_

### formula/classes.go
- **m299** (à_revérifier) Engine.Crosses juge le genre du résultat final et les croisements : un agrégat sur un tableau calculé rend false (SUM(SEQUENCE(3)), SUM(T(SEQUENCE(3)))). Pour tester qu'une fonction propage le genre tableau, la mettre au premier niveau de la formule dans TestCrosses. — _ag2, t81_
- **m346** loffice formula : quand classes.go relit une formule (parse avec marks=true), un argument référence, ANCHORARRAY ou UNIQUE peut être enveloppé dans un atExpr ; un test de sa forme syntaxique dans reading.call doit d'abord le déballer (voir spilled), sinon FORMULATEXT affiche un « @ » de trop. — _ag1, t104_

### formula/eval.go
- **m352** formula : table() charge 1 cellule faite par cellule à chaque appel, donc MAP sur 10 000 valeurs d'un VLOOKUP ou COUNTIF sur 10 000 lignes rend #NUM! alors que SUM dans le même MAP est calculé (constaté au 27/12/2026). — _ag1, t106_

### formula/eval_test.go
- **m269** (à_revérifier) loffice/formula : l'aide de test eval() (formula/eval_test.go) applique c.scalar au résultat et réduit un tableau à une cellule ; pour vérifier un résultat de plage, appeler c.Eval ou passer par ARRAYTOTEXT. — _ag2, t78_

### formula/fn_date.go
- **m355** (à_revérifier) Go : time.Time.Sub sature à 292 ans ; un numéro de série de date se calcule sur les secondes Unix (daysFrom dans formula/fn_date.go), sinon toute date après 2192 est fausse et les boucles sur des coupons ne finissent pas. — _ag1, t106_

### formula/fn_lambda.go
- **m338** (à_revérifier) (dormante : jamais utile, 0/8) loffice/formula : sans le correctif de t106 (commit 0d34759), le budget compte chaque appel d'un LAMBDA mais pas la relecture d'une plage à chaque appel : MAP(SEQUENCE(1000),LAMBDA(r,SUM(A1:A10000))) prend 12 s. Si formula/budget.go n'a pas c.readCells, le défaut est toujours là (au 27/12/2026, le correctif était sur a4/loffice/ag1, pas encore sur main). — _ag3, t102_

### formula/fn_text.go
- **m294** (à_revérifier) (dormante : jamais utile, 0/8) formula : strings.ToLower change la longueur en octets de certaines lettres (Ⱥ, ẞ, İ) ; une place trouvée dans le texte en minuscules ne s'applique pas à l'original. cuts() (fn_text.go) parcourt les deux lettre à lettre. — _ag2, t81_
- **m356** formula et xlsx n'ont aucun recover() : un panic dans une fonction de formule fait tomber le calcul ; ne pas convertir en int un nombre donné par la formule sans le borner (1E+300 devient négatif). — _ag1, t106_

### formula/functions.go
- **m292** (à_revérifier) Avec byValue, une référence à une cellule vide arrive à f en TypeBlank, comme un argument omis. Si les deux diffèrent (WEEKDAY(d,Z1) donne #NUM!, WEEKDAY(d,) le type 1), lire l'omission dans prepare, sur les arguments d'origine (voir dayKindFunction, formula/fn_date.go). — _ag4, t83_

### formula/range_test.go
- **m293** (à_revérifier) (dormante : jamais utile, 0/8) formula : TestFunctionsOfHugeArguments (range_test.go) appelle toute fonction sur 70 000 cellules avec une limite de 64 Mo et 10 s ; une fonction passée en byValue doit donc allouer peu par élément (ex. : analyser un code de format une fois, aide formatting() de fn_text.go ; ne pas reconstruire un texte agrégé à chaque élément, ce que seul le mode sans -short détecte pour 2 arguments). — _ag2, t81_

### opc/
- **m309** (dormante : jamais utile, 0/8) loffice : la limite par défaut MaxPartSize est 64 MiB (20a75c3) ; une feuille de 100k×20 pèse ~72 Mo, donc loffice peut enregistrer un classeur qu'il refuse ensuite de rouvrir avec les limites par défaut (un bench ou un test de grand classeur doit passer ses propres opc.Limits). — _ag3, t98_

### xlsx/
- **m10** Dans loffice (et ses worktrees a4), lancer go avec GOWORK=off : le go.work parent (/home/me/Code/Citadelle/go.work) ne les inclut pas, et go build/vet/test échouent sinon (« directory prefix . does not contain modules listed in go.work »). `go test ./xlsx` sans -short dure ≈ 4 min, et la suite corpus complète de xlsx sous -race ≈ 18 min en local : lancer en async ou avec un délai long (go test -timeout 25m, timeout_s=1800). dotnet, qpdf, soffice et unzip ne sont pas installés : les obtenir par nix (nix shell nixpkgs#dotnet-sdk_8 etc.) ; pour lire un xlsx du corpus sans unzip, python3 -I avec zipfile. — _ag6, t6_
- **m343** loffice : depuis un worktree a4, git ne marche pas sur forge (.git est un fichier pointeur vers le poste). Pour comparer le corpus avant/après, exporter HEAD en local (`git archive HEAD -- . ':!corpus'`) dans un sous-dossier temporaire du worktree, y poser la sonde avec le glob ../../corpus/files, et lancer les deux dans un seul `forge run --avec corpus/files --recup <sorties>`, sans recopier le corpus. — _ag1, t103_

### xlsx/calc.go
- **m321** (dormante : jamais utile, 0/8) Excel enregistre #SPILL! comme t="e" #VALUE! avec vm= vers xl/richData/rdrichvalue.xml (errorType 8). Un écart « #VALUE! enregistré, #SPILL! calculé » du corpus n'est donc pas une erreur du moteur si errorType vaut 8. — _ag4, t91_
- **m324** (à_revérifier) Comparer un recalcul aux valeurs enregistrées d'un classeur : remplacer d'abord les "v" des cellules à formule par une sentinelle (tree.Apply, ot.OpCel), sinon une cellule non recalculée passe pour juste. — _ag1, t92_

### xlsx/corpus_test.go
- **m281** loffice : l'instantané de mcp__a4__run (merge_checks lancés par run compris) n'emporte pas corpus/files (ignoré par git), même avec `forge run --avec corpus/files` : les tests du corpus y sont alors sautés sans échec, ou forge échoue. Commencer cmd par `mkdir -p corpus && cp -r --reflink=auto /home/me/Code/Citadelle/loffice/corpus/files corpus/files` (copie, pas de lien symbolique), puis effacer cette copie à la fin. — _ag3, t89_

### xlsx/fuzz_test.go
- **m311** (dormante : jamais utile, 0/8) loffice : en 30 s de fuzz sur le poste, les cibles xlsx FuzzOpen/FuzzParts, docx FuzzOpen et pptx FuzzOpen ne font qu'une dizaine d'exécutions (legacy FuzzWorkbook environ 200) : leur « ok » couvre très peu ; un défaut de ces cibles peut être intermittent. — _ag3, t98_

### xlsx/moves_test.go
- **m116** loffice : les tests qui lisent corpus/files (ignoré par git : xlsx, pptx/diagram_test.go) sont sautés sans échec quand le corpus manque (worktree neuf : « no corpus ») et ceux de xlsx aussi sous -short, ce qui ne prouve rien. Vérifier `ls corpus/files`, sinon `mkdir -p <wt>/corpus && cp -al /home/me/Code/Citadelle/loffice/corpus/files <wt>/corpus/files` (pas de lien symbolique, à cause de forge), puis lancer sans -short (`forge run --distant --avec corpus/files -- … go test -run TestCorpus -v ./xlsx`, environ 105 s). Avant tout rm -rf de <wt>/corpus/files, vérifier `readlink <wt>/corpus` : un lien vers le dépôt principal fait effacer son vrai corpus (incident du 01/12). TestCorpusMoves n'appelle pas Calc.Follow : pour valider les tableaux, passer par sent() de xlsx/tables_test.go. — _oa, t17_

## contrat

### dart/lib/src/text/composition.dart
- **m303** (à_revérifier) trame v0.7.0 : une modification annulée dans le même pas (insertion puis suppression avec continues) laisse un pas d'annulation au delta vide ; undo ne l'écarte pas et un Ctrl+Z ne change rien à l'écran. — _ag1, t90_

### formula/budget.go
- **m262** loffice/formula : chaque formule a un budget de cellules (formula/budget.go : maxHeld tenues à la fois, maxMade produites en tout), au-delà duquel elle rend #NUM!, même sous IFERROR ou COUNT. Une fonction qui crée un tableau passe par c.newTable ou c.room ; un travail qui ne crée aucune cellule (relire une série pour chaque résultat, boucler sur un nombre saisi) se compte avec c.spend(n), c.later() laissant gratuit le premier résultat tiré d'une série. — _ag1, t76_
- **m351** formula : la relecture d'une plage ou d'un tableau compte dans le budget (1/8 de cellule faite par cellule, première lecture du calcul gratuite). Une fonction qui parcourt une plage passe par c.eachOf, ou par c.readCells(a, c.reread(), f), jamais par Book.Cells directement. — _ag1, t106_

### formula/classes.go
- **m276** (à_revérifier) Formule ordinaire (ni cm ni t="array") : Engine.set la réécrit une fois par ordinary() (formula/classes.go), qui croise avec la ligne ou la colonne de la cellule toute plage donnée là où une valeur seule est attendue ; eval, zip et combine n'ont rien à savoir. La table classes donne une lettre par argument : v valeur seule, r plage ou tableau tel quel, a tableau (rien n'est croisé dessous), V et R comme v et r mais croisés même sous un a, t valeur ou tableau (plage de plusieurs cellules : #VALUE!) ; la dernière lettre se répète, une paire entre parenthèses. Une fonction absente de la table attend des valeurs seules partout : en ajouter toute nouvelle qui prend une plage ou un tableau, et la mettre dans gives si elle rend un tableau ou une référence. SetDynamic, formules matricielles, noms définis, mises en forme conditionnelles et validations ne sont jamais croisés. — _ag2, t79_

### formula/eval.go
- **m279** (à_revérifier) Moteur formula : le + unaire d'une plage de plusieurs cellules rend un tableau (Eval de unaryExpr), celui d'une cellule seule rend sa référence. Une fonction qui refuse une plage mais accepte un tableau (ISEVEN, ISODD) ne regarde que le type de la valeur, jamais l'écriture de son argument. — _ag2, t79_

### formula/fn_logic.go
- **m261** (à_revérifier) loffice, paquet formula (t76, 25/12/2026) : IF, IFERROR et IFNA combinent condition, branches et repli élément par élément (combine, partagé avec zip) ; chaque branche est évaluée au plus une fois, seulement si une cellule la prend, et une branche non évaluée n'agrandit pas le résultat. — _ag1, t76_
- **m295** (à_revérifier) (dormante : jamais utile, 0/8) formula : N et T (aide referenced, fn_logic.go) lisent une plage par sa première cellule, même en formule ordinaire, et un tableau valeur par valeur ; classes.go les traite comme des arguments qui propagent la forme d'un tableau. — _ag2, t81_

### formula/fn_lookup.go
- **m291** (à_revérifier) (dormante : jamais utile, 0/8) ROW et COLUMN d'une plage de plusieurs lignes ou colonnes rendent un tableau de tous les numéros (c.places dans formula/fn_lookup.go) ; les fonctions non traitées valeur par valeur n'en prennent que le premier (c.number passe par c.scalar). — _ag3, t82_
- **m341** (à_revérifier) La recherche binaire d'Excel de XMATCH et XLOOKUP (search_mode 2 et -2) compare les clés de tous les types (nombres < textes < booléens) et n'enjambe que les vides et les erreurs, contrairement à MATCH, VLOOKUP et LOOKUP qui enjambent les autres types (preuve : corpus poi/xlookup.xlsx Sheet2!F2 = 0,22). — _ag1, t103_

### formula/functions.go
- **m289** (à_revérifier) Formules loffice : une fonction qui rend un résultat par valeur se déclare avec byValue(min, max, f) (formula/functions.go) et sa chaîne de classes dans `classes` (formula/classes.go) : les arguments v, V ou t arrivent à f en valeurs seules (diffusion de combine, #N/A au-delà d'un tableau trop petit), les r, R et a entiers ; t = une plage de plusieurs cellules donne #VALUE!, un tableau est accepté (Utilitaire d'analyse). Exemple : "ISEVEN": "t" et byValue(1, 1, func(c *Context, v []Value) Value {…}) ; une fonction qui lit ses plages une seule fois pour tous les résultats fixe `prepare` elle-même, comme ifs (formula/criteria.go) pour COUNTIF et SUMIFS. — _ag2, t80_

### formula/value.go
- **m328** (à_revérifier) (dormante : jamais utile, 0/8) loffice/formula : OFFSET et INDIRECT appelés avec un tableau d'arguments rendent un tableau de références (TypeRefs, formula/value.go), que seules les fonctions de readsRefs (formula/functions.go : SUBTOTAL, AGGREGATE, SUMIF(S), COUNTIF(S), AVERAGEIF(S), MINIFS, MAXIFS, COUNTBLANK, N, T) lisent une à une ; pour les autres et dans une cellule, c'est #VALUE!. — _a4, t87_

### mcp/
- **m5** (à_revérifier) Contraintes de l'hôte (serveur Citadelle, Héraut) pour le MCP de loffice : voie principale = http.Handler monté par le serveur et appelé par Héraut en HTTP depuis son conteneur (stdio = dev local seulement). mcp.Config.Authorize vérifie à chaque requête que le service appelant est autorisé par l'admin (modèle Services v3) et, quand la requête nomme un utilisateur et un document, que cet utilisateur peut le lire (le modifier si Write) et a consenti à ce que l'IA le fasse pour lui ; l'IA n'a aucun droit propre. Auteur Word = nom stable de l'IA, demandeur en métadonnée du lot, UndoMine par demandeur ; aperçu puis application avec version, échec sans écrasement ; délais de plusieurs dizaines de secondes ; rien d'exposé ni d'affiché si l'hôte n'active pas l'IA. — _orchestra_

### mcp/tools.go
- **m113** (à_revérifier) loffice MCP : l'outil select (curseur ou présence de l'IA) reste autorisé comme une lecture (Access.Write=false, aucun `write` déclaré dans mcp/tools.go), décision de l'hôte Citadelle : la présence ne modifie pas le document. — _orchestra_

### opc/encoding.go
- **m307** loffice : le modèle JSON ne porte que des chaînes UTF-8 valides ; opc.Package.Read (utf8XML) remplace les octets invalides d'une partie XML par U+FFFD, sinon l'aller-retour enregistrement/relecture diverge (trouvé par FuzzParts). — _ag3, t98_

### testdata/formula/formats-excel.json
- **m325** (à_revérifier) loffice : testdata/formula/formats-excel.json (ce qu'écrit Excel) a la forme de formats.json plus deux champs facultatifs, date1904 et bool (n≠0 = TRUE, évalué par TEXT). Il est lu par TestFormatsExcel (formula/numfmt_test.go) et, avec formats.json (régénéré par `go test ./formula -run FormatVectors -update`), par dart/test/number_format_test.dart : un cas ajouté doit passer en Go et en Dart. — _ag1, t92_

### xlsx/calc.go
- **m277** (à_revérifier) Une formule tapée est dynamique ; si son résultat tient dans une cellule, follow.mark (xlsx/calc.go) ne lui écrit cm et fa (fa = sa propre cellule) que lorsque Engine.Crosses dit que la lecture ordinaire pourrait donner autre chose, et les retire sinon : =SUM(IF(A1:A5>2,B1:B5,0)) porte cm, =SUM(A1:A5) et =A1+1 non. Sans cela, la formule changerait de résultat à la réouverture. — _ag2, t79_

### xlsx/external.go
- **m320** (à_revérifier) (dormante : jamais utile, 0/8) Liens externes du tableur (xlsx/external.go) : les formules [N]Feuille!A1 ne lisent le cache de xl/externalLinks qu'avec Document.NewCalc (sur le Document rendu par Open), pas avec la fonction NewCalc, où elles gardent seulement leur valeur enregistrée (Context.lose()) ; les feuilles externes ont des identifiants négatifs dans Value/Each/Size. La sonde de corpus (.a4/systems/loffice/shared/sonde-corpus_probe_test.go.txt) utilise NewCalc : un écart qu'elle montre sur une formule [1]Feuille!… peut être un artefact. — _ag4, t91_

### xlsx/looks.go
- **m280** Mises en forme conditionnelles (xlsx/looks.go) : la formule d'une règle est de type tableau (OpenOffice « Microsoft Excel File Format » 3.2.4), jamais ordinaire : aucune plage n'y est croisée avec la ligne de la cellule, et d'un tableau seule la première valeur compte, pour toutes les cellules de la règle. — _ag2, t79_

### xlsx/strings.go
- **m288** xlsx : la table des textes (sharedStrings) garde chaque <si> à son rang, doublons compris, et n'indexe que la première occurrence (xlsx/strings.go, writestrings.go ; correctif t89, commit 1ee80a4). Avec le code antérieur (v1.0.0 et suivantes), les classeurs dont la table avait des doublons, et eux seuls, ont pu être abîmés. — _a4, t89_

## décision

### (général)
- **m260** (dormante : jamais utile, 0/8) Le cache de build Go du poste est dans /data/go-build depuis le 25/12/2026 (accord de l'humain ; `go env -w GOCACHE=/data/go-build`, écrit dans ~/.config/go/env, valable pour tous les builds Go du compte), après 4 alertes disque en 3 jours sur /. Le vider ne libère donc plus rien sur / : sur une alerte a4, chercher ailleurs ce qui a grossi. Si /data manque de place, le vider sans redemander, mais seulement quand aucun build ne tourne (`pgrep -x 'go|compile|link'`), car il est partagé avec les autres systèmes. Revenir en arrière : `go env -u GOCACHE`. — _orchestra_
- **m313** (dormante : jamais utile, 0/8) loffice, publication d'une version : aucun tag de version n'est posé ni publié sans l'accord transmis par sys:main/orchestra. On pousse main seul, on attend la CI GitHub verte sur ce commit, puis seulement on lance la tâche kind=release qui pose le tag (un tag poussé avec main désignerait un commit non vérifié) ; elle reste en blocked jusque-là et rien n'est fusionné entre les deux. — _orchestra_

### CHANGELOG.md
- **m257** (à_revérifier) (dormante : jamais utile, 0/8) loffice n'a plus de CHANGELOG.md ni de dart/README.md (ménage md « strict minimum » demandé par l'humain, t74, 22/12/2026) : ne pas les recréer, même lors d'une montée de version ; l'historique des versions est dans git et les tags. — _ag1, t74_

### agent/
- **m3** (à_revérifier) Coédition IA dans loffice : l'IA est un participant de la salle du hub (paquet Go agent, en processus via un trame.Conn en mémoire) et passe par le même Check que les humains. Word : suivi des modifications signé de son nom (lots atomiques avec aperçu CriticMarkup). PowerPoint et Excel (sans suivi) : écriture directe mais visible (curseur et nom de l'IA, surlignage temporaire de ce qu'elle vient de modifier). « Annuler les miennes » (UndoMine) ne retire que ses éditions. Le serveur MCP est écrit à la main sans dépendance (http.Handler pour un hôte + cmd/loffice-mcp en stdio). Inspiré de WordCraft, Revise et Adeu ; pourquoi : réutiliser rebase, historique et UI d'acceptation existants. — _orchestra_

### formula/classes.go
- **m314** (à_revérifier) formula/classes.go : comme Excel (exceljet.net/articles/why-some-excel-functions-wont-spill), les fonctions de l'Utilitaire d'analyse refusent une plage passée directement (classe 't', #VALUE!), sauf PMT, CUMIPMT et XIRR ; GCD, LCM, MULTINOMIAL ('r') et les coefficients de SERIESSUM prennent aussi des plages. SQRTPI, QUOTIENT, MROUND et FACTDOUBLE, pourtant relevées sur cette liste, ne sont pas dans la table au 27/12/2026 (donc pas de #VALUE!). — _ag3, t86_

### formula/fn_stats.go
- **m347** (à_revérifier) loffice VAR*/STDEV* gardent le calcul en deux passes bien qu'Excel enregistre souvent les bits de la formule par somme des carrés (13/15 contre 4/15 dans le corpus) ; il en reste 8 écarts dans functions-excel-2010 et forcepoint97 (Sheet2!M44 et dépendants). — _ag1, t104_

## préférence

### (général)
- **m199** 📌 Économie de contexte, demandée par l'humain le 11/11/2026, pour les agents, les relecteurs, les subagents de fusion et l'orchestra. Ne jamais afficher un fichier entier de plus de 150 lignes, ni la sortie brute d'un test, d'un build ou d'un banc. Chercher avec grep -n, lire une plage (sed -n 'a,bp', ou Read avec offset/limit), envoyer les sorties longues dans un fichier filtré par grep ou tail -n 40. Ne pas relire un fichier déjà lu. — _orchestra_
- **m200** 📌 Tests allégés, chacun exécuté une seule fois (humain, 11/11/2026). Pas de suite complète : ni flutter test ou dart test sans cible, ni go test ./... du module. Lancer analyze ou vet, puis les tests ciblés des fichiers touchés et de leurs voisins, une seule fois, sans reprise « pour être sûr ». La suite complète reste aux merge_checks qu'a4 lance lui-même, sans modèle. — _orchestra_
- **m201** (dormante : jamais utile, 0/8) Charge et machine (humain, 11/11/2026). Au plus 3 à 4 agents actifs à la fois ; les sessions sont réparties entre les comptes du pool (claude1, claude2, claude3, shero) plutôt que concentrées sur un seul : l'orchestra fixe l'instance (paramètre instance) de chaque tâche selon l'usage des comptes (system_status), tâches opus sur le compte le moins consommé. La machine (31 Go, sans swap) est partagée : tout run de navigateur ou de VM se lance dans bancs.slice (`systemd-run --user --scope -q --slice=bancs.slice -p MemoryMax=6G -p MemorySwapMax=0 -- …`). Pas de banc pour un changement sans effet sur le client. — _orchestra_
- **m270** (dormante : jamais utile, 0/8) Profils de tâches (humain, 11/11/2026, précisé le 25/12/2026 : « trop d'opus »). Sonnet, le modèle par défaut, pour les tâches de tous les jours : sonnet/medium, ou sonnet/high si la tâche est délicate. Opus seulement pour ce qui demande de la réflexion ou qui est important (moteur de calcul, formats de fichiers, architecture) et pour le design ou l'UI ; jamais pour une tâche longue : une tâche opus de 240 requêtes à 150 k de contexte a épuisé une fenêtre de 5 h en 40 minutes. haiku/high, jamais haiku/medium, pour le trivial et le mécanique (renommages, déplacements purs, mises en forme, petites relectures). — _orchestra_

### agent/
- **m114** (à_revérifier) Coédition IA (décision de l'humain, 04/11) : l'IA écrit en direct dans le document même quand d'autres personnes l'ont ouvert ; aucune attente ni verrou parce que des humains sont présents dans la salle. — _orchestra_

### chart/
- **m186** (à_revérifier) Portée de la v1.0 de loffice, fixée par l'humain (publiée le 11/11/2026, puis 1.1.0 le 13/11) : stabilité (aucun panic, aucun bug connu), fidélité des fichiers Office à l'aller-retour et à l'édition, manques fonctionnels comblés ; l'API Go/Dart n'a pas à être figée. Les formats .doc, .ppt, .xlsb et ODF sont repoussés après la 1.0 (non pris en charge) ; les graphiques chartex sont en lecture seule. — _orchestra_
