#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
"${ZIG:-zig}" c++ -target x86_64-windows-gnu -std=c++20 -Os -fno-sanitize=all -s -fno-stack-protector -fno-strict-aliasing -nostdlib -fno-exceptions -fno-rtti -shared -Wl,--entry,DllMain native/adapter.cpp -lkernel32 -o payload/K2GritCamera.dll
rm -f payload/adapter.lib
