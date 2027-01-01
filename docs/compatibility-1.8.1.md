# K2XPC 1.3.2 compatibility — 1.8.1

[K2XPC 1.3.2](https://github.com/dodoflump/K2XPC/releases/tag/v1.3.2) fixes gamma correction and a Skirmish setup crash, and reduces automatic HDR highlights. This version has two changed presentation shaders. Unlike the 1.8.0 port, accepting the new executable hash alone would leave display effects unsupported.

## Official Win64 identity and shader layouts

- K2XPC 1.3.2 commit: a2e47bdb176c0073dd1d03a8e537c5288b8c466e.
- Official executable SHA-256: a4bba02aa92494262244e250d40b4531f79ad9a002aab0a9a877b08abe01d375.

| Shader | Size (bytes) | File offset | Original FNV word fingerprint |
| --- | ---: | --- | --- |
| Original post | 62112 | 0x71a310 | abac4b87ee87b54e |
| HD post | 29040 | 0x733ff0 | 71d000fbbc42f769 |
| New SDR saturation/gamma | 2500 | 0x7300c0 | ee20a108bafcd9ec |
| New HDR | 4560 | 0x730a90 | ac79c1e0055382e8 |

The first two blocks match 1.1.2 byte-for-byte. The new SDR display shader retains the gamma exponent and sign-controlled alpha. The new HDR shader retains gamma before saturation and the upstream HDR luminance calculations. The host now limits automatic highlights to twice reference white; Lite leaves that behavior intact. The neutral-saturation marker still activates the effects without altering saturation. A precomposited HDR page receives display grain only once.

The complete runtime module export list, PPUContext and link structures match 1.3.1 (ABI 4, 79 callbacks plus link). The camera adapter stays byte-identical to 1.8.0. The official 1.3.2 host exports were verified. Build game code in the original launcher when upgrading from a pre-1.3 release; an existing working 1.3.1 game-code build does not need rebuilding for 1.3.2.

## Verification

- All six pre-existing patched shader result fingerprints match the 1.8.0 layer exactly. Two new display variants are added.
- SPIRV-Tools validates all 16 original/patched modules against Vulkan 1.1. The native runtime reconstructs all eight target modules byte-for-byte and rejects a deliberately altered fingerprint.
- Actual offscreen software Vulkan rendering (Mesa llvmpipe) compared 36 synthetic SDR/HDR cases with gamma 0.8, 1.0, 1.2, negative SDR alpha-pass mode, three saturation values and HDR scene/HUD flags. With grain and zoom off, the patched and official output matched exactly. Additional checks verified live grain, unchanged signed SDR alpha, non-neutral gamma, and no double grain on the precomposited HDR page.
- Go checks verify the new official executable, shader fingerprints, original host helpers, callbacks and rollback. Synthetic camera and offline tests remain applicable. Windows x64 build cross-compiled; no actual Windows game session or physical HDR display has been tested.

K2 Grit Lite remains an unofficial offline-only experimental visual utility. Use Original for online play. No game assets, original binaries or complete shaders are distributed here.
