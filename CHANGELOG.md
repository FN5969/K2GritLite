# Release notes

## 1.8.1 · Experimental Preview

- Adds the official K2XPC 1.3.2 Win64 build. New SDR/HDR shader variants preserve the release’s gamma correction, signed alpha and HDR highlight behavior.
- Rebuilt the Vulkan layer with two new fingerprinted display shaders. All six legacy patched module fingerprints are unchanged; the ABI 4 camera adapter is reused unchanged.
- Keeps the 1.8 profile, rollback, offline guard, camera and live controls.
- Validated all 16 official/patched shader modules, runtime reconstruction across all eight variants, and 36 software-Vulkan comparisons with non-neutral gamma. Synthetic tests confirmed active grain and no double grain on precomposited HDR pages. Real Windows gameplay is still pending.

## 1.8.0 · Experimental Preview

- Recognizes official Windows x64 K2XPC 1.3.0 and 1.3.1. The four post-processing, HD, saturation and HDR shader blocks are unchanged; the existing Vulkan layer is retained.
- Rebuilt the camera/game-module adapter for runtime-link ABI 4 and 79 callbacks. Old ABI 2 builds remain supported. An older game DLL is rejected with instructions to build game code in the original launcher.
- Offline visual-effects sessions only on 1.3.x. Turn off ONLINE in the original launcher; Original remains available for unmodified play. No online setting is rewritten.
- Retains all 1.7 effects, phone controls, settings recovery and single-file packaging. Imports 1.7 profile/history into a separate profile18 file.
- Existing native graphics settings added by K2XPC are preserved (not overridden by Lite).

### Verification

Verified official Win64 executable SHA-256, all four shader fingerprints, exported host helpers, complete adapter callback set, profile migration, offline guard and settings rollback. Synthetic host and Go tests passed; the Windows build is cross-compiled. Actual gameplay on Windows with a player-generated 1.3.x module remains to be tested.

## 1.7.0

- Single-file Windows 10 and 11 x64 distribution with a native Go launcher. The runtime has no Python dependency.
- Added recognition of the official Windows 1.1.3 release. Its four relevant shader blocks match 1.1.2 byte for byte. The original 1.1.0 and 1.1.2 profiles remain supported.
- Included a camera adapter that uses existing game code through the K2XPC module interface. This removes the separate camera build, EBOOT selection and compiler cache.
- Retained desktop and phone live controls, ADS blur radius, grain scaling, FPS compensation, session recovery and named profile history. The retired Focus settings remain disabled.
- Moved local preferences to `profile17.json` and retained read-only migration from earlier profiles.
- Added optional `--play` and `--choose` command-line modes to the executable.

### Verification status

Local tests cover settings recovery, legacy import, profile history, phone permissions, shared control values and synthetic camera callbacks. Browser tests used a simulated game process and mobile viewport. Shader compatibility was compared against original 1.1.2 and 1.1.3 Windows binaries. A real Windows game session and physical phone pairing are pending.
