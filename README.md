# RemotePlayForever — partage local via Steam Remote Play Together

> **Base de travail open source, pas un nouvel outil Steam-free.** Cette archive reprend sans modification fonctionnelle le code de [RemotePlayForever](https://github.com/KayZedd/remoteplayforever), version source `0.1.1` (MIT). Elle permet d’ouvrir une session Steam Remote Play Together pour un jeu lancé depuis Steam ou un exécutable non-Steam. Elle ne remplace pas Steam et n’implémente pas son propre streaming/WebRTC.
>
> **État de cette archive :** cette branche ajoute un manifeste `requireAdministrator` au binaire release (Windows affiche le dialogue UAC normal) et un bouton qui demande à l’interface Steam Remote Play Together de s’ouvrir; l’invitation par lien reste disponible. La validation Windows/Steam doit être faite sur une machine réelle. Voir `docs/ETUDE-DEPOTS.md` pour le choix d’architecture.

## Ce que fait le logiciel

- Hôte Windows x64, Steam doit être démarré et une session utilisateur ouverte.
- Choix d’un jeu Steam installé ou d’un exécutable non-Steam; lancement du programme et création d’une session Remote Play Together.
- Création d’un lien d’invitation Steam à partager avec chaque invité; la personne invitée rejoint via Steam ou Steam Link. Le bouton « Ouvrir l’interface Steam Remote Play » demande au client Steam de rouvrir son interface Remote Play Together via l’interface client interne déjà utilisée par le projet. Le dépôt ne contient pas de binding Steamworks officiel; cette interface Steam est non documentée et instable, et ce bouton n’est pas une API garantie de sélection d’amis.
- Autorisations activables pendant la session pour clavier, souris et manette des invités. Les manettes sont acheminées par Steam Remote Play / Steam Input, pas par un pilote de manette virtuelle écrit par ce projet.
- Bouton **End session** pour fermer la session et déconnecter les invités sans nécessairement fermer le jeu.

### Partage vidéo et confiance

Pour un jeu Steam, le logiciel utilise son AppID et Steam lance le jeu selon son option de lancement par défaut. Pour une application non-Steam (jeu ou autre), le lanceur utilise l’AppID public 480, charge le renderer d’overlay Steam dans son processus helper et demande la diffusion du bureau : le flux montre **tout le bureau**, et non une fenêtre choisie. Les exécutables et scripts `.bat`/`.cmd` sont pris en charge par le lanceur; les raccourcis `.lnk` ne sont pas directement résolus. Le chargement de la DLL ne garantit pas que Shift+Tab fonctionne : l’overlay doit accrocher un renderer compatible (DirectX/OpenGL/Vulkan); une application sans rendu pris en charge peut ne pas afficher l’overlay. Fermez ou masquez les fenêtres privées avant de partager.

L’invitation est gérée par Steam. Ce projet ne comporte pas de mode WebRTC indépendant, de salle LAN, d’approbation locale par invité, ni de protocole d’authentification indépendant. Ne pas présenter le lien Steam comme une invite exigeant une approbation de l’hôte. Ne partagez le lien qu’avec les personnes voulues.

## Installation (Windows)

Cette archive ne contient pas d’exécutable précompilé. Pour une utilisation immédiate, téléchargez un binaire et vérifiez son origine sur la page officielle : <https://github.com/KayZedd/remoteplayforever/releases>. Les versions amont ne sont pas signées; Windows SmartScreen peut afficher un avertissement. Vérifiez la somme SHA-256 publiée avant d’exécuter un fichier.

Prérequis d’usage : Windows x64 et client Steam démarré, connecté. Le binaire release demande une élévation UAC à chaque lancement; aucun contournement de l’UAC n’est effectué. Pour éviter une différence de niveau d’intégrité, démarrez aussi Steam avec le même niveau de droits (notamment élevé si RemotePlayForever est élevé); sinon l’IPC Steam, le lancement, l’overlay ou l’injection du renderer peuvent échouer. Les applications non-Steam diffusent le bureau complet. Les jeux avec anti-triche peuvent refuser l’overlay ou le lancement.

## Utilisation

1. Démarrez Steam et connectez-vous.
2. Téléchargez et lancez RemotePlayForever depuis sa version amont officielle, ou compilez depuis cette archive (instructions ci-dessous).
3. À l’invite UAC, autorisez l’exécution si vous souhaitez continuer. Dans l’onglet **Launch**, sélectionnez le jeu / fichier `.exe`, puis utilisez **Launch with Remote Play Together**. Le lancement d’un jeu Steam repose sur la configuration Steam et sa licence habituelle.
4. Utilisez **Ouvrir l’interface Steam Remote Play** pour demander l’ouverture de l’interface Remote Play Together, ou envoyez le lien invité affiché/copier dans le presse-papiers. **Chaque lien est destiné à une personne.** Utilisez **Another guest** pour en générer un autre.
5. Dans la carte de session, activez ou désactivez individuellement les permissions clavier, souris et manette disponibles pour les invités. Ces interrupteurs contrôlent les capacités exposées par Steam; ils ne créent pas de canaux d’entrée isolés.
6. Cliquez sur **End session** pour mettre fin au partage.

Pour un jeu non-Steam, les contrôleurs peuvent nécessiter le choix d’un modèle **Gamepad** dans la configuration de manette de l’overlay Steam (Shift+Tab), pour les manettes de l’hôte comme celles des invités. Consultez la FAQ « Controller ignored by a non-Steam game? » du projet amont pour les détails.

## Compiler depuis les sources

Le projet est un logiciel Rust 2024 ciblant Windows x64. L’amont annonce Rust 1.85 ou ultérieur. Installez Rust stable et les outils de compilation Windows nécessaires, puis ouvrez PowerShell à la racine du dépôt :

```powershell
cargo test --locked
cargo build --release --locked
```

Le binaire attendu est `target\release\remoteplayforever.exe`. L’installateur Inno Setup est optionnel et requiert Inno Setup 6 :

```powershell
.\build_installer.ps1
```

La CI `.github/workflows/ci.yml` exécute le formatage, Clippy, les tests et une compilation sur `windows-latest`. Uniquement les binaires de profil release embarquent le manifeste administrateur; les builds debug/tests restent sans cette exigence.

## Dépannage et limites

- **Steam n’est pas détecté / la session échoue :** démarrez le client Steam, connectez-vous et vérifiez qu’il s’exécute au même niveau de droits que RemotePlayForever (élevé si l’application l’est). Consultez `%LOCALAPPDATA%\RemotePlayForever\launch.log`.
- **L’invitation ne fonctionne plus après une mise à jour :** l’intégration utilise des interfaces internes non documentées de Steam, susceptibles de changer sans préavis. Consultez les issues et versions amont.
- **Jeu non-Steam sans manette :** vérifiez l’overlay Steam, l’autorisation manette et le modèle d’entrée Steam Input. Tous les jeux ne prennent pas en charge les manettes invitées.
- **Anti-triche / DRM :** aucune tentative de contournement n’est proposée. Le logiciel ne doit pas être utilisé pour contourner licences, DRM, mécanismes de sécurité ou règles anti-triche. Un jeu peut bloquer le lancement ou l’overlay; évitez les jeux compétitifs protégés.
- **Affichage/overlay :** une application non-Steam expose le bureau complet; aucun sélecteur fiable de fenêtre arbitraire n’est fourni. Shift+Tab n’est pas garanti pour une application arbitraire : Steam doit pouvoir accrocher un renderer graphique pris en charge; les logiciels sans renderer 3D compatible peuvent ne pas afficher l’overlay.
- **Entrées :** ce projet s’appuie sur Steam pour le transport et l’injection. L’archive ne garantit pas l’injection par scan code, la remise à zéro des touches en cas de déconnexion/perte de focus/expiration, le rejet des paquets périmés, une manette virtuelle isolée par invité, le mappage DPI/multi-écran, une reconnexion sans perte d’état, ou un raccourci global d’arrêt d’urgence.
- **Steam-free :** non pris en charge par cette base. LibreRemotePlay est une piste séparée, expérimentale, basée WebRTC, mais son adoption demanderait une intégration et des validations de sécurité/entrée distinctes.
- **UAC/élévation :** le manifeste release déclenche l’UAC; l’annulation empêche le lancement. Les dialogues UAC ne sont pas supprimés ni contournés. Une installation dans Program Files peut être distincte de l’élévation requise au démarrage de l’application.
- **Langue :** interface amont en anglais ou polonais seulement. Une localisation française complète de l’interface n’est pas incluse.

Pour les limitations détaillées propres à la version amont, consultez aussi son `README.pl.md`, sa documentation et ses notes de version.

## Licence et attribution

Le code source amont est sous licence MIT; le fichier `LICENSE` et les avis originaux sont conservés. Les crédits et le contexte de réutilisation figurent dans `docs/ETUDE-DEPOTS.md`. Aucun code, binaire, pilote ou ressource de SpoutRemotePlayHost, LibreRemotePlay, RemotePlayWhatever ou remoteplay-display n’est incorporé par cette archive. Les dépendances tierces gardent leurs propres licences.
