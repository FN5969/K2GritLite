'use strict';
// Field names are the profile keys shared with patch.py.
const GritControls=(()=>{
 const actions=['ads','reload','swap','sprint','impact','breath'];
 const modes=['Standard','Reverse','Combined · HD'];
 const modeText=[
  'Depth of field is blended over motion blur.',
  'Motion blur is blended over depth of field.',
  'The HD path samples depth blur along motion vectors. The Original path uses Reverse.'
 ];
 const sections=[
  ['Aiming down sights',1,'Increase the radius to soften the scene while aiming. Near-field gain scales the effect on nearby surfaces.',
   ['ads','Enable aiming blur'],['ads_radius','ADS blur radius',0,300],['near_gain','Near-field gain',0,300],
   ['ads_mix','Blur strength',0,100],['aim_time','Transition',0,600,' ms']],
  ['Movement & impact',0,'Impact uses a sudden drop of at least 15% of maximum health. Gunfire may trigger it too.',
   ['sprint','Blur the edges while sprinting',null,4],['peripheral','Peripheral blur',0,100],
   ['impact','Heavy damage',null,5],['shock','Impact blur',0,100]],
  ['Lens breathing',0,'A small crop simulates a change in magnification. This also affects the HUD.',
   ['breath','Zoom during transitions'],['zoom','Zoom',0,150,'zoom']],
  ['Weapon detail',2,'Keep nearby surfaces sharp while blurring the background. Reload timing is estimated from input and ammunition.',
   ['reload','During reload'],['duration','Reload time limit',300,4000,' ms'],
   ['swap','On weapon switch',null,3],['swap_time','Switch duration',100,1200,' ms'],['background','Background blur',0,100]],
  ['Depth mask',6,'In the mask preview, the weapon should appear white against a black background. Nearby walls may also appear white.',
   ['cutoff','Depth threshold',0,100,''],['flip','Invert mask']],
  ['Transitions',0,'Controls how the effect fades in and out.',
   ['smooth','Smooth transitions'],['enter','Fade in',0,600,' ms'],['leave','Fade out',0,900,' ms']]
 ];
 const fields=sections.flatMap(row=>row.slice(3));
 const test=id=>id?'<button class="text trial" data-test="'+id+'">'+(id===6?'Mask':'Test')+' · 5s</button>':'';
 function field([key,label,lo,hi]){
   if(lo==null)return '<div class="line optCheck"><label class="assist"><input type="checkbox" id="'+key+'">'+label+'</label>'+test(hi)+'</div>';
   return '<div class="knob"><label for="'+key+'">'+label+'</label><output id="out-'+key+'" for="'+key+'"></output><input type="range" min="'+lo+'" max="'+hi+'" id="'+key+'"></div>'
 }
 function card([name,id,info,...items]){
   return '<div class="pane"><div class="line"><h2>'+name+'</h2>'+test(id)+'</div><p>'+info+'</p>'+items.map(field).join('')+'</div>'
 }
 function create(root,update){
   root.innerHTML='<div class="pane optTop"><div class="line"><label class="assist"><input type="checkbox" id="optics">Enable optics</label><span id="optBadge" class="badge"></span></div>'+
    '<div class="quickset">'+modes.map((v,i)=>'<button data-order="'+i+'">'+v+'</button>').join('')+'</div>'+
    '<p id="orderInfo"></p><p id="optStatus"></p><div id="eventStatus"></div></div>'+
    '<div class="columns builder"><div>'+sections.slice(0,3).map(card).join('')+'</div><div>'+sections.slice(3).map(card).join('')+'</div></div>';
   const by=id=>root.querySelector('#'+id);
   const fieldsWithMain=[['optics'],...fields];
   for(const [key,,lo] of fieldsWithMain){
     const el=by(key);
     if(lo==null)el.onchange=()=>update({[key]:Number(el.checked)});
     else el.oninput=()=>update({[key]:Number(el.value)});
   }
   for(const el of root.querySelectorAll('[data-order]'))el.onclick=()=>update({order:+el.dataset.order,optics:1});
   for(const el of root.querySelectorAll('[data-test]'))el.onclick=()=>update({},+el.dataset.test);
   return (p,s,enabled)=>{
     for(const [key,,lo,hi,unit='%'] of fieldsWithMain){
       const el=by(key);el.disabled=!enabled;
       if(lo==null)el.checked=!!p[key];
       else{
         el.value=p[key];
         el.style.setProperty('--amount',(p[key]-lo)*100/(hi-lo)+'%');
         by('out-'+key).value=unit==='zoom'?(p[key]/100).toFixed(2)+'%':p[key]+unit;
       }
     }
     for(const el of root.querySelectorAll('[data-order]')){
       el.disabled=!enabled;el.classList.toggle('on',+el.dataset.order===p.order);
       el.setAttribute('aria-pressed',String(+el.dataset.order===p.order));
     }
     for(const el of root.querySelectorAll('[data-test]')){
       const i=+el.dataset.test;
       el.disabled=!enabled||!s.online||!p.optics||(i!==6&&!p[actions[i-1]]&&!(i===1&&p.breath));
       el.title='Enable this effect and start the game to preview it.';
     }
     by('orderInfo').textContent=modeText[p.order];
     const msg=[];
     if(!p.optics)msg.push('Optics are off. Your values are retained.');
     else{
       if(s.fxonly)msg.push('Enable Depth of Field in K2XPC.');
       else if(!s.running)msg.push('Lite enables depth of field for this session.');
       if(!s.running&&!s.fxonly&&p.order===2&&!p.post_resolution)msg.push('Original post-processing will switch to 720p for this launch.');
       if(actions.some(k=>p[k])&&s.running&&!s.live)msg.push('Restart with an automatic effect enabled for game events.');
       if(s.running&&p.breath&&!s.screen_ready)msg.push('Restart with lens breathing enabled.');
     }
     if(s.running&&s.temp_hd)msg.push('Temporary 720p remains active until exit.');
     if(s.running&&s.temp_dof)msg.push('Game depth of field stays on until exit.');
     by('optStatus').textContent=msg.join(' ');
     const ev=s.live?.events||0;
     by('eventStatus').textContent=!s.online?'Live tests become available in the game.':!p.optics?'':(ev&1)?
       [(ev&2)?'Aiming':(ev&4)?'Sprinting':'On foot','Reloads '+((ev>>8)&127),'Switches '+((ev>>16)&255),'Hits '+(ev>>>24)].join(' · '):'Waiting for game events';
     by('optBadge').textContent=s.online?'LIVE':p.optics?'ON':'OFF';
     by('optBadge').classList.toggle('online',!!p.optics);
   }
 }
 // Coalesce slider movement. Only send the fields that this device changed.
 function queue(send,receive,fail){
   let pending={},busy=false,timer,preview=0,session=0;
   async function flush(){
     if(busy||(!Object.keys(pending).length&&!preview))return;
     const payload={op:'change',changes:pending,preview,session};
     busy=true;pending={};preview=0;
     try{
       const state=await send(payload);
       if(!Object.keys(pending).length&&!preview)receive(state)
     }catch(e){pending={};preview=0;fail(e)}
     finally{busy=false;if(Object.keys(pending).length||preview)timer=setTimeout(flush,45)}
   }
   return {
     push:(values,test,id)=>{
       Object.assign(pending,values);preview=test||preview;session=id;
       clearTimeout(timer);timer=setTimeout(flush,test?0:55);
     },
     waiting:()=>busy||!!preview||!!Object.keys(pending).length,
     async settle(){while(this.waiting())await new Promise(r=>setTimeout(r,25))}
   }
 }
 return {create,actions,queue};
})();
