# K2XPC 1.3.x compatibility

Upstream releases checked: [1.3.0](https://github.com/dodoflump/K2XPC/releases/tag/v1.3.0) and [1.3.1](https://github.com/dodoflump/K2XPC/releases/tag/v1.3.1). On 1.3.0 the author reports up to 39% more FPS on their test system, restored experimental online play, and changes to modifiers. 1.3.1 adds experimental voice chat, fixes frame pacing under external frame limiters and depth-effect flicker, and attempts recovery from some AMD driver resets. Earlier releases added shadow distance, soft shadows, character detail, accessibility settings and aiming changes. K2 Grit Lite does not change those new options.

## Verified host identity

| Windows release | SHA-256 of K2XPC.exe |
| --- | --- |
| 1.3.0 | 1e62308979699cadb56e73f11695167fb2f7d279d48cd50bf8129e58a5caff79 |
| 1.3.1 | f988cc7418d2dc3e31e62529c181e43bc33722a458eff3ef77f39cf581e86f59 |

Files came from the official release archives. No upstream executables, game data, generated game code, or user settings are included here.

## Shader and layout checks

The catalog from 1.1.2 matches both official executables **byte for byte**; each block occurs exactly once. File offsets changed but the layer matches size and fingerprint, not offsets.

| Shader | Bytes | 1.3.0 offset | 1.3.1 offset | FNV-1a word fingerprint |
| --- | ---: | --- | --- | --- |
| Original post | 62112 | 0x65e570 | 0x719f10 | abac4b87ee87b54e |
| HD post | 29040 | 0x678100 | 0x733a90 | 71d000fbbc42f769 |
| Display saturation | 2324 | 0x674320 | 0x72fcc0 | 4029757111e49379 |
| HDR | 4368 | 0x674c40 | 0x7305e0 | e5b5e2fbdd4b829c |

The relevant source GLSL and host push-range layouts remain the same (52-byte original compute, 48-byte HD compute, 64-byte display fragment, same descriptor layout counts), so the prior Vulkan DLL is unchanged. Depth handling elsewhere in the 1.3.1 renderer has changed; a real GPU/gameplay check is still necessary.

## Runtime module

The upstream runtime link version changed from 2 to 4, while the declared PPUContext layout and link structure are unchanged. The official 1.3.0 and 1.3.1 module export lists match one another. The old 53 callbacks remain, with 26 additional direct forwards, for 79 total plus the link entry point. The adapter checks runtime version, every required callback, the original link return version, and the two host helper exports. In 1.3.x modded sessions always use the forwarding adapter for the offline guard, even when camera and automatic optics are disabled. The original module is not modified.

Run BUILD GAME CODE in K2XPC after updating to 1.3.0/1.3.1 from an older release. Lite reads the module's actual PE export directory, not arbitrary strings. If the ABI-4 exports are missing, it asks the player to rebuild in the original launcher rather than using an older module.

Lite is for offline visual tuning. It checks the launcher's online choice and inherited KZ_NET, and the adapter refuses a modded ABI-4 session if the launcher enables online play during startup. It does not change online settings or connect to a server. Original launches bypass this mod.

## Verification limits

The adapter was rebuilt, tests exercise synthetic ABI 2 and ABI 4, direct forwarding, missing exports, offline refusal, camera/ADS and matrix restoration. Go tests check real host shader bytes/exports, PE exports of the embedded adapter, profile migration and rollback. Win64 executable cross-build succeeded. Full Windows gameplay and actual player-produced game DLL behavior have **not** been run here; this is an experimental compatibility preview, not a guarantee of in-game compatibility.
