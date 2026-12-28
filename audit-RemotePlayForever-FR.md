# Audit technique — RemotePlayForever-FR

**Date :** 28 décembre 2026  
**Dépôt examiné :** `jessdc2021-cmd/RemotePlayForever-FR` (branche/révision visible : `f1bb62c12ea9dff9c83758b193b58f0155f1972a`)  
**Périmètre :** lancement d’exécutables avec privilèges élevés, overlay Steam, Remote Play Together et applications non-Steam.

## Conclusion

Aucun changement de code n’a été appliqué. Une correction qui prétend garantir à la fois l’élévation et l’overlay Steam pour toute application ne serait pas sûre à livrer sans test Windows/Steam : l’UAC et les frontières de privilèges Windows affectent précisément l’injection de l’overlay et l’interaction Steam. Le dépôt distant n’a pas été modifié.

La capacité « lancer un exécutable arbitraire comme application non-Steam » existe déjà dans le chemin normal : `LaunchPlan::for_target` le classe `External`, `spawn_external` démarre l’assistant overlay, et `overlay.rs` charge `GameOverlayRenderer64.dll` puis exécute la cible avec l’AppID 480. `rpt.rs` crée ensuite le groupe et le lien Remote Play Together avec cet AppID. Pour les chemins de jeux Steam installés identifiés par leurs manifestes, le lanceur utilise plutôt leur AppID natif.

Cela ne revient pas à transformer automatiquement chaque programme en jeu Steam. Pour les exécutables non-Steam, le code documente lui-même le flux du bureau complet; l’overlay peut dépendre du jeu, du mode d’affichage, de Steam et de l’intégrité du processus. Les raccourcis non-Steam enregistrés dans Steam ne sont pas détectés comme AppID de jeu par le mécanisme actuel, qui recherche des manifests d’installation Steam.

## Cause établie pour le problème d’élévation

Le journal fourni établit l’échec concret :

```text
overlay: loaded ... GameOverlayRenderer64.dll for game id 480
overlay: could not start "D:\\Games\\Assassin's Creed Mirage\\ACMirage.exe": L’opération demandée nécessite une élévation. (os error 740)
Tracked process tree exited (exit code: 1)
Game closed. Ending the session...
```

Dans `src/overlay.rs`, le programme est créé avec `Command::new(target).spawn()`. Lorsqu’un manifeste demande « Exécuter en tant qu’administrateur », Windows renvoie l’erreur 740; le lanceur courant ne fait pas de demande UAC. Le chargement préalable de la DLL depuis le processus de niveau standard ne constitue pas une élévation et ne peut pas imposer l’overlay dans un processus de niveau supérieur.

Windows ne permet pas de contourner silencieusement UAC : une élévation nécessite le consentement ou les informations d’identification demandés par Windows. Un assistant lancé par `ShellExecute(..., "runas", ...)` pourrait déclencher cette invite, mais ce n’est pas une solution validée pour conserver l’injection de l’overlay, Shift+Tab et le suivi du processus. Steam, les protections anti-triche et les politiques du jeu peuvent aussi bloquer le hook ou le lancement. Je ne recommande donc ni désactiver UAC, ni contourner l’élévation, ni annoncer que cette combinaison est garantie.

## Résultat par demande

- **Application exigeant l’administrateur, quel que soit le mode de lancement de RemotePlayForever :** non garanti dans l’état. Le lancement externe direct échoue avec l’erreur Windows 740, même si l’interface principale a été lancée normalement. Le lancement de RemotePlayForever lui-même en administrateur ne doit pas être présenté comme une correction générale : il crée des problèmes de séparation d’intégrité avec Steam et ses fenêtres/processus.
- **Shift+Tab / overlay Steam :** le dépôt tente de charger le renderer Steam avant le processus externe; le succès de chargement n’assure pas que l’overlay fonctionnera dans chaque jeu. Les jeux élevés et les protections de jeu sont une limite particulière.
- **Invitations Remote Play Together / gestion Steam :** le code existant s’appuie sur des interfaces internes au client Steam (dont `BCreateRemotePlayGroup`, `BCreateRemotePlayInviteAndSession` et `ShowRemotePlayTogetherUI`) et crée des liens d’invitation. Ce mécanisme n’est pas une API stable et reste dépendant d’une session Steam active. Pour une cible externe, l’identifiant de session est l’AppID 480, et non un AppID spécifique au logiciel.
- **Tout programme comme jeu :** les chemins arbitraires sont déjà traités comme cibles externes, mais ne sont pas tous enregistrés dans la bibliothèque Steam. Pour une cible élevée, la voie la plus prometteuse à étudier est l’enregistrement/choix d’un raccourci non-Steam dans Steam puis un lancement piloté par Steam, avec détection de son AppID et suivi de la session; cela demande une intégration distincte et des essais réels. Steam ne garantit pas que le jeu acceptera l’overlay ou Remote Play.

## Prochaine correction recommandée

1. Ajouter une détection ciblée de l’erreur système 740 au point de lancement et afficher une erreur explicite en français/anglais/polonais, sans démarrer une session RPT vide. Le message doit dire que l’UAC est requis et que l’overlay sur un processus élevé n’est pas garanti.
2. Ajouter une option explicite et documentée pour lancer via Steam un raccourci non-Steam déjà enregistré, après confirmation utilisateur; ne jamais créer/modifier de raccourci Steam en silence. Retrouver de manière robuste l’AppID des raccourcis (format VDF/binaire), et conserver le lancement direct actuel comme mode de compatibilité.
3. Faire une matrice de tests sur Windows : application standard, manifeste `requireAdministrator`, Steam démarré/non démarré, overlay activé/désactivé, Shift+Tab, création/envoi d’invitation et fin de session. Confirmer notamment que l’invite UAC n’entraîne pas la perte du processus de jeu suivi.
4. Documenter que les anti-triches peuvent interdire l’overlay ou le partage. Ne pas injecter/contourner leurs contrôles.

## Vérifications effectuées

- Lu les sources actuelles de `src/runner.rs`, `src/steam.rs`, `src/overlay.rs`, `src/rpt.rs`, `src/main.rs` et `Cargo.toml` via le connecteur GitHub et comparé les mécanismes concernés avec les sources/journaux présents dans les fichiers fournis.
- Confirmé dans le journal une erreur 740, après chargement du renderer et avant la création effective du processus de jeu; le processus de session RPT se termine ensuite.
- Aucun commit, branche, PR, release ou autre modification distante n’a été créé.
- Aucun changement de code local n’a été proposé comme « correctif testé » : l’environnement ici ne permet pas de valider l’élévation, l’overlay et les invitations sur une vraie session Windows/Steam.

## Limites

Cet audit analyse le code et les éléments de journal fournis; il ne certifie pas le comportement d’une version compilée particulière. L’intégration RPT utilise des méthodes internes Steam susceptibles de changer. La compatibilité overlay/RPT est en dernier ressort déterminée par Windows, Steam, le jeu et ses protections.