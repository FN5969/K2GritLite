# Building K2 Grit Lite

Players need only the executable from the **Win64** release. These instructions are for developers.

## Build the single executable

Run `build.cmd` on a Windows machine with Go 1.25, or cross-compile from a Linux host with Go using the command below. Go resolves the two dependencies pinned in `go.mod` and `go.sum` at build time. The release includes the web UI, a QR encoder, the Windows icon and both native components.

```sh
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o K2Grit.exe .
```

No compiler or scripting language is required by the resulting executable. The regular Go build uses the included Win64 binaries in `payload` and does not run the optional native rebuild tools. To regenerate the application resources after editing the icon or version, use `go-winres make --arch amd64` with go-winres 0.3.3.

## Tests

Run `go test -v ./...` on Windows or Linux. Windows tests verify local shared memory and resolve the adapter exports. Linux unit tests use in-memory substitutes for Win32 calls. Use `go test -race ./...` with a supported local race detector. To exercise the adapter code with a simulated host on Linux, run these commands from the repository root.

```sh
g++ -std=c++20 -O2 -fno-strict-aliasing native/tests/adapter_test.cpp -o /tmp/camera-test
/tmp/camera-test
```

An optional release test takes `K2XPC_112` as an absolute path to the unmodified Windows reference executable, with `K2XPC_113`, `K2XPC_130` and/or `K2XPC_131` as paths to unmodified official target executables. It checks their identity, host symbols and four shader blocks against the layer catalog. The normal CI run skips this test when the files are absent.

## Camera adapter

`payload/K2GritCamera.dll` is an independent adapter built from `native/adapter.cpp`, `native/camera.cpp` and the small game module interface in `native/adapter.h`. Rebuild it on Linux using `ZIG=/path/to/zig sh native/build.sh` with Zig 0.13.0. Then rebuild the executable.

At launch, Lite writes the adapter to a unique temporary directory using the filename expected by the K2XPC module interface. It passes that path via `KZ_GAME_MODULE` and the absolute path of the original player-generated module via `K2G_SOURCE`. The adapter checks runtime link version 2 or 4 and forwards the link to the original module. ABI 2 requires 53 callbacks; ABI 4 requires 79 (26 additional direct forwards). Four optional local camera callbacks supply camera lift and optical event signals when requested; otherwise they forward unchanged. ABI 4 rejects online mode at game attach before network initialization, and the launcher checks the original module export list and the ONLINE selection before preparing a modded session. The game directory keeps its own module unchanged.

For another release, verify the full game module export list, context layout, runtime link version, host helper signatures, shader fingerprints, Vulkan layouts, game settings and in-game behavior before adding its executable hash.

## Optional shader development

The existing Vulkan layer works unchanged with the 1.1.3, 1.3.0 and 1.3.1 shader blocks, verified against official Win64 builds. Rebuilding that component from scratch is a separate developer task. The two optional scripts under `native/shaders` generate shader differences. They never run in Lite or during the normal Go build.

Use Linux x86-64, Python 3, `libshaderc.so.1`, Vulkan-Headers and Zig 0.13.0. Provide the original K2XPC Win64 1.1.0 and 1.1.2 ZIP files and the respective source ZIPs for commit `c54a23f5bbaf2d803242a7662cf794befd417cd5` and tag `v1.1.2`. From the repository root, run the following.

```sh
python3 -B native/shaders/make_delta.py K2XPC-1.1.0.zip source110.zip K2XPC-1.1.2.zip source112.zip > native/data.inc
ZIG=/path/to/zig VK_INCLUDE=/path/to/Vulkan-Headers/include DELTA_INCLUDE="$PWD/native" bash native/shaders/rebuild.sh
```

The layer matches original shader modules by size and fingerprint and checks the output before applying settings. Keep the upstream archives, generated game code, game files, recovery journals and personal settings out of your release.

## Windows release checklist

- For K2XPC 1.3.x, press BUILD GAME CODE in the original launcher first. Verify the game works offline, then Check again in Lite. Verify that Play declines ONLINE and Original still launches normally.
- Run without elevation from a folder containing only `K2Grit.exe` on Windows 10 and 11 x64. Check selection and automatic recognition of an existing installation, including a non-ASCII path.
- Verify **Original** first. Then try **Play** with 0 cm lift and automatic optics disabled. Check shader status in the game and confirm settings recovery after exit.
- Try **Optics → Try all** and +7 cm. Check aiming, crouching, standing still, reload detection and whether the weapon sights line up.
- Pair a real phone over a trusted private network. Check bidirectional updates, Restore, Keep changes and revocation when the game closes.
- Repeat with **Shaders only** and camera/automatic optics disabled (ABI 4 should forward all callbacks unchanged). Check cancellation of the game picker and interrupted-session recovery with a disposable settings copy. Confirm that the original game module remains unchanged.
