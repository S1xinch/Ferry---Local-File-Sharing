package main

import (
	"html/template"
	"net/http"
)

type loginPage struct{ Next, Error string }

// render shows a page in the visitor's language (see i18n.go).
func render(w http.ResponseWriter, r *http.Request, name string, data any) {
	renderIn(w, pickLang("", acceptLang(r)), name, data)
}

func renderIn(w http.ResponseWriter, lang, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Language", lang)
	if err := pagesFor(lang).ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

var pages = template.Must(template.New("").Funcs(pageFuncs).Parse(`
{{define "head"}}<!doctype html>
<html lang="{{lang}}"><head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<meta name="robots" content="noindex">
<link rel="icon" href="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'%3E%3Crect width='32' height='32' rx='6' fill='%231f5fbf'/%3E%3Cpath d='M11 7.5v17M11 7.5h11M11 16h8' stroke='white' stroke-width='3.5' stroke-linecap='round'/%3E%3C/svg%3E">
<style>
/* Calm Blue: neutral until something needs attention. The accent is blue so a
   button never reads as a status; red (out) and amber (low) are only for
   problems, always with a word and a shape. Every text colour passes WCAG AA,
   and --field (input borders) has 3:1 against the background. */
:root{--bg:#f6f6f4;--panel:#fff;--line:#e2e1dc;--text:#1d1d1b;--dim:#5f5e59;--accent:#1f5fbf;--accent-text:#fff;
--out:#b42318;--out-bg:#fdecea;--out-fill:#c4320a;--out-ink:#fff;--low:#8a4a00;--low-bg:#fff4e0;--low-fill:#f5b347;--low-ink:#2b1a00;
--ok:#2e8540;--field:#85847e;--track:#ecebe6;--hover:#f0efea;--sel:#e7eefa;--input:#fff;
--mono:ui-monospace,"Cascadia Mono",Consolas,Menlo,monospace}
@media (prefers-color-scheme:dark){:root{--bg:#161716;--panel:#1f201e;--line:#34352f;--text:#ecebe6;--dim:#a3a29b;--accent:#7aa7ff;--accent-text:#0b1730;
--out:#ff8f80;--out-bg:#3a1c19;--low:#f3b453;--low-bg:#382910;--low-fill:#f3b453;--ok:#4caf68;--field:#75766f;--track:#2c2d29;--hover:#272824;--sel:#1e2a3e;--input:#191a18;color-scheme:dark}}
*{box-sizing:border-box}
body{margin:0;background:var(--bg);color:var(--text);font:14px/1.45 "Segoe UI",system-ui,-apple-system,sans-serif}
main{max-width:860px;margin:0 auto;padding:24px 16px 48px}
a{color:var(--accent)}
.card{background:var(--panel);border:1px solid var(--line);border-radius:6px}
button,.btn{font:inherit;line-height:1.45;color:var(--text);background:var(--panel);border:1px solid var(--line);border-radius:4px;padding:6px 12px;cursor:pointer;text-decoration:none;display:inline-block;white-space:nowrap}
button:hover,.btn:hover{border-color:var(--dim)}
button.primary,.btn.primary{background:var(--accent);border-color:var(--accent);color:var(--accent-text);font-weight:600}
button.danger{color:var(--out)}
button.small,.btn.small{padding:2px 9px;font-size:13px}
button:disabled{opacity:.45;cursor:default;border-color:var(--line)}
input,select,textarea{font:inherit;color:var(--text);background:var(--input);border:1px solid var(--field);border-radius:4px;padding:6px 9px}
textarea{resize:vertical}
:focus-visible,input:focus,select:focus,textarea:focus{outline:2px solid var(--accent);outline-offset:1px}
progress,input[type=checkbox]{accent-color:var(--accent)}
.muted{color:var(--dim)}
.error{color:var(--out)}
</style>
{{end}}

{{define "phone-head"}}<meta name="apple-mobile-web-app-title" content="Ferry">
<script>
// Text in the visitor's language; see i18n.go.
const WORDS={{words}};
function T(s,v){let o=WORDS[s]||s;if(v)for(const k in v)o=o.split('{'+k+'}').join(v[k]);return o}
</script>
<link rel="apple-touch-icon" href="/__ferry/icon.png">
<link rel="manifest" href="/__ferry/manifest.json">
<style>
/* Phones: fingers need 44px targets, and inputs under 16px make iOS zoom in. */
@media (pointer:coarse),(max-width:600px){
button,.btn{min-height:44px;padding:10px 14px}
button.small,.btn.small{min-height:40px;padding:8px 12px;font-size:14px}
input,select,textarea{font-size:16px}
main{padding-left:max(16px,env(safe-area-inset-left));padding-right:max(16px,env(safe-area-inset-right))}
}
</style>{{end}}

{{define "login"}}{{template "head"}}{{template "phone-head"}}<title>{{t "Enter PIN"}}</title></head><body>
<main style="max-width:380px;padding-top:12vh">
<form class="card" method="post" style="padding:24px">
<h1 style="margin:0 0 4px;font-size:22px">{{t "Enter the PIN"}}</h1>
<p class="muted" style="margin:0 0 16px">{{t "It is shown in the Ferry window on the computer you are connecting to."}}</p>
<input name="pin" inputmode="numeric" autocomplete="one-time-code" autofocus required maxlength="12"
 style="width:100%;font:600 28px/1 var(--mono);letter-spacing:6px;padding:12px">
{{if .Error}}<p class="error" style="margin:12px 0 0">{{.Error}}</p>{{end}}
<button class="primary" style="width:100%;margin-top:16px;padding:10px">{{t "Open"}}</button>
</form>
</main></body></html>{{end}}

{{define "offline"}}{{template "head"}}<title>{{t "Website not running"}}</title></head><body>
<main><div class="card" style="padding:24px">
<h1 style="margin:0 0 8px;font-size:22px">{{t "The website is not running"}}</h1>
<p class="muted" style="margin:0">{{t "Nothing is answering on port {port} of the host computer. Start the website there, then reload this page." "port" .Port}}</p>
</div></main></body></html>{{end}}

{{define "visitor-css"}}<style>
nav{display:flex;flex-wrap:wrap;gap:4px;align-items:center;font-size:18px;font-weight:600;margin-bottom:16px}
nav a{text-decoration:none;color:var(--text)}
nav span{color:var(--dim)}
.bar{display:flex;gap:8px;flex-wrap:wrap;margin-bottom:16px;align-items:center}
.bar .grow{flex:1}
#drop{border:2px dashed var(--line);border-radius:6px;padding:20px;text-align:center;margin-bottom:16px;background:var(--panel)}
#drop.over{border-color:var(--accent)}
progress{width:100%;margin-top:10px}
.notice{padding:10px 14px;margin-bottom:16px}
.texts{padding:12px 14px;margin-bottom:16px}
.texts label{display:block;font-weight:600;margin-bottom:6px}
.trow{display:flex;gap:8px;align-items:flex-start}
.trow textarea{flex:1;min-width:0;min-height:38px}
.texts .note{font-size:12px;margin:6px 0 0}
#tlist{list-style:none;margin:0;padding:0}
#tlist li{display:flex;gap:10px;align-items:flex-start;padding:8px 0;border-top:1px solid var(--line)}
#tform[hidden]+#terr+#tlist li:first-child{border-top:0;padding-top:0}
#tlist .msg{flex:1;min-width:0}
#tlist .meta{font-size:12px}
.ttext{white-space:pre-wrap;overflow-wrap:anywhere;max-height:12em;overflow:auto}
.tap-hint{display:none}
@media (pointer:coarse){.drop-hint{display:none}.tap-hint{display:inline}}
/* On a phone the send button stays at the bottom of the screen, under a thumb. */
@media (max-width:600px){
body.can-send main{padding-bottom:calc(96px + env(safe-area-inset-bottom))}
#drop{border:0;padding:0;background:none;text-align:left;margin-bottom:12px}
#drop>p:first-of-type{display:none}
#drop .primary{position:fixed;z-index:5;left:max(16px,env(safe-area-inset-left));right:max(16px,env(safe-area-inset-right));
bottom:calc(16px + env(safe-area-inset-bottom));width:auto;min-height:52px;font-size:16px;box-shadow:0 2px 10px rgba(0,0,0,.25)}
#status:empty{display:none}
nav{font-size:17px}
}
</style>{{end}}

{{define "texts"}}<div class="card texts" id="texts"{{if .ReadOnly}} hidden{{end}}>
<form id="tform"{{if .ReadOnly}} hidden{{end}}>
<label for="tnew">{{t "Send a link or a note"}}</label>
<div class="trow"><textarea id="tnew" rows="1" maxlength="10000" placeholder="{{t "Paste or type it here"}}"></textarea><button class="primary">{{t "Send"}}</button></div>
<p class="muted note">{{t "It shows up in the Ferry window on the computer you are connected to. Everyone with the PIN can read texts sent here."}}</p>
</form>
<p id="terr" class="error" hidden></p>
<ul id="tlist"></ul>
</div>
<script>
(function(){
const box=document.getElementById('texts'),form=document.getElementById('tform'),input=document.getElementById('tnew'),list=document.getElementById('tlist'),err=document.getElementById('terr');
let key='';
const cap=s=>s?s.charAt(0).toUpperCase()+s.slice(1):s;
function linkify(el,text){
  text.split(/(https?:\/\/[^\s<>"]+)/).forEach((part,i)=>{
    if(i%2){const a=document.createElement('a');a.href=part;a.textContent=part;a.target='_blank';a.rel='noopener noreferrer';el.appendChild(a)}
    else if(part)el.appendChild(document.createTextNode(part));
  });
}
// Copying needs a secure page, which a plain Wi-Fi link is not, so fall
// back to selecting the text and copying it the old way.
function copy(text,btn){
  const done=()=>{btn.textContent=T('Copied');setTimeout(()=>{btn.textContent=T('Copy')},1500)};
  const fallback=()=>{
    const t=document.createElement('textarea');t.value=text;t.setAttribute('readonly','');t.style.position='fixed';t.style.opacity='0';
    document.body.appendChild(t);t.select();t.setSelectionRange(0,text.length);
    let ok=false;try{ok=document.execCommand('copy')}catch(e){}
    t.remove();if(ok)done();else btn.textContent=T('Select it and copy');
  };
  if(navigator.clipboard&&window.isSecureContext)navigator.clipboard.writeText(text).then(done,fallback);else fallback();
}
function draw(d){
  const ts=d.texts||[];
  if(ts.length)box.hidden=false;
  const k=ts.map(t=>t.id).join(',');
  if(k===key)return;
  key=k;list.textContent='';
  for(const t of ts){
    const li=document.createElement('li'),msg=document.createElement('div'),meta=document.createElement('div'),body=document.createElement('div'),b=document.createElement('button');
    msg.className='msg';meta.className='muted meta';body.className='ttext';
    meta.textContent=(t.host?T('From the computer sharing this'):T('From {name}',{name:t.from}))+', '+t.time;
    linkify(body,t.text);
    b.type='button';b.className='small';b.textContent=T('Copy');b.onclick=()=>copy(t.text,b);
    msg.append(meta,body);li.append(msg,b);list.appendChild(li);
  }
}
function load(){
  if(document.hidden)return;
  fetch('/__ferry/texts',{cache:'no-store'}).then(r=>r.ok?r.json():null).then(d=>{if(d)draw(d)}).catch(()=>{});
}
form.onsubmit=e=>{
  e.preventDefault();
  const text=input.value;
  if(!text.trim()){input.focus();return}
  fetch('/__ferry/texts',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({text})})
    .then(r=>r.json().then(d=>{if(!r.ok)throw new Error(d.error);input.value='';err.hidden=true;draw(d)}))
    .catch(e=>{err.textContent=e instanceof SyntaxError||e instanceof TypeError?T('Could not send. Check the connection and try again.'):T(cap(e.message));err.hidden=false});
};
input.onkeydown=e=>{if(e.key==='Enter'&&(e.ctrlKey||e.metaKey))form.requestSubmit()};
load();setInterval(load,3000);document.addEventListener('visibilitychange',load);
})();
</script>{{end}}

{{define "upload"}}<form id="drop" method="post" enctype="multipart/form-data">
<input id="pick" type="file" name="files" multiple hidden>
<p style="margin:0 0 10px"><span class="drop-hint">{{t "Drop files here to send them to this folder"}}</span><span class="tap-hint">{{t "Send photos or files to this folder"}}</span></p>
<button type="button" class="primary" onclick="pick.click()"><span class="drop-hint">{{t "Choose files"}}</span><span class="tap-hint">{{t "Send files"}}</span></button>
<progress id="prog" value="0" max="100" hidden></progress>
<p id="status" class="muted" style="margin:8px 0 0"></p>
</form>
<script>
document.body.classList.add('can-send');
const drop=document.getElementById('drop'),pick=document.getElementById('pick'),prog=document.getElementById('prog'),status=document.getElementById('status');
function send(files){
  if(!files.length)return;
  const fd=new FormData();for(const f of files)fd.append('files',f);
  const x=new XMLHttpRequest();x.open('POST',location.pathname);
  prog.hidden=false;status.textContent=files.length===1?T('Uploading 1 file...'):T('Uploading {n} files...',{n:files.length});
  x.upload.onprogress=e=>{if(e.lengthComputable)prog.value=e.loaded/e.total*100};
  x.onload=()=>{if(x.status<400)location.href=x.responseURL;else status.textContent=T('Upload failed: {why}',{why:x.responseText})};
  x.onerror=()=>status.textContent=T('Upload failed, connection lost.');
  x.send(fd);
}
pick.onchange=()=>send(pick.files);
['dragenter','dragover'].forEach(t=>drop.addEventListener(t,e=>{e.preventDefault();drop.classList.add('over')}));
['dragleave','drop'].forEach(t=>drop.addEventListener(t,e=>{e.preventDefault();drop.classList.remove('over')}));
drop.addEventListener('drop',e=>send(e.dataTransfer.files));
</script>{{end}}

{{define "list"}}{{template "head"}}{{template "phone-head"}}<title>{{.Title}}</title>
{{template "visitor-css"}}
<style>
table{width:100%;border-collapse:collapse}
td{padding:8px 12px;border-top:1px solid var(--line)}
tr:first-child td{border-top:0}
tbody tr:hover{background:var(--hover)}
td.name a{text-decoration:none;color:var(--text);word-break:break-word}
td.thumb{width:56px;padding-right:0}
td.thumb a{display:block;width:56px;height:56px;text-decoration:none}
td.thumb img{display:block;width:56px;height:56px;object-fit:cover;border-radius:6px;background:var(--bg)}
.tile{display:grid;place-items:center;width:56px;height:56px;border-radius:4px;background:var(--bg);border:1px solid var(--line);color:var(--dim);font:700 11px/1 "Segoe UI",system-ui,sans-serif;letter-spacing:.04em;text-transform:uppercase}
.tile.dir{background:var(--sel);color:var(--accent)}
td.meta{color:var(--dim);white-space:nowrap;font-size:13px;text-align:right;font-variant-numeric:tabular-nums}
td.act{width:1%;white-space:nowrap}
td.act a{font-size:13px}
th{padding:6px 12px;border-bottom:1px solid var(--line);text-align:left;font-size:13px;font-weight:600;color:var(--dim);white-space:nowrap}
th.meta{text-align:right}
th button{background:none;border:0;padding:0;font:inherit;color:inherit;cursor:pointer}
th button:hover,th[aria-sort] button{color:var(--text)}
th[aria-sort=ascending] button::after{content:" \2191"}
th[aria-sort=descending] button::after{content:" \2193"}
.sortby{display:inline-flex;gap:6px;align-items:center}
@media (max-width:560px){td.meta.date,th.meta.date{display:none}}
@media (pointer:coarse),(max-width:600px){
td{padding:6px 10px}
td.name a{display:block;padding:10px 0}
td.act a{display:inline-block;padding:12px 4px;min-width:44px;text-align:center}
}
.views{display:inline-flex}
.views button{border-radius:0}
.views button:first-child{border-radius:4px 0 0 4px}
.views button:last-child{border-radius:0 4px 4px 0;margin-left:-1px}
.views button.on{background:var(--sel);border-color:var(--accent);color:var(--accent);position:relative}
/* The grid: big thumbnails with the name under each, for folders of photos. */
#files[data-view=grid] table{display:block;padding:8px}
#files[data-view=grid] tbody{display:grid;grid-template-columns:repeat(auto-fill,minmax(112px,1fr));gap:8px}
#files[data-view=grid] tr{display:flex;flex-direction:column;min-width:0}
#files[data-view=grid] tbody tr:hover{background:none}
#files[data-view=grid] td{border:0;padding:0}
#files[data-view=grid] thead,#files[data-view=grid] td.meta,#files[data-view=grid] td.act{display:none}
#files[data-view=grid] td.thumb,#files[data-view=grid] td.thumb a{width:100%;height:auto}
#files[data-view=grid] td.thumb img,#files[data-view=grid] .tile{width:100%;height:auto;aspect-ratio:1}
#files[data-view=grid] td.name a{display:block;padding:4px 2px 2px;font-size:12px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
@media (max-width:600px){#files[data-view=grid] tbody{grid-template-columns:repeat(auto-fill,minmax(96px,1fr));gap:6px}}
</style></head><body><main>
<nav>{{range $i, $c := .Crumbs}}{{if $i}}<span>/</span>{{end}}<a href="{{$c.Href}}">{{$c.Name}}</a>{{end}}</nav>
{{if .Notice}}<div class="card notice">{{.Notice}}</div>{{end}}
<div class="bar"><span class="muted grow">{{t "{n} items" "n" (len .Entries)}}</span>
{{if .Entries}}<label class="sortby muted">{{t "Sort by"}} <select id="sort">
<option value="name">{{t "Name, A to Z"}}</option><option value="-name">{{t "Name, Z to A"}}</option>
<option value="-modified">{{t "Modified, newest first"}}</option><option value="modified">{{t "Modified, oldest first"}}</option>
{{if .HasAdded}}<option value="-added">{{t "Added, newest first"}}</option><option value="added">{{t "Added, oldest first"}}</option>{{end}}
<option value="-size">{{t "Size, largest first"}}</option><option value="size">{{t "Size, smallest first"}}</option>
</select></label>
<span class="views" role="group" aria-label="{{t "Show as"}}"><button type="button" class="small" data-view="list">{{t "List"}}</button><button type="button" class="small" data-view="grid">{{t "Grid"}}</button></span>{{end}}
<a class="btn" href="?zip">{{t "Download all as zip"}}</a>
<a class="btn" href="/__ferry/logout">{{t "Log out"}}</a></div>
{{template "texts" .}}
{{if not .ReadOnly}}{{template "upload" .}}{{end}}
<div class="card" id="files" data-view="{{if .Photos}}grid{{else}}list{{end}}">{{if .Entries}}<table>
<thead><tr><th></th><th data-key="name"><button type="button">{{t "Name"}}</button></th><th class="meta" data-key="size"><button type="button">{{t "Size"}}</button></th>
<th class="meta date" data-key="modified"><button type="button">{{t "Modified"}}</button></th>{{if $.HasAdded}}<th class="meta date" data-key="added"><button type="button">{{t "Added"}}</button></th>{{end}}<th></th></tr></thead>
<tbody>{{range .Entries}}<tr data-name="{{.Name}}" data-dir="{{if .IsDir}}1{{end}}" data-size="{{.Bytes}}" data-modified="{{.ModUnix}}" data-added="{{.AddedUnix}}">
<td class="thumb"><a href="{{.Href}}" tabindex="-1" aria-hidden="true">{{if .Thumb}}<img src="{{.Href}}?thumb" alt="" loading="lazy" decoding="async">{{else if .IsDir}}<span class="tile dir">{{t "Folder"}}</span>{{else}}<span class="tile">{{.Badge}}</span>{{end}}</a></td>
<td class="name"><a href="{{.Href}}">{{.Name}}</a></td>
<td class="meta">{{.Size}}</td>
<td class="meta date">{{.Modified}}</td>
{{if $.HasAdded}}<td class="meta date">{{.Added}}</td>{{end}}
<td class="act">{{if .IsDir}}<a href="{{.Href}}?zip">{{t "zip"}}</a>{{else}}<a href="{{.Href}}?dl">{{t "download"}}</a>{{end}}</td>
</tr>{{end}}</tbody>
</table>{{else}}<p class="muted" style="padding:14px;margin:0">{{t "This folder is empty."}}</p>{{end}}</div>
<script>
(function(){
// List or grid: the visitor's last choice wins over the folder's default.
const files=document.getElementById('files'),btns=document.querySelectorAll('.views button');
function set(v,save){
  files.dataset.view=v;
  btns.forEach(b=>{b.classList.toggle('on',b.dataset.view===v);b.setAttribute('aria-pressed',b.dataset.view===v)});
  if(save)try{localStorage.setItem('ferry-view',v)}catch(e){}
}
let v=files.dataset.view;try{v=localStorage.getItem('ferry-view')||v}catch(e){}
set(v,false);
btns.forEach(b=>b.onclick=()=>set(b.dataset.view,true));

// Sorting happens here in the page, folders always first. "-" means
// newest, largest or Z first. Files with no known added time go last.
const sel=document.getElementById('sort'),body=files.querySelector('tbody');
if(!sel||!body)return;
const coll=new Intl.Collator(undefined,{numeric:true,sensitivity:'base'});
function sortBy(v,save){
  if(![...sel.options].some(o=>o.value===v))v='name';
  sel.value=v;
  const desc=v[0]==='-',key=desc?v.slice(1):v;
  const rows=[...body.rows];
  rows.sort((a,b)=>{
    const da=a.dataset.dir?0:1,db=b.dataset.dir?0:1;
    if(da!==db)return da-db;
    let c=0;
    if(key!=='name'){
      const x=+a.dataset[key],y=+b.dataset[key];
      if(key==='added'&&(!x||!y))c=(!x)-(!y);
      else c=desc?y-x:x-y;
    }
    if(!c){c=coll.compare(a.dataset.name,b.dataset.name);if(key==='name'&&desc)c=-c}
    return c;
  });
  rows.forEach(r=>body.appendChild(r));
  files.querySelectorAll('th[data-key]').forEach(th=>{
    if(th.dataset.key===key)th.setAttribute('aria-sort',desc?'descending':'ascending');else th.removeAttribute('aria-sort');
  });
  if(save)try{localStorage.setItem('ferry-sort',v)}catch(e){}
}
sel.onchange=()=>sortBy(sel.value,true);
// A heading sorts by its column; again flips it. Dates and sizes start newest or largest first.
files.querySelectorAll('th[data-key] button').forEach(b=>b.onclick=()=>{
  const k=b.parentNode.dataset.key,cur=sel.value,first=k==='name'?k:'-'+k;
  sortBy(cur===first?(k==='name'?'-name':k):first,true);
});
let sv='name';try{sv=localStorage.getItem('ferry-sort')||sv}catch(e){}
sortBy(sv,false);
})();
</script>
</main></body></html>{{end}}

{{define "drop"}}{{template "head"}}{{template "phone-head"}}<title>{{t "Send files to {name}" "name" .Title}}</title>
{{template "visitor-css"}}</head><body><main>
<nav><span style="color:var(--text)">{{t "Send files to {name}" "name" .Title}}</span></nav>
{{if .Notice}}<div class="card notice">{{.Notice}} {{t "Thank you."}}</div>{{end}}
<div class="bar"><span class="muted grow">{{t "Files you send go into the folder {name} on the computer running Ferry. You cannot see what is already in it, and nothing there is replaced." "name" .Title}}</span>
<a class="btn" href="/__ferry/logout">{{t "Log out"}}</a></div>
{{template "upload" .}}
{{template "texts" .}}
</main></body></html>{{end}}
`))
