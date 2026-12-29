// Optional first-person controls for the K2XPC 1.1.0, 1.1.2 and 1.1.3 game module interface.
// No physics, input, weapon, health, save or projectile field is written.
#ifndef GRIT_TEST
#include "adapter.h"
extern "C" {
__declspec(dllimport) size_t __stdcall VirtualQuery(const void*,void*,size_t);
__declspec(dllimport) unsigned long __stdcall GetEnvironmentVariableA(const char*,char*,unsigned long);
__declspec(dllimport) void* __stdcall OpenFileMappingA(unsigned long,int,const char*);
__declspec(dllimport) void* __stdcall MapViewOfFile(void*,unsigned long,unsigned long,unsigned long,size_t);
__declspec(dllimport) int __stdcall CloseHandle(void*);
}
#endif
PPU_FUNC(grit_base_00173E80);
PPU_FUNC(grit_base_00081F10);
PPU_FUNC(grit_base_00685D70);
PPU_FUNC(grit_base_006977E0);

namespace grit {
static constexpr u32 version=0x47430102;
static volatile u32 *ui;
static volatile const u32 *settings;
static bool tried;
static void connect(){
    if(tried)return;
    tried=true;
#ifndef GRIT_TEST
    char name[96];
    const unsigned long n=GetEnvironmentVariableA("K2G_CAMERA",name,sizeof(name));
    if(n==0||n>=sizeof(name))return;
    void *h=OpenFileMappingA(6,0,name);
    if(!h)return;
    auto p=(volatile u32*)MapViewOfFile(h,6,0,0,32);
    CloseHandle(h);
    if(p && p[0]==version)ui=p;
    const auto len=GetEnvironmentVariableA("K2G_FOCUS",name,sizeof(name));
    if(ui&&len>0&&len<sizeof(name)){
        h=OpenFileMappingA(4,0,name);
        if(h){
            p=(volatile u32*)MapViewOfFile(h,4,0,0,32);CloseHandle(h);
            if(p&&p[0]==0x47464401)settings=p;
        }
    }
#endif
    if(ui)ui[3]=1;
}
static inline bool valid(u32 a){return a>=0x10000 && a<0xE0000000 && (a&3u)==0;}
static inline u32 read32(u8* base,u32 a){return __builtin_bswap32(*(volatile u32*)(base+a));}
static inline void writeZ(u8* base,u32 rep,u32 bits){*(volatile u32*)(base+rep+0xE8)=__builtin_bswap32(bits);}
static inline float number(u32 b){return __builtin_bit_cast(float,b);}
static inline u32 bits(float v){return __builtin_bit_cast(u32,v);}
static inline float clamp(float x,float low,float high){return x<low?low:x>high?high:x;}
struct Frame {
    u32 actor,rep,raw,raised;
    float shift,z,standing,eye;
    u64 time,view;
    bool wrote;
};
// The on-foot look and the render updates are serialized by the game, just
// like the port's own player_body and late input. Never touch other entities.
static Frame frame;
static u32 actor;
static u64 lastLook;
static bool scoped,walking,readLook;
static PPUContext* lookContext;
// Optional reads for the local soldier. No polling of Windows key state.
static u32 joy,owner,previousGun,previousMag,previousRounds,sequence;
static float previousHP;
static bool pressed;
static u32 field(u8* base,u32 ptr,u32 off){
    if(!valid(ptr)||!valid(ptr+off))return 0;
#ifndef GRIT_TEST
    struct Info { u64 addr,allocation;u32 protect0,align;u64 size;u32 state,protect,type,pad; } v;
    if(VirtualQuery(base+ptr+off,&v,sizeof(v))!=sizeof(v)||v.state!=0x1000||(v.protect&0x101))return 0;
#endif
    return read32(base,ptr+off);
}
static void signals(PPUContext& ctx,u8* base,u32 self,u32 who){
    if(!ui)return;
    const u32 opts=settings?settings[2]:0;
    if(!walking||!(opts&1)){ui[7]=owner=0;previousGun=previousMag=0;previousHP=0;pressed=false;return;}
    u32 state=1u|(scoped?2u:0u)|(base[self+0x402]?4u:0u);
    const bool same=who==owner;
    if(opts&32u){
        const u32 h=field(base,who,0xE0);
        const float hp=number(field(base,h,0x18)),maxhp=number(field(base,field(base,h,12),16));
        if(same&&maxhp>0&&maxhp<1e6f&&hp>0&&previousHP<=maxhp*1.1f&&previousHP-hp>=0.15f*maxhp)
            sequence=(sequence&0x00ffffffu)|((sequence+0x01000000u)&0xff000000u);
        previousHP=hp;
    }else previousHP=0;
    const u32 held=read32(base,self+0x29C),gun=valid(held)?held-12:0;
    if(same&&valid(gun)&&previousGun&&gun!=previousGun)
        sequence=(sequence&0xff00ffffu)|((sequence+0x10000u)&0xff0000u);
    u32 mag=0,rounds=0;
    bool down=false;
    if((opts&4u)&&valid(gun)&&field(base,field(base,field(base,gun,0),536),0)==0x19B5B0){
        const u32 ammo=field(base,gun,0x1A4);
        mag=field(base,ammo,0x118);
        if(valid(mag)){
            rounds=field(base,mag,0x10);
            const u32 reserve=field(base,mag,0xC);
            state|=8;
            const bool tracked=same&&mag==previousMag&&previousGun==gun;
            if(tracked&&rounds>previousRounds)sequence|=0x8000;
            if(reserve&&reserve<100000&&rounds<10000){
                const u32 res=field(base,ammo,0xC4),spec=field(base,res,0x68);
                u32 cap=field(base,spec,16);
                if((field(base,res,0x170)>>24)&&field(base,spec,20))cap=field(base,spec,20);
                if(valid(joy)&&(!cap||rounds<cap)&&!read32(base,self+640)){
                    // Same guest action query as the port. Preserve all caller registers.
                    PPUContext temp;
                    for(u32 i=0;i<sizeof(temp);++i)((volatile u8*)&temp)[i]=((const u8*)&ctx)[i];
                    temp.r[1]-=0x200;temp.r[3]=joy;temp.r[4]=9;
                    sub_00082290(temp,base);
                    down=(u32)temp.r[3]==1;
                }
                if((down&&!pressed)||(tracked&&previousRounds>0&&!rounds))
                    sequence=(sequence&0xffff00ffu)|((sequence+256u)&0x7f00u);
            }
        }
    }
    pressed=down;previousRounds=rounds;previousMag=mag;
    if(valid(gun))previousGun=gun;
    owner=who;ui[7]=sequence|state;
}

static void report(u32 mode,float shift){
    if(ui){ui[4]=(u32)(shift*1000.0f+0.5f);ui[3]=mode;ui[5]=ui[5]+1;}
}
static void update(u8* base,u32 rep,u32 who,u64 now){
    if(!ui)return;
    auto& t=frame;
    if(t.actor!=who||t.rep!=rep){t={};t.actor=who;t.rep=rep;}
    const u32 before=read32(base,rep+0xE8);
    const float z=number(before);
    t.wrote=false;
    if(!(z>-100000.0f && z<100000.0f)){report(1,0);return;}
    const bool live=walking && now-lastLook<=300000;
    const bool autoMode=ui[2]!=0;
    const u32 cm=ui[1];
    float want=cm<=15?cm*0.01f:0.0f;
    u32 mode=want>0?2:1;
    if(!live){want=0;mode=1;}
    else if(autoMode && scoped){want=0;mode=3;}
    else if(autoMode && t.view && now-t.view<220000 && t.standing>0.0f){
        // Estimate a lowered stance from the drop relative to standing height.
        // Do not assume the character origin is always at the feet.
        const float k=clamp((t.standing-t.eye-0.15f)/0.20f,0.0f,1.0f);
        if(k>0.0f){want*=1.0f-k;mode=4;}
    }
    const float dt=t.time && now>=t.time ? clamp((now-t.time)*0.000001f,0.0f,0.08f) : 0.0f;
    if(!live || !cm || now-t.time>350000)t.shift=0.0f;
    else t.shift+=clamp(want-t.shift,-dt*1.1f,dt*0.72f);
    t.time=now;t.raw=before;t.raised=bits(z+t.shift);t.z=number(t.raised);
    if(t.shift>0.000001f){writeZ(base,rep,t.raised);t.wrote=true;}
    report(mode,t.shift);
}
}

// The local soldier's own look update and its nested read of the stick.
PPU_FUNC(orig_00173E80){
    using namespace grit;
    connect();
    const u32 self=(u32)ctx.r[3];
    const u32 who=valid(self)?read32(base,self+0x10):0;
    const bool alive=valid(who) && read32(base,who+0x5C4)==1;
    lookContext=&ctx;readLook=false;
    grit_base_00173E80(ctx,base);
    lookContext=nullptr;
    actor=who;
    walking=alive && readLook;
    if(walking){
        const float zoom=number(read32(base,self+0x310));
        scoped=zoom>0.001f && zoom<0.975f;
        lastLook=kz_guest_us();
    }else report(1,0);
    signals(ctx,base,self,who);
}
PPU_FUNC(orig_00081F10){
    using namespace grit;
    if(lookContext==&ctx){readLook=true;joy=(u32)ctx.r[3];}
    else if(lookContext==nullptr)walking=false;
    grit_base_00081F10(ctx,base);
}

// The draw matrix consists of four 16-byte rows at +B0. The fourth row
// starts at +E0 and +E8 is its world Z, in metres. Cameras and hands follow
// this rig. No edits to the actual position of the simulated soldier.
PPU_FUNC(orig_00685D70){
    using namespace grit;
    const u32 rep=(u32)ctx.r[3];
    const u32 who=valid(rep)?read32(base,rep+0x84):0;
    if(ui && frame.wrote && frame.rep==rep && frame.actor==who){
        // The game can reuse the previous matrix if the player stands still.
        // Undo only the exact value we wrote before requesting the next blend.
        if(read32(base,rep+0xE8)==frame.raised)writeZ(base,rep,frame.raw);
        frame.wrote=false;
    }
    grit_base_00685D70(ctx,base);
    if(!ui||!valid(who)||who!=actor||read32(base,rep+0x84)!=who)return;
    update(base,rep,who,kz_guest_us());
}

// Read back the first-person view to estimate stance. Never add a second
// offset here, and never write any camera matrix (other camera types share it).
PPU_FUNC(orig_006977E0){
    using namespace grit;
    const u32 rep=(u32)ctx.r[3];
    grit_base_006977E0(ctx,base);
    if(!ui||!walking||!frame.time||frame.actor!=actor||!valid(rep)||read32(base,rep)!=0xF72DF0)return;
    const u64 now=kz_guest_us();
    if(now-frame.time>180000)return;
    const float rel=number(read32(base,rep+0xE8))-frame.z;
    if(!(rel>0.25f && rel<2.10f))return;
    if(!frame.view||now-frame.view>600000)frame.standing=rel;
    else if(rel>frame.standing)frame.standing+=(rel-frame.standing)*0.08f;
    frame.view=now;frame.eye=rel;
    ui[6]=ui[6]+1;
}
