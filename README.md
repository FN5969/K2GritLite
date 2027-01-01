# K2 Grit Lite

**1.8.1 · Windows 10 and 11 x64 · K2XPC 1.3.0, 1.3.1 and 1.3.2 (legacy 1.1.0, 1.1.2, 1.1.3)**

K2 Grit Lite is an independent, unofficial experimental visual tuning utility for [K2XPC](https://github.com/dodoflump/K2XPC). Adjust motion blur, grain, lighting and camera height. Tune aiming blur with your phone while the game stays on screen.

> **Experimental test project.** This is a personal visual-effects experiment, not an official K2XPC release or a supported modification. The current build is a preview; real Windows gameplay and physical phone pairing have not yet been verified. Use at your own discretion and keep a backup of your game settings.

## Download

Get the Windows x64 executable or ZIP from the [GitHub Releases](../../releases) page. You must already have a working K2XPC installation built from your own copy of Killzone 2. K2 Grit Lite does not distribute the game or K2XPC itself.

The player download contains **one file, K2Grit.exe**. It runs offline. No Python, package manager, compiler, extra runtime installation or administrator access is required by Lite. The dashboard opens in Edge or Chrome if available, with the system browser as a fallback.

![Effects panel with the Grit preset selected](docs/effects.png)

## Start playing

1. Make sure a supported **K2XPC** release already runs with your own game files. Complete its initial game setup first. **When upgrading from older builds to 1.3.x, run BUILD GAME CODE in the original launcher once before using Lite.** An existing working 1.3.1 game-code build can be reused with 1.3.2. Turn off ONLINE for modded sessions; use Original for online play. Lite uses that installation and its existing Vulkan driver.
2. Close the game and any older Lite panel. Extract **K2GritLite-1.8.1-Win64.zip** to any local folder. Double-click **K2Grit.exe** as a normal user.
3. If prompted, use **Status → Browse** to select **K2XPC.exe**. Lite also looks beside its own executable and remembers the last selection.
4. Choose a preset and press **Play**. For adjustable aiming blur, enable optics and aiming blur in **Optics**, then try **ADS blur radius** at 145%. New installations start with automatic effects disabled.
5. The next time you play, launch the panel again or use a Windows shortcut to `K2Grit.exe --play` for your saved profile. Add `--choose` instead to open the game picker on startup.

Use **Original** to play without Lite effects. If something looks wrong, set the camera to 0 cm and turn off automatic optics. This forwards the original camera calls unchanged. On 1.3.x the adapter remains present to guard offline-only effects.

## What changes during play

| Setting | When applied | Notes |
| --- | --- | --- |
| Trail length, blur strength, small-motion filter | Launch | Uses the game's motion vectors. |
| Output grain and frame-rate compensation | Launch | Grain is sized for the output resolution and also covers the HUD. |
| Lighting, post-processing, FPS, MSAA and saturation | Launch | Enable **Shaders only** to keep the game settings file untouched. |
| Aiming blur, radius, near-field gain, transitions | Live | Start with aiming blur enabled for automatic detection. |
| Reload, switching, sprint and impact | Live | Automatic triggers are experimental. Five-second tests simulate individual signals. |
| Lens breathing | Live if the display pass loaded | Start with breathing or output grain enabled. The crop includes the HUD. |
| Camera lift | Live if the adapter loaded | Range 0 to 15 cm. Check sight alignment and cover. |

## Phone remote

1. Put the PC and phone on the same trusted private network. Ethernet and Wi-Fi can work together if the devices can reach each other.
2. On the PC, open **Phone**, select your home network address and press **Enable phone access**. If Windows asks, allow access on private networks only.
3. Scan the QR code. The link is also available under **Show temporary link**. The QR code is generated locally.
4. Check the profile on your phone. After **Play**, wait for **LIVE** to adjust optics or camera height. Launch-only settings are read-only on the phone.
5. **Restore** on either device discards temporary edits. **Keep changes** on the PC saves them. Uncommitted edits disappear when the game closes.

The desktop dashboard stays on loopback. The phone listener starts off. It binds to the selected private IPv4 address and a temporary port. The phone cannot launch the game, choose files, save changes or manage profiles. The temporary link carries an access key and uses unencrypted HTTP. Keep the link private and use it only on a trusted LAN. Lite never adds firewall rules or opens a router port.

**Turn off and revoke link** closes the listener. It also stops on game exit, when Lite closes or after 30 minutes without an authenticated phone request. A new pairing gets a new link. Keep the dashboard open while pairing.

## Optics and camera

**Standard** blends depth of field over motion blur. **Reverse** swaps the blending order. **Combined** samples blur along the motion vector with HD post-processing. It can cost more GPU time. The split Original path falls back to Reverse.

When optics are enabled at launch, Lite temporarily enables game depth of field. Combined raises Original post-processing to 720p for that session and preserves higher post resolutions. Turning optics off during a session bypasses its shader effects immediately. Launch-time overrides last until exit. In **Shaders only** mode, enable matching settings in the game.

The retired Focus controls are ignored during import. Native depth strength stays at 100% before optical adjustments. The weapon outline can still appear in some scenes. Experiment with the aiming radius for each weapon.

Reload and weapon changes use a depth mask. A white weapon on a black background is the intended mask preview. Nearby walls may be included. Adjust the depth threshold or invert the mask as needed. Reload detection uses input and magazine changes. Interrupted reloads and individual shells may be misidentified. Impact blur uses a sudden health loss of at least 15% of maximum health.

With a nonzero lift or automatic effects enabled, Lite uses the K2XPC game module interface to call the player's existing game code through an included adapter. This does not rebuild or replace the original game module. Test camera height and automatic effects on your own setup before relying on them. 1.3.x uses runtime link version 4; the adapter forwards all 79 callbacks, including 26 added since 1.1.3. With camera and automatic optics off, all callbacks are forwarded unchanged. Lite declines modded 1.3.x sessions when online play is selected; use Original or K2XPC.exe directly for online play.

## Undo, recovery and removal

- **Discard edits** reloads your last saved settings. **Save** and **Play** store the current profile. **Undo** and **Redo** cover the last 20 saved states, including camera settings, named profiles, deletions and reset.
- Lite reads previous profiles, including 1.6 and 1.7 (with its saved history), and saves its own settings in `%LOCALAPPDATA%\K2GritLite\profile18.json`. Older profiles stay in place. The history supports up to 24 named profiles per state.
- During a launch, Lite unpacks the embedded Vulkan layer and, the game-module adapter when required into a private temporary folder under the Lite data directory. Windows loads them from there. They are removed at the end of a normal session. There is no global Vulkan installation.
- In normal mode Lite backs up `userdata\port_settings.txt` before applying session overrides. On exit it restores its changes while retaining separate edits made by the game. With **Shaders only**, Lite skips those writes. Profile preferences still save locally.
- If interrupted, close the game and reopen Lite with the same game folder. **Status → Check again** retries recovery. Keep the recovery journal and backup until recovery succeeds. After recovery, it is safe to remove leftover `run-` folders with Lite and the game closed.
- Lite stays running during play for live changes and rollback. A quick launch exits when the game closes. With the game and dashboard closed, the local helper exits after up to 100 seconds. No startup task is installed.
- To remove Lite, finish recovery, close the dashboard and delete **K2Grit.exe**. You can also remove `profile18.json`, `game18.txt` and `studio18.log` from the data directory. Keep shared backups and older profiles if you use other versions.

## Development

See [build and test instructions](BUILD.md), [release notes](CHANGELOG.md) and [third-party notices](web/notices.txt). The GitHub workflow builds a single Windows executable and runs platform tests. It does not publish releases.

The repository contains no game data, K2XPC executable or player-generated code. The dashboard screenshot illustrates the interface using a simulated session. The 1.3.2 Win64 release has unchanged original and HD compute post-processing shaders, but new gamma-aware SDR/HDR display shaders. Lite 1.8.1 includes both new variants while preserving the previous six shader variants and ABI 4 adapter. Software Vulkan rendering verified non-neutral gamma, alpha and HDR page behavior; the new gamma and HDR fixes are preserved. Actual gameplay, driver compatibility, camera alignment and physical phone connectivity still need testing on Windows. See [1.8.1 compatibility notes](docs/compatibility-1.8.1.md) and [1.8.0 notes](docs/compatibility-1.8.md).


## Acknowledgements

A special thank you to **[dodoflump](https://github.com/dodoflump)**, the original developer of [K2XPC](https://github.com/dodoflump/K2XPC), for the extraordinary work that made playing Killzone 2 natively on modern PCs possible. This little experimental project would not exist without that work.

Thanks as well to the K2XPC community and the developers of the tools and libraries used by K2 Grit Lite. See [third-party notices](web/notices.txt). This independent fan project is not affiliated with or endorsed by the K2XPC developer, Guerrilla Games, or Sony.
