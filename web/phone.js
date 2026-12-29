'use strict';
const $=id=>document.getElementById(id);
let key=location.hash.slice(1),state,sequence=0,applied=0,failures=0;
try{
 if(key)sessionStorage.setItem('grit',key);
 else key=sessionStorage.getItem('grit')||'';
}catch{}
if(location.hash)history.replaceState(null,'','/');
const labels={
 length:'Trail length',weight:'Blur strength',threshold:'Small-motion filter',
 grain:'Native grain',bloom:'Bloom',lens:'Lens reflections',dust:'Lens dust',
 film_amount:'Output grain',film_size:'Grain size',film_light:'Midtone bias',
 film_rate:'Grain updates',angle:'Shutter angle',compensation:'FPS compensation',
 post_resolution:'Post-processing',fps:'Frame cap',msaa:'MSAA',saturation:'Saturation',
 depth_of_field:'Depth of field',color_grading:'Color grading',vignette:'Vignette',cut_fps:'Cutscene FPS'
};
function format(k,v){
 if(v==null)return 'Inherit';
 if(['depth_of_field','color_grading','vignette'].includes(k))return v?'On':'Off';
 if(k==='angle')return v+'°';
 if(k==='film_rate')return v+' Hz';
 if(k==='msaa')return v===0?'Original':v===1?'Off':v+'×';
 if(k==='post_resolution')return v?v+'p':'Original';
 if(k==='cut_fps')return v===1?'Game cap':'30';
 if(k==='fps')return ({0:'Display',[-1]:'Uncapped',[-2]:'Half display'})[v]||v;
 return v+'%';
}
const renderControls=GritControls.create($('optic'),change);
async function request(path,data){
 const n=++sequence;
 if(!key)throw Error('Scan the QR code on the PC to pair this device.');
 const r=await fetch('/'+path,{method:'POST',headers:{'Content-Type':'application/json','X-Grit-Key':key},
   body:JSON.stringify(data),signal:AbortSignal.timeout(4500)});
 if(!r.ok)throw Error(r.status===403?'Link expired. Scan the current QR code.':'Change unavailable. Check the game session.');
 const s=await r.json();s.seq=n;return s
}
const live=GritControls.queue(body=>request('live',body),accept,offline);
function change(changes,preview=0){
 if(!state?.online)return;
 for(const [k,v] of Object.entries(changes)){
   if(k==='height'||k==='guard')state[k]=v;
   else state.p[k]=v;
 }
 state.changed=true;render();live.push(changes,preview,state.session)
}
function accept(s){
 if(s.seq<applied)return;
 state=s;failures=0;applied=s.seq;render();
}
function render(){
 const s=state;
 renderControls(s.p,s,s.online);
 $('connection').textContent=s.online?'LIVE':s.running?'WAITING':'PAIRED';
 $('connection').className='badge ok';
 $('message').textContent=s.online?'Changes are temporary. Select Keep changes on the PC to save them.':
   s.running?'Waiting for the live controls. Use a modded launch.':'Saved profile · Start the game with Lite on the PC to test changes.';
 $('saved').textContent=s.online?(s.changed?'Temporary changes':'Using saved settings'):'Read only';
 $('restore').disabled=!s.online;
 $('height').disabled=$('guard').disabled=!s.online||!s.live;
 $('height').value=s.height;$('guard').checked=s.guard;$('cm').value='+'+s.height+' cm';
 $('cameraNote').textContent=s.live?'Actual lift · '+(s.live.mm/10)+' cm':'Launch with camera lift or automatic optics enabled on the PC.';
 const table=$('values');table.replaceChildren();
 function row(name,value){
   const dt=document.createElement('dt'),dd=document.createElement('dd');dt.textContent=name;dd.textContent=value;table.append(dt,dd)
 }
 row('Shaders only',s.fxonly?'On':'Off');
 for(const [k,name] of Object.entries(labels)){
   let v=format(k,s.p[k]);
   if(s.fxonly&&['post_resolution','fps','msaa','saturation','depth_of_field','color_grading','vignette','cut_fps'].includes(k))v='In game';
   if(s.running&&s.temp_hd&&k==='post_resolution')v='720p · temporary';
   if(s.running&&s.temp_dof&&k==='depth_of_field')v='On · temporary';
   row(name,v)
 }
}
function offline(e){
 failures++;state=null;
 $('message').textContent=e.message==='Failed to fetch'?'Disconnected. Check Wi-Fi and the Phone tab on your PC.':e.message;
 $('connection').textContent='OFFLINE';$('connection').className='badge';
 $('saved').textContent='Disconnected';
 for(const el of document.querySelectorAll('main input, main button, #restore'))el.disabled=true;
}
$('height').oninput=()=>change({height:+$('height').value});
$('guard').onchange=()=>change({guard:$('guard').checked});
$('restore').onclick=async()=>{
 await live.settle();if(!state?.online)return;
 try{accept(await request('live',{op:'restore',session:state.session}))}catch(e){offline(e)}
};
for(const el of document.querySelectorAll('[data-tab]'))el.onclick=()=>{
 for(const b of document.querySelectorAll('[data-tab]')){
   $(b.dataset.tab).hidden=b!==el;b.classList.toggle('on',b===el)
 }
 window.scrollTo(0,0)
};
let reading=false;
async function sync(){
 if(reading||live.waiting()||document.hidden||failures>=3)return;
 reading=true;
 try{const s=await request('state',{});if(!live.waiting())accept(s)}
 catch(e){if(!live.waiting())offline(e)}
 finally{reading=false}
}
sync();setInterval(sync,1100);document.addEventListener('visibilitychange',sync);
