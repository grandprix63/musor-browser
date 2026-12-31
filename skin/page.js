(()=>{
"use strict";
const $ = id => document.getElementById(id);
const all = selector => [...document.querySelectorAll(selector)];
const defaults = {theme:"plum",art:true,time:true,peak:true,rotate:false,crew:1,edition:5,tone:'classic',askFirst:false,twelve:false,onboarded:false,links:[
  ["Formula 1","https://www.formula1.com/"],["YouTube","https://www.youtube.com/"]
]};
const previousDefaults = new Set(["https://github.com/","https://www.wikipedia.org/","https://www.reddit.com/","https://store.steampowered.com/"]);
function upgrade(old) {
  const next={...structuredClone(defaults),...old};
  if(old && old.edition!==5){
    if(!old.edition && old.theme==="violet")next.theme="plum";
    next.onboarded=false;
  }
  if(old && !old.edition && Array.isArray(old.links)){
    const personal=old.links.filter(([,url])=>!previousDefaults.has(url));
    const fresh=defaults.links.filter(([,url])=>!personal.some(([,u])=>u===url));
    next.links=[...fresh.slice(0,Math.max(0,6-personal.length)),...personal];
  }
  if(![0,1,2].includes(next.crew)) next.crew=1;
  if(!["classic","hype","roast"].includes(next.tone)) next.tone="classic";
  if(!["plum","rose","slate","riot"].includes(next.theme)) next.theme="plum";
  if(!Array.isArray(next.links)) next.links=structuredClone(defaults.links);
  next.links=next.links.filter(a=>Array.isArray(a)&&a.length===2&&a.every(t=>typeof t==="string")).slice(0,6);
  return next;
}
const key = "musor.start.v1";
let cfg, asking = false, who = 1;
let revision=0, initial=true, noticeTimer;
let loading=0;
async function bounded(task,ms){
  let timer;
  try {
    return await Promise.race([task,new Promise((_,reject)=>{
      timer=setTimeout(()=>reject(new Error("No response")),ms);
    })]);
  } finally {clearTimeout(timer);}
}
async function load(){
  if($("welcome").open||$("settings").open)return;
  const before=revision, attempt=++loading;
  let raw,ready=true;
  try {
    raw=typeof window.MusorGetUI==="function" ?
      await bounded(window.MusorGetUI(),2500) : localStorage.getItem(key);
  } catch {ready=false;}
  if(attempt!==loading||before!==revision||$("welcome").open||$("settings").open)return;
  if(ready) {
    try {cfg=upgrade(raw?JSON.parse(raw):null);} catch {cfg=structuredClone(defaults);}
  }
  draw();
  if(!cfg.onboarded&&!document.hidden)showSetup();
  else if(initial&&cfg.onboarded&&!document.hidden){
    initial=false;
    if(cfg.askFirst)mode(true,false);
  }
}
function save() {
  revision++;
  const encoded=JSON.stringify(cfg);
  try {
    if(typeof window.MusorSetUI==="function")window.MusorSetUI(encoded);
    else localStorage.setItem(key,encoded);
  } catch { $("error").textContent="Storage is off. Changes apply to this tab only."; }
  draw();
}
function tick() {
  const now=new Date();
  $("day").textContent=now.toLocaleDateString("en-GB",{weekday:"short",day:"numeric",month:"short"});
  $("clock").textContent=now.toLocaleTimeString("en-GB",{hour:"2-digit",minute:"2-digit",hour12:!!cfg?.twelve});
}
tick(); setInterval(tick,10000);
function website(s) {
  s=s.trim();
  if(!s || /[\s\\]/.test(s))return null;
  const explicit=/^https?:\/\//i.test(s);
  try {
    const u = new URL(explicit?s:"https://"+s);
    if(u.username||u.password||!["http:","https:"].includes(u.protocol))return null;
    if(!explicit&&!u.hostname.includes(".")&&u.hostname!=="localhost"&&!u.hostname.startsWith("["))return null;
    return u.href;
  } catch { return null; }
}
function icon(h) {
  const paths={
    "www.formula1.com":"M2 17l7-8q2-2 5-2h8M7 17l5-5h5l-4 5m4 0 5-7",
    "www.youtube.com":"M6 5h12q4 0 4 4v6q0 4-4 4H6q-4 0-4-4V9q0-4 4-4ZM10 9l5 3-5 3Z",
    "+":"M5 12h14M12 5v14"
  };
  const svg=document.createElementNS("http://www.w3.org/2000/svg","svg"),p=document.createElementNS(svg.namespaceURI,"path");
  svg.setAttribute("viewBox","0 0 24 24");p.setAttribute("d",paths[h]||"M14 3h7v7m0-7L10 14M9 5H4v15h15v-5");svg.append(p);return svg;
}
function draw(){
  document.documentElement.toggleAttribute("data-peak",cfg.peak);
  $("peak").checked=cfg.peak;
  $("twelve").checked=cfg.twelve;$("twelve").disabled=!cfg.time;
  $("askFirst").checked=cfg.askFirst;
  selected("[data-tone]","tone",cfg.tone);
  tick();
  $("rotate").checked=cfg.rotate;$("rotate").disabled=!cfg.peak;
  $("edition").textContent=cfg.peak?"PEAK REBELLION / 1.4":"MUSOR / 1.4";
  $("motto").hidden=!cfg.peak;
  if(!asking)who=cfg.crew;
  if(lastLead!==cfg.crew||lastRotate!==cfg.rotate||lastTone!==cfg.tone)shuffleLine(true);
  document.documentElement.dataset.theme=cfg.theme;
  document.documentElement.toggleAttribute("data-plain",!cfg.art);
  document.querySelector(".hero").hidden=!cfg.art;
  document.querySelector(".date").hidden=!cfg.time;
  $("art").checked=cfg.art;$("showTime").checked=cfg.time;
  all("[data-theme]:not(html)").forEach(b=>b.setAttribute("aria-pressed",String(b.dataset.theme===cfg.theme)));
  $("sites").replaceChildren();$("links").replaceChildren();
  cfg.links.forEach(([title,url],i)=>{
    const href=website(url);if(!href)return;
    const a=document.createElement("a");a.href=href;a.append(icon(new URL(href).hostname),title);
    $("sites").append(a);
    const item=document.createElement("div"),del=document.createElement("button");
    item.className="link";del.textContent="Remove";del.setAttribute("aria-label","Remove "+title);
    del.onclick=()=>{cfg.links.splice(i,1);save();};
    item.append(title,del);$("links").append(item);
  });
  $("add").hidden=cfg.links.length>=6;
}
$("tune").onclick=()=>$("settings").showModal();
$("art").onchange=e=>{cfg.art=e.target.checked;save();};
$("showTime").onchange=e=>{cfg.time=e.target.checked;save();};
$("twelve").onchange=e=>{cfg.twelve=e.target.checked;save();};
$("askFirst").onchange=e=>{cfg.askFirst=e.target.checked;save();};
all("[data-tone]").forEach(b=>b.onclick=()=>{cfg.tone=b.dataset.tone;save();});
all("button[data-theme]").forEach(b=>b.onclick=()=>{cfg.theme=b.dataset.theme;save();});
$("add").onsubmit=e=>{
  e.preventDefault();
  const name=$("title").value.trim(),href=website($("url").value);
  if(!href||!name){$("error").textContent="Enter a name and a valid web address.";return;}
  if(cfg.links.length>=6)return;
  $("error").textContent="";cfg.links.push([name,href]);e.target.reset();save();
};
addEventListener("storage",load);
addEventListener("pageshow",e=>{if(e.persisted)load();});
document.addEventListener("visibilitychange",()=>{if(!document.hidden)load();});

const crew=["George Russell","Tux","Weston McKennie"];
const banter=[
  ["Box, box. You left a tab open in 2022.","Pole position. First search. Absolutely no idea what I came here for.","My engineer says close 12 tabs. I’ve asked for a second opinion.","I’ve been under investigation for track limits since I dragged that tab to the other monitor.","The stewards have deleted that sponsored lap.","We’re a tenth down in sector two. Who’s downloading a game?","Rain in five minutes. Enough time for one more extremely specific search.","I opened a private window. The pit wall immediately asked for a debrief."],
  ["My other browser is a terminal.","I asked for cookies. They sent a contract. I ate the contract.","All this RAM and you still forgot why you opened this tab.","I tried touching grass. Permission denied.","I’m a flightless bird with a downloads folder full of penguin wallpapers. Don’t make this weird.","Someone called me a mascot. I maintain this entire iceberg.","I’ve named the rubber duck in my debugging kit DuckDuckGo.","I keep a backup of my backup. It’s mostly pictures of fish."],
  ["I saw the autoplay button. Straight red.","You take the shot. I’ll mark the trackers.","I lost the ball. Found it in your downloads from March.","That tab’s been warming the bench for a month. Give it a game.","One more replay and I swear I’ll start the homework.","VAR spent six minutes looking at your search. Still no idea what you meant.","That pass was so good I bookmarked it.","If the gaffer asks, the highlights reel is tactical research."]
];
const hype=[
  ["One clean lap. You can argue with the stewards afterwards.","You got out of bed on cold tyres. Respect.","Forget pole. First corner, one move. Go.","You’re quicker than you think. I checked the sector times twice.","Get the ugly first draft down. We’ll call it a qualifying run.","Five minutes of focus. I’ll keep the pit wall quiet."],
  ["You’ve survived every Monday so far. That’s suspiciously good uptime.","One tiny task. Then a snack the size of a printer.","I believe in you. I even gave you write access.","Somebody built a whole operating system for fun. Start with the first line.","Save it. Ship it. Waddle away like a legend.","Your idea has legs. Mine barely clear the floor. Go on."],
  ["Take the shot. I’ll deal with anyone who calls it a cross.","You’re starting today. Get your boots out of the microwave.","You’ve got ninety minutes. We only need one good touch.","Give me that awful first draft. I can work with a bad pass.","Head up. The last ten minutes count just as much as the first ten.","You do the hard bit. I’ve already choreographed the celebration."]
];
const roasts=[
  ["That loading circle has done more laps than you today.","You bookmarked a productivity guide. That’s as close as you got.","I asked for a gap to the car ahead. You gave me a gap in your CV.","You’ve gone wide at Turn One. It was a straight road.","Box, box. We’re changing the strategy. And possibly the driver.","Your fastest sector is closing the laptop when someone walks in.","You opened the same tab twice. We’re investigating an unsafe release.","That search took three attempts. They’re bringing out the safety car."],
  ["You named a folder ‘Sort later’. Archaeologists are on their way.","I found a file called final_FINAL_7. How’s the peace treaty going?","I’ve got two flippers and I still type faster than that.","Your Downloads folder has developed a government.","I’d clear your cache but I’m afraid it’s load-bearing.","I gave you root access. You used it to change the wallpaper.","There are easier ways to waste RAM. I just can’t think of any.","You clicked ‘Remind me tomorrow’ like tomorrow hasn’t got enough problems."],
  ["You paused a 12-second tutorial to check the comments.","Your attention span just requested a transfer.","You’re time-wasting and we’re two goals down.","That attempt was so far off target I just caught it in the car park.","You’d lose a penalty shootout to a traffic cone.","VAR looked at your to-do list. Absolutely no contact.","You put the group project on your back. Then you went for a nap.","You’ve done the warm-up six times. At some point we play football."]
];
const banks={classic:banter,hype,roast:roasts};
const toneNames={classic:"Classic",hype:"Hype me up",roast:"Roast me"};
const paints={plum:"Musor Purple",riot:"Pink Riot",rose:"Wild Grape",slate:"Midnight"};
const paintNotes={
  plum:"The original dark purple. Tux has a spare tin in the freezer.",
  riot:"Raspberry pink and electric violet. Takes over your tabs and toolbar too.",
  rose:"A softer purple for the new tab. Weston calls it the away kit.",
  slate:"Indigo after dark. George insists it’s technically a night race."
};
let draft=null,step=0,lastLead=-1,lastRotate=false,lastTone="",reviewing=false;
let lineIndex=Math.floor(Math.random()*240),voice=1,sampleIndex=0,sampleVoice=1;
function lineFor(tone,i,n){
  const lines=banks[tone][i];
  return lines[n%lines.length];
}
function shuffleLine(reset=false){
  lastLead=cfg.crew;lastRotate=cfg.rotate;lastTone=cfg.tone;
  voice=reset||!cfg.rotate?cfg.crew:(voice+1)%crew.length;
  $("speaker").textContent=crew[voice];
  $("line").textContent=lineFor(cfg.tone,voice,lineIndex);
  if(!cfg.rotate||((voice+1)%3===cfg.crew))lineIndex++;
}
function previewVoice(reset=false){
  if(reset){sampleVoice=draft.crew;sampleIndex=0;}
  else if(draft.rotate){
    sampleVoice=(sampleVoice+1)%crew.length;
    if(sampleVoice===draft.crew)sampleIndex++;
  } else sampleIndex++;
  $("mic").textContent=crew[sampleVoice];
  $("sampleLine").textContent=lineFor(draft.tone,sampleVoice,sampleIndex);
}
const scenes=[
  ["The Rebellious Gang","Pick your ringleader.","Weston stole the armband. George lodged an appeal. Tux has already put it on eBay.","Find my browsers →"],
  ["Tux / Moving day","Bring the good stuff.","“I can get your bookmarks across the border. That folder called New Folder (37) is on you.”","To the paint shop →"],
  ["George Russell / Garage 63","Pick your paint.","“The team gave me a carbon fibre budget. Tux spent it on a frankly irresponsible amount of pink.”","Check the mic →"],
  ["The Rebellious Gang / Pirate radio","How much lip?","Weston’s on the mic. George has a right of reply. The penguin has diplomatic immunity.","Pick the lineup →"],
  ["Weston McKennie / Team sheet","Who’s starting?","“I asked for two wingers. They gave me Formula 1 and YouTube. Fine. At least one of them’s quick.”","Final checks →"],
  ["The Rebellious Gang / Launch control","Last chance to behave.","“George took the wheel. Weston took the aux. I cut the brakes.” — Tux, holding a USB cable","Activate Peak Rebellion →"]
];
let scanID=0;
function chooseSource(key){
  const button=$("bringData");
  button.dataset.source=key;
  selected("#sources button","source",key);
  const choice=all("#sources button").find(b=>b.dataset.source===key);
  button.textContent=choice?"Import from "+choice.textContent+" ↗":"Open import window ↗";
}
async function findBrowsers(){
  const request=++scanID;
  $("rescan").disabled=true;
  $("importHelp").hidden=true;
  $("sources").replaceChildren();
  $("found").textContent="Looking for browsers on this computer…";
  chooseSource("");
  try {
    const sources=JSON.parse(await bounded(window.MusorSources(),8000));
    if(request!==scanID)return;
    if(!Array.isArray(sources))throw new Error("Unavailable");
    $("found").textContent=sources.length?"Browsers found on this computer":"No supported browser profiles found";
    for(const [key,label] of sources){
      const item=document.createElement("button");
      item.dataset.source=key;
      item.textContent=label;
      item.onclick=()=>chooseSource(key);
      $("sources").append(item);
    }
    chooseSource(sources[0]?.[0]||"");
  } catch {
    if(request!==scanID)return;
    $("found").textContent="Scan unavailable. Try the import window.";
    if(typeof window.MusorSources!=="function") $("importHelp").hidden=false;
  } finally {
    if(request===scanID)$("rescan").disabled=false;
  }
}
$("rescan").onclick=findBrowsers;
const panels=all(".stage");
const finalStep=panels.length-1;
document.querySelector(".meter").replaceChildren(...panels.map(()=>document.createElement("i")));
const personalLinks=d=>d.links.filter(([,href])=>!defaults.links.some(([,u])=>u===href));
function selected(selector,attr,value){
  all(selector).forEach(b=>b.setAttribute("aria-pressed",String(b.dataset[attr]===String(value))));
}
function reflect(){
  document.documentElement.dataset.theme=draft.theme;
  selected("[data-lead]","lead",draft.crew);
  selected("[data-paint]","paint",draft.theme);
  selected("[data-radio]","radio",draft.peak?(draft.rotate?"relay":"solo"):"off");
  const lead=["George","Tux","Weston"][draft.crew];
  $("soloLine").textContent=lead+" only";
  $("readback").textContent=!draft.peak?"Quiet new tabs. Ask the gang is still available.":
    draft.rotate?lead+" opens. Click the line to pass the mic around The Rebellious Gang.":
    crew[draft.crew]+" gets the first word on new tabs and in Ask the gang.";
  selected("[data-style]","style",draft.tone);
  selected("[data-start]","start",draft.askFirst?"ask":"web");
  selected("[data-clock]","clock",draft.twelve?"12":"24");
  $("timeOptions").hidden=!$("draftClock").checked;
  $("paintNote").textContent=paintNotes[draft.theme];
  $("banterHint").textContent=draft.peak?"Click the line for another. All jokes are scripted locally.":"Radio silence is on. Pick a voice on screen one to hear these lines on new tabs.";
  $("captainRecap").textContent=crew[draft.crew];
  $("paintRecap").textContent=paints[draft.theme];
  $("toneRecap").textContent=draft.peak?toneNames[draft.tone]+(draft.rotate?" · Whole gang":" · Solo"):"Radio silence";
  $("tabRecap").textContent=(draft.askFirst?"Ask the gang":"Web")+($("draftClock").checked?(draft.twelve?" · 12h":" · 24h"):"");
  $("launch").textContent=step===finalStep&&!draft.peak?"Start quietly →":reviewing?"Back to launch →":scenes[step][3];
  $("back").textContent=reviewing?"← Review":"← Back";
  const boxes=[$("draftF1"),$("draftYT")];
  const full=personalLinks(draft).length+boxes.filter(b=>b.checked).length>=6;
  boxes.forEach(b=>b.disabled=full&&!b.checked);
  $("linkNote").textContent=full?"Six spots filled. Remove a shortcut in Customise to make room.":"Your own shortcuts keep their spots. Edit them later in Customise.";
}
function showStep(i){
  step=i;
  if(step===finalStep)reviewing=false;
  if(i===3)previewVoice(true);
  const [host,headline,cue]=scenes[i];
  $("number").textContent="0"+(i+1)+" / "+String(panels.length).padStart(2,"0");
  $("host").textContent=host;$("headline").textContent=headline;$("cue").textContent=cue;
  panels.forEach((panel,n)=>panel.hidden=n!==i);
  all(".meter i").forEach((bar,n)=>bar.classList.toggle("passed",n<=i));
  $("back").disabled=i===0&&!reviewing;
  reflect();
  $("welcome").scrollTop=0;
  $("headline").focus({preventScroll:true});
}
function showSetup(){
  if($("welcome").open)return;
  draft=structuredClone(cfg);reviewing=false;
  $("activated").hidden=true;
  $("draftArt").checked=draft.art;$("draftClock").checked=draft.time;
  [$("draftF1"),$("draftYT")].forEach((b,i)=>b.checked=draft.links.some(([,url])=>url===defaults.links[i][1]));
  $("importHelp").hidden=true;
  $("welcome").showModal();
  showStep(0);
  findBrowsers();
}
function finishSetup(commit){
  ++scanID;
  if(commit){
    draft.art=$("draftArt").checked;draft.time=$("draftClock").checked;
    const wanted=[$("draftF1").checked,$("draftYT").checked];
    const changed=wanted.some((yes,i)=>yes!==draft.links.some(([,u])=>u===defaults.links[i][1]));
    if(changed)draft.links=[...defaults.links.filter((_,i)=>wanted[i]),...personalLinks(draft)].slice(0,6);
    cfg=draft;
  }
  cfg.onboarded=true;cfg.edition=5;initial=false;
  save();$("welcome").close();draft=null;
  who=cfg.crew;mode(cfg.askFirst);
  if(commit&&cfg.peak){
    $("signature").textContent=["George • The stewards have been politely ignored.","Tux • I signed the paperwork with a wet flipper.","Weston • That’s a straight red. Frame it."][cfg.crew];
    $("activated").hidden=false;
    clearTimeout(noticeTimer);
    noticeTimer=setTimeout(()=>$("activated").hidden=true,3800);
  }
}
$("welcome").oncancel=e=>{e.preventDefault();finishSetup(false);};
$("skip").onclick=()=>finishSetup(false);
$("activated").onclick=()=>$("activated").hidden=true;
$("back").onclick=()=>{if(reviewing)showStep(finalStep);else if(step>0)showStep(step-1);};
$("soundcheck").onclick=()=>previewVoice();
all("[data-edit]").forEach(b=>b.onclick=()=>{reviewing=true;showStep(Number(b.dataset.edit));});
all("[data-style]").forEach(b=>b.onclick=()=>{draft.tone=b.dataset.style;reflect();previewVoice(true);});
all("[data-start]").forEach(b=>b.onclick=()=>{draft.askFirst=b.dataset.start==="ask";reflect();});
all("[data-clock]").forEach(b=>b.onclick=()=>{draft.twelve=b.dataset.clock==="12";reflect();});
$("launch").onclick=()=>{if(reviewing)showStep(finalStep);else if(step<finalStep)showStep(step+1);else finishSetup(true);};
all("[data-lead]").forEach(b=>b.onclick=()=>{draft.crew=Number(b.dataset.lead);reflect();});
all("[data-paint]").forEach(b=>b.onclick=()=>{draft.theme=b.dataset.paint;reflect();});
all("[data-radio]").forEach(b=>b.onclick=()=>{draft.peak=b.dataset.radio!=="off";draft.rotate=b.dataset.radio==="relay";reflect();});
$("draftClock").onchange=$("draftF1").onchange=$("draftYT").onchange=reflect;
$("openSetup").onclick=showSetup;
$("replay").onclick=()=>{$("settings").close();showSetup();};
$("peak").onchange=e=>{cfg.peak=e.target.checked;save();};
$("rotate").onchange=e=>{cfg.rotate=e.target.checked;save();};
$("motto").onclick=()=>shuffleLine();
const intro=["Pit wall here. Try ‘120 mph to km/h’. Or shout ‘Box box’ and see what happens.","I do maths, conversions and the world’s least secure sandwich orders. Try ‘sudo make me a sandwich’.","I’ve got dice, a coin and a very strong opinion about stoppage time. Ask for ‘VAR’."];
function pick(i){
  who=i;$("secret").textContent=["Box box","sudo make me a sandwich","VAR"][i];$("name").textContent=crew[i];$("reply").textContent=intro[i];
  $("fallback").hidden=true;
  all("[data-who]").forEach(b=>b.setAttribute("aria-pressed",String(Number(b.dataset.who)===i)));
}
all("[data-who]").forEach(b=>b.onclick=()=>{pick(Number(b.dataset.who));$("q").focus();});
function mode(a,focus=true){
  asking=a;$("web").setAttribute("aria-pressed",String(!a));$("ask").setAttribute("aria-pressed",String(a));
  document.body.classList.toggle("asking",a);$("crew").hidden=!a;$("sites").hidden=a;
  const label=a?"Ask for maths, conversions, dice or a joke":"Search DuckDuckGo or enter a website";
  $("q").placeholder=label;$("q").setAttribute("aria-label",label);if(focus)$("q").focus();
  if(a)pick(who);
}
$("web").onclick=()=>mode(false);$("ask").onclick=()=>mode(true);
const fmt=x=>Number.isFinite(x)?Number(x.toPrecision(12)).toString():"That’s out of range.";
const replyIndex=[0,0,0],hypeIndex=[0,0,0];
function answer(raw) {
  const s=raw.toLowerCase().trim().replace(/[?!.]+$/,"").replace(/^(what is |what's |calculate |convert )/,"").replace(/\s+/g," ");
  if(/^(box box|box, box|pit stop)$/.test(s))return ["Four tyres. Two seconds. You’re still looking for the tab playing music.","Swapped your tyres for four very round penguins. Grip is questionable.","I’ve been standing here with a water bottle for eleven laps."][who];
  if(s==="make me a sandwich")return "Permission denied. Try ‘sudo make me a sandwich’.";
  if(s==="sudo make me a sandwich")return ["Request received. Sandwich arriving on lap 63.","Granted. Two slices of bread and an entire herring. You have 15 minutes to regret this.","Done. Tux put fish in it. I’d ask for a transfer."][who];
  if(s==="var")return ["We call them stewards here. Same wait, smaller screen.","I checked /var. Mostly logs. One very suspicious breadcrumb.","After careful review, that was clearly a foul. On my lunch break."][who];
  let m=s.match(/^(-?\d+(?:\.\d+)?)\s*(\+|-|\*|x|×|\/|÷|% of)\s*(-?\d+(?:\.\d+)?)$/);
  if(m){
    const a=Number(m[1]),b=Number(m[3]);
    if(!b&&"/÷".includes(m[2]))return "Division by zero? Even the stewards can’t sort that one out.";
    return fmt(({"+":a+b,"-":a-b,"*":a*b,"x":a*b,"×":a*b,"/":a/b,"÷":a/b,"% of":a*b/100})[m[2]]);
  }
  m=s.match(/^(-?\d+(?:\.\d+)?)\s*([a-z°/]+) (?:in|to) ([a-z°/]+)$/);
  if(m){
    const a=Number(m[1]),u=m[2].replace("°",""),v=m[3].replace("°","");
    const units=[{km:1000,mi:1609.344,miles:1609.344,m:1,cm:.01,ft:.3048,in:.0254},{mph:1.609344,kph:1,"km/h":1,"m/s":3.6},{lb:.45359237,lbs:.45359237,kg:1,g:.001},{h:3600,min:60,s:1,ms:.001}];
    for(const set of units)if(Object.hasOwn(set,u)&&Object.hasOwn(set,v))return fmt(a*set[u]/set[v])+" "+v;
    if(u+v==="cf")return fmt(a*1.8+32)+" °F";
    if(u+v==="fc")return fmt((a-32)/1.8)+" °C";
  }
  if(/^(flip (a )?coin|heads or tails|coin flip)$/.test(s))return Math.random()<.5?"Heads.":"Tails.";
  m=s.match(/^(?:roll )?(?:a )?(?:die|dice|d([1-9]\d{0,4}))$/);
  if(m)return "You rolled "+(1+Math.floor(Math.random()*Number(m[1]||6)))+".";
  if(/^(hype me up|peak rebellion|pep talk|motivate me)$/.test(s))return lineFor("hype",who,hypeIndex[who]++);
  if(/^(roast|roast me|heckle me)$/.test(s))return lineFor("roast",who,replyIndex[who]++);
  if(/^(pink riot|pink|why pink)$/.test(s))return ["Pink is faster. We’ve done absolutely no testing on this.","The printer ran out of black. I panicked.","I washed the home kit with a red sock. You’re welcome."][who];
  if(/\bjoke\b/.test(s))return ["I tried being a web developer. Couldn’t handle all the backseat drivers.","I opened 63 tabs. Now I know why they call it a fan club.","My browser saves everything. I’m starting it in goal on Saturday."][who];
  if(/^(hi|hello|hey|help|what can you do)$/.test(s))return intro[who]+" Try ‘flip a coin’ or ‘32 F to C’.";
  if(/\b(reopen|restore|closed tab)\b/.test(s))return "Ctrl + Shift + T brings a closed tab back. No time machine needed.";
  if(/\bprivate (window|tab|browsing)\b/.test(s))return "Ctrl + Shift + P opens a private window.";
  if(/^(time|the time|what time is it)$/.test(s))return new Date().toLocaleTimeString();
  return null;
}
function web(q){location.assign("https://duckduckgo.com/?q="+encodeURIComponent(q));}
$("search").onsubmit=e=>{
  e.preventDefault();const q=$("q").value.trim();if(!q)return;
  if(!asking){const u=website(q);if(u)location.assign(u);else web(q);return;}
  const a=answer(q);
  $("reply").textContent=a?a:["I’ll need a bigger pit crew for that.","That’s outside my tiny penguin brain.","That one went straight over the crossbar."][who];
  $("fallback").hidden=a!==null;
  $("fallback").onclick=()=>web(q);
};
$("q").oninput=()=>{$("fallback").hidden=true;};
all(".examples button").forEach(b=>b.onclick=()=>{$("q").value=b.textContent;$("search").requestSubmit();});

cfg=structuredClone(defaults);load();

})();
