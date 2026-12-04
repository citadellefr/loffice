# Mémoire du projet (export a4)

Vue générée par a4 — ne pas éditer (outils remember / forget, `a4 mem`, panneau Mémoire).

## convention

### (général)
- **m73** xlsx : les notes et fils de commentaires sont les champs de cellule "note" ({author,text,shape}) et "thread" ([{id,author,date,text,done}]), jamais ensemble ; ils suivent donc lignes et colonnes sans code propre. Le writer (xlsx/comments.go) régénère comments, threadedComments, persons, VML et rels quand les cellules changent ou que des lignes bougent ; moveParts ne touche plus ni comments ni VML. Une nouvelle clé de cellule doit aussi entrer dans cellKeys de check.go (m43). — _ag5, t15_

### agent/helpers_test.go
- **m53** (à_revérifier) Les tests de l'agent ont des golden dans agent/testdata. testdata/sample.docx est généré par buildSample (helpers_test.go) ; `GOWORK=off go test ./agent -update` les réécrit. Lancer -update seul, sans -race ni -count : un golden écrit pendant une course reste faux. — _ag5, t23_

### agent/sheets.go
- **m133** formula.ParseArea n'accepte pas une ligne ou colonne seule (« 5 », « C ») comme plage de lignes : agent/sheets.go les double (« 5:5 ») puis exige area.Rows ou area.Cols, ce qui refuse aussi une plage de cellules passée à delete_rows. — _ag2, t26_

### agent/sheets_test.go
- **m129** Tests xlsx de l'agent : attendre le recalcul du hub en interrogeant Range jusqu'à ce que la cellule ait la valeur ET la formule attendues, car la valeur seule peut déjà être la bonne avant que le Follower réécrive la formule décalée par un insert/delete. — _ag2b, t26_

### dart/lib/src/excel/editor.dart
- **m178** (à_revérifier) Dart (excel/editor.dart) : une suite d'éditions qui doit s'arrêter au premier refus de la session s'applique avec `.every(_edit)` et non `forEach` (insertTableEdits, totalsEdits) ; sinon la ligne de total d'un tableau est ajoutée malgré un refus. Les autres `_edit` du dossier sont des appels uniques. — _a4, t43_

### dart/lib/src/excel/formula_text.dart
- **m26** Fonction Excel ajoutée au package Go formula : son nom français va dans la table Dart `_functions` de dart/lib/src/excel/formula_text.dart (le package Go ne connaît que les noms anglais ; la table est une bijection, deux noms anglais ne peuvent partager un nom français). Si elle date d'Excel 2010 ou après, la déclarer aussi dans `newer` (formula/rewrite.go, rempli par init ; contient en plus ANCHORARRAY et SINGLE) et dans `_newer`/`_windowed` du fichier Dart, qui doivent rester alignés ; sinon une formule saisie est enregistrée sans préfixe _xlfn. Ne pas confondre avec `prefixes` de formula/fn_eng.go (préfixes du système métrique). — _ag2, t8_

### dart/test/chart_extended_test.dart
- **m218** Tests de peintre Dart : utiliser un Canvas espion (noSuchMethod) avec un ColorContext à schéma d'accent non vide, sinon aucune forme remplie n'est vue. (Pour lancer dart/flutter sans PATH, voir m2.) — _ag1, t55_

### formula/fn_securities.go
- **m57** formula : les fonctions de titres (PRICE, YIELD, COUP*, DURATION, ACCRINT) partagent le type `bond` de formula/fn_securities.go (dates des coupons précédent/suivant, nombre de coupons, décompte des jours par base 0-4). Les fonctions escomptées passent par `Context.discounted` et `Context.yearFrac`, extrait de YEARFRAC dans fn_date.go. — _ag5, t9_

### formula/structured.go
- **m90** (à_revérifier) formula : les références structurées (formula/structured.go) sont calculées si le Book ou la Source implémente formula.Tables (Table(name), TableAt(sheet,row,col)) ; sans Tables, l'évaluation rend ErrUnsupported. resolve(tb, s, pos) donne la zone, relue à chaque Eval ; seules les dépendances (Engine.readsTable) sont figées à Set, donc l'engin doit être reconstruit (ou ses formules reposées) quand un tableau change de zone ou de colonnes. — _ag6, t17_

### tools/validate/run.sh
- **m121** (à_revérifier) Validation Open XML SDK hors CI : tools/validate/run.sh [dossier [famille...]] (familles opc, pptx, xlsx, legacy, docx, charts) écrit ce que les tests du corpus réécrivent et éditent (LOFFICE_OUT, LOFFICE_EDITED, LOFFICE_MOVED), compile Validate.dll une fois dans <dossier>/validate et valide ; dotnet n'est pas dans le PATH, le script le prend de nix (`nix shell nixpkgs#dotnet-sdk_8`). Les familles peuvent tourner en parallèle avec un même dossier ; opc (3641 fichiers) prend ~25 min, le total ~35 min. À la main, les deux dossiers de Validate.dll doivent porter les mêmes chemins relatifs, et corpus/files est un lien que find ne suit pas (utiliser un glob Go). — _ag4, t29_

### xlsx/links.go
- **m78** (à_revérifier) xlsx : les liens hypertexte sont le champ `link` de la cellule ({"url"|"loc","tip"}), lu par Document.links (xlsx/links.go) qui retire de la feuille les hyperlinks éditables ; ceux sur plus de 1024 cellules ou à adresse non canonique restent dans le XML de la feuille. Une fusion vérifiée par merges.apply (xlsx/merges.go) compare aux fusions de l'arbre. — _ag3, t14_

### xlsx/tables.go
- **m89** (à_revérifier) xlsx : les tableaux (ListObjects) sont l'attribut "tables" de leur feuille. Un tableau d'ID 0 ou inconnu est créé à la sauvegarde (writetables.go), et un tableau lu absent de l'attribut voit sa part supprimée. Le décalage par insertion ou suppression de lignes et colonnes est fait par le suivi serveur (Calc.Follow, tablefollow.go, Table.shifted). Le mover de moves.go ne décale plus que les tableaux que l'arbre ne porte pas. — _ag6, t17_

### xlsx/tables_test.go
- **m107** Pour tester une édition xlsx comme le serveur la traite : moveRows (Check, Apply, Moved) puis Calc.Follow(e, nil). Le helper sent() de xlsx/tables_test.go le fait ; apply() de edit_test.go ne lance ni Moved ni Follow. — _ag6, t17_

## piège

### (général)
- **m21** La machine n'a pas unzip. Pour lire un xlsx du corpus, utiliser python3 -I avec zipfile. — _ag5, t5_
- **m74** xlsx notes : l'index "shape" d'une note est son rang dans l'ordre (ligne, colonne) du fichier lu, pas l'ordre de comments.xml, sinon une réécriture (qui émet dans l'ordre des cellules) change l'arbre relu (TestCorpusRewrite). Un fil lu dans un fichier a une note fantôme tc={GUID} qu'on ne lit pas comme une note. — _ag5, t15_

### agent/agent.go
- **m50** (à_revérifier) agent/agent.go : un client trame qui réutilise peer.Client doit reprendre la numérotation n de ses ops à partir du champ ack de la trame doc (ou vider Client). Le hub (room.apply) ignore sans répondre (ni ack ni nack) un op dont n <= acks[Client], et le client attend alors indéfiniment. — _ag5, t23_

### agent/edit.go
- **m52** (à_revérifier) agent/edit.go removeRange : un flux Word garde toujours sa marque finale, qui ne part qu'avec le flux entier, et seulement si un autre flux termine son parent (un body ou un tc finit par un paragraphe). Supprimer le dernier paragraphe d'un flux retire donc la marque du précédent et le contenu, et la marque finale reprend les attributs du précédent ; en Direct, state.follow suit les ids par la marque, si bien que le survivant garde l'id du paragraphe supprimé. — _ag5, t23_
- **m190** loffice agent : revises() (t36) compte l'op "delete", qui sert aussi aux slides. Le nœud docx behalf ne doit être ajouté que pour Word (!a.direct()), sinon le Check pptx refuse la suppression d'une slide (ErrReadOnly). — _ag2, t26_

### agent/helpers_test.go
- **m131** (à_revérifier) Dans les tests agent, human.edit envoie depuis la dernière version lue par le humain, pas la version courante : le hub transforme donc son op, et un Ins At=3 peut atterrir ligne 4. Consommer les frames op avec human.next("op") jusqu'à la version de l'agent avant d'envoyer une op positionnelle. — _ag2, t26_

### agent/sheets_test.go
- **m183** Revue de fusion loffice : git diff et les fichiers lus doivent venir de la tête de branche ET du résultat fusionné. Une branche a4 peut passer ses tests seule et ne plus compiler sur main (helper de test du même nom dans le même paquet) ou reposer sur une règle du Check que main a changée. Simuler la fusion dans un clone jetable (git clone puis git merge) avant le verdict. — _oa, t26_

### agent/slides.go
- **m150** (à_revérifier) pptx : les enfants d'un nœud master ne sont pas que ses layouts, les formes du masque (sp, pic…) y sont aussi (pptx/pptx.go) ; pour lister les dispositions (agent/slides.go), filtrer Type=="layout". Les fixtures testdata/pptx ont des masques sans forme et ne révèlent pas le cas : tester sur corpus/files/python-pptx (ex. mst-placeholders.pptx). — _ag2, t26_

### chart/testdata/
- **m224** (à_revérifier) (dormante : jamais utile, 0/8) Open XML SDK (tools/validate) sur le chartex : les valeurs de cx:binning (binSize, binCount, underflow, overflow) sont le texte de l'élément (`<cx:binSize>3</cx:binSize>`), pas un attribut val ; le préfixe cx1 de mc:Requires doit être déclaré (xmlns:cx1="http://schemas.microsoft.com/office/drawing/2015/9/8/chartex") ; les id de cNvPr de l'AlternateContent doivent être uniques. Pour valider des fixtures sans original, passer en 1er argument un dossier de fichiers de même nom (testdata/*/blank|transitional) et LOFFICE_EDITED=1. — _ag1, t55_

### corpus/
- **m250** Dans les worktrees d'agents loffice (.a4/systems/loffice/agents/agN/wt), corpus/ est tantôt une vraie copie (260 Mo, ignorée par git), tantôt un lien symbolique vers /home/me/Code/Citadelle/loffice/corpus (ag3, ag5 au 01/12/2026). Avant tout rm -rf de <wt>/corpus/files, vérifier readlink <wt>/corpus : sinon on efface le corpus du dépôt principal (incident du 01/12, restauré par cp -al depuis ag1). Pour gagner de la place, préférer cp -al depuis le dépôt principal. — _orchestra_

### dart/
- **m2** dart/ Flutter et Dart ne sont pas dans le PATH de cette machine. Soit `nix shell nixpkgs#flutter -c flutter test` depuis loffice/dart (suite complète ≈ 1 min 40), soit ajouter au PATH /nix/store/x8cc2489gk0lhbgm5q3y7pxfb7v9r706-flutter-wrapped-3.47.4-sdk-links/bin (Flutter 3.47.4, Dart 3.13.3) avant flutter test / dart analyze. — _orchestra_

### dart/analysis_options.yaml
- **m6** dart format ne lit formatter.page_width de analysis_options.yaml qu'après `flutter pub get` (il lui faut .dart_tool/package_config.json) ; sans cela le réglage est ignoré silencieusement et la largeur reste 80. — _ag1, t1_

### dart/lib
- **m7** Le reformatage Dart à page_width 200 peut laisser des `if` sans accolades sur plusieurs lignes, que flutter_lints signale (curly_braces_in_flow_control_structures) : relancer flutter analyze après dart format. — _ag1, t1_

### docx/fuzz_test.go
- **m160** Fuzz docx/pptx : une exécution = 3 Open + 2 écritures (~20 000 à 30 000 allocs) ; débit mesuré au-dessus de 100 exec/s, sans comportement quadratique (profil go test -cpuprofile, benchmark FuzzOpen). Les « 0 exec/s » vus pendant ~30 s sont la minimisation des entrées intéressantes, que go ne compte pas, surtout sur une machine chargée : ce n'est pas un blocage. — _a4, t32_

### formula/engine.go
- **m19** (à_revérifier) formula : les plages sont évaluées paresseusement, et la conversion scalaire (Context.scalar) lit les cellules après Eval. Tout état « en cours de calcul » (busy, pile) doit donc être levé après le remplissage de la valeur (fill), pas juste après Eval. — _ag5, t5_
- **m65** (à_revérifier) formula/engine.go : Calc rend dynamique toute formule tapée par le client, même scalaire (xlsx/calc.go, SetDynamic), donc un parcours de tout e.spills par cellule, formule ou lecture de plage devient quadratique : les parcours doivent porter sur e.spread, l'index des formules dynamiques dont la plage, voulue ou déversée, dépasse leur cellule. e.spread est tenu à jour par spreads (set et spill) ; une formule redevenue d'une cellule n'en sort qu'à la fin de Recalc. BenchmarkFollow ne charge que des formules lues du fichier ; pour mesurer les formules saisies (Calc.set typed=true), utiliser BenchmarkFollowTyped (xlsx/calc_test.go), un collage OpCel de milliers de formules. — _ag6, t6_

### formula/eval.go
- **m172** formula : c.table (et c.grid) rogne les colonnes d'une référence de lignes entières (drapeau Rows) à la largeur utilisée de sa propre feuille, donc deux aires de même forme sur deux feuilles peuvent donner des tables de largeurs différentes. Un appelant qui fixe lui-même la forme (tables() pour COUNTIFS/SUMIF) doit effacer Rows/Cols avant c.table (fn_stats.go) ; SUMPRODUCT(Feuil1!1:1,Feuil2!1:1) rend encore #VALUE! (fn_math.go compare les formes après rognage), défaut non corrigé. — _ob, t33_

### formula/fn_array.go
- **m139** SORT décroissant met les vides en tête (TestArrays le fixe) : sur une colonne entière, la table compacte ne peut pas répéter sa dernière ligne, d'où sortedRows dans fn_array.go. — _ag4, t33_

### formula/fn_array_test.go
- **m100** Dans formula/eval_test.go et fn_array_test.go, evalTable applique l'intersection implicite (c.scalar) au résultat d'une plage : un test ne peut pas attendre une plage multi-cellules d'XLOOKUP ; il faut un tableau (matrice) ou une fonction. — _ag1, t12_

### formula/fn_finance2_test.go
- **m58** Les exemples de la doc Microsoft sont parfois des valeurs d'Excel arrondies à sa propre tolérance (XIRR 0.373362535 alors que la racine exacte est 0.3733625335) ou tronquées (TBILLYIELD, MIRR) : les tests comparent à la demi-unité du dernier chiffre écrit. — _ag5, t9_

### formula/fn_lambda_test.go
- **m93** (à_revérifier) In formula tests, do not name a defined name FACT (or any other built-in Excel function): the builtin is called instead of the name, and the engine reads no dependencies. — _ag5, t11_

### formula/fn_logic.go
- **m231** formula/fn_logic.go : IF dont la condition est un tableau (et IFERROR/IFNA dont le 2e argument est un tableau) évalue la branche une fois par cellule (mapValues, c.branch) : coût quadratique (IF(A1:B3000+1,A1:B3000+1,A1:B3000+1) prend 10 s et 5 Go) et, avec des branches tableaux, des tableaux imbriqués (SUM(IF(A1:D10>0,A1:D10+1,0)) = 0). Défaut présent sur main, non corrigé par t33. — _ag4, t33_

### formula/fn_special.go
- **m27** math.Erfcinv de Go perd ses chiffres dans la queue (il calcule Erfinv(1-x)) : pour une normale inverse précise à 1e-9, affiner le résultat par Halley sur la CDF calculée avec Erfc (normInv, formula/fn_special.go). — _ag2, t8_

### formula/fn_stats.go
- **m169** formula : depuis les tables compactes, deux aires de même forme n'ont pas forcément la même longueur de Cells (c.table tient les lignes de la feuille + une vide répétée, selon R1). Pour lire plusieurs aires en parallèle (SUMIF, COUNTIFS), itérer sur Rows*Cols avec At(i/Cols, i%Cols), jamais indexer Cells[i] d'une table par l'indice d'une autre. — _ag4, t33_

### internal/xmldom/xmldom_test.go
- **m37** loffice : opc importe internal/xmldom (opc/strict.go). Un test d'internal/xmldom ou d'internal/xmltok (package interne) ne doit donc pas importer opc, sinon il y a un cycle d'import en test. Pour lire un zip dans ces tests, utiliser archive/zip. — _ag1, t7_

### mcp/office_test.go
- **m132** Un test d'annulation xlsx doit vérifier toute la grille, pas une cellule : après une annulation fausse, B1 peut valoir la bonne valeur par hasard alors que lignes et colonnes sont restées décalées. — _ag2, t26_

### pptx/builtin_test.go
- **m42** (à_revérifier) pptx TestBuiltinStyles compare builtin_styles.dart à la sortie de dartStyles (pptx/builtin_test.go), qui imite dart format : un id par ligne, sauf si la liste tient dans dartPageWidth (200, le page_width de dart/analysis_options.yaml). Changer ce page_width ou reformater builtin_styles.dart casse le test ; garder la constante alignée. — _a4, t27_

### pptx/corpus_test.go
- **m213** Les tests pptx qui construisent writer{} à la main (corpus_test.go) doivent initialiser spids, sinon panic dans writer.shape. — _ag2, t53_

### pptx/pptx.go
- **m217** (à_revérifier) Un graphique chartex est empaqueté dans un mc:AlternateContent (xlsx : ancre de dessin, pptx : spTree, docx : w:r) dont le Choice contient le graphicFrame ; il faut passer par chart.FindRef(graphicData) et par pptx chartChoice() pour retrouver le cadre, sinon le graphique est ignoré. — _ag1, t55_

### pptx/transition_test.go
- **m122** (à_revérifier) (dormante : jamais utile, 0/8) `-run Edits` de pptx (CI, run.sh) n'écrit que 2 fichiers édités ; TestTransitions et TestComments écrivent aussi avec LOFFICE_EDITED (saveCorpus) mais sous des noms (comments/two.pptx) sans original : le validateur les ignore. Copier la sortie en <dossier>/poi/aptia.pptx pour la valider. — _ag4, t29_

### pptx/write.go
- **m212** pptx dropStaleTiming/pruneAnimation (suppression d'une forme animée) et animation.go `without` (suppression d'effets dans la liste) doivent rester équivalents : le test TestDeleteShapesAsDeleteEffects compare les deux sur tous les sous-ensembles de formes ; le transfert de nodeType ne doit se faire qu'au niveau groupe et étape, pas tmRoot/mainSeq. — _ag2, t53_

### tools/validate/Program.cs
- **m204** (à_revérifier) Les graphiques écrits par python-pptx/POI portent des c:axId négatifs, invalides pour l'Open XML SDK. Changer le type renomme l'élément de tracé (c:barChart → c:lineChart) et déplace donc ces erreurs ; tools/validate/Program.cs (Unplaced) ignore ce nom d'élément pour ne pas les compter comme nouvelles. — _ag3, t45_

### xlsx/
- **m10** Dans loffice (et dans ses worktrees a4), lancer go avec GOWORK=off : le go.work parent (/home/me/Code/Citadelle/go.work) n'inclut ni loffice ni les worktrees, et go build/vet/test échouent sinon (« directory prefix . does not contain modules listed in go.work »). `go test ./xlsx` sans -short dure ≈ 4 min : le lancer en arrière-plan ou avec un délai long. dotnet, qpdf et soffice ne sont pas installés : nix est disponible (nix shell nixpkgs#dotnet-sdk_8 etc.) pour les obtenir sans toucher au système. — _ag6, t6_

### xlsx/calc.go
- **m23** (à_revérifier) xlsx : le writer ne doit jamais réécrire le texte d'une formule lue d'un fichier, sinon TestCorpusRewrite échoue (LibreOffice écrit par exemple ISO.CEILING sans préfixe). Les préfixes _xlfn. sont posés à la saisie, par Calc via formula.Stored, et seulement pour les formules tapées par le client. — _ag6, t6_
- **m40** (à_revérifier) xlsx : Calc.Follow doit flusher après chaque ins/rem de l'édit (f.shift puis f.flush). Sinon les décalages successifs lisent le texte non décalé de l'arbre et le dernier écrase les précédents dans f.cells. Le book "moves" est posé par workbook.moved (format.go) avant calc.Follow, pour survivre à un panic du calcul. — _ag3, t28_
- **m148** Le coût d'un renommage de feuille sur 100 000 formules vient surtout de formula.Rename (réécriture des textes) et du Set de chaque formule dans Calc.rebuild, pas de la recherche des cercles (≈ 60 ms). BenchmarkRenameSheet et BenchmarkOpenFormulas (xlsx/calc_test.go) le mesurent. — _ag3, t34_
- **m175** (à_revérifier) (dormante : jamais utile, 0/8) loffice xlsx : quand des lignes ou colonnes sont supprimées (rem), le Follower (xlsx/calc.go shift, éditions sid 0) réécrit les formules des autres cellules (parfois en #REF!) et décale ou retire aussi valid, cf, charts, filter, tables, print, names, le nœud looks et les attributs m/fa des cellules. Réinsérer les lignes ne répare rien : l'inverse d'un rem (agent/direct.go inverse, state.unshifted) doit reposer ces attributs et les formules cassées (state.broken : celles dont Shift(-n) puis Shift(+n) ne redonne pas le texte). Le Check refuse d'écrire charts, qui part dans Record.Lost. — _ag2, t26_

### xlsx/chartbook_test.go
- **m203** (dormante : jamais utile, 0/8) Dans les tests xlsx du dépôt loffice, la feuille du classeur de test s'appelle « Feuille1 » et non « Sheet1 » : une référence de graphique « Sheet1!… » ne la trouve pas (ErrChartLayout dans chartbook). — _ag3, t45_

### xlsx/check.go
- **m43** (à_revérifier) xlsx : Document.Check (xlsx/check.go) refuse toute clé de cellule absente de cellKeys (check.go:265). Une nouvelle clé du modèle de cellule (par ex. cm) doit y être ajoutée, sinon toute édition qui la porte est refusée (« this part of the workbook cannot be edited ») ; TestCorpusEdits, lancé seulement sans -short, le détecte. — _ag6, t6_

### xlsx/validation_test.go
- **m111** (à_revérifier) xlsx tests : le paquet xlsx a déjà une fonction de test `validation(fields string)` (validation_test.go) ; un nom de fonction non test `validation` dans le paquet fait échouer la compilation des tests mais pas go build. Lancer go vet ./xlsx après un renommage. Dans moveRows des tests, At est 1-based pour OpIns/OpRem sur les lignes (At:1 insère avant la ligne 1). — _ag2, t40_

## contrat

### agent/
- **m5** (à_revérifier) Contraintes de l'hôte (serveur Citadelle, Héraut) pour le MCP de loffice : voie principale = http.Handler monté par le serveur, Héraut l'appelle en HTTP depuis son conteneur (stdio = dev local seulement) ; autorisation à deux niveaux par une fonction de l'hôte à chaque requête (service appelant autorisé par l'admin, modèle Services v3, + droits de l'utilisateur « au nom de » sur ce document ; l'IA n'a aucun droit propre) ; écriture refusée si l'utilisateur n'a pas consenti ; auteur Word = nom stable de l'IA, demandeur en métadonnée du lot, UndoMine par demandeur ; aperçu→application avec version/ETag, échec sans écrasement ; délais de plusieurs dizaines de secondes ; rien d'exposé ni d'affiché si l'hôte n'active pas l'IA. — _orchestra_

### agent/direct.go
- **m130** UndoMine en édition directe : chaque utilisateur a une pile. Ses annulations s'enchaînent, la dernière d'abord, et ne sont jamais rebasées sur ses propres lots : rebaser sur eux perd de l'information, par exemple deux réécritures du même texte donnent « UnAlpha ». Seule une édition étrangère les traverse, en descendant la pile avec l'édition transformée à chaque étage (rebaseMine, rebase). — _ag2, t26_
- **m192** loffice agent : UndoMine reposant telle quelle une valeur d'avant (texte de formule, valid, cf, plage fa…), qui contient des références absolues, refuse avec ErrChanged quand un humain a inséré ou supprimé depuis des lignes ou colonnes ; le rebase OT déplace la cellule mais pas le texte, et les décalages du Follower passent en server=true sans passer par overlap. Sont couverts : formule f, plage fa, fusion m, attributs valid/cf/filter/tables/print/charts, names (state.moves dans clash). — _ag2, t26_

### agent/edit.go
- **m152** Record.Lost (agent) liste ce qu'UndoMine a annulé sans pouvoir le refaire : les notes d'une slide et les commentaires d'autrui, que le Check pptx interdit de recréer. L'outil MCP undo_mine l'affiche avec « Not restored ». — _ag2, t26_
- **m166** (à_revérifier) loffice agent : le planner ne supprime directement que les insertions de l'agent faites pour le même utilisateur (docx.BehalfOf == lot, ou même date que le lot) ; sinon la suppression est une révision de suivi (jamais d'effacement sans trace). — _ag1, t36_

### agent/slides.go
- **m134** Participant IA dans PowerPoint et Excel : agent/slides.go, agent/sheets.go et agent/direct.go (édition directe), avec leurs outils MCP (mcp/tools.go, tous avec schéma). L'annulation (UndoMine) d'une suppression de lignes/colonnes xlsx ne se réduit pas à ins + cellules + formules : voir m175 pour ce que le Follower décale ou retire aussi. — _a4, t26_

### agent/state.go
- **m51** (à_revérifier) Le paquet loffice/agent donne aux paragraphes des ids pN qui suivent leur marque, et aux tableaux des ids tN. Ces ids et les versions (jeton de session-n) ne valent que pour un même Agent : une autre session renumérote. Le Journal (Options.Journal) transmet de session en session le « au nom de » des révisions. — _ag5, t23_

### chart/chartex.go
- **m216** Les graphiques chartex (cx:chartSpace) sont lus en lecture seule : chart.Chart.Extended() est vrai, chart.Patch refuse CXNS, xlsx checkChart ne tolère qu'un JSON identique et internal/chartpart renvoie ErrReadOnly pour tout changement de contenu ; seul le cadre (déplacement/redimensionnement) est modifiable. — _ag1, t55_
- **m219** Graphiques chartex (Excel 2016) : Go les lit en lecture seule (chart/chartex.go, voir m216) et Dart les dessine (chart_painter.dart → chart_extended.dart : waterfall, histogram/pareto, boxWhisker, funnel, treemap, sunburst) ; regionMap n'est pas dessiné, _substitute affiche « Carte non affichée ». Le panneau d'édition est désactivé pour un tracé extended (chart_tabs.dart, excel/editor.dart). Le corpus libreoffice/forum-mso-de-138303.pptx contient un vrai chartex dans un mc:AlternateContent de premier niveau avec un repli p:pic : il est lu comme cadre de graphique (TestFallbackPicture, voir m217). (t55) — _a4, t55_

### chart/edit.go
- **m141** (à_revérifier) Dans chart.Patch et refresh, une série est identifiée par son index (c:idx), pas par sa position : un client qui ajoute une série doit lui donner un index que le tracé n'a pas, sinon elle reprend l'élément de cet index avec sa mise en forme. Dart : ChartEdits.setSeries. — _ag1, t18_

### dart/lib/loffice.dart
- **m214** (à_revérifier) IA visible dans les éditeurs Dart : ils prennent `AiParticipant? ai` (id + nom, exporté par loffice.dart) ; sans lui aucun élément propre à l'IA n'apparaît. chrome/ai.dart porte tout le partagé : peerColor/peerLabel (couleur aiColor et libellé « ✦ nom » du pair reconnu par son id), paintTag (étiquette), AiAvatar, et AiMarks (lit les marques `recent` de l'eph, fondu sur 4 s). Excel et PowerPoint recréent leurs AiMarks quand `ai` change (_watchAi dans didUpdateWidget) ; Word lit widget.ai au tracé. — _a4, t60_

### dart/lib/src/excel/formula_text.dart
- **m29** Noms français dans la table `_functions` de dart/lib/src/excel/formula_text.dart : T.TEST et CHISQ.TEST ne sont pas traduits (leurs noms de compatibilité sont TEST.STUDENT et TEST.KHIDEUX) ; les pages Microsoft fr-FR laissent aussi DROP et EXPAND non traduits, et leurs noms EXCLURE et ETENDRE viennent d'autres sources, à vérifier avec Excel FR. — _ag2, t8_

### dart/lib/src/pdf/canvas.dart
- **m207** (à_revérifier) (dormante : jamais utile, 0/8) Export PDF (Dart) : PdfExport.ignored (Set<Ignored>, enum de pdf/canvas.dart) et PdfExport.missing (caractères sans police) disent ce que l'export a écarté. wordPdf, deckPdf et workbookPdf prennent `PdfExport? export`, et les trois éditeurs appellent showExportNotice(messenger, _s, pdfExport) (chrome/export_notice.dart), qui montre dans un SnackBar l'avis de strings.exportNotice(missing, ignored), null si rien n'a été écarté. — _a4, t59_
- **m251** Moteur PDF (Dart) : tiled(shader, TileSpec) (ImageTile, PatternTile, pdf/canvas.dart) mémorise la mosaïque d'un shader, que PdfCanvas écrit en motif PDF (PdfDocument.tiling) ; le moteur ne la redit pas. Un PNG opaque non entrelacé (gris ou palette jusqu'à 8 bits, RVB 8 bits, sans tRNS) est intégré tel quel en FlateDecode avec prédicteur (PdfDocument.png, _pngFrame) ; les autres images passent par le décodage du moteur, avec un masque alpha si elles ne sont pas opaques. — _librarian_

### dart/lib/src/powerpoint/animation_sequence.dart
- **m226** (à_revérifier) Diaporama Dart : AnimationSequence(slide) découpe l'attribut animations en pas (clic ouvre un pas, with part avec l'effet de tête, after à la fin de ce qui précède ; les effets avant le premier clic forment un pas auto). sequence.looks(done, elapsedMs) rend Map<idForme, ShapeLook> ; SlidePainter.paint(canvas, slide, looks:) dessine les formes de premier niveau selon leur look (opacité 0 = non dessinée) ; les vignettes et l'aperçu de transition n'en passent pas. Un preset inconnu d'entrée ou de sortie retombe sur Fondu, un preset inconnu d'accentuation ou de trajectoire sur la pulsation d'échelle. — _ag6, t54_

### dart/lib/src/powerpoint/animations_pane.dart
- **m220** (à_revérifier) PowerPoint (Dart) : AnimationsPane (powerpoint/animations_pane.dart) liste les effets de l'attribut `animations` de la diapo dans l'ordre et envoie à chaque édition la liste entière (Change.set sur la diapo, null si vide). Il ajoute à la forme seule sélectionnée (hors cellule) les effets de la galerie que Go sait écrire (entrées : Apparition, Fondu, Entrée brusque des 4 côtés, Zoom ; sorties : Disparition, Fondu), réordonne, supprime et change le déclencheur ; délai et durée sont gelés pour un effet qui porte un `xml`. (t53) — _a4, t53_

### dart/lib/src/word/layout.dart
- **m241** Word (Dart) : habillage carré d'une image sur un paragraphe qui change de page. Dans `_para` (word/layout.dart), au changement de page ou de colonne le paragraphe est re-layouté autour des exclusions de la nouvelle page, rognées à la hauteur du haut de la première ligne suivante (`_around(plain, top, cut)`) : les lignes de la page suivante reprennent toute la largeur, celles de la page d'ancrage gardent le contournement. Si le paragraphe part entier (i == 0), il est re-layouté à `_y + space`, pas à l'ancien `top`. Test : word_layout_test.dart balaie 1 à 79 lignes de remplissage, dont le cas d'une note de bas de page qui repousse le paragraphe. WordEditor.now (défaut DateTime.now) rend les dates de champs testables. (t63, t65) — _a4, t65_

### docx/behalf.go
- **m165** (à_revérifier) loffice docx : l'attribution « au nom de » d'une révision de l'agent est un nœud `behalf` (parent doc, id déterministe docx.BehalfNode(auteur, date, utilisateur)) écrit dans w:docVars de settings.xml (variable loffice.behalf.<id>) ; docx.BehalfOf(tree, auteur, date) la relit. Check refuse un nœud behalf d'un autre auteur, sa suppression et sa modification ; l'id déterministe fait refuser par le hub un doublon. Agent.date() saute les dates déjà prises. Options.Journal ne sert plus qu'à la monotonie des dates. — _ag1, t36_
- **m187** docx : à l'enregistrement, writer.liveBehalf ne garde que les nœuds behalf dont (auteur, date UTC) est porté par une révision (w:ins/w:del/…PrChange) d'une partie wordprocessingml du paquet ; settings.xml est réécrit si cet ensemble diffère de celui lu. BehalfOf compare aussi auteur et date du nœud (l'id FNV-32 seul peut collisionner). — _ag5, t48_

### docx/write.go
- **m229** (dormante : jamais utile, 0/8) Champs Word : la liste blanche d'édition de docx/write.go accepte les champs TOC, SEQ, REF, PAGEREF, les signets et les caractères de champ créés par un client ; docx/builtin.go définit les styles TOC 1 à 3. Côté Dart (word/fields.dart), updateFields(doc, layout, strings, {now, where}) rend l'édition qui met à jour dates et heures, numéros de SEQ, textes de REF, pages et tables des matières (signets _Toc créés ou réutilisés), en laissant tels quels les champs en erreur ; insertToc insère une table des matières (tocInstructions = TOC \o "1-3" \h). — _a4, t57_

### drawingml/effect.go
- **m196** Ombres externes DrawingML : drawingml.ReadShadow (drawingml/effect.go) lit l'a:outerShdw d'un a:effectLst en Shadow{Color, Blur, Dist, Dir} (Blur et Dist en EMU) et ShapeProps l'expose dans l'attribut « shadow ». Côté Dart, ShapeStyle.shadow (powerpoint/deck.dart) est peint par DrawingPainter.shadow (drawing/paint.dart, appelé par slide_painter.dart : ombre du remplissage, ou du contour si la forme n'a pas de remplissage) et passe au PDF par PdfCanvas drawShadow/_blur (pdf/canvas.dart). — _a4, t49_

### format.go
- **m9** Hub (format.go) : un panic de Open, Check, Encode, Follow, media ou addPicture rend une erreur, pile journalisée par slog, au lieu de tuer le serveur ; le helper guard (format.go) est différé dans open et dans chaque méthode, texte et CSV compris. Si Follow panique, Calc.Refresh (xlsx/calc.go) recalcule les formules du classeur depuis l'arbre. — _a4, t2_

### formula/engine.go
- **m60** (à_revérifier) formula/engine.go : Engine.run calcule une liste de formules (all) par tour de déversement. Les cercles se cherchent sur all, pas sur e.dirty : ordre de lecture (Kahn) puis components (Tarjan) sur le reste ; join remet cf.circle à nil à chaque tour. Les cercles dynamiques (INDIRECT/OFFSET) sont trouvés à l'évaluation par loop, à partir de la pile e.stack, et fusionnés. Sans Options.Iteration, les cellules d'un cercle valent 0 ; avec, resolve les recalcule jusqu'à Count tours ou jusqu'à un écart < Delta, et e.again relance un second passage. Le recalcul again ne vide pas e.filled, qui garde les cellules qu'un déversement a libérées. — _ag6, t6_
- **m147** formula.Engine.Known(circular) donne au nouvel engin les cercles de celui qu'il remplace et marque le scan fait ; Calc.Follow s'en sert quand l'édition ne fait que renommer des feuilles ou régler l'itération (mêmes positions, mêmes lectures), sinon Circular() refait un scan complet. Exception : si un texte (formule, nom défini, validation…) cite un nom que prend une feuille renommée, sheetsChanged() renvoie vrai, graph passe à vrai et Known n'est pas appelé. — _ag3, t34_

### formula/eval.go
- **m232** (à_revérifier) formula : Table (value.go : held, cut, blankTail, At) ne porte que les premières lignes remplies d'une plage, le reste étant un blanc répété ; Context.table (eval.go) rogne une plage de lignes ou colonnes entières à la taille utilisée de sa feuille (pour tables(), voir m172). Bornes mémoire : maxCells (1<<20) ne limite que les tableaux faits d'après une taille demandée ou une zone clairsemée, une zone au moins à moitié remplie (crowded) étant admise car sa mémoire est proportionnelle au classeur ; newTable (eval.go), seule fabrique de tables dont la taille logique dépasse les cellules tenues, rend nil, donc #NUM!, au-delà de maxSize (1<<22) cellules, ce qui borne aussi tout parcours par Rows×Cols (eachOf). c.array rend un tableau dense ou #NUM! sans changer la forme d'une référence explicite, et c.pair lit deux tables appariées en ignorant les paires vides au-delà des lignes tenues. Tests (formula/range_test.go) : essayer les formules hostiles sur A:XFD (1,7e10 cellules logiques), pas seulement sur MUNIT. — _ag4, t33_

### formula/fn_lambda.go
- **m95** (à_revérifier) Formules LAMBDA : un appel à une fonction inconnue est d'abord résolu comme un nom défini contenant une LAMBDA (Context.named), sinon ErrUnsupported ; les valeurs TypeLambda ne sortent jamais du calcul (cellule, scalar(), cellValue du moteur → #CALC!). Côté Dart (formula_text.dart), les noms de fonctions inconnus gardent leur casse dans les deux sens de traduction. — _ag5, t11_
- **m171** formula (fn_lambda.go) : MAP, BYROW et BYCOL donnent à la LAMBDA des références, non des valeurs, quand l'argument est une plage à une zone : type `operand` (c.operand ; sub, at, line) = une cellule pour MAP, une ligne ou colonne pour BYROW/BYCOL ; tout autre tableau garde ses valeurs. Les plages de lignes ou colonnes entières sont bornées à la feuille par c.trim (eval.go), que c.table réutilise. — _a4, t41_

### formula/functions.go
- **m164** (à_revérifier) CELL, INFO et SHEETS sont marquées `structural` (formula/functions.go), pas `volatile` : le moteur ne les recalcule (Engine.Structural()) que lorsque les feuilles du classeur changent, pas à chaque édition (×70-80 sur 100 000 formules sinon). Calc (xlsx/calc.go) implémente SheetCount() et FileName(sheet) (« [nom.xlsx]Feuille », "" sans nom) ; formula.Options.FileName est renseigné par le hub (format.go) avec path.Base du fichier servi, et engineBook les transmet à la source. — _a4, t38_

### formula/parse.go
- **m35** (dormante : jamais utile, 0/8) formula : MaxDepth = 64 borne l'imbrication des fonctions et des parenthèses (ErrDepth, formula/parse.go). Des tests de fuzz (fuzz_test.go) couvrent formula, xlsx, chart, docx et pptx. — _a4, t4_

### formula/rewrite.go
- **m94** (à_revérifier) formula.Stored adds _xlpm. in front of LET/LAMBDA parameters and their uses in scope (rewrite.go params()), and _xlfn. in front of LET, LAMBDA, MAP, REDUCE, SCAN, BYROW, BYCOL, MAKEARRAY, ISOMITTED; the parser strips _xlpm. from names without a sheet. — _ag5, t11_

### internal/chartpart/chartpart.go
- **m205** (à_revérifier) (dormante : jamais utile, 0/8) Graphiques docx/pptx (internal/chartpart) : le nœud porte « chart » (modèle chart.Chart, patché sur la seule partie) et « chartData » ({categories, series:[{index,name,values}]}, absent sans classeur incorporé ou pour une disposition non simple). Toute modification des données sans chartData est refusée par ErrReadOnly. En docx, le graphique est un nœud de type « chart » placé après le corps, que l'image désigne par img.chartNode. — _ag3, t45_

### internal/xmltok/xmltok.go
- **m92** Ouverture des fichiers qu'Office ouvre : xmltok accepte un DOCTYPE sans entité ni définition externe (token Doctype, ignoré par les lecteurs) et Unescape garde le contenu des CDATA ; opc lit les parties XML en UTF-16 (BOM) ou ISO-8859-1/windows-1252 (opc/encoding.go : utf8XML, déclaration réécrite en UTF-8 à la lecture seulement), et checkProlog refuse un DOCTYPE qui déclare des entités ou a une définition externe. — _a4, t30_

### legacy/xlscond.go
- **m185** legacy (.xls) : le bloc de format de nombre d'un DXFN de mise en forme conditionnelle (DXFNumIFmt ou DXFNumUsr, MS-XLS 2.5.95/99/101) devient le numFmt du <dxf> de la règle (xlscond.go : conditionalStyle, conditionalFormat ; xlsstyle.go : book.format, partagé avec style()) ; le bloc d'alignement (8 octets) est sauté, sinon il décale bordure et motif. Une liste de validation écrite dans l'enregistrement DV est une chaîne dont les valeurs finissent à un nul et dont les espaces de tête ne font pas partie (xlsvalid.go : dvFormula), comme dans Excel et LibreOffice. — _a4, t44_

### mcp/tools.go
- **m113** (à_revérifier) loffice MCP : l'outil select (curseur ou présence de l'IA) reste autorisé comme une lecture (Access.Write=false), décision de l'hôte Citadelle : la présence ne modifie pas le document. Aucun tag de version loffice (v0.12.0…) ne doit être posé ni publié sans l'accord transmis par sys:main/orchestra. — _orchestra_

### opc/strict.go
- **m36** opc : dans un paquet OOXML Strict (Package.Strict(), opc/strict.go), Read rend chaque partie XML traduite en Transitional (espaces de noms, types de relations, pourcentages DrawingML « 75% » → 75000) et Set/Add retraduisent en Strict ; les lecteurs et writers des formats ne voient donc que du Transitional. La traduction (Package.translate(contentType, data, toStrict bool)) passe par xmldom et ne touche que xmlns*, le Type des Relationship, les attributs uri et les pourcentages, jamais le texte ; comparer e.Space avec l'URI du sens d'entrée (Strict à la lecture, Transitional à l'écriture), car Set sur xmlns ne met pas à jour Element.Space. Table et liste des attributs pourcentage : opc/strict.go. — _ag1, t7_

### pptx/animation.go
- **m211** Slide pptx : attribut JSON `animations` = liste ordonnée d'Effect {target (id du nœud forme), para{from,to}, class entr|emph|exit|path, preset, subtype, trigger click|with|after, delay, dur, xml}. xml présent = effet opaque (XML de confiance, seul le déclencheur s'applique). Les cibles sont des ids de nœuds ; l'écriture les convertit en cNvPr via writer.spids ; Check refuse ErrAnimation ; Follow retire les effets des formes supprimées avec pptx.without. — _ag2, t53_

### pptx/pptx.go
- **m38** (à_revérifier) loffice pptx : l'attribut « xml » d'une forme (XML brut hors texte) n'est pas mis à jour par OpSet avant la sauvegarde. Après une édition, l'arbre en mémoire diffère donc de sa relecture. Pour tester une réécriture, comparer la relecture à celle d'un fichier de référence qui a reçu les mêmes éditions. — _ag1, t7_

### xlsx/calc.go
- **m11** (à_revérifier) Formule dynamique Excel 365 dans l'arbre xlsx : l'ancre porte f, fa (aire déversée) et cm=1, et les cellules déversées n'ont que v. Une formule tapée par le client (OpCel avec f chaîne) est dynamique. Calc pose fa et cm, et le writer crée xl/metadata.xml (XLDAPR) dès qu'une cellule réécrite a cm et f (xlsx/metadata.go). — _ag6, t6_

### xlsx/charts.go
- **m142** (à_revérifier) checkChart (xlsx/charts.go) ne re-borne pas ce qu'un graphique garde de la version courante de l'arbre (comparaison JSON de chaque Data, titres égaux) : un graphique lu du fichier hors bornes ou une référence #REF! après suppression de lignes reste éditable. Seuls les nouveaux Data sont bornés, et maxChartRead limite les cellules lues anew par édit. — _ag1, t18_

### xlsx/check.go
- **m106** (à_revérifier) xlsx Check (check.go, shifts > 0 && shifts < len(e)) refuse une édition qui mêle insertion ou suppression de lignes/colonnes (OpIns/OpRem) et autres changements : un client envoie deux éditions, l'insertion seule puis le reste (cf. insertTableEdits/totalsEdits de dart/lib/src/excel/tables.dart). Les tests Dart qui n'appliquent l'édition qu'en local (tree.apply) ne voient pas ce refus. (t17) — _ag6, t17_

### xlsx/validation.go
- **m84** (à_revérifier) xlsx : la validation de données est le champ "valid" de la feuille (ex "lists", renommé en t16 ; xlsx/validation.go, dart/lib/src/excel/validation.dart) et la mise en forme conditionnelle le champ "cf" ; tous deux sont éditables, vérifiés par checkValidations/checkConditionals. Une règle dont le JSON est inchangé (priorité ignorée) garde son élément cfRule d'origine (cellIs, containsText, extLst x14 ; xlsx/writeconditional.go) ; seules les règles neuves reçoivent un cfRule et un <dxf> écrit par styleWriter.dxf. — _ag1, t16_
- **m110** (à_revérifier) xlsx : writeValidations (xlsx/validation.go) ne retire que les éléments dataValidation que le modèle lit (eachValidation → ok) ; les non lus (type inconnu, formule manquante, etc.), dans dataValidations ou x14 extLst, restent dans le XML avec leur sqref décalé ou retiré par mover.sheet (moves.go) avant l'écriture. Le test TestValidationKept (rules_test.go) utilise rulesBookWith(t, listed, extended) pour en injecter. — _ag2, t40_

### xlsx/writebook.go
- **m253** xlsx/writebook.go : freePrefix choisit, pour l'espace de noms des relations, un préfixe que ni la racine ni les attributs des feuilles n'utilisent ; sinon la réécriture du classeur rendrait lisible une feuille conservée telle quelle dont le r:id n'est pas résolu. — _librarian_

### xlsx/xlsx.go
- **m20** (à_revérifier) xlsx : l'attribut book "iterate" ({"count","delta"} ou absent) reflète calcPr iterate/iterateCount/iterateDelta, avec les valeurs par défaut d'Excel 100/0.001. L'attribut book "circular" ({sheetId:["A1"…]}) est dérivé : posé par NewCalc et Follow, l'éditeur s'en sert pour avertir. — _ag5, t5_

## décision

### agent/
- **m3** (à_revérifier) Coédition IA dans loffice : l'IA est un participant de la salle du hub (paquet Go agent, en processus via un trame.Conn en mémoire), passe par le même Check que les humains, et écrit dans Word en suivi des modifications signé de son nom (lots atomiques avec aperçu CriticMarkup, UndoMine). Le serveur MCP est écrit à la main sans dépendance (http.Handler pour un hôte + cmd/loffice-mcp en stdio). Inspiré de WordCraft, Revise et Adeu ; pourquoi : réutiliser rebase, historique et UI d'acceptation existants. — _orchestra_

## préférence

### (général)
- **m198** 📌 Profils de tâches demandés par l'humain le 11/11/2026, pour économiser l'usage. Par défaut sonnet/medium ; sonnet/high pour une tâche délicate ; haiku/high, jamais haiku/medium, pour le trivial et le mécanique (renommages, déplacements purs, découpage de gros fichiers, mises en forme, petites relectures). Opus seulement par exception justifiée, quand sonnet a échoué ou qu'un bug subtil est identifié, et jamais pour une tâche longue : une tâche opus de 240 requêtes à 150 k de contexte a épuisé une fenêtre de 5 h en 40 minutes. — _orchestra_
- **m199** 📌 Économie de contexte, demandée par l'humain le 11/11/2026, pour les agents, les relecteurs, les subagents de fusion et l'orchestra. Ne jamais afficher un fichier entier de plus de 150 lignes, ni la sortie brute d'un test, d'un build ou d'un banc. Chercher avec grep -n, lire une plage (sed -n 'a,bp', ou Read avec offset/limit), envoyer les sorties longues dans un fichier filtré par grep ou tail -n 40. Ne pas relire un fichier déjà lu. — _orchestra_
- **m200** 📌 Tests allégés, chacun exécuté une seule fois (humain, 11/11/2026). Pas de suite complète : ni flutter test ou dart test sans cible, ni go test ./... du module. Lancer analyze ou vet, puis les tests ciblés des fichiers touchés et de leurs voisins, une seule fois, sans reprise « pour être sûr ». La suite complète reste aux merge_checks qu'a4 lance lui-même, sans modèle. — _orchestra_
- **m201** (dormante : jamais utile, 0/8) Charge et machine (humain, 11/11/2026). Au plus 3 à 4 agents actifs à la fois ; les sessions sont réparties entre les comptes du pool (claude1, claude2, claude3, shero) plutôt que concentrées sur un seul : l'orchestra fixe l'instance (paramètre instance) de chaque tâche selon l'usage des comptes (system_status), tâches opus sur le compte le moins consommé. La machine (31 Go, sans swap) est partagée : tout run de navigateur ou de VM se lance dans bancs.slice (`systemd-run --user --scope -q --slice=bancs.slice -p MemoryMax=6G -p MemorySwapMax=0 -- …`). Pas de banc pour un changement sans effet sur le client. — _orchestra_
- **m248** Alertes disque a4 (humain, 28 et 30/11/2026) : vider le cache de build Go (go clean -cache, ~/.cache/go-build, partagé par la machine) à chaque alerte, sans redemander ; c'est le principal levier côté loffice (le cache regrossit d'environ 6 Go en 4 jours, les worktrees ne pèsent qu'≈1,1 Go). Si les alertes se répètent à cause des builds du système principal (cache Go, /nix/store), faire lancer nix-collect-garbage par le principal plutôt qu'abaisser le seuil d'alerte. — _orchestra_

### agent/
- **m4** (à_revérifier) Coédition IA dans PowerPoint et Excel (sans suivi des modifications) : l'IA écrit directement, de façon visible (curseur et nom de l'IA, surlignage temporaire de ce qu'elle vient de modifier), avec « annuler les miennes » qui retire seulement ses éditions. Dans Word, suivi des modifications signé de son nom. — _orchestra_
- **m114** (à_revérifier) Coédition IA (décision de l'humain, 04/11) : l'IA écrit en direct dans le document même quand d'autres personnes l'ont ouvert ; aucune attente ni verrou parce que des humains sont présents dans la salle. — _orchestra_

### chart/
- **m186** Portée de la v1.0 de loffice, fixée par l'humain (publiée le 11/11/2026, puis 1.1.0 le 13/11) : stabilité (aucun panic, aucun bug connu), fidélité des fichiers Office à l'aller-retour et à l'édition, manques fonctionnels comblés ; l'API Go/Dart n'a pas à être figée. Les formats .doc, .ppt, .xlsb et ODF sont repoussés après la 1.0 (non pris en charge) ; les graphiques chartex sont en lecture seule. — _orchestra_
