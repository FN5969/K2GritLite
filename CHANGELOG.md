# Release notes

## 1.7.0

- Single-file Windows 10 and 11 x64 distribution with a native Go launcher. The runtime has no Python dependency.
- Added recognition of the official Windows 1.1.3 release. Its four relevant shader blocks match 1.1.2 byte for byte. The original 1.1.0 and 1.1.2 profiles remain supported.
- Included a camera adapter that uses existing game code through the K2XPC module interface. This removes the separate camera build, EBOOT selection and compiler cache.
- Retained desktop and phone live controls, ADS blur radius, grain scaling, FPS compensation, session recovery and named profile history. The retired Focus settings remain disabled.
- Moved local preferences to `profile17.json` and retained read-only migration from earlier profiles.
- Added optional `--play` and `--choose` command-line modes to the executable.

### Verification status

Local tests cover settings recovery, legacy import, profile history, phone permissions, shared control values and synthetic camera callbacks. Browser tests used a simulated game process and mobile viewport. Shader compatibility was compared against original 1.1.2 and 1.1.3 Windows binaries. A real Windows game session and physical phone pairing are pending.
