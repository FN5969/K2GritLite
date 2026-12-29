from pathlib import Path
import json
CONTROLS=json.loads((Path(__file__).resolve().parents[2]/"schema.json").read_text())["controls"]
FX={k:CONTROLS[k] for k in ("length","weight","threshold","grain","bloom","lens","dust")}
FILM={k:CONTROLS[k] for k in ("film_amount","film_size","film_light")}

def once(s,old,new):
    if s.count(old)!=1:
        raise ValueError('Unsupported K2XPC sources. Expected exactly one match for '+old[:58])
    return s.replace(old,new,1)

GLSL = r"""
float k2gLength() {
    return float(K2G_LENGTH)*0.01 * (kScale==0u ? 1.0 : float(kScale)/1024.0);
}
float k2gNoise(vec2 p) {
    vec3 n = fract(vec3(p.x, p.y, p.x) * vec3(0.1031, 0.1137, 0.1379));
    n += dot(n, n.yzx + 31.7);
    return fract((n.x+n.y)*n.z);
}
float k2gSpecks(vec2 grid) {
    vec2 cell = floor(grid);
    vec2 delta = fract(grid)-0.5 - 0.56*(vec2(k2gNoise(cell+9.1),k2gNoise(cell+18.0))-0.5);
    float rad = 0.065+0.15*k2gNoise(cell+67.6);
    float spot = max(0.0,1.0-dot(delta,delta)/(rad*rad));
    return spot*spot*smoothstep(0.53,0.96,k2gNoise(cell));
}
// Modulate light only. Shadows do not receive a flat overlay.
float k2gLight(ivec2 p,ivec2 dims) {
    if (K2G_BLOOM == 0) return 0.0; // shaders-only mode
    float base = float(K2G_BLOOM)*0.01;
    if (K2G_DUST == 0) return base;
    vec2 uv = (vec2(p)+0.5)/vec2(dims);
    vec2 grid = uv*vec2(48.0,27.0);
    float dust = k2gSpecks(grid) + 0.53*k2gSpecks(grid*0.52+0.37);
    return base*(1.0+float(K2G_DUST)*0.013*dust);
}
float k2gAlpha(float v) {
    float protect = K2G_THRESHOLD == 0 ? 1.0 : smoothstep(0.0, float(K2G_THRESHOLD)*1.6,v);
    return clamp(floor(0.5+v*float(K2G_WEIGHT)*0.01*protect),0.0,255.0);
}
"""
def glsl(s,hd):
    if 'K2Grit' in s or 'K2G_LENGTH' in s:
        raise ValueError('Use unmodified K2XPC sources.')
    field='float rx, ry;' if hd else 'int kind, param, wide;'
    s=once(s,field,field+' layout(offset=52) uint kScale; uint kFocus; uint kOpt; uint kAds; uint kAct;')
    spec=''.join('layout(constant_id = %d) const int K2G_%s = %d;\n'%(i,k.upper(),v[1]) for i,(k,v) in enumerate(FX.items(),3))
    s=once(s,'void main() {',spec+GLSL+'\nvoid main() {')
    if not hd:
        m='ivec2 d = ivec2(v.yz) - 128;'
        s=once(s,m,m+'\n    d = ivec2(round(vec2(d) * k2gLength())); v.x = uint(k2gAlpha(float(v.x)));')
        m='if ((kind & 1) != 0) r.x = 0u;'
        s=once(s,m,'''r.x = uint(min(255.0, floor(float(r.x) * (float(K2G_GRAIN)*0.01) + 0.5)));
    '''+m)
        m='* clamp(1.0 - d * d, 0.0, 1.0)).yzw);'
        s=once(s,m,m+' r.yzw = min(uvec3(255), uvec3(floor(vec3(r.yzw)*(float(K2G_LENS)*0.01)+0.5)));')
        m='vec3 c; for (int n = 0; n < 3; n++) c[n] = min(mul(float(i[n + 1]), k), 1.0);'
        s=once(s,m,'k *= k2gLight(p, ivec2(w,h)); '+m)
    else:
        m='vec2 reach = (v.yz - 128.0) * vec2(a, b);'
        s=once(s,m,m+' reach *= k2gLength(); v.x = k2gAlpha(v.x);')
        m='(flags & 1) != 0 ? 0.0 : g)'
        s=once(s,m,'(flags & 1) != 0 ? 0.0 : min(255.0, g * (float(K2G_GRAIN)*0.01)))')
        m='* clamp(1.0 - d2 * d2, 0.0, 1.0)'
        s=once(s,m,m+' * (float(K2G_LENS)*0.01)')
        m='min(floor(s.rgb + 0.01) * a, vec3(1.0))'
        s=once(s,m,'min(floor(s.rgb + 0.01) * a * k2gLight(p, ivec2(w,h)), vec3(1.0))')
    return optics(focus(s,hd),hd)

# Grain is applied in display space, with one seed per film exposure.
FINISH = r"""
float kHash(uvec2 p) {
    uint h = p.x * 1597334677u + p.y * 3812015801u + kPhase * 2798796415u;
    h ^= h >> 16; h *= 0x7feb352du; h ^= h >> 15; h *= 0x846ca68bu; h ^= h >> 16;
    return float(h >> 8) * (1.0 / 16777216.0) - 0.5;
}
vec3 kFilm(vec3 c, int height) {
    float pitch = max(0.8, float(height)*float(K2G_FILM_SIZE)/72000.0);
    vec2 g = gl_FragCoord.xy / pitch + vec2(0.5);
    uvec2 p = uvec2(g);
    vec2 a = smoothstep(vec2(0.0), vec2(1.0), fract(g));
    float coarse = mix(mix(kHash(p), kHash(p+uvec2(1,0)), a.x),
                       mix(kHash(p+uvec2(0,1)), kHash(p+uvec2(1,1)), a.x), a.y);
    float fine = kHash(uvec2(gl_FragCoord.xy) + uvec2(15371, 9437));
    float y = clamp(dot(c, vec3(.2126,.7152,.0722)),0.0,1.0);
    float response = mix(1.0, .18 + 3.28*y*(1.0-y), float(K2G_FILM_LIGHT)*.01);
    float n = (coarse + .28*fine)*response*float(K2G_FILM_AMOUNT)*.00235;
    return clamp(c + n, 0.0, 1.0);
}
"""
def finish(s,hdr):
    spec=''.join('layout(constant_id = %d) const int K2G_%s = %d;\n'%(i,k.upper(),v[1]) for i,(k,v) in enumerate(FILM.items(),3))
    last='vec4 light;' if hdr else 'vec4 color;'
    s=once(s,last,last+' layout(offset=48) uint kPhase; uint kZoom;')
    s=once(s,'void main() {',spec+FINISH+'\nvoid main() {')
    if hdr:
        m='(gl_FragCoord.xy - vec2(at)) / vec2(size) * src.xy'
        s=once(s,m,'((kZoom==0u || src.z==1.0)?'+m+':(0.5+((gl_FragCoord.xy-vec2(at))/vec2(size)-0.5)/(1.0+float(kZoom)*.0001))*src.xy)')
        s=once(s,'if (src.z != 1.0)', 'if (src.z != 1.0 && abs(src.z-1.01)>0.0001)')
        # A precomposited HDR page has already received grain in the SDR pass.
        s=once(s,'o = vec4(pq(', 'if (src.z != 1.0) c = kFilm(c,size.y);\n  o = vec4(pq(')
    else:
        m='(gl_FragCoord.xy - vec2(aa)) / vec2(flags, bit) * color.xy;'
        s=once(s,m,m+' if(kZoom!=0u)at=.5*color.xy+(at-.5*color.xy)/(1.+float(kZoom)*.0001);')
        s=once(s,'(c - y) * color.z','(c - y) * (abs(color.z-1.01)<0.0001 ? 1.0 : color.z)')
        assert s.rstrip().endswith('}')
        s=s.rstrip()[:-1]+'o.rgb = kFilm(o.rgb,bit);\n}\n'
    return s

# kFocus is a per-dispatch control, low byte = edge protection, next byte = DoF mix.
# No history or global-coordinate mask. The source is not a segmentation map.
FOCUS = r"""
float k2gFocusMix(ivec2 p, float fz, vec2 stepSize) {
    float strength = float((kFocus >> 8u) & 255u) * 0.01;
    float guard = float(kFocus & 255u) * 0.01;
    if (guard == 0.0 || strength == 0.0) return strength;
    // The mask is already downsampled and filtered. Use a minimum footprint
    // of two console pixels so shallow transitions are also detected.
    vec2 d = stepSize * clamp(2.8 * fz / 128.0, 2.0, 5.5);
    ivec2 off = max(ivec2(1),ivec2(floor(d+0.5)));
    vec2 mid = k2gFocusSample(p);
    vec2 lo = mid, hi = mid;
    for (int j=0; j<4; ++j) {
        ivec2 dir = j==0 ? ivec2(1,0) : j==1 ? ivec2(-1,0) :
                    j==2 ? ivec2(0,1) : ivec2(0,-1);
        vec2 v = k2gFocusSample(clamp(p + dir*off,ivec2(0),ivec2(w-1,h-1)));
        lo=min(lo,v); hi=max(hi,v);
    }
    vec2 span = hi-lo;
    float silhouette = smoothstep(0.032, 0.205, span.y);
    float contrast = smoothstep(0.050, 0.245, span.x);
    // Flat-focus detail retains most of its defocus. Even on the bright
    // side of the silhouette, restore the previous premultiplied layer.
    float edge = max(silhouette * (0.62+0.38*contrast), contrast * (0.55+0.45*silhouette));
    return strength * (1.0 - guard*edge);
}
"""
SAMPLE_BUFFER = r"""
vec2 k2gFocusSample(ivec2 v) {
    int loc = v.y*ss+v.x;
    vec3 rgb = vec3(bytes(m[src + loc]).yzw) / 255.0;
    return vec2(dot(rgb,vec3(0.299,0.587,0.114)),float(m[param + loc] >> 24)/255.0);
}
"""
SAMPLE_IMAGE = r"""
vec2 k2gFocusSample(ivec2 v) {
    vec2 uv0 = (vec2(v)+0.5)/vec2(w,h);
    vec3 rgb = texel(A,v).rgb;
    return vec2(dot(rgb,vec3(0.299,0.587,0.114)),textureLod(C,uv0,0.0).a);
}
"""
def focus(s,hd):
    s=once(s,'void main() {',(SAMPLE_IMAGE if hd else SAMPLE_BUFFER)+FOCUS+'\nvoid main() {')
    if hd:
        s=once(s,'if ((flags & 2) != 0) { // up to 37', 'if ((flags & 2) != 0 && (kFocus & 0xff00u) != 0u) { // up to 37')
        # Both large-disc and full resolution branches end in the same blend.
        m='o = floor(min(o * (1.0 - t) + vec4(min(s.rgb'
        s=once(s,m,'t *= k2gFocusMix(p,fz,vec2(rx,ry)*(c*128.0));\n        '+m)
    else:
        begin=s.index('} else if (OP == DOF)')
        end=s.index('} else if (OP == FAR_SOURCE)',begin)
        part=s[begin:end]
        m='if (fz == 0) { m[o] = word(was); return; }'
        part=once(part,m,'''if (fz == 0 || (kFocus & 0xff00u) == 0u) { m[o] = word(was); return; }
    float kMix = k2gFocusMix(p,float(fz),ROUND*float(S));''')
        # The scale>1 fallback has two separate early stores, both using t.
        m='t = min(float(fz) * (1.00392163 / 256.0) * 16.0, 1.0)'
        assert part.count(m)==2
        part=part.replace(m,m+' * kMix')
        s=s[:begin]+part+s[end:]
    return s

# These channels travel with the defocus amount. Only alpha has a meaning
# to the game. Keep the centre sample across both of its smoothing passes.
OPTICS = r"""
float kNear(float z) {
    float threshold=exp2((float((kOpt>>8)&255u)-50.0)*.14-9.0);
    float v=1.0-smoothstep(threshold*.88,threshold*1.12,z);
    return (kOpt&8u)!=0u?1.0-v:v;
}
ivec2 kLimit(vec2 p){return clamp(ivec2(floor(p+.5)),ivec2(0),ivec2(w-1,h-1));}
float kFront(vec4 mask){
    return smoothstep(.22,.78,mask.r/max(.001,mask.r+mask.g));
}
float kAmount(uint word0,int shift){return float((word0>>shift)&255u)*.01;}
vec2 kDefocus(ivec2 p,vec4 mask) {
    float fore=kFront(mask),aim=kAmount(kOpt,16),pull=kAmount(kAct,0);
    float f=mask.a;
    float radius=6.0*f*mix(1.0,float(kAds&511u)*.01,aim)
        *mix(1.0,float((kAds>>9)&511u)*.01,aim*fore);
    float opacity=min(16.0*f,1.0)*mix(1.0,kAmount(kOpt,24),aim);
    float bg=kAmount(kAct,8);
    float edge=smoothstep(.35,1.1,length(2.0*(vec2(p)+.5)/vec2(w,h)-1.0));
    float peripheral=kAmount(kAct,16)*edge;
    float shock=kAmount(kAct,24);
    radius=mix(radius,9.0*bg*(1.0-fore),pull);
    opacity=mix(opacity,min(1.0,bg*3.0)*(1.0-fore),pull);
    radius=max(radius,max(6.0*peripheral,7.0*shock));
    opacity=max(opacity,min(1.0,2.0*max(peripheral,shock)));
    return vec2(min(radius,18.0),opacity*smoothstep(.0,.45,radius));
}
vec4 kComposite(ivec2 p,vec4 motion,vec2 scale,vec2 velocity) {
    vec4 mask=kMask(p);
    float fore=kFront(mask);
    if((kOpt&4u)!=0u)return vec4(vec3(fore),1.0);
    vec2 k=kDefocus(p,mask);
    float amt=k.y*k2gFocusMix(p,mask.a*255.,scale);
    if(amt<.001)return motion;
    bool combine=(kOpt&3u)==2u && motion.a>.003 && dot(velocity,velocity)>.25;
    // A disc of confusion. Weight the same side of the depth transition.
    // In HD distribute samples along the motion segment as well, using
    // the local radius at each point instead of fetching a previous frame.
    vec3 sum=vec3(0);float total=0.;
    vec2 ray=vec2(1.,0.);
    int count=combine?24:16;
    for(int i=0;i<count;i++){
        vec2 centre=vec2(p);
        float radius=k.x;
        if(combine){
            float along=(float(i%6)-2.5)*.4;
            centre+=velocity*along*smoothstep(.0,.45,motion.a);
            vec4 local=kMask(kLimit(centre));
            vec2 shape=kDefocus(kLimit(centre),local);
            radius=shape.x*shape.y;
        }
        vec2 d=ray*sqrt((float(i)+.5)/float(count));
        ray=mat2(-.7373689,.6754903,-.6754903,-.7373689)*ray;
        ivec2 q=kLimit(centre+d*radius*scale);
        float weight0=1.0;
        if((kOpt&16u)!=0u){
            float diff=abs(kFront(kMask(q))-fore);
            weight0=1.0-smoothstep(.10,.64,diff);
        }
        sum+=kRGB(q)*weight0;
        total+=weight0;
    }
    vec3 color=total>.001?sum/total:kRGB(p);
    vec4 defocused=vec4(color,1.);
    if((kOpt&3u)==1u)return motion+defocused*amt*(1.-motion.a);
    return mix(motion,defocused,amt);
}
"""
IMAGE_READ=r"""
vec4 kMask(ivec2 q){return textureLod(C,(vec2(q)+.5)/vec2(w,h),0.);}
vec3 kRGB(ivec2 q){return texel(A,q).rgb;}
"""
BUFFER_READ=r"""
vec4 kMask(ivec2 q){return vec4(bytes(m[param+q.y*ss+q.x]).yzwx)/255.;}
vec3 kRGB(ivec2 q){return vec3(bytes(m[src+q.y*ss+q.x]).yzw)/255.;}
"""
def optics(s,hd):
    s=once(s,'void main() {',(IMAGE_READ if hd else BUFFER_READ)+OPTICS+'\nvoid main() {')
    if hd:
        s=once(s,'put(p, vec4(0, 0, 0, s / float(n * n)));','''vec3 raw=vec3(0.);
    if ((kOpt&16u)!=0u){
        float near0=kNear(depth_of(texel(A,p*n+ivec2(n/2))));
        raw=vec3(near0,1.0-near0,.5)*255.;
    }
    put(p,vec4(raw,s/float(n*n)));''')
        m='else put(p, min(floor(s * 255.0 * c + 0.002), vec4(255)) * d);'
        s=once(s,m,'''else {
        vec4 result=min(floor(s*255.*c+.002),vec4(255))*d;
        if(c==2.0 && (kOpt&16u)!=0u)result.rgb=texel(A,p).rgb*255.;
        put(p,result);
    }''')
        m='if ((flags & 2) != 0 && (kFocus & 0xff00u) != 0u)'
        s=once(s,m,'''if((flags&2)!=0 && kOpt!=0u){
        vec2 velocity=vec2(0.);
        if ((flags&1)!=0 && (kOpt&3u)==2u && o.a>0.)
            velocity=(floor(textureLod(B,uv,0.).rg*255.+.02)-128.)*vec2(a,b)*k2gLength();
        o=floor(clamp(kComposite(p,o/255.,vec2(rx,ry)*(c*128.),velocity)*255.+.5,0.,255.));
    }else '''+m)
    else:
        i=s.index('} else if (OP == HBLUR || OP == VBLUR)')
        j=s.index('} else if (OP == MODULATE)',i)
        tag='if(kind==2 && wide==0 && (kOpt&16u)!=0u)r.yzw=at(p.x,p.y).yzw;'
        part=s[i:j].replace('m_store(o, r); return;',tag+' m_store(o, r); return;')
        s=s[:i]+'''if((kOpt&16u)!=0u){
        float near0=kNear(z);r.yzw=uvec3(vec3(near0,1.-near0,.5)*255.+.5);
    }
    '''+part+tag+'\n  '+s[j:]
        m='} else if (OP == UPSAMPLE)'
        s=once(s,m,'if(wide==0 && (kOpt&16u)!=0u)r.yzw=c.yzw;\n  '+m)
        m='uvec4 was = bytes(m[src2 + p.y * ss2 + p.x]);'
        s=once(s,m,m+'''
    if(kOpt!=0u){
        vec4 result=kComposite(p,vec4(was.yzwx)/255.,ROUND*float(S),vec2(0));
        m[o]=word(uvec4(clamp(result.wxyz*255.+.5,0.,255.)));return;
    }''')
    return s
