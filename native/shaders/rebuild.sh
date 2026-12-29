#!/bin/bash
set -eu
cd "$(dirname "$0")/.."
: "${ZIG:=zig}"
: "${VK_INCLUDE:?Path to Vulkan-Headers/include}"
: "${DELTA_INCLUDE:?Directory with data.inc}"
flags=(-target x86_64-windows-gnu -Os -fno-sanitize=all -s -fno-stack-protector -fno-strict-aliasing -nostdlib -Wl,--subsystem,windows)
"$ZIG" cc "${flags[@]}" -isystem "$(dirname "$ZIG")/lib/libc/include/any-windows-any" -shared -I"$VK_INCLUDE" -I"$DELTA_INCLUDE" -Wl,--entry,DllMain layer.c nocrt.c -lkernel32 -o ../payload/K2GritLayer.dll
