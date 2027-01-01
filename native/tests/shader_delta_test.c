/* Developer-only test of the actual runtime delta code. Use only inputs from
   official releases and temporary generated files; do not distribute SPIR-V. */
#define _POSIX_C_SOURCE 200809L
#include "../layer.c"
#include <assert.h>
#include <string.h>
static void* read_bin(const char* root,const char* name,const char* kind,size_t* n){
    char path[2048];snprintf(path,sizeof path,"%s/%s-%s.spv",root,name,kind);
    FILE* f=fopen(path,"rb");assert(f);fseek(f,0,SEEK_END);long size=ftell(f);
    assert(size>0 && size%4==0);rewind(f);void* p=malloc((size_t)size);assert(p);
    assert(fread(p,1,size,f)==(size_t)size);fclose(f);*n=(size_t)size;return p;
}
int main(int argc,char** argv){
    const char* names[]={"post","post_hd","newhd","film","newfilm","hdr","gammafilm","gammahdr"};
    assert(COUNT(variants)==COUNT(names));
    for(unsigned i=0;i<COUNT(names);i++){
        size_t a,b;uint32_t* input=read_bin(argc>1?argv[1]:"spv",names[i],"official",&a);
        uint32_t* expected=read_bin(argc>1?argv[1]:"spv",names[i],"patched",&b);
        const Variant* v=variants+i;assert(a==v->count*4 && b==v->target*4);
        uint32_t* out=graphics(input,v);assert(out&&memcmp(out,expected,b)==0);
        release(out);input[5]^=1;assert(graphics(input,v)==NULL);
        printf("%s: exact reconstruction and unknown shader rejection passed\n",names[i]);free(input);free(expected);
    }
    puts("8 shader variants verified");return 0;
}
