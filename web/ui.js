'use strict';
const $=id=>document.getElementById(id);
let s,p,profiles,named='',queued=false,sequence=0,seen=0,toaster,oldLogs='',lastURL='',dirtyRevision=0;
const equal=(a,b)=>a&&b&&Object.keys(a).every(k=>a[k]===b[k]);
const clone=o=>Object.assign({},o);
function note(t){$('toast').hidden=false;$('toast').textContent=t;clearTimeout(toaster);toaster=setTimeout(()=>$('toast').hidden=true,4100)}
async function call(action,data){
 const idx=++sequence;
 const res=await fetch(action,data?{method:'POST',headers:{'Content-Type':'application/json','X-Studio':'1'},body:JSON.stringify(data)}:{});
 const d=await res.json();if(!res.ok)throw Error(d.error||'Request failed.');
 d.idx=idx;return d
}
function page(id){
 for(const el of document.querySelectorAll('main>section')){
   el.hidden=el.id!==id;$(el.id+'Tab').classList.toggle('on',!el.hidden)
 }
 if(id==='film')filmPreview(true);if(id==='effects')demo.draw();
 if(id==='build')$('logs').scrollTop=$('logs').scrollHeight;
 window.scrollTo(0,0)
}
function ask(title,body,ok,input=false){
 $('dtitle').textContent=title;$('dbody').textContent=body;$('confirm').textContent=ok;
 $('dinput').hidden=!input;$('dinput').required=input;$('dinput').value=input?named:'';$('dialog').returnValue='cancel';
 $('dialog').showModal();(input?$('dinput'):$('decline')).focus();
 return new Promise(r=>{$('dialog').onclose=()=>r($('dialog').returnValue==='ok'?(input?$('dinput').value.trim():true):false)})
}
$('decline').onclick=()=>$('dialog').close('cancel');
const knobs=[
 ['length','Trail length',25,250,'Scale the sample distance along motion vectors. Double-click any slider here to reset it.'],
 ['weight','Blur strength',0,200,'Blend in motion blur. Set to 0% to disable it.'],
 ['threshold','Small-motion filter',0,100,'Reduce blur on slow-moving surfaces.'],
 ['grain','Native grain',0,250,'Adjust the built-in grain. For larger grain, see Grain & FPS.'],
 ['bloom','Bloom',0,200,'Control bright halos. Lens dust also needs bloom.'],
 ['lens','Lens reflections',0,200,'Change the strength of the internal reflections.'],
 ['dust','Lens dust',0,100,'Add a subtle texture to bright areas.'],
 ['film_amount','Output grain',0,120,'At 0%, only native grain remains.'],
 ['film_size','Grain size',50,300,'At 100%, grain cells span two pixels at 1440p or three at 4K.'],
 ['film_rate','Updates per second',0,120,'0 freezes the pattern. Try 24 for a film-like effect.'],
 ['film_light','Midtone bias',0,100,'Reduce grain in shadows and bright highlights.'],
 ['compensation','FPS compensation',0,100,'100% scales blur distance with frame rate.'],
 ['angle','Shutter angle',45,360,'180° matches normal length at 60 FPS. 90° halves it. 360° doubles it.']];
const yn=[[1,'On'],[0,'Off']];
const options=[
 ['post_resolution','Post-processing',[[0,'Original · 640×360'],[720,'1280×720'],[1080,'1920×1080'],[1440,'2560×1440'],[2160,'3840×2160']]],
 ['fps','Frame cap',[[30,'30 FPS'],[45,'45 FPS'],[60,'60 FPS'],[75,'75 FPS'],[90,'90 FPS'],[120,'120 FPS'],[0,'Display refresh'],[-2,'Half refresh'],[-1,'Uncapped']]],
 ['msaa','MSAA',[[0,'Original'],[1,'Off'],[2,'2×'],[4,'4×'],[8,'8×']]],
 ['saturation','Saturation',Array.from({length:41},(_,i)=>[i*5,i*5+'%'])],
 ['depth_of_field','Depth of field',yn],['color_grading','Color grading',yn],['vignette','Vignette',yn],['cut_fps','Cutscene FPS',[[30,'Original · 30 FPS'],[1,'Game cap']]]];
const live=GritControls.queue(body=>call('live',body),data=>accept(data,true),e=>note(e.message));
const drawOpt=GritControls.create($('lensPanel'),changeLive);
function changeLive(values,preview=0){
 if(s.busy&&!s.online)return;
 for(const [k,v] of Object.entries(values)){
   if(k==='height')$('height').value=v;else if(k==='guard')$('guard').checked=v;
   else p[k]=v
 }
 if(s.online)live.push(values,preview,s.session);
 if(preview)note('Preview active for five seconds.');
 refresh()
}
function needsModule(){return +$('height').value>0||p.optics&&GritControls.actions.some(k=>p[k])}
function create(){
 for(const el of document.querySelectorAll('main>section'))$(el.id+'Tab').onclick=()=>page(el.id);
 $('allOpt').onclick=()=>changeLive({optics:1,order:2,smooth:1,...Object.fromEntries(GritControls.actions.map(k=>[k,1]))});
 $('offOpt').onclick=()=>changeLive({optics:0});
 knobs.forEach(([key,name,min,max,help],i)=>{
  let div=document.createElement('div');div.className='knob';
  div.innerHTML='<label for="'+key+'">'+name+' <button type="button" class="info" aria-label="Help">i</button></label><output id="out-'+key+'" for="'+key+'"></output><input type="range" min="'+min+'" max="'+max+'" step="1" id="'+key+'">';
  $(i<3?'motion':i<7?'light':i<11?'filmControls':'exposure').append(div);div.querySelector('button').title=help;
  div.querySelector('button').onclick=e=>{e.preventDefault();note(help)};
  $(key).oninput=()=>{p[key]=+$(key).value;refresh()};$(key).ondblclick=()=>{p[key]=profiles.base[key];refresh()}
 });
 options.forEach(([key,name,values])=>{
  let row=document.createElement('label');row.textContent=name;let select=document.createElement('select');select.id=key;
  select.add(new Option('Inherit',''));for(let [n,v] of values)select.add(new Option(v,n));
  select.onchange=()=>{p[key]=select.value===''?null:+select.value;refresh()};row.append(select);$('options').append(row)
 });
 document.querySelectorAll('[data-key]').forEach(b=>b.onclick=()=>loadProfile(profiles[b.dataset.key]));
 $('saved').onchange=()=>{if($('saved').value)loadProfile(s.saved[$('saved').value],$('saved').value)};
 $('fxonly').onchange=()=>{refresh();if($('fxonly').checked)note('Enable the matching effects in the game menu.')};
 $('inherit').onclick=()=>{options.forEach(([k])=>p[k]=null);refresh()};
 $('undo').onclick=()=>loadState();
 $('split').oninput=()=>{$('divider').style.left=$('split').value+'%';demo.split=+$('split').value/100;demo.draw()};
 $('pause').onclick=()=>{demo.paused=!demo.paused;$('pause').textContent=demo.paused?'Resume':'Pause';demo.draw()};
 $('filmLink').onclick=()=>page('film');
 $('filmOff').onclick=()=>chooseFilm('base');$('filmAuto').onclick=()=>chooseFilm('grit');
 $('freeze').textContent=frozen?'Resume':'Pause';
 $('freeze').onclick=()=>{frozen=!frozen;$('freeze').textContent=frozen?'Resume':'Pause';filmPreview(true)};
 requestAnimationFrame(animateFilm);
 $('height').oninput=()=>changeLive({height:+$('height').value});
 $('height').ondblclick=$('zero').onclick=()=>changeLive({height:0});
 for(const b of document.querySelectorAll('[data-cm]'))b.onclick=()=>changeLive({height:+b.dataset.cm});
 $('guard').onchange=()=>changeLive({guard:$('guard').checked});
 for(const id of ['original','check','log','choose'])$(id).onclick=()=>job(id);
 $('gameSelect').onclick=()=>job('choose');
 $('enable').onclick=()=>job('phone',{enabled:true,address:$('address').value});
 $('disable').onclick=()=>job('phone',{enabled:false});
 $('rescan').onclick=()=>job('interfaces');
 $('pairURL').onclick=()=>$('pairURL').select();
 $('historyBack').onclick=()=>historyAction('undo');$('historyNext').onclick=()=>historyAction('redo');
 $('restoreLive').onclick=()=>commitLive('restore');$('keepLive').onclick=()=>commitLive('keep');
}
function list(){
 $('saved').replaceChildren(new Option('My profiles',''));
 for(const name of Object.keys(s.saved))$('saved').add(new Option(name,name));
 $('saved').value=named;$('remove').hidden=!named
}
function loadProfile(x,n=''){p=clone(x);named=n;list();refresh()}
function loadState(){
 $('height').value=s.height;$('guard').checked=s.guard;$('fxonly').checked=s.fxonly;
 dirtyRevision=s.revision;loadProfile(s.p,named&&Object.hasOwn(s.saved,named)?named:'')
}
function dirty(){return !equal(p,s.p)||s.guard!==$('guard').checked||s.fxonly!==$('fxonly').checked||s.height!==+$('height').value}
function refresh(){
 for(const [k,,lo,hi] of knobs){
   $(k).value=p[k];$(k).style.setProperty('--amount',(p[k]-lo)*100/(hi-lo)+'%');
   $('out-'+k).value=p[k]+(k==='angle'?'°':k==='film_rate'?'':'%');$('out-'+k).classList.toggle('dirty',p[k]!==profiles.base[k])
 }
 for(const [k] of options){$(k).value=p[k]??'';$(k).disabled=$('fxonly').checked}
 $('inherit').disabled=$('fxonly').checked;
 $('options').style.opacity=$('fxonly').checked?'.45':'1';
 document.querySelectorAll('[data-key]').forEach(el=>{let on=equal(p,profiles[el.dataset.key]);el.classList.toggle('on',on);el.setAttribute('aria-pressed',String(on))});
 drawHeight();filmInfo();$('undo').disabled=!dirty();demo.params=p;demo.draw();statusUI()
}
function chooseFilm(key){
 for(const [k] of knobs.slice(7))p[k]=profiles[key][k];
 refresh();note(key==='grit'?'Output grain and FPS compensation enabled.':'Output grain and FPS compensation disabled.')
}
function filmInfo(){
 const lengths=[30,60,120].map(fps=>p.weight?p.length*p.angle/180*(1+(fps/60-1)*p.compensation/100)*60/fps:0);
 const peak=Math.max(300,...lengths);
 const px=h=>(Math.max(.8,h*p.film_size/72000)).toLocaleString('en',{maximumFractionDigits:2});
 $('pitch').textContent=p.film_amount?'At 1440p ≈ '+px(1440)+' px. At 4K ≈ '+px(2160)+' px.':'Output grain is off. Try 35% to start.';
 $('shutter').textContent='1/'+Math.round(60*360/p.angle)+' s at 60 FPS';
 $('lengthExamples').replaceChildren();
 for(const [idx,fps] of [30,60,120].entries()){
   let rel=lengths[idx];
   let r=document.createElement('div');r.className='fpsBar';
   r.innerHTML='<span>'+fps+' FPS</span><div><b style="width:'+(100*rel/peak)+'%"></b></div><output>'+Math.round(rel)+'%</output>';
   $('lengthExamples').append(r)
 }
 $('blurText').textContent=p.weight?'Estimated at a constant pan speed, relative to the stock trail at 60 FPS. Actual results depend on game motion vectors.':'Motion blur is off. Increase blur strength under Effects.';
 filmPreview(true)
}
let frozen=matchMedia('(prefers-reduced-motion: reduce)').matches,phase=0,frameTime=0;
const sample=$('sample'),sampleCtx=sample.getContext('2d',{alpha:false}),img=sampleCtx.createImageData(sample.width,sample.height);
function filmPreview(force=false,t=performance.now()){
 if(!p||$('film').hidden||document.hidden)return;
 if(!force){
   if(frozen||!p.film_amount||!p.film_rate||t-frameTime<1000/Math.min(30,p.film_rate)-1)return;
   frameTime=t;phase=Math.floor(t*p.film_rate/1000)
 }
 const w=sample.width,h=sample.height,step=2160*p.film_size/72000;
 let seed=(p.film_rate?phase:0)+743;
 const rand=()=>{seed=(Math.imul(seed,1664525)+1013904223)>>>0;return seed/4294967296-.5};
 const stride=Math.ceil(w/step)+3,grid=new Float32Array(stride*(Math.ceil(h/step)+3));
 for(let k=0;k<grid.length;k++)grid[k]=rand();
 const smooth=x=>x*x*(3-2*x);
 for(let y=0,d=0;y<h;y++){
   let v=(y+.5)/step+.5,j=Math.floor(v),b=smooth(v-j);
   for(let x=0;x<w;x++){
     let u=(x+.5)/step+.5,i=Math.floor(u),a=smooth(u-i),at=i+j*stride;
     let n=(grid[at]*(1-a)+grid[at+1]*a)*(1-b)+(grid[at+stride]*(1-a)+grid[at+stride+1]*a)*b+.28*rand();
     let lum=.055+.89*x/w,mask=1-.0082*p.film_light*(1-4*lum*(1-lum));
     const c=255*(lum+n*mask*p.film_amount*.00235);
     img.data[d++]=c+3;img.data[d++]=c;img.data[d++]=c-5;img.data[d++]=255
   }
 }
 sampleCtx.putImageData(img,0,0)
}
function animateFilm(t){filmPreview(false,t);requestAnimationFrame(animateFilm)}
function drawHeight(){
 const v=+$('height').value;
 $('cm').value=(v?'+'+v:'0')+' cm';$('cm').classList.toggle('dirty',v>0);
 $('height').style.setProperty('--amount',v/15*100+'%');
 $('camTag').textContent='+'+v;$('camTag').hidden=!v;
 for(const b of document.querySelectorAll('[data-cm]'))b.classList.toggle('on',+b.dataset.cm===v);

}
function remoteUI(){
 const url=s.phone.url,active=!!url;
 if(url!==lastURL){
   lastURL=url;
   $('pairURL').value=url;
   if(active)$('pairQR').src='pair.png?session='+Date.now();
   else{$('pairQR').removeAttribute('src');$('pairURL').closest('details').open=false}
 }
 $('phoneDot').className=active?'yes':'';
 $('pairIdle').hidden=active;$('pairLive').hidden=!active;
 $('disable').hidden=!active;$('enable').hidden=active;
 $('address').disabled=$('rescan').disabled=active||queued;
 $('enable').disabled=queued||!$('address').value;
 $('disable').disabled=queued;
 $('remoteStatus').classList.toggle('on',active);
 $('remoteStatus').textContent=active?(s.phone.connected?'CONNECTED':'LISTENING'):'OFF';
 $('networkHelp').textContent=$('address').value?'':'No private IPv4 address found. Connect to your home network and select Refresh.';
}
function statusUI(){
 if(!p||!s)return;
 const cm=+$('height').value,lock=s.busy||queued,live=s.online;
 const editingCamera=(!lock||live&&!!s.live);
 const busyLive=s.running&&!!s.focus;
 document.querySelectorAll('.idle,[data-key],#saved,#fxonly,#filmOff,#filmAuto,#film input,#effects .knob input').forEach(el=>el.disabled=lock);
 for(const [k] of options)$(k).disabled=lock||$('fxonly').checked;
 $('inherit').disabled=lock||$('fxonly').checked;
 $('undo').disabled=lock||!dirty();
 for(const el of document.querySelectorAll('.camHeight input,[data-cm],#zero'))el.disabled=!editingCamera;
 $('offOpt').disabled=lock&&!live;
 drawOpt(p,{...s,fxonly:$('fxonly').checked},!lock||live);
 $('camStatus').textContent=s.live?'Current lift · '+s.live.mm/10+' cm':cm?'Selected lift · +'+cm+' cm':'Default camera height';
 $('camHint').textContent=s.live?(['Waiting for the player','Default height or off foot','Applying lift','Lowering while aiming','Lowering while crouching'][s.live.mode]||'Camera online'):
   s.running?'Start with lift or automatic optics enabled to adjust height.':needsModule()?'The camera adapter will load when you press Play.':'No camera adapter needed for this profile.';
 $('camDot').className=s.live?.tick?'yes':'';
 $('moduleDot').className='yes';
 $('moduleText').textContent='Camera adapter included';
 $('moduleInfo').textContent='Uses the game code in your K2XPC folder. No extra build is required.';
 $('status').className=s.phase;$('note').textContent=s.note;
 $('hint').textContent=live?(s.changed?'Temporary edits. Keep changes to save or Restore to discard.':'Optics and loaded camera controls update live.'):
   s.running?'Waiting for the game to close.':dirty()?'Save or Play to apply your edits.':$('fxonly').checked?'Enable matching effects in the game menu.':'Temporary game settings are restored on exit.';
 $('loc').textContent=s.game.split(/[\\/]/).pop()||'K2XPC';$('choose').title=s.game+' · select game folder';$('ver').textContent=s.ver||'—';
 $('dot').className=s.ready?'yes':'no';$('gamePath').textContent=s.issue||s.game;
 $('layerInfo').textContent=s.layer||(s.busy&&!s.running?'Checking…':'Loaded only for launches through Lite.');
 $('gameStatus').className=!s.issue&&s.ver?'yes':'no';$('layerStatus').className=s.layer?'no':'yes';
 $('fxStatus').className=s.active?'yes':'';
 $('fxInfo').textContent=s.active?'Last launch · '+s.active:'Verified during play. Effects may load after the main menu.';
 $('historyBack').disabled=lock||!s.can_undo;$('historyNext').disabled=lock||!s.can_redo;
 for(const id of ['historyBack','historyNext','save','original'])$(id).hidden=busyLive;
 $('keepLive').hidden=$('restoreLive').hidden=!busyLive;
 $('keepLive').disabled=!live||!s.changed||queued;
 $('restoreLive').disabled=!live||queued;
 $('play').hidden=busyLive;
 $('play').querySelector('span').textContent=s.running?'Game running':s.busy?'Please wait…':s.ready?'Play':(!s.game||!s.ver||s.ver==='Unknown'?'Choose game':'Check game');
 const logs=s.logs.join('\n');if(logs!==oldLogs){oldLogs=logs;$('logs').textContent=logs;$('logs').scrollTop=$('logs').scrollHeight}
 remoteUI()
}
function accept(d,reload=false){
 if(d.idx<seen)return;
 seen=d.idx;
 const changed=s&&(s.revision!==d.revision||s.running!==d.running);
 const wasRunning=s?.running;
 s=d;
 if(d.addresses){
   const old=$('address').value;
   $('address').replaceChildren(...d.addresses.map(ip=>new Option(ip,ip)));
   if(d.addresses.includes(old))$('address').value=old;
 }
 if(reload||!p||changed&&(s.running||wasRunning||s.revision!==dirtyRevision)&&!live.waiting())loadState();
 else statusUI()
}
async function historyAction(action){
 if(dirty()&&!await ask('Discard edits?','This will replace unsaved edits with the selected history entry.','Continue'))return;
 named='';await job(action)
}
async function job(action,extra={}){
 if(queued)return;
 queued=true;statusUI();
 try{
   const values=['play','save','delete'].includes(action)?{p:clone(p),height:+$('height').value,guard:$('guard').checked,fxonly:$('fxonly').checked,revision:dirtyRevision}:{};
   const data=await call(action,{...values,...extra});
   if(action==='save'){named=extra.name||'';note('Profile saved.')}
   if(action==='delete'){named='';note('Profile deleted. Undo is available.')}
   if(action==='reset')named='';
   accept(data,['undo','redo','save','play','delete'].includes(action));
 }catch(e){note(e.message)}finally{queued=false;statusUI()}
}
async function commitLive(op){
 await live.settle();
 if(s.online)await job('live',{op,session:s.session})
}
$('saveAs').onclick=async()=>{
 const name=await ask('Save profile','Choose a name for these settings.','Save',true);
 if(!name)return;if(Object.hasOwn(s.saved,name)&&!await ask('Replace profile?','Overwrite “'+name+'”?','Replace'))return;
 job('save',{name})
};
$('remove').onclick=async()=>{if(await ask('Delete “'+named+'”?','Your current settings will stay saved. Undo restores the named profile.','Delete'))job('delete',{name:named})};
$('save').onclick=async()=>{if(named&&!equal(s.saved[named],p)&&!await ask('Update profile?','Update “'+named+'” with these values?','Update'))return;job('save',{name:named})};
$('play').onclick=()=>{if(!s.ready){page('build');job(!s.game||!s.ver||s.ver==='Unknown'?'choose':'check');return}job('play')};
$('reset').onclick=async()=>{if(await ask('Reset settings?','Restore the Grit preset, zero lift and clear named profiles in 1.7. Undo is available. Previous versions are untouched.','Reset'))job('reset',{consent:'reset'})};
async function boot(){
 try{
  const d=await call('init');profiles=d.presets;create();accept(d,true);if(!d.ready)page('build');
  let reading=false;
  setInterval(async()=>{
   if(queued||reading||live.waiting())return;
   reading=true;
   try{const update=await call('state');if(!queued&&!live.waiting())accept(update)}
   catch{$('note').textContent='Connection lost. Reopen K2Grit.exe.'}
   finally{reading=false}
  },850)
 }catch(e){$('note').textContent=e.message;console.error(e)}
}
boot();
