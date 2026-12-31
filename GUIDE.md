# Musor Browser 1.4 • The Rebellious Gang

This is an independent, per-user customisation of Mozilla’s stable desktop engine for x86-64 Linux and Windows. The installers retrieve the English US build from Mozilla, verify its signed checksums and apply local changes. Internet access is needed. Allow around 1 GB free space. The engine is installed separately. No account is required.

## Install

- Windows 10/11 x64 — open Musor-1.4-Windows-x64-Setup.exe. This preview is unsigned. Start it from the Musor Browser shortcut. Uninstall via Installed apps.
- Linux x86-64 — from the download directory run `bash Musor-1.4-Linux-x86_64.run` as your desktop user. The installer uses Tk if available, or the terminal. You can force terminal setup by appending `--terminal`. Requires bash, tar, gzip and Mozilla's GTK 3 desktop runtime dependencies. Start from the apps menu or `~/.local/share/MusorBrowser/musor`. Run `~/.local/share/MusorBrowser/uninstall.sh` to remove the app. If XDG_DATA_HOME is set, substitute that for ~/.local/share.

Both uninstallers keep profiles. They live under %APPDATA%/MusorBrowser/Profile or ~/.config/MusorBrowser/Profile (XDG_CONFIG_HOME respected). Use OS settings if you want to change your default browser. Launch through Musor to use this profile and receive updates.

## Features and limits

- DuckDuckGo by default in both modes. Google and Bing are removed as providers. Their sites remain reachable. The address bar supports ordinary URLs. The new-tab web box sends queries to DuckDuckGo.
- Ask the gang is an offline scripted feature. Try a joke, 60 mph to km/h, 9 * 7, roll a d20, or flip a coin. It never acts as a live spokesperson. Searches leave the device only when you request web results.
- Strict tracking protection, major compatibility fixes on and minor fixes off. Quad9 encrypted DNS uses maximum protection with no automatic fallback. Networks blocking the resolver may require a change under Privacy and security.
- uBlock Origin is bundled with its original signature. Data reporting and studies are disabled. Network services including browser updates, add-on updates, Safe Browsing, optional account Sync and DNS still communicate with their providers. The policy banner in Settings links to these managed defaults.
- English main interface, home screen and shortcuts carry Musor branding. The original signed executables, internal identifiers, some system icons, technical pages, provider names, legal notices and external account services can still show upstream branding.
- On launch, at most daily after a successful check, Musor checks stable release metadata and stages a verified engine update for next launch. It replaces the built-in updater so the interface changes can be reapplied. See update.log in the installation directory or run the launcher with --update while closed. A changed upstream layout or signing key may require a new Musor build. Do not rely on a stale engine if updates fail. No hosted Musor release service is provided.
- The Windows installer is unsigned. Windows runtime behaviour has not been tested.

## Gang setup in 1.4

Close Musor and run the 1.4 installer under the same account. The installer uses your existing profile. The new setup opens once, including on upgrade. Your previous theme, shortcuts and gang settings are the starting point. On a fresh profile you can preselect the ringleader during installation.

1. **Pick your ringleader.** Choose George Russell, Tux or Weston McKennie. Keep one voice, pass the mic around by clicking the line or select radio silence.
2. **Bring the good stuff.** Pick a supported browser, open the built-in importer and confirm the items to copy. Continue without importing if you prefer. A completed import stays in place even if you cancel the rest of setup.
3. **Pick your paint.** Musor Purple remains the default. Pink Riot brings raspberry and violet to the new tab, tabs and toolbar. Wild Grape and Midnight change the new tab and keep the original purple toolbar. The toolbar changes when you save.
4. **How much lip?** Preview Hype me up, Classic or Roast me. Click the sample to cycle through more lines. Jokes are scripted on the device. The characters do not read your history, files or open tabs.
5. **Who’s starting?** Choose the artwork, clock format, Formula 1 and YouTube shortcuts and whether new tabs start in Web or Ask the gang. Custom shortcuts keep their spots.
6. **Last chance to behave.** Click a choice to edit it and return directly to the review. Select Activate Peak Rebellion to save and see a launch message. Radio silence replaces that button with Start quietly.

Choose **Gang setup** on a new tab to replay these screens or use **Customise** for quick changes. Skip setup discards unsaved selections. Try “Roast me”, “Hype me up” or “Pink Riot” in Ask the gang.

### Checks

On Linux the packaged launcher was checked headlessly with a local 162.0.2 engine, a fresh profile and a copy of a 1.3.1 test profile. Checks covered all six screens, detection of a test Chromium profile, a change from the review screen, activation, Pink Riot on restart, Ask the gang as the default, and switching back to Musor Purple. The home page cache fix from 1.3.1 remains in place. The live download, graphical installer window and Windows runtime were not exercised.

### Import limits

Detection uses the built-in importer in a normal, selected tab. It can find supported profiles such as Chrome, Chromium, Brave, Edge, Opera and Vivaldi. Available items depend on the operating system, browser and profile permissions. Some package formats and profile locations can prevent detection. If a browser is missing, export bookmarks to HTML from it and use the file option in the import window. You can also find Import browser data in Settings. Choosing an import source never changes Musor’s search provider.

DuckDuckGo is the single built-in web search option. Local history matches remain available in the address bar. Third-party engine shortcuts, trending queries and remote typing suggestions are disabled.

## Build

Use Go 1.24.4 or a compatible newer version, Bash and NSIS 3.11 with the amd64 Unicode plug-ins. Run `bash build.sh` here. The build outputs installers under ../dist. The included Windows icon resource can be regenerated with `go run github.com/akavel/rsrc@v0.10.2 -ico icons/Musor.ico -arch amd64 -o musor_windows_amd64.syso`.

Run `go test -buildvcs=false ./...` for local checks. Set MUSOR_NETWORK=1 to test the version lookup. Set MUSOR_FIXTURES to an absolute directory with the 162.0.2 Mozilla files SHA512SUMS, SHA512SUMS.asc, the linux-x86_64/en-US tar.xz, and the win64/en-US installer saved as sums, sums.asc, get1 and win.exe respectively to run signed-manifest, tamper-rejection and extraction tests. TestLocalTheme is for a fresh disposable engine copy only.

See notices for licensing and component sources. SHA256SUMS contains the two installer hashes.
