// Alternate KZ_GAME_MODULE entry point. The player's original game code
// stays in its own directory. Nothing is installed or registered globally.
#include "camera.cpp"
extern "C" {
__declspec(dllimport) void* __stdcall LoadLibraryExW(const wchar_t*,void*,u32);
__declspec(dllimport) void* __stdcall GetProcAddress(void*,const char*);
__declspec(dllimport) void* __stdcall GetModuleHandleW(const wchar_t*);
__declspec(dllimport) u32 __stdcall GetEnvironmentVariableW(const wchar_t*,wchar_t*,u32);
int __stdcall DllMain(void*,u32,void*) { return 1; }
int _fltused;
unsigned long _tls_index;
}
static bool camera_enabled;
#define ABI(id) "?" #id "@@YAXAEIAUPPUContext@@PEAE@Z"
#ifdef K2GRIT_TEST_HOST
#define LABEL(id)
#else
#define LABEL(id) __asm__(ABI(id))
#endif
#define ENTRY(id,fn) \
 static Callback original_##id; \
 extern "C" __declspec(dllexport) PPU_FUNC(wrap_##id) LABEL(id); \
 extern "C" PPU_FUNC(wrap_##id){ (fn)(ctx,base); }
#define DIRECT(id) ENTRY(id, original_##id)
#define CAMERA(id) ENTRY(id, camera_enabled ? id : original_##id)
#include "callbacks.inc"
#include "callbacks_v4.inc"
#undef DIRECT
#undef CAMERA
#define BASE(address) PPU_FUNC(grit_base_##address){original_orig_##address(ctx,base);}
BASE(00173E80)
BASE(00081F10)
BASE(00685D70)
BASE(006977E0)
static wchar_t source[32768];
extern "C" __declspec(dllexport) const void* kz_game_link(const void* rt) {
    if(!rt) return nullptr;
    const auto version=*static_cast<const u32*>(rt);
    if(version!=2 && version!=4) return nullptr;
    // 1.3.x can enter online play from its launcher. Decline the modified
    // session before net_init; Original mode never uses this adapter.
    wchar_t flag[2];
    if(version==4 && GetEnvironmentVariableW(L"KZ_NET",flag,2)) return nullptr;
    camera_enabled=GetEnvironmentVariableW(L"K2G_CAMERA",flag,2)!=0;
    auto host=GetModuleHandleW(nullptr);
    kz_guest_us=reinterpret_cast<decltype(kz_guest_us)>(GetProcAddress(host,"?kz_guest_us@@YA_KXZ"));
    sub_00082290=reinterpret_cast<Callback>(GetProcAddress(host,ABI(sub_00082290)));
    if(!sub_00082290 || !kz_guest_us) return nullptr;
    const auto len=GetEnvironmentVariableW(L"K2G_SOURCE",source,32768);
    if(!len || len>=32768) return nullptr;
    // LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR | LOAD_LIBRARY_SEARCH_SYSTEM32
    auto game=LoadLibraryExW(source,nullptr,0x900);
    if(!game) return nullptr;
    auto link=reinterpret_cast<decltype(&kz_game_link)>(GetProcAddress(game,"kz_game_link"));
    if(!link || link==kz_game_link) return nullptr;
#define DIRECT(id) original_##id=reinterpret_cast<Callback>(GetProcAddress(game,ABI(id))); if(!original_##id) return nullptr;
#define CAMERA DIRECT
#include "callbacks.inc"
    if(version==4){
#include "callbacks_v4.inc"
    }
#undef DIRECT
#undef CAMERA
    const auto info=link(rt);
    return info && *static_cast<const u32*>(info)==version ? info : nullptr;
}
