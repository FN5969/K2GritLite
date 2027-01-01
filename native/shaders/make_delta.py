"""Developer tool. Produce verified deltas from official Win64 builds and sources."""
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
        src=graphics.finish(s,glsl=='hdr.frag')
    else:src=graphics.glsl(s,glsl=='post_hd.comp')
    base=words(exe[start:start+size]);mod=words(compile_shader(src.encode(),1 if frag else 2))
    # A regression guard: the new display variant must retain upstream gamma
    # and signed-alpha behavior, including the HDR page path.
    if name=='gammafilm':
        assert 'if (abs(color.w) != 1.0) c = pow(c, vec3(abs(color.w)))' in src
        assert 'color.w < 0.0 ? t.a : 1.0' in src
    if name=='gammahdr':
        assert 'if (src.w != 1.0) c = pow(c, vec3(src.w))' in src
        assert 'if (src.z != 1.0) c = kFilm(c,size.y)' in src
    # Optional test-only module dumps: never distribute original or modified modules.
    import os
    dump=os.environ.get('K2GRIT_TEST_SPV')
    if dump:
        target=Path(dump);target.mkdir(parents=True,exist_ok=True)
        (target/(name+'-official.spv')).write_bytes(exe[start:start+size])
        (target/(name+'-patched.spv')).write_bytes(struct.pack('<%dI'%len(mod),*mod))
        (target/(name+'-patched.glsl')).write_text(src)
    assert base[0]==mod[0]==0x07230203 and (base[ops(base)[-2]]&65535)==56
    print('#define '+name+'_count',len(base))
    print('#define '+name+'_target',len(mod))
    print('#define '+name+'_hash',hex(fingerprint(base))+'ULL')
    print('#define '+name+'_result',hex(fingerprint(mod))+'ULL')
    controls=graphics.FILM if frag else graphics.FX
    pos=specs(mod,len(controls))
    assert [mod[i] for i in pos]==[v[1] for v in controls.values()]
    array(name+'_spec',pos)
    delta=edit(base,mod)
    # Verify the exact runtime reconstruction, independently of the compiler.
    recovered=[]; i=0
    while i<len(delta):
        header=delta[i];offset,count=header>>16,header&65535;i+=1
        assert count and offset+count<=len(base) and i+count<=len(delta)
        recovered.extend((base[offset+j]+delta[i+j])&0xffffffff for j in range(count));i+=count
    assert tuple(recovered)==mod
    array(name+'_data',delta)
    print(name,len(mod)*4,pos,file=sys.stderr)

if __name__=='__main__':
    a,b,c,d,e,f=sys.argv[1:]
    # Synthetic fullscreen triangle, test-only. No game assets.
    import os
    dump=os.environ.get('K2GRIT_TEST_SPV')
    if dump:
        target=Path(dump);target.mkdir(parents=True,exist_ok=True)
        vert=b'#version 450\nvoid main(){vec2 p=vec2((gl_VertexIndex<<1)&2,gl_VertexIndex&2);gl_Position=vec4(p*2.-1.,0.,1.);}'
        (target/'test.vert.spv').write_bytes(compile_shader(vert,0))
    old=zipfile.ZipFile(a).read('K2XPC/K2XPC.exe')
    new=zipfile.ZipFile(c).read('K2XPC/K2XPC.exe')
    assert hashlib.sha256(old).hexdigest()=='20907a681be662c325c39458880493a184bc725c0c4103e475ea048f0f07a04f'
    assert hashlib.sha256(new).hexdigest()=='687147d38f4288238fb4464ed3b69045c02ca7c9ab7e1c129f872f7a5e796c4d'
    gamma=zipfile.ZipFile(e).read('K2XPC/K2XPC.exe')
    assert hashlib.sha256(gamma).hexdigest()=='a4bba02aa92494262244e250d40b4531f79ad9a002aab0a9a877b08abe01d375'
    assert old[0x3595b0:][:62112]==new[0x3a5f10:][:62112]
    assert gamma.count(new[0x3a5f10:][:62112])==1
    assert gamma.count(new[0x3bf7f0:][:29040])==1
    assert fingerprint(words(gamma[0x7300c0:][:2500]))==0xee20a108bafcd9ec
    assert fingerprint(words(gamma[0x730a90:][:4560]))==0xac79c1e0055382e8
    with zipfile.ZipFile(b) as tree:
        generate(old,tree,'post',0x3595b0,62112,'post.comp')
        generate(old,tree,'post_hd',0x371c90,25164,'post_hd.comp')
        generate(old,tree,'film',0x36f350,2132,'saturation.frag')
    with zipfile.ZipFile(d) as tree:
        generate(new,tree,'newhd',0x3bf7f0,29040,'post_hd.comp')
        generate(new,tree,'newfilm',0x3bbcc0,2324,'saturation.frag')
        generate(new,tree,'hdr',0x3bc5e0,4368,'hdr.frag')

    with zipfile.ZipFile(f) as tree:
        generate(gamma,tree,'gammafilm',0x7300c0,2500,'saturation.frag')
        generate(gamma,tree,'gammahdr',0x730a90,4560,'hdr.frag')
