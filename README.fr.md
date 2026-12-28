# Partage — prototype Windows x64

**État : prototype incomplet, non utilisable pour jouer.** Ce dépôt contient du code original : serveur HTTPS local, jetons d’invitation, approbation admin, permissions et cœur d’état indépendant de la plateforme. Il ne prétend pas accomplir les fonctions manquantes listées ci-dessous.

## Démarrage

`Partage.exe` est compilé pour Windows x64, mais l’interface d’hôte n’est pas achevée. Exécuter dans le répertoire qui contient `web/guest.html`; le serveur écoute par défaut sur `127.0.0.1:8443` et imprime l’URL admin ainsi que le lien invité contenant un secret aléatoire. Le certificat HTTPS est auto-signé et régénéré à chaque lancement : ne transmettez pas le lien à des personnes non fiables. Ce certificat n’est pas déployé avec confiance ni valable pour une adresse LAN. Aucun port n’est ouvert automatiquement. Le mode `-listen 0.0.0.0:8443` ne rend pas le partage LAN fonctionnel.

L’admin n’est accessible que depuis une connexion loopback et exige un secret aléatoire; sa console web permet d’approuver/révoquer les invités, de régler les permissions et de libérer l’état simulé. Le raccourci global kill-switch n’est pas implémenté. Un invité nécessite une approbation explicite avant l’envoi d’état.

## Ce qui est réellement implémenté

- Application et cœur original en Go; compilation croisée possible avec `GOOS=windows GOARCH=amd64 CGO_ENABLED=0`.
- HTTPS auto-signé, jeton d’invitation aléatoire, contrôle Origin strict si Origin fourni, secrets admin, approbation explicite.
- État invité séquencé, snapshots, timeout, révocation et release-all dans le cœur testé; refcount logique de touches partagées entre invités.
- Adaptateur Windows embryonnaire `SendInput` clavier via scan codes/étendu, gardé par une vérification de fenêtre foreground. Aucune sélection/cible de fenêtre n’est encore connectée à l’interface.
- Page invité HTML originale avec collecte de KeyboardEvent.code et libération sur blur. Envoi réel d’état possible uniquement après approbation, sous réserve des limites ci-dessous.

## Manquant / limites importantes

- **Aucune capture ni diffusion vidéo/audio** : pas de GDI/BitBlt/PrintWindow, WebRTC ou JPEG; écran invité affiche un avis statique. Impossible de partager une fenêtre/un moniteur.
- Inventaire fenêtres Windows et écran principal rudimentaire seulement; aucun sélecteur, moniteurs additionnels/DPI non gérés.
- Souris non injectée; coordonnées non mappées. La console et le champ `buttons` ne fournissent pas de support manette opérationnel. Pas de ViGEmBus, pas de pad virtuel par invité. Le contrôle de foreground n’est pas câblé à une cible configurable.
- Pas de raccourci kill-switch, et le serveur/test d’intégration simule uniquement transport et injecteur. Race detector impossible ici car Go `-race` requiert CGO et aucun compilateur CGO n’est disponible.
- Aucun test navigateur headless, Wine ou machine Windows réelle; pas testé avec jeux, contrôleurs ni ViGEmBus.

Le Gamepad API des navigateurs requiert un contexte sécurisé (HTTPS/localhost). Le certificat auto-signé de développement doit être accepté explicitement par le navigateur; ceci n’est pas une configuration sûre pour internet. Pour un futur usage LAN, utiliser un VPN privé tel que Tailscale, certificat TLS valide avec nom correspondant, contrôle d’accès et filtrage réseau; ces éléments ne sont pas configurés par ce prototype. Ne pas exposer de port public.

## Tests et compilation

Depuis la racine : `go test ./...`, `go vet ./...`, `go test -race ./...` (nécessite CGO), `scripts/build-windows.sh`. CI GitHub exécute les tests et construit l’exe Windows.

## Steam et sécurité

Steam Remote Play Together / RemotePlayWhatever / remoteplayforever sont des projets séparés; ce prototype n’intègre pas Steam. Ne pas contourner DRM, anti-triche ou protections de jeux. N’accordez clavier/souris qu’à des invités de confiance : l’injection d’entrée peut contrôler le bureau.

## Licence et provenance

Code de ce prototype écrit pour cette tâche, sous licence MIT (`LICENSE`). Aucun code tiers ni dépôt source n’a été copié. Go toolchain utilisée pour compilation et dépendance `stdlib` uniquement.
