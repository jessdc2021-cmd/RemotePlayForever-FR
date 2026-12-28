# RemotePlayForever — fork français

Fork modifié de [RemotePlayForever](https://github.com/KayZedd/remoteplayforever) (licence MIT). Ajout de l’interface française et des outils de compilation. Le code amont et ses fonctions sont conservés. Attribution et licence : `LICENSE`.

## Compiler sous Windows x64

Installez Rust stable depuis https://rustup.rs/ et Visual Studio Build Tools avec la charge de travail **Développement Desktop en C++** (MSVC et Windows SDK). Double-cliquez sur `compiler.bat`. L’exécutable sera dans `target\release\remoteplayforever.exe`. Une compilation Linux ne produit pas un exécutable Windows.

## Première utilisation

Lancez `remoteplayforever.exe`. À la première ouverture, la langue du système est détectée : français si Windows est en français, sinon anglais. Dans **⚙ Paramètres > Interface > Langue**, choisissez **Français**, **English** ou **Polski**. Les options sélectionnées sont enregistrées automatiquement dans `config.json`.

### Jeu non-Steam

Dans **🚀 Lancer**, choisissez **📂 Parcourir…** ou déposez le fichier `.exe` du jeu dans la zone prévue. Ajoutez au besoin les **Arguments**, vérifiez **Manette de l’invité**, puis choisissez **▶ Jouer**. L’application démarre le jeu et crée une session Steam Remote Play Together.

### Jeu Steam

Ouvrez **📚 Jeux Steam**, recherchez un jeu installé et cliquez sur **▶ Jouer**. Steam démarre le jeu et l’application ouvre la session Remote Play Together. Steam doit être installé, démarré et connecté.

### Inviter et autorisations par invité

Dans la session, copiez le **Lien d’invitation** avec **📋 Copier** et envoyez-le à chaque invité. Chaque lien individuel est destiné à un invité; cliquez sur **➕ Inviter un autre joueur** pour générer un autre lien. Il doit l’ouvrir dans Steam et accepter l’invitation. Utilisez **➕ Inviter un autre joueur** pour créer un lien supplémentaire. Les cases **⌨ Clavier**, **🖱 Souris** et **🎮 Manette** déterminent les entrées autorisées. Elles peuvent être modifiées pendant la session pour chaque invité connecté; les réglages par défaut se trouvent sous **⚙ Paramètres > Invités**.

## Limites

La diffusion Steam Remote Play Together partage l’affichage du jeu/du bureau selon Steam; ce programme ne capture pas séparément une fenêtre de jeu et ne peut pas garantir un cadrage limité au jeu. Le comportement de capture dépend de Steam, du jeu et de ses paramètres.

## Données et annulation

Les paramètres et la liste des jeux récents sont dans `%APPDATA%\RemotePlayForever\config.json` (le chemin exact est aussi affiché sous **Paramètres > Données > Fichier de paramètres**). Le journal est `%LOCALAPPDATA%\RemotePlayForever\launch.log`; l’ancien journal rotatif peut être `launch.log.old`. Le bouton **Ouvrir le dossier des journaux** ouvre le dossier approprié. Pour réinitialiser les paramètres, fermez l’application puis supprimez ce `config.json` (faites-en une copie si vous souhaitez garder la liste récente); le fichier sera recréé au prochain démarrage. **Effacer les jeux récents** vide uniquement cette liste.

L’application écrit `config.json` dans `%APPDATA%\RemotePlayForever` et les journaux dans `%LOCALAPPDATA%\RemotePlayForever`; elle peut créer un raccourci sur le bureau si vous cliquez sur **Créer un raccourci sur le bureau** (supprimez ce raccourci pour l’annuler). Elle lit le registre Windows pour trouver Steam, sans y écrire. Pendant une session non-Steam, elle active temporairement le partage du bureau dans Steam, puis le désactive à la fermeture de la session; le groupe RPT peut rester côté Steam si la version de Steam ne fournit pas la fonction de suppression. Le bitrate est appliqué comme paramètre de session, non écrit dans une clé de registre. Pour interrompre un partage restant, terminez la session dans Steam et fermez l’application. La vérification de nouvelle version est désactivée par défaut; si vous l’activez dans **Paramètres > Interface**, une requête anonyme de version est envoyée à GitHub, sans informations personnelles ni données de jeu.

Le vérificateur de nouvelle version amont est désactivé par défaut dans ce fork pour éviter de suggérer des versions amont comme mises à jour françaises; il n’installe pas automatiquement de mises à jour.
