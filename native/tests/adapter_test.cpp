// Linux test: simulate documented runtime and game exports with synthetic data.
#include <cassert>
#include <cstring>
#include <cstdio>
#include <cwchar>
#define K2GRIT_TEST_HOST
#define __declspec(x)
#define __stdcall
#include "../adapter.cpp"

static u32 cameraBlock[8]={0x47430102,7,1};
static u32 opticsBlock[8]={0x47464401,100<<8,3};
static u64 ticks=1000000;
static u64 clockUs(){return ticks;}
static u8 memory[0x26000];
static u32 version=2;
static int rt,mod,found,calls;
static bool missing, missing_extra, online, camera_on=true;
static const void* linked(const void* ptr){assert(ptr==&version);return &version;}
static PPU_FUNC(pass){++calls;}
static PPU_FUNC(look){++calls;wrap_orig_00081F10(ctx,base);}
extern "C" {
size_t VirtualQuery(const void*,void*,size_t){return 0;}
unsigned long GetEnvironmentVariableA(const char* key,char* out,unsigned long){strcpy(out,key);return strlen(out);}
void* OpenFileMappingA(unsigned long,int,const char* name){return strcmp(name,"K2G_CAMERA")==0?cameraBlock:opticsBlock;}
void* MapViewOfFile(void* h,unsigned long,unsigned long,unsigned long,size_t){return h;}
int CloseHandle(void*){return 1;}
void* GetModuleHandleW(const wchar_t*){return &rt;}
u32 GetEnvironmentVariableW(const wchar_t* key,wchar_t* out,u32){
 if(!std::wcscmp(key,L"KZ_NET"))return online?1:0;
 if(!std::wcscmp(key,L"K2G_CAMERA"))return camera_on?1:0;
 out[0]='x';out[1]=0;return 1;
}
void* LoadLibraryExW(const wchar_t*,void*,u32 flags){assert(flags==0x900);return &mod;}
void* GetProcAddress(void* h,const char* name){
 if(h==&rt) {
  if(strcmp(name,"?kz_guest_us@@YA_KXZ")==0)return (void*)clockUs;
  if(strcmp(name,ABI(sub_00082290))==0)return (void*)pass;
  return nullptr;
 }
 if(h!=&mod)return nullptr;
 if(strcmp(name,"kz_game_link")==0)return (void*)linked;
 if(missing || (missing_extra && !strcmp(name,ABI(orig_00048AE8))))return nullptr;
 ++found;
 return !strcmp(name,ABI(orig_00173E80))?(void*)look:(void*)pass;
}
}
static void put(u32 addr,u32 v){v=__builtin_bswap32(v);memcpy(memory+addr,&v,4);}
int main(){
 PPUContext c{};
 u32 old=1;
 assert(!kz_game_link(&old));
 missing=true;assert(!kz_game_link(&version));missing=false;
 assert(kz_game_link(&version)==&version && found==53);
 wrap_orig_000819E8(c,memory);assert(calls==1);
 const u32 self=0x10000,actor=0x14000,rep=0x18000,view=0x1C000;
 put(self+16,actor);put(actor+0x5C4,1);put(rep+0x84,actor);
 put(rep+0xE8,grit::bits(10.0f));put(view,0xF72DF0);put(view+0xE8,grit::bits(11.7f));
 auto frame=[&]{
  ticks+=20000;c.r[3]=self;wrap_orig_00173E80(c,memory);
  c.r[3]=rep;wrap_orig_00685D70(c,memory);
  c.r[3]=view;wrap_orig_006977E0(c,memory);
 };
 for(int i=0;i<10;++i)frame();
 assert(calls==41 && cameraBlock[3]==2 && cameraBlock[4]==70);
 assert(cameraBlock[6]==10 && (cameraBlock[7]&1));
 float z=grit::number(grit::read32(memory,rep+0xE8));
 assert(z>10.069f && z<10.071f);
 put(self+0x310,grit::bits(.6f));
 for(int i=0;i<5;++i)frame();
 assert(cameraBlock[3]==3 && cameraBlock[4]==0 && (cameraBlock[7]&2));
 assert(grit::number(grit::read32(memory,rep+0xE8))==10.f);
 // New ABI 4: all 79 callbacks must resolve. Missing v4 export and
 // online environment must stop the modified session before linking.
 version=4;found=0;missing_extra=true;assert(!kz_game_link(&version));missing_extra=false;
 found=0;online=true;assert(!kz_game_link(&version) && found==0);online=false;
 camera_on=false;found=0;assert(kz_game_link(&version)==&version && found==79);
 const auto before=calls;
 wrap_orig_00048AE8(c,memory);wrap_orig_00685D70(c,memory);
 assert(calls==before+2 && !camera_enabled); // shader-only direct forwarding
 camera_on=true;found=0;assert(kz_game_link(&version)==&version && found==79 && camera_enabled);
 version=3;assert(!kz_game_link(&version));
 puts("ABI 2 (53) and 4 (79) callbacks, camera lift, ADS, offline guard, direct forwarding passed");
}
