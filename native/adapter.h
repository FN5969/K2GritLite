#pragma once
using u8 = unsigned char;
using u32 = unsigned int;
using u64 = unsigned long long;
using size_t = __SIZE_TYPE__;

// Only the GPR prefix is read. Preserve the complete aligned 1.1.x / 1.3.x context
// when querying the host's built-in action helper.
struct alignas(64) PPUContext { u64 r[32]; u8 opaque[896]; };
static_assert(sizeof(PPUContext)==1152 && sizeof(void*)==8);
#define PPU_FUNC(n) void n(PPUContext& ctx, u8* base)
using Callback = void (*)(PPUContext&,u8*);
static Callback sub_00082290;
static u64 (*kz_guest_us)();
