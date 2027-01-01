/* K2 Grit Lite. App-local explicit Vulkan layer. Only verified K2XPC
   shader variants and push-constant layouts. No executable edits. */
#define VK_NO_PROTOTYPES
#include <vulkan/vk_layer.h>
#include "data.inc"
#ifdef _WIN32
#define WIN32_LEAN_AND_MEAN
#include <windows.h>
BOOL WINAPI DllMain(HINSTANCE dll,DWORD why,LPVOID opaque){return TRUE;}
static uint64_t micros(void){
    LARGE_INTEGER t,f;
    if(!QueryPerformanceFrequency(&f) || !QueryPerformanceCounter(&t) || f.QuadPart<=0)return 0;
    uint64_t n=t.QuadPart,hz=f.QuadPart;
    return n/hz*1000000ULL+(n%hz)*1000000ULL/hz;
}
static void event(const char *s){
    WCHAR path[1024];
    DWORD n=GetEnvironmentVariableW(L"K2G_STATUS",path,1024), count=0;
    if(!n || n>=1024)return;
    HANDLE h=CreateFileW(path,FILE_APPEND_DATA,FILE_SHARE_READ|FILE_SHARE_WRITE,NULL,OPEN_EXISTING,FILE_ATTRIBUTE_NORMAL,NULL);
    if(h==INVALID_HANDLE_VALUE)return;
    while(s[count])++count;
    WriteFile(h,s,count,&n,NULL);CloseHandle(h);
}
static uint32_t *buffer(size_t n){return HeapAlloc(GetProcessHeap(),0,n);}
static void release(uint32_t *w){HeapFree(GetProcessHeap(),0,w);}
static int option(const char *key,int low,int fallback,int high){
    char buf[12]; DWORD len=GetEnvironmentVariableA(key,buf,sizeof(buf));
    if(!len || len>=sizeof(buf))return fallback;
    const char *p=buf;
#else
#include <stdlib.h>
#include <time.h>
static uint64_t micros(void){
    struct timespec t;
    if(clock_gettime(CLOCK_MONOTONIC,&t))return 0;
    return (uint64_t)t.tv_sec*1000000ULL+t.tv_nsec/1000;
}
#include <stdio.h>
static void event(const char *s){
    const char *path=getenv("K2G_STATUS");if(!path)return;
    FILE *f=fopen(path,"a");if(f){fputs(s,f);fclose(f);}
}
static uint32_t *buffer(size_t n){return malloc(n);}
static void release(uint32_t *w){free(w);}
static int option(const char *key,int low,int fallback,int high){
    const char *p=getenv(key);
    if(!p||!*p)return fallback;
#endif
    int v=0;
    while(*p){if(*p<'0'||*p>'9'||v>999)return fallback;v=10*v+*p++-'0';}
    return v>=low && v<=high ? v : fallback;
}

// Optional, read-only views of the launcher's own per-session controls.
// Event counters occupy the last word of the camera view in 1.5.
#define FOCUS_V1 0x47464401u
#define CAMERA_V1 0x47430102u
#define NORMAL_FOCUS (100u << 8)
#ifdef _WIN32
static const uint32_t *view(const char *key){
    char name[96];
    DWORD n=GetEnvironmentVariableA(key,name,sizeof name);
    if(!n || n>=sizeof name)return NULL;
    HANDLE h=OpenFileMappingA(FILE_MAP_READ,FALSE,name);
    if(!h)return NULL;
    const uint32_t *p=MapViewOfFile(h,FILE_MAP_READ,0,0,32);
    CloseHandle(h);return p;
}
static void unview(const uint32_t *p){if(p)UnmapViewOfFile(p);}
#else
// Portable test harness only.
#include <sys/mman.h>
#include <sys/stat.h>
#include <fcntl.h>
#include <unistd.h>
static const uint32_t *view(const char *key){
    const char *name=getenv(key);
    if(!name||name[0]!='/')return NULL;
    int fd=shm_open(name,O_RDONLY,0);
    if(fd<0)return NULL;
    struct stat st;void *p=MAP_FAILED;
    if(fstat(fd,&st)==0 && st.st_size>=32)p=mmap(NULL,32,PROT_READ,MAP_SHARED,fd,0);
    close(fd);return p==MAP_FAILED?NULL:p;
}
static void unview(const uint32_t *p){if(p)munmap((void*)p,32);}
#endif
static const uint32_t *checked_view(const char *key,uint32_t magic){
    const uint32_t *p=view(key);
    if(p && p[0]!=magic){unview(p);return NULL;}
    return p;
}
static uint64_t fingerprint(const uint32_t *data,size_t size){
    uint64_t h=14695981039346656037ULL;
    for(size_t i=0;i<size;++i)h=(h^data[i])*1099511628211ULL;
    return h;
}
static int eq(const char *a,const char *b){
    if(!a || !b)return 0;
    while(*a && *a==*b){a++;b++;}
    return *a==*b;
}
#define COUNT(x) (sizeof(x)/sizeof(*x))
typedef struct {
    const uint32_t *delta,*slots;
    uint32_t count,target,n;
    uint64_t hash,result;
    int film;
    const char *label;
} Variant;
#define VARIANT(id,f,what) {id##_data,id##_spec,id##_count,id##_target,COUNT(id##_data),id##_hash,id##_result,f,what}
static const Variant variants[]={
    VARIANT(post,0,"standard\n"), VARIANT(post_hd,0,"hd\n"), VARIANT(newhd,0,"hd\n"),
    VARIANT(film,1,"film\n"), VARIANT(newfilm,1,"film\n"), VARIANT(hdr,1,"hdr\n"),
    VARIANT(gammafilm,1,"film\n"), VARIANT(gammahdr,1,"hdr\n")
};
static uint32_t *graphics(const uint32_t *input,const Variant *v){
    const uint32_t *delta=v->delta,*slots=v->slots;
    const uint32_t count=v->count,target=v->target,n=v->n;
    if(fingerprint(input,count)!=v->hash)return NULL;
    uint32_t *out=buffer(target*sizeof(*out));
    if(!out)return NULL;
    uint32_t at=0;
    for(size_t i=0;i<n;){
        uint32_t h=delta[i++],len=h&65535,src=h>>16;
        if(!len || src+len>count || at+len>target || i+len>n)goto invalid;
        while(len--)out[at++]=input[src++]+delta[i++];
    }
    if(at!=target || fingerprint(out,target)!=v->result)goto invalid;
    if(v->film){
        out[slots[0]]=option("K2G_FILM_AMOUNT",0,0,120);
        out[slots[1]]=option("K2G_FILM_SIZE",50,100,300);
        out[slots[2]]=option("K2G_FILM_LIGHT",0,70,100);
        return out;
    }
    out[slots[0]]=option("K2G_LENGTH",25,100,250);
    out[slots[1]]=option("K2G_WEIGHT",0,100,200);
    out[slots[2]]=option("K2G_THRESHOLD",0,0,100);
    out[slots[3]]=option("K2G_GRAIN",0,100,250);
    out[slots[4]]=option("K2G_BLOOM",0,100,200);
    out[slots[5]]=option("K2G_LENS",0,100,200);
    out[slots[6]]=option("K2G_DUST",0,0,100);
    return out;
invalid:
    release(out);event("invalid\n");return NULL;
}

/* K2XPC probes the GPU with a short-lived instance before the rendering one.
   Each dispatch table is kept until its corresponding Vulkan destroy call. */
typedef struct {
    void *key;VkInstance handle;PFN_vkGetInstanceProcAddr next;
    PFN_GetPhysicalDeviceProcAddr phys;
    PFN_vkDestroyInstance destroy;int game;
} Instance;
typedef struct {
    uint64_t seen;
    unsigned tick,prev,demo,remaining,reload,swap,hit,ads,pull,run,hitFade,zoom;
} Optics;
typedef struct {
    void *key;PFN_vkGetDeviceProcAddr next;
    PFN_vkDestroyDevice destroy;PFN_vkCreateShaderModule shader;int game;
    PFN_vkCreatePipelineLayout layout;PFN_vkCmdPushConstants push;PFN_vkQueuePresentKHR present;
    VkPipelineLayout standard,hd,screen;
    unsigned film,rate,angle,compensation,scale,phase;
    uint64_t last,elapsed;
    unsigned history[8],cursor,filled,total,reported;
    const uint32_t *focus,*camera;
    uint32_t initial,optics[4];
    Optics lens;
} Device;
static uint32_t focus_value(const Device *q){
    unsigned v=q->focus?__atomic_load_n(q->focus+1,__ATOMIC_RELAXED):q->initial;
    if((v&255u)>100u || ((v>>8)&255u)>100u || (v>>16)>1u)return NORMAL_FOCUS;
    // The existing camera module signals scoped mode only when its
    // automatic lowering is on. Outside that mode, leave all DoF intact.
    if(v&65536u){
        if(!q->camera || !__atomic_load_n(q->camera+2,__ATOMIC_RELAXED) ||
            __atomic_load_n(q->camera+3,__ATOMIC_RELAXED)!=3u)return NORMAL_FOCUS;
    }
    return v & 65535u;
}
static Instance inst[16];static Device dev[16];
static unsigned char in_use;
static void lock(void){while(__atomic_test_and_set(&in_use,__ATOMIC_ACQUIRE)){}}
static void unlock(void){__atomic_clear(&in_use,__ATOMIC_RELEASE);}
static Instance *get_inst(void *obj){
    if(!obj)return NULL;
    void *key=*(void**)obj;
    Instance *out=NULL;lock();
    for(unsigned i=0;i<COUNT(inst);i++)if(inst[i].key==key){out=inst+i;break;}
    unlock();return out;
}
static Device *get_dev(void *obj){
    if(!obj)return NULL;
    void *key=*(void**)obj;
    Device *out=NULL;lock();
    for(unsigned i=0;i<COUNT(dev);i++)if(dev[i].key==key){out=dev+i;break;}
    unlock();return out;
}
static VKAPI_ATTR VkResult VKAPI_CALL shader_module(VkDevice d,const VkShaderModuleCreateInfo *ci,const VkAllocationCallbacks *a,VkShaderModule *mod){
    Device *q=get_dev(d); if(!q||!q->shader)return VK_ERROR_INITIALIZATION_FAILED;
    if(q->game && ci && ci->pCode)for(unsigned i=0;i<COUNT(variants);i++){
        const Variant *v=variants+i;
        if(ci->codeSize!=4*v->count || (v->film && !q->film))continue;
        uint32_t *words=graphics(ci->pCode,v);
        if(words){
            VkShaderModuleCreateInfo info=*ci;info.pCode=words;info.codeSize=4*v->target;
            VkResult r=q->shader(d,&info,a,mod);release(words);
            if(r==VK_SUCCESS){event(v->label);return r;}
            event("fallback\n");break;
        }
    }
    return q->shader(d,ci,a,mod);
}
/* K2XPC has two compute layouts, both with one set and a single range.
   Add a Q10 exposure multiplier at byte 52 and DoF controls at byte 56. The screen layout has
   room for the phase word without any change to the original range. */
static VKAPI_ATTR VkResult VKAPI_CALL pipeline_layout(VkDevice d,const VkPipelineLayoutCreateInfo *ci,const VkAllocationCallbacks *a,VkPipelineLayout *out){
    Device *q=get_dev(d);if(!q || !q->layout)return VK_ERROR_INITIALIZATION_FAILED;
    if(q->game && ci && ci->pushConstantRangeCount==1 && ci->pPushConstantRanges && !ci->pPushConstantRanges->offset){
        VkPushConstantRange range=*ci->pPushConstantRanges;
        if(ci->setLayoutCount==1 && range.stageFlags==VK_SHADER_STAGE_COMPUTE_BIT && (range.size==48 || range.size==52)){
            int hd=range.size==48;
            VkPipelineLayoutCreateInfo copy=*ci;
            range.size=72;copy.pPushConstantRanges=&range;
            VkResult r=q->layout(d,&copy,a,out);
            if(r==VK_SUCCESS){if(hd)q->hd=*out;else q->standard=*out;}
            return r;
        }
        if(q->film && ci->setLayoutCount==3 && range.stageFlags==VK_SHADER_STAGE_FRAGMENT_BIT && range.size==64){
            VkResult r=q->layout(d,ci,a,out);
            if(r==VK_SUCCESS)q->screen=*out;
            return r;
        }
    }
    return q->layout(d,ci,a,out);
}
static VKAPI_ATTR void VKAPI_CALL push_constants(VkCommandBuffer cb,VkPipelineLayout pl,VkShaderStageFlags stages,uint32_t offset,uint32_t size,const void *data){
    Device *q=get_dev(cb);if(!q||!q->push)return;
    if(q->game && !offset && data){
        if(stages==VK_SHADER_STAGE_COMPUTE_BIT && ((size==52 && pl==q->standard)||(size==48 && pl==q->hd))){
            uint32_t args[18];args[12]=0;
            for(unsigned i=0;i<size/4;i++)args[i]=((const uint32_t*)data)[i];
            args[13]=__atomic_load_n(&q->scale,__ATOMIC_RELAXED);
            args[14]=focus_value(q);
            for(int i=0;i<3;i++)args[15+i]=__atomic_load_n(q->optics+i,__ATOMIC_ACQUIRE);
            if(size==52 && (args[15]&3u)==2u)args[15]--; // no velocity in the split pass
            q->push(cb,pl,stages,0,72,args);return;
        }
        if(q->film && stages==VK_SHADER_STAGE_FRAGMENT_BIT && pl==q->screen && (size==32 || size==48)){
            const uint32_t *args=data;
            if(args[2]>0 && args[2]<=32768 && args[3]>0 && args[3]<=32768){
                uint32_t phase[2]={__atomic_load_n(&q->phase,__ATOMIC_RELAXED),__atomic_load_n(q->optics+3,__ATOMIC_RELAXED)};
                q->push(cb,pl,stages,48,8,phase);
            }
        }
    }
    q->push(cb,pl,stages,offset,size,data);
}
/* K2XPC presents on one queue thread. Ignore pauses. Smooth over recent
   intervals, not reciprocal frame times. Angle is referenced to 60 FPS. */
static unsigned exposure(const Device *q){
    unsigned ratio=1024;
    if(q->filled>=3 && q->total){
        ratio=(unsigned)((1024000000ULL*q->filled+30ULL*q->total)/(60ULL*q->total));
        if(ratio<256)ratio=256;
        if(ratio>4096)ratio=4096;
    }
    unsigned mixed=1024*(100-q->compensation)+ratio*q->compensation;
    return (mixed*q->angle+9000)/18000;
}
static void advance(Device *q,uint64_t now){
    uint64_t dt=now-q->last;
    if(!q->last || dt>100000 || !dt){
        q->filled=q->cursor=q->total=0;
    }else{
        q->elapsed+=dt;
        if(q->filled==COUNT(q->history))q->total-=q->history[q->cursor];
        else q->filled++;
        q->history[q->cursor]=(unsigned)dt;
        q->cursor=(q->cursor+1)%COUNT(q->history);
        q->total+=(unsigned)dt;
    }
    q->last=now;
    __atomic_store_n(&q->scale,exposure(q),__ATOMIC_RELAXED);
    __atomic_store_n(&q->phase,(uint32_t)(q->elapsed*q->rate/1000000ULL),__ATOMIC_RELAXED);
}
static unsigned fade(unsigned v,unsigned on,unsigned dt,unsigned up,unsigned down){
    unsigned t=on?up:down,step=t?(dt*1000u+t-1)/t:1000u;
    return on?(v+step>1000u?1000u:v+step):(step>v?0u:v-step);
}
static unsigned after(unsigned t,unsigned dt){return t>dt?t-dt:0;}
static unsigned ease(unsigned x){return ((x*x/1000)*(3000-2*x)+500)/1000;}
static void animate(Device *q,uint64_t now){
    Optics *l=&q->lens;
    unsigned dt=(!q->last||now<=q->last||now-q->last>300000)?16u:(unsigned)((now-q->last+500)/1000);
    if(!dt)dt=1;
    unsigned opts=q->focus?__atomic_load_n(q->focus+2,__ATOMIC_ACQUIRE):0;
    unsigned opt=0,ads=0,act=0,zoom=0;
    if(opts&1){
        unsigned r=__atomic_load_n(q->focus+3,__ATOMIC_RELAXED),s=__atomic_load_n(q->focus+4,__ATOMIC_RELAXED);
        unsigned t=__atomic_load_n(q->focus+5,__ATOMIC_RELAXED),b=__atomic_load_n(q->focus+6,__ATOMIC_RELAXED);
        unsigned demo=__atomic_load_n(q->focus+7,__ATOMIC_RELAXED);
        unsigned tick=q->camera?__atomic_load_n(q->camera+5,__ATOMIC_RELAXED):0;
        unsigned state=q->camera?__atomic_load_n(q->camera+7,__ATOMIC_RELAXED):0;
        if(l->tick!=tick){l->seen=now;l->tick=tick;}
        if(!tick||now-l->seen>400000)state=0;
        if(demo!=l->demo){l->demo=demo;l->remaining=5000;}
        unsigned preview=l->remaining?demo&255:0;
        l->remaining=after(l->remaining,dt);
        if(preview==7){l->remaining=0;preview=0;}
        l->reload=after(l->reload,dt);l->swap=after(l->swap,dt);l->hit=after(l->hit,dt);
        if((state&l->prev&1u)!=0){
            unsigned changes=state^l->prev;
            if(changes&0x7f00)l->reload=t>>20;
            if(state&0x8000)l->reload=0;
            if(changes&0xff0000u){l->swap=b>>18;l->reload=0;}
            if(changes&0xff000000u)l->hit=115;
        }else l->reload=l->swap=l->hit=0;
        l->prev=state;
        if(!(opts&4))l->reload=0;
        if(!(opts&8))l->swap=0;
        if(!(opts&32))l->hit=0;
        unsigned up=opts&1024?t&1023:0,down=opts&1024?(t>>10)&1023:0;
        unsigned aim=opts&1024?b&1023:0;
        unsigned scope=(state&2)||preview==1;
        unsigned pulling=l->reload||l->swap||(preview==2&&(opts&4))||(preview==3&&(opts&8));
        l->ads=opts&2?fade(l->ads,scope&&!pulling,dt,aim,aim):0;
        l->pull=opts&12?fade(l->pull,pulling,dt,up,down):0;
        l->run=opts&16?fade(l->run,((state&4)||preview==4)&&!scope&&!pulling,dt,up,down):0;
        l->hitFade=opts&32?fade(l->hitFade,l->hit||preview==5,dt,opts&1024?45:0,opts&1024?380:0):0;
        l->zoom=opts&64?fade(l->zoom,scope||pulling,dt,scope?aim:up,down):0;
        zoom=ease(l->zoom)*((b>>10)&255)/1000;
        unsigned blend=(ease(l->ads)*100+500)/1000;
        unsigned pull=(ease(l->pull)*100+500)/1000;
        unsigned run=ease(l->run)*((s>>8)&255)/1000;
        unsigned hit=ease(l->hitFade)*((s>>16)&255)/1000;
        unsigned order=(opts>>8)&3;
        if(blend||pull||run||hit||preview==6){
            opt=order|(preview==6?4u:0u)|(opts&2048?8u:0u)|((s>>24)<<8)|(blend<<16)|((r>>18)<<24)|16u;
            ads=r&0x3ffffu;
            act=pull|((s&255)<<8)|(run<<16)|(hit<<24);
        }else opt=order;
    }else *l=(Optics){0};
    __atomic_store_n(q->optics+1,ads,__ATOMIC_RELAXED);
    __atomic_store_n(q->optics+2,act,__ATOMIC_RELAXED);
    __atomic_store_n(q->optics+3,zoom,__ATOMIC_RELAXED);
    __atomic_store_n(q->optics,opt,__ATOMIC_RELEASE);
}
static VKAPI_ATTR VkResult VKAPI_CALL present_frame(VkQueue queue,const VkPresentInfoKHR *info){
    Device *q=get_dev(queue);
    if(!q||!q->present)return VK_ERROR_EXTENSION_NOT_PRESENT;
    if(q->game){
        uint64_t now=micros();animate(q,now);advance(q,now);
        if(q->compensation && !q->reported && q->filled==8){q->reported=1;event("clock\n");}
    }
    return q->present(queue,info);
}
static VKAPI_ATTR VkResult VKAPI_CALL create_instance(const VkInstanceCreateInfo *ci,const VkAllocationCallbacks *a,VkInstance *out){
    VkLayerInstanceCreateInfo *chain=(VkLayerInstanceCreateInfo*)ci->pNext;
    while(chain && !(chain->sType==VK_STRUCTURE_TYPE_LOADER_INSTANCE_CREATE_INFO && chain->function==VK_LAYER_LINK_INFO))
        chain=(VkLayerInstanceCreateInfo*)chain->pNext;
    if(!chain||!chain->u.pLayerInfo)return VK_ERROR_INITIALIZATION_FAILED;
    VkLayerInstanceLink *link=chain->u.pLayerInfo;
    PFN_vkGetInstanceProcAddr next=link->pfnNextGetInstanceProcAddr;
    PFN_GetPhysicalDeviceProcAddr phys=link->pfnNextGetPhysicalDeviceProcAddr;
    PFN_vkCreateInstance fn=(PFN_vkCreateInstance)next(VK_NULL_HANDLE,"vkCreateInstance");
    if(!fn)return VK_ERROR_INITIALIZATION_FAILED;
    chain->u.pLayerInfo=link->pNext;
    VkResult r=fn(ci,a,out);if(r!=VK_SUCCESS)return r;
    int game=ci->pApplicationInfo && eq(ci->pApplicationInfo->pApplicationName,"kz2");
    PFN_vkDestroyInstance destroy=(PFN_vkDestroyInstance)next(*out,"vkDestroyInstance");
    lock();
    for(unsigned i=0;i<COUNT(inst);++i)if(!inst[i].key){
        inst[i]=(Instance){*(void**)*out,*out,next,phys,destroy,game};
        unlock();if(game)event("instance\n");return r;
    }
    unlock();destroy(*out,a);return VK_ERROR_TOO_MANY_OBJECTS;
}
static VKAPI_ATTR void VKAPI_CALL destroy_instance(VkInstance h,const VkAllocationCallbacks *a){
    Instance *q=get_inst(h);if(!q)return;
    PFN_vkDestroyInstance destroy=q->destroy;
    lock();q->key=NULL;unlock();destroy(h,a);
}
static VKAPI_ATTR VkResult VKAPI_CALL create_device(VkPhysicalDevice p,const VkDeviceCreateInfo *ci,const VkAllocationCallbacks *a,VkDevice *out){
    Instance *q=get_inst(p);
    VkLayerDeviceCreateInfo *chain=(VkLayerDeviceCreateInfo*)ci->pNext;
    while(chain && !(chain->sType==VK_STRUCTURE_TYPE_LOADER_DEVICE_CREATE_INFO && chain->function==VK_LAYER_LINK_INFO))
        chain=(VkLayerDeviceCreateInfo*)chain->pNext;
    if(!q||!chain||!chain->u.pLayerInfo)return VK_ERROR_INITIALIZATION_FAILED;
    VkLayerDeviceLink *link=chain->u.pLayerInfo;
    PFN_vkGetDeviceProcAddr next=link->pfnNextGetDeviceProcAddr;
    PFN_vkCreateDevice fn=(PFN_vkCreateDevice)link->pfnNextGetInstanceProcAddr(q->handle,"vkCreateDevice");
    if(!fn)return VK_ERROR_INITIALIZATION_FAILED;
    chain->u.pLayerInfo=link->pNext;
    VkResult r=fn(p,ci,a,out);if(r!=VK_SUCCESS)return r;
    PFN_vkDestroyDevice destroy=(PFN_vkDestroyDevice)next(*out,"vkDestroyDevice");
    PFN_vkCreateShaderModule shader=(PFN_vkCreateShaderModule)next(*out,"vkCreateShaderModule");
    PFN_vkCreatePipelineLayout layout=(PFN_vkCreatePipelineLayout)next(*out,"vkCreatePipelineLayout");
    PFN_vkCmdPushConstants push=(PFN_vkCmdPushConstants)next(*out,"vkCmdPushConstants");
    PFN_vkQueuePresentKHR present=(PFN_vkQueuePresentKHR)next(*out,"vkQueuePresentKHR");
    unsigned film=option("K2G_FILM_AMOUNT",0,0,120),rate=option("K2G_FILM_RATE",0,24,120);
    unsigned angle=option("K2G_ANGLE",45,180,360),comp=option("K2G_COMPENSATION",0,0,100);
    const uint32_t *focus=q->game?checked_view("K2G_FOCUS",FOCUS_V1):NULL;
    const uint32_t *camera=q->game?checked_view("K2G_CAMERA",CAMERA_V1):NULL;
    uint32_t initial=option("K2G_DOF_EDGE",0,0,100) | (option("K2G_DOF_MIX",0,100,100)<<8)
                     | (option("K2G_DOF_AIM",0,0,1)<<16);
    lock();
    for(unsigned i=0;i<COUNT(dev);++i)if(!dev[i].key){
        Device *t=dev+i;
        t->key=*(void**)*out;t->next=next;t->destroy=destroy;t->shader=shader;t->game=q->game;
        t->layout=layout;t->push=push;t->present=present;
        t->standard=t->hd=t->screen=VK_NULL_HANDLE;
        t->film=film||(option("K2G_OPTICS",0,0,1)&&option("K2G_BREATH",0,0,1));t->rate=rate;t->angle=angle;t->compensation=comp;
        t->filled=t->total=t->cursor=t->reported=t->phase=0;t->last=t->elapsed=0;
        t->scale=exposure(t);t->focus=focus;t->camera=camera;t->initial=initial;
        t->lens=(Optics){0};
        for(int j=0;j<4;j++)t->optics[j]=0;
        animate(t,micros());
        unlock();if(q->game)event("device\n");
        if(focus)event("focus\n");
        if(camera)event("aim\n");
        return r;
    }
    unlock();unview(focus);unview(camera);destroy(*out,a);return VK_ERROR_TOO_MANY_OBJECTS;
}
static VKAPI_ATTR void VKAPI_CALL destroy_device(VkDevice h,const VkAllocationCallbacks *a){
    Device *q=get_dev(h);if(!q)return;
    PFN_vkDestroyDevice destroy=q->destroy;
    unview(q->focus);unview(q->camera);
    lock();q->key=NULL;unlock();destroy(h,a);
}
#define MATCH(cmd,fn) if(eq(name,"vk" #cmd))return (PFN_vkVoidFunction)fn
static PFN_vkVoidFunction VKAPI_CALL gdpa(VkDevice h,const char *name){
    MATCH(GetDeviceProcAddr,gdpa);
    MATCH(CreateShaderModule,shader_module);
    MATCH(CreatePipelineLayout,pipeline_layout);
    MATCH(CmdPushConstants,push_constants);
    MATCH(DestroyDevice,destroy_device);
    Device *q=get_dev(h);if(q&&q->present){MATCH(QueuePresentKHR,present_frame);}
    return q?q->next(h,name):NULL;
}
static PFN_vkVoidFunction VKAPI_CALL gipa(VkInstance h,const char *name){
    MATCH(GetInstanceProcAddr,gipa);
    MATCH(GetDeviceProcAddr,gdpa);
    MATCH(CreateInstance,create_instance);
    MATCH(DestroyInstance,destroy_instance);
    MATCH(CreateDevice,create_device);
    MATCH(DestroyDevice,destroy_device);
    MATCH(CreateShaderModule,shader_module);
    MATCH(CreatePipelineLayout,pipeline_layout);
    MATCH(CmdPushConstants,push_constants);
    Instance *q=get_inst(h);if(q&&eq(name,"vkQueuePresentKHR")&&q->next(h,name))return (PFN_vkVoidFunction)present_frame;
    return q?q->next(h,name):NULL;
}
static PFN_vkVoidFunction VKAPI_CALL gppa(VkInstance h,const char *name){
    Instance *q=get_inst(h);return q&&q->phys?q->phys(h,name):NULL;
}
#ifdef _WIN32
__declspec(dllexport)
#endif
VKAPI_ATTR VkResult VKAPI_CALL vkNegotiateLoaderLayerInterfaceVersion(VkNegotiateLayerInterface *v){
    if(!v||v->loaderLayerInterfaceVersion<2)return VK_ERROR_INITIALIZATION_FAILED;
    v->loaderLayerInterfaceVersion=2;
    v->pfnGetInstanceProcAddr=gipa;v->pfnGetDeviceProcAddr=gdpa;
    v->pfnGetPhysicalDeviceProcAddr=gppa;return VK_SUCCESS;
}
