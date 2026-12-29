"""Developer tool. Produce deltas from two official Win64 builds and their sources."""
import struct,hashlib,zipfile,sys,difflib
from pathlib import Path
from ctypes import *
import graphics
lib=CDLL("libshaderc.so.1")
P,B,I,U,Z=c_void_p,c_char_p,c_int,c_uint,c_size_t
def call(name,ret,*args):
    f=getattr(lib,"shaderc_"+name)
    f.restype=ret
    f.argtypes=args
    return f
def compile_shader(src,stage=2):
    comp=call("compiler_initialize",P)()
    opts=call("compile_options_initialize",P)()
    call("compile_options_set_target_env",None,P,I,U)(opts,0,(1<<22)|(1<<12))
    call("compile_options_set_optimization_level",None,P,I)(opts,2)
    res=call("compile_into_spv",P,P,B,Z,I,B,B,P)(comp,src,len(src),stage,b'grit.glsl',b'main',opts)
    if call("result_get_compilation_status",I,P)(res):
        raise RuntimeError(call("result_get_error_message",B,P)(res))
    n=call("result_get_length",Z,P)(res)
    raw=string_at(call("result_get_bytes",P,P)(res),n)
    call("result_release",None,P)(res)
    call("compile_options_release",None,P)(opts)
    call("compiler_release",None,P)(comp)
    return raw

def words(blob):
    return struct.unpack('<%dI'%(len(blob)//4),blob)
def fingerprint(data):
    h=14695981039346656037
    for v in data:h=((h^v)*1099511628211)&0xffffffffffffffff
    return h
def ops(w):
    at=5; index=[]
    while at<len(w):
        index.append(at)
        n=w[at]>>16
        assert n>0
        at+=n
    assert at==len(w)
    return index+[len(w)]
def specs(w,n):
    ids,offset={},{}
    for a in ops(w)[:-1]:
        op=w[a]&65535
        if op==71 and w[a+2]==1:ids[w[a+1]]=w[a+3]
        if op==50 and w[a+2] in ids:offset[ids[w[a+2]]]=a+3
    return [offset[i] for i in range(3,3+n)]
def edit(old,new):
    # Align eight-instruction windows. Store a source range per run, and
    # differences against the caller's words. No standalone shader in the package.
    a,b=ops(old),ops(new)
    def keys(ix,w):
        t=[w[i] for i in ix[:-1]]
        return [tuple(t[i:i+8]) for i in range(len(t))]
    m=difflib.SequenceMatcher(None,keys(a,old),keys(b,new),autojunk=False)
    mapping=list(range(len(new)))
    for i,j,n in m.get_matching_blocks():
        if n: mapping[b[j]:b[j+n]]=range(a[i],a[i+n])
    for i,v in enumerate(mapping):
        if v>=len(old):mapping[i]=i%len(old)
    out=[];pos=0
    while pos<len(mapping):
        orig=mapping[pos];end=pos+1
        while end<len(mapping) and mapping[end]==orig+end-pos:end+=1
        out.append((orig<<16)+(end-pos))
        out.extend((new[i]-old[mapping[i]])&0xffffffff for i in range(pos,end))
        pos=end
    return out

def array(name,vals):
    print('static const uint32_t '+name+'[] = {')
    for pos in range(0,len(vals),12):
        print(','.join(str(v)+'u' if v>2147483647 else str(v) for v in vals[pos:pos+12])+',')
    print('};')
def generate(exe,tree,name,start,size,glsl):
    def source(f):
        path=next(s for s in tree.namelist() if s.endswith('/runtime/src/gpu/glsl/'+f))
        return tree.read(path).decode('utf-8-sig')
    s=source(glsl)
    frag=glsl.endswith('.frag')
    if frag:
        if '#include "common.glsl"' in s:
            s=s.replace('#include "common.glsl"',source('common.glsl'))
        src=graphics.finish(s,name=='hdr')
    else:src=graphics.glsl(s,glsl=='post_hd.comp')
    base=words(exe[start:start+size]);mod=words(compile_shader(src.encode(),1 if frag else 2))
    assert base[0]==mod[0]==0x07230203 and (base[ops(base)[-2]]&65535)==56
    print('#define '+name+'_count',len(base))
    print('#define '+name+'_target',len(mod))
    print('#define '+name+'_hash',hex(fingerprint(base))+'ULL')
    print('#define '+name+'_result',hex(fingerprint(mod))+'ULL')
    controls=graphics.FILM if frag else graphics.FX
    pos=specs(mod,len(controls))
    assert [mod[i] for i in pos]==[v[1] for v in controls.values()]
    array(name+'_spec',pos)
    array(name+'_data',edit(base,mod))
    print(name,len(mod)*4,pos,file=sys.stderr)

if __name__=='__main__':
    a,b,c,d=sys.argv[1:]
    old=zipfile.ZipFile(a).read('K2XPC/K2XPC.exe')
    new=zipfile.ZipFile(c).read('K2XPC/K2XPC.exe')
    assert hashlib.sha256(old).hexdigest()=='20907a681be662c325c39458880493a184bc725c0c4103e475ea048f0f07a04f'
    assert hashlib.sha256(new).hexdigest()=='687147d38f4288238fb4464ed3b69045c02ca7c9ab7e1c129f872f7a5e796c4d'
    assert old[0x3595b0:][:62112]==new[0x3a5f10:][:62112]
    with zipfile.ZipFile(b) as tree:
        generate(old,tree,'post',0x3595b0,62112,'post.comp')
        generate(old,tree,'post_hd',0x371c90,25164,'post_hd.comp')
        generate(old,tree,'film',0x36f350,2132,'saturation.frag')
    with zipfile.ZipFile(d) as tree:
        generate(new,tree,'newhd',0x3bf7f0,29040,'post_hd.comp')
        generate(new,tree,'newfilm',0x3bbcc0,2324,'saturation.frag')
        generate(new,tree,'hdr',0x3bc5e0,4368,'hdr.frag')
