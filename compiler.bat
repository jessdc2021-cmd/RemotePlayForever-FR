@echo off
setlocal
cd /d "%~dp0"
if not exist Cargo.toml goto no_project
set "PATH=%USERPROFILE%\.cargo\bin;%PATH%"
where cargo >nul 2>nul
if errorlevel 1 goto no_cargo
cargo build --release --locked
if errorlevel 1 goto build_failed
echo Build termine avec succes.
echo Executable : target\release\remoteplayforever.exe
pause
exit /b 0
:no_project
echo Extrayez d'abord tout le ZIP (clic droit, Extraire tout), puis relancez compiler.bat depuis le dossier extrait
pause
exit /b 1
:no_cargo
echo Rust et Cargo sont introuvables. Installez Rust depuis https://rustup.rs puis relancez ce fichier.
pause
exit /b 1
:build_failed
echo La compilation a echoue. Verifiez les erreurs ci-dessus et les prerequis C++ de Visual Studio Build Tools.
pause
exit /b 1
