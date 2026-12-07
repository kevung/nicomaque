.. _historique:

Historique des versions
=======================

Les versions suivent la numérotation sémantique. Une sortie du moteur qui change à entrée égale
(proposition, classement) donne une version mineure. Le format du journal est versionné
indépendamment (champ ``version`` de chaque événement, voir :ref:`annexe_tests`).

0.14.0 — 7 décembre 2026
------------------------

- Retrait d'un résultat (``result_withdrawn``) : il est refusé dès que le résultat a déjà servi.
  Nouveaux codes de ``WithdrawalRefusal`` : ``later_match`` (un des deux joueurs a joué depuis un
  match non annulé, ou un match d'une ronde suisse ultérieure), ``later_bye`` (une exemption d'une
  ronde ultérieure), ``side_phase_opened`` (une phase latérale ouverte ou abandonnée sur la ronde
  du match). ``WithdrawalRefusal`` porte ``Since``, ``Round`` et ``SidePhase`` (:ref:`journal`).
- Le journal passe en version 4. Le refus neuf ne vaut que pour un retrait de version 4 : un
  retrait de version 3 se rejoue sous la règle de 0.13.0. Un lecteur 0.13.0 refuse un journal de
  version 4.

0.13.0 — 6 décembre 2026
------------------------

- Retrait d'un résultat saisi : l'événement ``result_withdrawn`` ramène un match terminé à « en
  cours ». Refus typés (``WithdrawalRefusal``) : ``tournament_closed``, ``phase_closed``,
  ``player_busy``, ``player_withdrawn``. Un lecteur antérieur refuse un journal qui le contient.
- Tableau à élimination : une place lancée dont le joueur n'est plus connu reçoit l'avertissement
  ``bracket_source_unplayed`` et une proposition ``cancel_match``.

0.12.0 — 27 novembre 2026
-------------------------

- Consolante en parallèle : le directeur peut y renoncer (``ActWaiveSidePhase``,
  ``side_phase_waived``) tant qu'aucun match n'y est lancé. Elle est close sans jeu, la clôture ne
  l'attend plus, et son classement dit ``waived``. Après un match lancé, le renoncement est refusé
  (``*WaiverRefusal``). Un journal sans renoncement se rejoue comme avant
  (:ref:`format_consolante`).

0.11.0 — 27 novembre 2026
-------------------------

- Consolante en parallèle (``consolation_of``) : une phase reçoit les perdants d'une seule ronde
  d'un suisse par rondes ou d'un seul tour de tableau, et se joue en même temps que la phase
  principale, sans jamais faire jouer deux matchs à la fois à un même joueur. Son ouverture est
  proposée (``ActOpenSidePhase``) et écrite au journal (``side_phase_opened``). Son classement est
  à part (``SectionRanking("phase:<i>")``), et la clôture attend qu'elle soit finie
  (:ref:`format_consolante`).
- Équipes : des coéquipiers sont tenus pour s'être déjà rencontrés (``avoid_teams``,
  ``Player.Team``), et un classement par équipes est disponible.
- Poules : le repêché d'un qualifié retiré est le suivant au classement de sa poule, départage
  (``tiebreak``) compris.
- Suisse par rondes : le plafond de recherche est partagé entre les candidats à l'exemption. Un
  grand champ impair, avec ``avoid_clubs``, ne multiplie plus le coût par leur nombre.
- Simulation et prévision (``sim.Run``, ``sim.Forecast``) : les tables de la salle les bornent.
  Un match sans table libre attend au lieu d'être lancé.

0.10.0 — 19 novembre 2026
-------------------------

- Budget de recherche déterministe de l'appariement : ``ProposeSearch`` propose avec un budget
  compté en pas (``SearchBudget``), fixé par l'appelant et indépendant de la machine ; une
  recherche qui l'épuise renvoie ``ErrSearchBudget``. Dans la simulation, ``sim.Options.Search``
  fixe ce budget, ``Result.SearchSteps`` rapporte les pas consommés, et ``ErrStalled`` signale
  un tournoi qui ne progresse plus.
- L'appariement suisse est plus rapide, avec des appariements identiques.
- Près de la borne, l'admission d'un format peut dépendre de ``seed`` : le nombre de pas d'une
  recherche varie avec le tirage.

0.9.0 — 12 novembre 2026
------------------------

- Suisse classique à rondes fixes (``swiss_rounds``), avec départage arithmétique
  (``tiebreak``), appariement Monrad (``pairing: "monrad"``, ``monrad_widen``), têtes de série
  saisies (``seeding: "seed"``), accélération (``accelerated``) et demi-exemptions annoncées
  (``half_bye``).
- Poules : nombre de poules (``groups``), serpentin, classement par départage ; barrage final
  entre premiers de poule en option (``final_barrage``), éteinte par défaut.
- Évitement par pays (``avoid_countries``), borné aux premières rondes (``avoid_rounds``), club
  hôte exclu (``avoid_except``).
- Phase à appariement manuel (``manual``) : le directeur pose les matchs et les exemptions,
  retire celles posées par erreur (``bye_cancelled``), le moteur classe.
- Remplacement d'un joueur qui n'a pas joué (``player_replaced``) et échange de deux places
  (``players_swapped``).
- Suisse classique au fil de l'eau (``swiss_rounds`` avec ``mode: "continuous"``).
- Un tournoi commencé sous 0.8.0 se relit et se poursuit à l'identique : mêmes propositions,
  mêmes statuts, même classement — jusqu'à un joueur inscrit sous l'identifiant ``BYE``, relu
  comme 0.8.0 l'a joué. Deux écarts, voulus. Une phase d'un seul entrant
  (``entry: "top:1"``, ou un seul qualifié), où 0.8.0 attendait sans fin, ne bloque plus le
  tournoi : la clôture est proposée, son entrant en est le vainqueur. Et l'avertissement
  ``barrage_stale``, que 0.8.0 n'avait pas, apparaît après un ``result_corrected`` qui change
  les joueurs d'un barrage déjà tiré.
- Journal en version 3 : les refus nouveaux ne valent que pour les événements écrits depuis.
  L'identifiant ``BYE`` n'est plus accepté à l'inscription, ni une entrée ``top:N`` sans
  entier N ≥ 1 à la création ou au changement de configuration.
- Avertissement ``barrage_stale`` : une poule corrigée après le tirage de son barrage.
- **Compatibilité** : un journal écrit par 0.9 ne se relit pas avec un moteur 0.8, qui refuse
  les types d'événements et les formats nouveaux — mais pas toujours : 0.8.0 n'a pas de garde
  de version et lit en silence, autrement, au moins six cas. Il ignore ``tiebreak`` sur
  ``round_robin`` (autre classement), ``groups`` sur ``round_robin`` (autre tirage des
  poules), ``avoid_countries`` sur ``swiss_lives`` et ``avoid_except`` sur ``swiss_lives``
  avec ``avoid_clubs`` (autre appariement). Il ignore ``final_barrage`` : poules finies, il
  propose la clôture là où 0.9 propose le tirage de ``barrage:final`` — un écrivain 0.8 clôt
  le tournoi sans barrage final, donc avec un autre vainqueur, et ne refuse le journal qu'une
  fois ce tirage écrit. Et dans une phase d'un seul entrant (``entry: "top:1"``, ou un seul
  qualifié), il attend sans fin là où 0.9 propose la clôture. La règle : quand plusieurs
  programmes partagent un journal, tout lecteur passe à 0.9 **avant** le premier écrivain, et
  un moteur 0.8 ne poursuit jamais un tournoi écrit par 0.9. Pour la suite, ``Replay`` refuse
  un événement dont la version dépasse ``JournalVersion``.

0.8.0 — 28 octobre 2026
-----------------------

- Le projet est repris sous ``github.com/kevung/nicomaque``. Le code est celui de 0.7.0 ; seul
  le chemin de module change.
- L'ancien module ``github.com/PileOfCells/backgammon-tournoi`` est déprécié à partir de sa
  version 0.7.1, qui renvoie au nouveau.
- La documentation est réorganisée et publiée en français et en anglais.

0.7.0 — 22 octobre 2026
-----------------------

- Appariements, classement et matchs restants en fonctions pures du paquet ``rules`` (``Pair``,
  ``Rank``, ``RemainingMatches``), sans changement de règle.
- Dotation répartie à l'unité par la méthode du plus fort reste : avec un barème à 100 %, la
  somme distribuée égale exactement le pool après retenue.

0.6.0 — 22 octobre 2026
-----------------------

- Paquet ``rules`` : dotation, prévision de fin et feuille d'appariements en fonctions pures,
  sans changement de règle.

0.5.1 et 0.5.2 — 5 octobre 2026
-------------------------------

- Licence MIT ; Nicolas Harmand et Kévin Unger titulaires du droit d'auteur.

0.5.0 — 4 octobre 2026
----------------------

- Statut de chaque joueur (``State.Statuses``) : en jeu, exempté, qualifié, pas encore fixé,
  éliminé, vainqueur, retiré.
- Repêchage proposé d'un qualifié de poule retiré avant le tirage (événement ``repechage``).

0.4.1 — 26 septembre 2026
-------------------------

- Un joueur retiré d'un tableau est classé avec les perdants du match qui l'attendait.

0.4.0 — 26 septembre 2026
-------------------------

- ``External.BusyPlayers`` : un joueur occupé dans une autre épreuve de la salle n'est pas
  apparié, sans rien écrire au journal.

0.3.0 — 26 septembre 2026
-------------------------

- Indisponibilité d'un joueur sans retrait (``player_unavailable``, ``player_available``).
- Un joueur retiré est classé sur son parcours, avec la note ``withdrawn``.
- Correction de fiche sans toucher à l'état (``player_updated``).
- Table partagée signalée (``table_shared``) ; tables occupées par une autre épreuve
  (``External.BusyTables``).
- Au suisse, une correction qui élimine un joueur en match ou lui rend une vie est signalée.
- Mode par rondes : une ronde reste ouverte jusqu'à ce que tous ses joueurs y soient engagés.
- Les options de construction d'un tableau tiré sont figées (journal en version 2).

0.2.1 — 7 septembre 2026
------------------------

- Rendu : la table n'est affichée qu'une fois attribuée.

0.2.0 — 7 septembre 2026
------------------------

- Configuration modifiable en cours de tournoi (``config_changed``) et réouverture d'un tournoi
  clos (``reopened``).
- Micro-rondes (``batch_minutes``) et pauses programmées (``Config.Breaks``).
- Réparation proposée d'un graphe désaccordé après une correction.
- Dotation : droit d'entrée, retenue, barème par section.
- Têtes de série en option (``seeding: "rating"``), désactivées par défaut.
- Retardataires installés sur une place d'exemption libre.
- Longueurs de match par tour ; fin de suisse allongée.
- Export CSV des joueurs.
- Rendu traduisible (``Labeler``) et pages autonomes ; feuille d'appariements imprimable.
- Fuzzing d'``Apply`` et du rejeu de journal ; lecture des journaux en version 0.

0.1.0 — 7 septembre 2026
------------------------

- Première version publiée : journal d'événements, suisse à vies, tableaux, blocs GSL, poules,
  rendu, simulation, console de direction et démonstration.
- Codes structurés à la place des textes, journal versionné.
- Tables indisponibles, réservées et déplaçables.
- Score facultatif, forfait sur un seul match, remarque, retrait différé.
