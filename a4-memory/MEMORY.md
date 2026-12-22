# Mémoire du projet (export a4)

Vue générée par a4 — ne pas éditer (outils remember / forget, `a4 mem`, panneau Mémoire).

## convention

### corpus/
- **m256** 📌 (à_revérifier) loffice: compilations, analyses and tests go through the forge machine (human's request, 06/12/2026), launched from the root of the repo or worktree, never from dart/. forge falls back to the poste on its own if it doesn't answer within 5 s. - Go: `forge run --avec corpus/files -- nix shell nixpkgs#go nixpkgs#gcc -c sh -c 'GOWORK=off go vet ./pkg && GOWORK=off go test -race -short ./pkg'`. - `--avec corpus/files` sends the git-ignored corpus. Without it, the corpus tests are skipped ("no corpus"). corpus/ must be a real directory, not a symlink. - Dart: `forge run -- nix shell nixpkgs#flutter -c sh -c 'cd dart && flutter pub get && flutter analyze && flutter test test/x_test.dart'`. The Dart tests read ../testdata. - Limit: 5 GB of RAM per forge job. - Tests stay targeted to the affected packages and run only once (m200). The a4 test guard refuses `go test ./...` even through forge. check: lines follow the same form. — _orchestra_

## piège

### dart/
- **m2** (à_revérifier) Flutter et Dart ne sont pas dans le PATH de cette machine : les lancer par `nix shell nixpkgs#flutter -c …` (via forge, voir m256) avant flutter test / dart analyze. Tests ciblés, jamais la suite complète (m200). — _orchestra_

### dart/analysis_options.yaml
- **m6** dart format ne lit formatter.page_width (200) de dart/analysis_options.yaml qu'après `flutter pub get` (il lui faut .dart_tool/package_config.json) ; sans cela le réglage est ignoré silencieusement et la largeur reste 80. À 200, il peut laisser des `if` sans accolades sur plusieurs lignes, que flutter_lints signale (curly_braces_in_flow_control_structures) : relancer flutter analyze après dart format. — _ag1, t1_

### formula/fn_logic.go
- **m231** formula/fn_logic.go : IF dont la condition est un tableau (et IFERROR/IFNA dont le 2e argument est un tableau) évalue la branche une fois par cellule (mapValues, c.branch) : coût quadratique (IF(A1:B3000+1,A1:B3000+1,A1:B3000+1) prend 10 s et 5 Go) et, avec des branches tableaux, des tableaux imbriqués (SUM(IF(A1:D10>0,A1:D10+1,0)) = 0). Défaut présent sur main, non corrigé par t33. — _ag4, t33_

### xlsx/
- **m10** Dans loffice (et dans ses worktrees a4), lancer go avec GOWORK=off : le go.work parent (/home/me/Code/Citadelle/go.work) n'inclut ni loffice ni les worktrees, et go build/vet/test échouent sinon (« directory prefix . does not contain modules listed in go.work »). `go test ./xlsx` sans -short dure ≈ 4 min : le lancer en arrière-plan ou avec un délai long. dotnet, qpdf, soffice et unzip ne sont pas installés : nix est disponible (nix shell nixpkgs#dotnet-sdk_8 etc.) pour les obtenir sans toucher au système ; pour lire un xlsx du corpus sans unzip, utiliser python3 -I avec zipfile. — _ag6, t6_

### xlsx/moves_test.go
- **m116** Le corpus (corpus/files, ignoré par git) manque dans un worktree neuf : les tests qui le lisent (corpus, TestCorpusMoves, tableaux, openCorpus, pptx/diagram_test.go) sont sautés (t.Skip « no corpus », go test ./xlsx en ~1 s) au lieu d'échouer, ce qui ne prouve rien. Vérifier `ls corpus/files`, sinon le fournir par une copie en liens durs : mkdir -p <wt>/corpus && cp -al /home/me/Code/Citadelle/loffice/corpus/files <wt>/corpus/files. Pas de lien symbolique : avec forge, corpus/ doit être un vrai dossier (m256). Avant tout rm -rf de <wt>/corpus/files, vérifier `readlink <wt>/corpus` : si c'est un lien vers le dépôt principal, on efface son vrai corpus (incident du 01/12, restauré par cp -al). TestCorpusMoves n'appelle pas Calc.Follow : pour valider les tableaux, voir m107. — _oa, t17_

## contrat

### agent/
- **m5** (à_revérifier) Contraintes de l'hôte (serveur Citadelle, Héraut) pour le MCP de loffice : voie principale = http.Handler monté par le serveur, Héraut l'appelle en HTTP depuis son conteneur (stdio = dev local seulement) ; autorisation à deux niveaux par une fonction de l'hôte à chaque requête (service appelant autorisé par l'admin, modèle Services v3, + droits de l'utilisateur « au nom de » sur ce document ; l'IA n'a aucun droit propre) ; écriture refusée si l'utilisateur n'a pas consenti ; auteur Word = nom stable de l'IA, demandeur en métadonnée du lot, UndoMine par demandeur ; aperçu→application avec version/ETag, échec sans écrasement ; délais de plusieurs dizaines de secondes ; rien d'exposé ni d'affiché si l'hôte n'active pas l'IA. — _orchestra_

### mcp/tools.go
- **m113** (à_revérifier) loffice MCP : l'outil select (curseur ou présence de l'IA) reste autorisé comme une lecture (Access.Write=false, mcp/tools.go), décision de l'hôte Citadelle : la présence ne modifie pas le document. Aucun tag de version loffice ne doit être posé ni publié sans l'accord transmis par sys:main/orchestra. — _orchestra_

## décision

### README.md
- **m257** (à_revérifier) loffice n'a plus de CHANGELOG.md ni de dart/README.md (ménage md « strict minimum » demandé par l'humain, t74, 22/12/2026) : ne pas les recréer ; l'historique des versions est dans git et les tags. — _ag1, t74_

### agent/
- **m3** (à_revérifier) Coédition IA dans loffice : l'IA est un participant de la salle du hub (paquet Go agent, en processus via un trame.Conn en mémoire) et passe par le même Check que les humains. Word : suivi des modifications signé de son nom (lots atomiques avec aperçu CriticMarkup). PowerPoint et Excel (sans suivi) : écriture directe mais visible (curseur et nom de l'IA, surlignage temporaire de ce qu'elle vient de modifier). « Annuler les miennes » (UndoMine) ne retire que ses éditions. Le serveur MCP est écrit à la main sans dépendance (http.Handler pour un hôte + cmd/loffice-mcp en stdio). Inspiré de WordCraft, Revise et Adeu ; pourquoi : réutiliser rebase, historique et UI d'acceptation existants. — _orchestra_

## préférence

### (général)
- **m198** 📌 Profils de tâches demandés par l'humain le 11/11/2026, pour économiser l'usage. Par défaut sonnet/medium ; sonnet/high pour une tâche délicate ; haiku/high, jamais haiku/medium, pour le trivial et le mécanique (renommages, déplacements purs, découpage de gros fichiers, mises en forme, petites relectures). Opus seulement par exception justifiée, quand sonnet a échoué ou qu'un bug subtil est identifié, et jamais pour une tâche longue : une tâche opus de 240 requêtes à 150 k de contexte a épuisé une fenêtre de 5 h en 40 minutes. — _orchestra_
- **m199** 📌 Économie de contexte, demandée par l'humain le 11/11/2026, pour les agents, les relecteurs, les subagents de fusion et l'orchestra. Ne jamais afficher un fichier entier de plus de 150 lignes, ni la sortie brute d'un test, d'un build ou d'un banc. Chercher avec grep -n, lire une plage (sed -n 'a,bp', ou Read avec offset/limit), envoyer les sorties longues dans un fichier filtré par grep ou tail -n 40. Ne pas relire un fichier déjà lu. — _orchestra_
- **m200** 📌 Tests allégés, chacun exécuté une seule fois (humain, 11/11/2026). Pas de suite complète : ni flutter test ou dart test sans cible, ni go test ./... du module. Lancer analyze ou vet, puis les tests ciblés des fichiers touchés et de leurs voisins, une seule fois, sans reprise « pour être sûr ». La suite complète reste aux merge_checks qu'a4 lance lui-même, sans modèle. — _orchestra_
- **m201** (dormante : jamais utile, 0/8) Charge et machine (humain, 11/11/2026). Au plus 3 à 4 agents actifs à la fois ; les sessions sont réparties entre les comptes du pool (claude1, claude2, claude3, shero) plutôt que concentrées sur un seul : l'orchestra fixe l'instance (paramètre instance) de chaque tâche selon l'usage des comptes (system_status), tâches opus sur le compte le moins consommé. La machine (31 Go, sans swap) est partagée : tout run de navigateur ou de VM se lance dans bancs.slice (`systemd-run --user --scope -q --slice=bancs.slice -p MemoryMax=6G -p MemorySwapMax=0 -- …`). Pas de banc pour un changement sans effet sur le client. — _orchestra_
- **m248** (dormante : jamais utile, 0/8) Alertes disque a4 (humain, 28 et 30/11/2026) : vider le cache de build Go (go clean -cache, ~/.cache/go-build, partagé par la machine) à chaque alerte, sans redemander ; c'est le principal levier côté loffice (le cache regrossit d'environ 6 Go en 4 jours, les worktrees ne pèsent qu'≈1,1 Go). Si les alertes se répètent à cause des builds du système principal (cache Go, /nix/store), faire lancer nix-collect-garbage par le principal plutôt qu'abaisser le seuil d'alerte. — _orchestra_

### agent/
- **m114** (à_revérifier) Coédition IA (décision de l'humain, 04/11) : l'IA écrit en direct dans le document même quand d'autres personnes l'ont ouvert ; aucune attente ni verrou parce que des humains sont présents dans la salle. — _orchestra_

### chart/
- **m186** Portée de la v1.0 de loffice, fixée par l'humain (publiée le 11/11/2026, puis 1.1.0 le 13/11) : stabilité (aucun panic, aucun bug connu), fidélité des fichiers Office à l'aller-retour et à l'édition, manques fonctionnels comblés ; l'API Go/Dart n'a pas à être figée. Les formats .doc, .ppt, .xlsb et ODF sont repoussés après la 1.0 (non pris en charge) ; les graphiques chartex sont en lecture seule. — _orchestra_
