// Procedural comparison, independent of the renderer. No game textures or extracted assets.
'use strict';
const demo=(()=>{
 const cv=document.getElementById('scene'),ctx=cv.getContext('2d',{alpha:false}),W=cv.width,H=cv.height;
 function layer(w=W,h=H){const c=document.createElement('canvas');c.width=w;c.height=h;return c.getContext('2d')}
 const still=layer(),vehicle=layer(233,95),grain=layer(W/2,H/2),dots=layer(),light=layer();
 let seed=38127;
 function rand(){seed=(1664525*seed+1013904223)>>>0;return seed/4294967296}
 function rect(g,x,y,w,h,fill){g.fillStyle=fill;g.fillRect(x,y,w,h)}
 function line(g,x,y,xx,yy,col,l=1){g.strokeStyle=col;g.lineWidth=l;g.beginPath();g.moveTo(x,y);g.lineTo(xx,yy);g.stroke()}
 function poly(g,coords,c){g.fillStyle=c;g.beginPath();for(let i=0;i<coords.length;i+=2)g.lineTo(coords[i],coords[i+1]);g.closePath();g.fill()}
 function glow(g,x,y,r,color,strength){
  g.save();g.globalAlpha*=strength;let grd=g.createRadialGradient(x,y,0,x,y,r);grd.addColorStop(0,color);grd.addColorStop(.24,color+'72');grd.addColorStop(1,color+'00');rect(g,x-r,y-r,2*r,2*r,grd);g.restore()
 }
 let sky=still.createLinearGradient(0,0,0,262);
 ['#48515b','#9c9487','#e8bf90','#826653'].forEach((c,i)=>sky.addColorStop(i/3,c));
 rect(still,0,0,W,H,sky);
 for(let i=0;i<230;i++)glow(still,rand()*W,rand()*120,12+rand()*127,rand()>.51?'#5c5960':'#eed0a9',.095);
 glow(still,558,105,145,'#ffdea6',1);glow(still,558,105,48,'#fffada',1);
 const sources=[[558,105,98],[127,167,47],[680,163,53],[748,160,40],[246,135,31]];
 for(let j=0;j<3;j++){
  const color=['#77695f','#514e4b','#313338'][j];still.globalAlpha=[.4,.62,.9][j];
  for(let i=0;i<54;i++){
   let x=Math.floor(rand()*W),h=rand()*(94-18*j)+8;
   if(j===2&&x>260&&x<640)h*=.66;
   rect(still,x,205-h,15+rand()*46,h+30,color);rect(still,x+4,200-h,12,6,color);rect(still,x+6,200-h-16*rand(),1,26,color);
   if(i%3===0)for(let k=0;k<6;k++)rect(still,x+3+(k%3)*6,212-h+Math.floor(k/3)*6,3,2,'#dca371')
  }
 }
 still.globalAlpha=1;
 for(const [x,y,w] of [[53,14,24],[104,46,15],[273,99,9],[623,50,16],[657,90,13],[770,30,27]]){
  poly(still,[x,y,x+w,y,x+w+4,214,x-5,214],'#383738');
  rect(still,x-2,y,w+4,5,'#27282a');rect(still,x+2,y+5,3,168,'#696058');
  for(let h=y+11;h<200;h+=27)rect(still,x-2,h,w+4,3,'#211f21');
  for(let h=0;h<15;h++)glow(still,x-h*5,y-h*2,13+h*2,'#363435',.14);
  rect(still,x,y-3,4,3,'#ff8550')
 }
 function tower(x,h,span,dir){
  const c='#292c31';let end=x+dir*span;
  for(let i=h;i<220;i+=19){line(still,x-6,i,x+6,i+18,c,2);line(still,x+6,i,x-6,i+18,c,2)}
  for(const a of [-7,6])rect(still,x+a,h,3,220-h,c);
  line(still,x-44*dir,h,end,h,c,5);line(still,x,h-38,end-14*dir,h,c,1.5);
  line(still,x,h-38,x-41*dir,h,c,1.7);rect(still,x-2,h-39,4,41,c);
  rect(still,x-17,h-12,32,14,c);rect(still,x-44*dir-7,h-8,20,19,c);
  line(still,end-12*dir,h,end-12*dir,h+44,c);rect(still,end-14*dir,h+44,4,8,c)
 }
 tower(200,66,167,1);tower(712,83,130,-1);tower(435,133,66,1);
 for(let i=0;i<5;i++){
  still.strokeStyle='#28282adc';still.lineWidth=1+i*.36;still.beginPath();still.moveTo(-2,8+i*12);still.quadraticCurveTo(132,81+i*12,209,46+i*10);still.stroke()
 }
 for(let i=0;i<2;i++){let x=i?680:0;rect(still,x,155,156,78,'#222327');rect(still,x,150,155,7,'#151820');
  for(let j=0;j<7;j++)rect(still,x+j*23,173,16,5,'#7c5841')
 }
 rect(still,0,214,W,118,'#37363a');rect(still,0,226,W,22,'#1c1e23');
 for(let i=0;i<520;i++){
  let x=rand()*W,y=245+rand()*90;
  rect(still,x,y,rand()*46,rand()*2.9,rand()>.5?'#10162250':'#82694938')
 }
 for(let y of [222,240,264,298]){rect(still,0,y,W,3,'#131822');rect(still,0,y-1,W,1,'#99836b')}
 for(let a=0;a<2;a++)for(let x=0;x<W;x+=25)rect(still,x,277+a*42,13,16,'#10171d80');
 for(let [x,y,r] of sources.slice(1)){rect(still,x-5,y-3,10,6,'#ffeaba');glow(still,x,y,13,'#fe7828',1)}
 for(let [x,y,r] of sources){glow(light,x,y,r,'#ff923f',.75);glow(light,x,y,r*.4,'#ffda82',.9)}
 for(let n=0;n<870;n++){const x=rand()*W,y=rand()*H;glow(dots,x,y,rand()*4+1,'#fff7dd',rand()*.63)}
 // A small freight locomotive moving past the static background.
 const v=vehicle;
 for(let x of [40,71,159,191]){glow(v,x,76,15,'#15171a',.9);rect(v,x-11,69,22,12,'#141719');rect(v,x-6,73,11,5,'#42464a')}
 poly(v,[4,43,17,29,116,29,124,11,179,11,197,38,215,42,225,65,215,73,5,73],'#161c20');
 rect(v,119,8,66,5,'#2a2a27');rect(v,131,17,24,16,'#60554a');poly(v,[159,16,177,16,189,34,159,34],'#b58b54');
 rect(v,14,33,104,28,'#393634');rect(v,12,36,105,6,'#a94e31');rect(v,124,39,68,25,'#363231');
 for(let j=0;j<13;j++)rect(v,23+7*j,44,4,13,'#121719');
 rect(v,0,64,222,4,'#0c1114');rect(v,140,43,44,3,'#c86538');rect(v,203,47,12,6,'#ffebac');
 for(let i=0;i<6;i++)line(v,24+i*24,16,24+i*24,32,'#25272a',2);
 line(v,24,16,144,16,'#28292c',2);glow(v,210,49,21,'#fd8a3c',1);
 const pixels=grain.createImageData(W/2,H/2);
 let tick=0,last=0;
 function noise(){
  const data=pixels.data;for(let i=0;i<data.length;i+=4){const n=rand()*255;data[i]=data[i+1]=data[i+2]=n;data[i+3]=255}grain.putImageData(pixels,0,0)
 }
 function render(lo,hi,k,shift){
   ctx.save();ctx.beginPath();ctx.rect(lo,0,hi-lo,H);ctx.clip();ctx.drawImage(still.canvas,0,0);
   let x=shift;const blur=k.length*.067*(k.angle||180)/180,weight=Math.min(1,k.weight*.0065)*(1-k.threshold*.004);
   ctx.drawImage(vehicle.canvas,x,156);
   for(let j=0;j<8;j++){ctx.globalAlpha=weight/(8-j*weight);ctx.drawImage(vehicle.canvas,x+(j-3.5)*blur,156)}
   ctx.globalCompositeOperation='screen';ctx.globalAlpha=Math.min(1,k.bloom*.006);ctx.drawImage(light.canvas,0,0);
   glow(ctx,x+212,202,70,'#fa782c',1);
   ctx.globalAlpha=Math.min(1,k.lens*.0032);glow(ctx,338,215,31,'#ffb95d',.75);glow(ctx,271,251,43,'#a33923',.57);glow(ctx,390,185,10,'#ffc177',.9);
   ctx.globalAlpha=k.dust*.01*Math.min(1,k.bloom/100);ctx.drawImage(dots.canvas,0,0);
   ctx.globalCompositeOperation='source-over';ctx.globalAlpha=1;
   if(k.vignette!==0){let vg=ctx.createRadialGradient(410,172,78,410,178,455);vg.addColorStop(0,'#00000000');vg.addColorStop(1,'#0b1118a8');rect(ctx,0,0,W,H,vg)}
   ctx.globalCompositeOperation='overlay';ctx.globalAlpha=Math.min(.48,k.grain*.00125);ctx.drawImage(grain.canvas,0,0,W,H);
   if(k.film_amount){
    ctx.globalAlpha=Math.min(.48,k.film_amount*.0027);ctx.globalCompositeOperation=k.film_light>35?'overlay':'soft-light';
    const size=Math.max(.65,k.film_size/100);
    for(let i=0;i<1/size;i++)for(let j=0;j<1/size;j++)ctx.drawImage(grain.canvas,i*W*size,j*H*size,W*size,H*size);
   }
   ctx.restore()
 }
 let d={split:.44,paused:matchMedia('(prefers-reduced-motion: reduce)').matches,params:null,draw(){
  if(!this.params||document.getElementById('effects').hidden)return;
  let base={length:100,weight:100,grain:100,threshold:0,bloom:100,lens:100,dust:0},edge=Math.floor(this.split*W),shift=278+234*Math.sin(tick);
  render(0,edge,base,shift);render(edge,W,this.params,shift);
 }};
 noise();if(d.paused)document.getElementById('pause').textContent='Resume';
 function run(t){if(!d.paused&&t-last>47&&d.params&&!document.hidden&&!document.getElementById('effects').hidden){tick+=Math.min(.06,(t-last)/1000)*.81;last=t;noise();d.draw()}requestAnimationFrame(run)}
 requestAnimationFrame(run);return d
})();
