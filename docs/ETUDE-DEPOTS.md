# Étude des dépôts de partage Remote Play

Inspection faite le 27 décembre 2026 sur des clones Git superficiels (`--depth 1`); état et commit ci-dessous sont ceux présents pendant cette inspection. Ce relevé décrit les sources examinées, sans audit exhaustif de toutes les dépendances transitives.

## Résumé comparatif

| Dépôt | Commit inspecté / activité | Fonction réellement constatée | Licence constatée | Réutilisation / limites |
|---|---|---|---|---|
| `m4dEngi/RemotePlayWhatever` | `d1541b3`, 2026-04-22 | Petit client wxWidgets/C++ contrôlant le client Steam par IPC interne afin de lancer/inviter à une session Remote Play Together pour un jeu Steam, y compris non-Steam lancé via Steam. Le README avertit que des changements Steam récents cassent le fonctionnement et recommande une alternative. | MIT (`LICENSE`) | Copie/modification/combinaison permise sous MIT, avec conservation avis copyright/licence. Dépendance conceptuelle sur API Steam internes instables. Pas un service de streaming indépendant ni un partage universel sans Steam. Son état d’avertissement déconseille d’en faire l’unique base actuelle. |
| `PiterWeb/LibreRemotePlay` | `8dda79d`, 2026-12-26 | Alternative pair-à-pair WebRTC avec application Go, frontend Svelte/TypeScript, streaming vidéo et support clavier/souris annoncé expérimental; gamepad, client navigateur, mode LAN et gestion de relais/signaling décrits dans le README. Le README avertit que le logiciel est expérimental. | GPL-3.0 (texte GNU GPL v3 dans `LICENSE`) | Réutilisation et combinaison possibles sous obligations GPL-3.0, notamment copyleft et fourniture des sources correspondantes lors de distribution d’un dérivé; vérifier les obligations complètes et licences de chaque dépendance avant incorporation. Aucun code copié ici. Point de départ possible pour mode Steam-free, mais ce dépôt demande validation réelle des entrées, autorisations, authentification, capture et packaging. |
| `KayZedd/remoteplayforever` | `dda439c`, 2026-12-01 | Application GUI Windows x64 Rust qui démarre un jeu Steam ou exécutable via overlay Steam, crée un groupe et liens d’invitation via interfaces Steam internes; options par invité clavier/souris/contrôleur. AppID 480 pour les jeux non-Steam, dont le flux expose tout le bureau. | MIT (`LICENSE`) | Base la plus directement utilisable pour un prototype strictement Steam, avec avis MIT conservé. Elle ne fournit ni transport propriétaire Steam-free, ni contrôle natif des paquets d’entrée distants : ces flux relèvent de Steam. Le code amont réutilise la technique et séquence d’invitation de `RemotePlayForge` (MIT, attribution explicite dans les sources/README). Réutilisation de ce dépôt n’autorise pas à copier les binaires Steam propriétaires. |
| `guitaripod/remoteplay-display` | `dffdcfe`, 2026-12-26 | Outil **Linux/KDE Plasma 6 Wayland** qui commute des moniteurs physiques vers un écran factice pour aligner la résolution/fréquence pendant des sessions Steam Remote Play ou Sunshine; restauration et tests simulés KWin. Ce n’est pas un système de partage d’écran/entrée. | GPL-3.0 (`LICENSE`) | Réutilisable comme logiciel GPL-3.0 sous ses obligations, mais hors cible Windows et hors fonction de transport souhaitée. Peut servir de référence fonctionnelle pour gestion d’affichage Linux, pas comme implémentation de partage universel. Aucun code copié. |
| `justjoseorg/SpoutRemotePlayHost` | `fb4cf56`, 2026-10-20 | Hôte compagnon Go pour Spout/Steam Remote Play; appairage, serveur local et gestion de moniteurs virtuels/Steam, plus fonctionnalités de gestion de l’hôte. Le README dit explicitement que le programme ne transporte pas lui-même le flux : Steam le fait. | **Aucun fichier `LICENSE` ni déclaration de licence trouvés dans l’arbre Git inspecté.** Le README mentionne certains composants externes sous MIT, ce qui ne place pas le dépôt entier sous MIT. | En l’absence de licence explicite constatée, ne pas copier, modifier ou redistribuer son code. Le comportement/documentation a seulement été inspecté; demander une permission écrite ou confirmation d’une licence avant réutilisation. |

## Candidat retenu et architecture réaliste

L’archive utilise le dépôt MIT `KayZedd/remoteplayforever` en tant que base de prototype Steam-path uniquement. C’est le dépôt examiné dont la fonction correspond le mieux au cas d’usage immédiat « inviter des amis à jouer à un exécutable non-Steam ou à un jeu Steam » et qui est sous licence MIT explicite. Le dépôt amont inclut GUI, sélection de jeu, appels Steam, permissions d’entrée via Steam et CI Windows. Aucun changement de code d’exécution n’est apporté ici.

Une architecture Steam-free séparée fondée sur LibreRemotePlay/WebRTC serait une phase distincte, potentiellement un orchestrateur avec un backend de signalisation et capture/transport WebRTC bien défini. Mélanger arbitrairement les deux implémentations dans cette archive ajouterait des dépendances et une obligation GPL sans produire une intégration éprouvée. Il serait trompeur d’annoncer un mode Steam-free, un sélecteur de fenêtre non-Steam ou des garanties d’entrée/sécurité non implémentées.

`RemotePlayWhatever` n’est pas la base retenue, car son propre README avertit de ruptures avec des mises à jour Steam. `SpoutRemotePlayHost` et `remoteplay-display` sont des outils adjacents d’affichage/gestion d’hôte et non des moteurs de streaming; remoteplay-display cible Linux. Les licences de Spout empêchent en outre de présumer de droits de réutilisation.

## Évaluation des exigences d’entrée/sécurité

L’amont retenu permet de régler clavier, souris et contrôleur pour les invités à travers les appels Steam `SetPerUserKeyboardInputEnabled`, `SetPerUserMouseInputEnabled`, `SetPerUserControllerInputEnabled`. L’inspection source a trouvé des tests unitaires de parsing/protocole Steam, session, configuration, lancement et autres composants, mais pas de tests d’une nouvelle machine à états d’injection ni de scénarios contrôlés de perte/réordonnancement de paquets. Comme il n’y a pas de transport d’entrée indépendant implémenté dans cette archive, les exigences suivantes ne sont ni implémentées ni garanties ici :

- remise à zéro des touches/boutons lors d’un timeout, perte de focus ou déconnexion distante;
- numéros de séquence avec élimination explicite des événements périmés;
- périphérique de manette virtuelle physiquement/virtuellement isolé par invité;
- gestion du DPI, des coordonnées relatives à fenêtre, des écrans multiples et du changement de résolution;
- reconnexion avec remise à zéro et resynchronisation de l’état;
- raccourci global d’arrêt d’urgence;
- permission locale de l’hôte, jeton d’accès applicatif distinct du lien Steam, ou mode hôte lié seulement à loopback (Steam gère ses invitations selon ses propres mécanismes).

Aucun essai n’a cherché à contourner DRM, anti-triche, licences Steam ou contrôles de sécurité. Ne pas tenter de désactiver ces contrôles.

## Périmètre de copie et attribution

- Le contenu source et `LICENSE` conservés dans cette archive viennent du commit `KayZedd/remoteplayforever` `dda439c` et restent soumis à MIT.
- Le workflow GitHub Actions amont est conservé comme workflow CI de compilation/test; il n’est pas une preuve d’une compilation effectuée dans cet environnement.
- Aucun code source ni exécutable issu des quatre autres dépôts n’a été incorporé.
- Le README amont crédite RemotePlayWhatever pour la technique originale et RemotePlayForge (MIT, auteur okabeeer) pour la résolution de méthodes et la séquence groupe/invitation/entrée. Ce crédit est conservé par le code amont; il ne faut pas retirer leurs avis.
- Les dépendances Cargo du projet ont leurs propres licences; pour une distribution binaire, générer et vérifier un inventaire complet (par exemple via `cargo deny`) avant publication.
