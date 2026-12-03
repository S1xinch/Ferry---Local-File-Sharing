package main

import "html/template"

func init() {
	template.Must(pages.Parse(panelHTML))
}

const panelHTML = `
{{define "panel-locked"}}{{template "head"}}<title>Ferry</title></head><body>
<main style="max-width:460px;padding-top:12vh"><div class="card" style="padding:24px">
<h1 style="margin:0 0 8px;font-size:20px">{{t "Open Ferry again"}}</h1>
<p class="muted" style="margin:0">{{t "This page only works when opened by the Ferry app. Open Ferry from your apps and it will bring you back here."}}</p>
</div></main></body></html>{{end}}

{{define "panel"}}{{template "head"}}<title>Ferry</title>
<style>
/* The window is the app: a header with the pages, then a list on the left and
   a detail panel on the right, and a status bar along the bottom. */
[hidden]{display:none!important}
html,body{height:100%}
body{overflow:hidden}
#intro{position:fixed;inset:0;z-index:40;background:var(--bg);display:none;place-items:center;cursor:pointer;transition:opacity .45s ease}
#intro.play{display:grid}
#intro.out{opacity:0}
#intro svg{width:min(440px,88vw);height:auto;overflow:visible}
#intro .pc{fill:none;stroke:var(--text);stroke-width:3;stroke-linejoin:round;stroke-linecap:round}
#intro .screen{fill:var(--panel);transition:fill .35s ease}
#intro.arrived .screen.to{fill:var(--accent)}
#intro .file{fill:var(--accent)}
#intro .cargo{transition:opacity .25s ease}
#intro.arrived .cargo{opacity:0}
#intro .landed{fill:var(--accent-text);opacity:0;transform:translateY(-6px);transition:opacity .3s ease .1s,transform .3s ease .1s}
#intro.arrived .landed{opacity:1;transform:none}
#intro .wave{fill:none;stroke:var(--accent);stroke-width:3;stroke-linecap:round;opacity:.55}
#intro .waves{animation:drift 1.2s linear infinite}
#intro .ferry{animation:cross 1.7s cubic-bezier(.45,0,.3,1) .25s both}
#intro .bob{animation:bob .9s ease-in-out infinite alternate;transform-box:fill-box;transform-origin:50% 100%}
#intro .hull{fill:var(--text)}
#intro .cabin{fill:var(--panel);stroke:var(--text);stroke-width:2.5}
#intro .stack{fill:var(--accent)}
#intro .name{font:700 22px/1 "Segoe UI",system-ui,-apple-system,sans-serif;fill:var(--text);letter-spacing:.02em;opacity:0;animation:fadein .4s ease 1.6s forwards}
@keyframes cross{from{transform:translateX(0)}to{transform:translateX(158px)}}
@keyframes bob{from{transform:translateY(0) rotate(-2.5deg)}to{transform:translateY(-3px) rotate(2.5deg)}}
@keyframes drift{from{transform:translateX(0)}to{transform:translateX(-40px)}}
@keyframes fadein{to{opacity:1}}
.app.enter{animation:enter .45s ease both}
@keyframes enter{from{opacity:0;transform:translateY(8px)}to{opacity:1;transform:none}}

.app{height:100%;display:flex;flex-direction:column}
.app>header{display:flex;gap:6px;align-items:center;padding:10px 16px;border-bottom:1px solid var(--line);background:var(--panel);flex:none}
.app>header h1{font-size:16px;margin:0 14px 0 0;display:flex;gap:8px;align-items:center}
.logo{width:20px;height:20px;flex:none}
.logo rect{fill:var(--accent)}
.logo path{fill:none;stroke:var(--accent-text);stroke-width:3.5;stroke-linecap:round}
.grow{flex:1}
button.on{background:var(--sel);border-color:var(--accent);color:var(--accent);font-weight:600}
.banner{display:flex;gap:10px;align-items:center;padding:8px 16px;background:var(--sel);border-bottom:1px solid var(--line);flex:none}
.banner span{flex:1}
.app>main.page{display:none;flex:1;min-height:0;max-width:none;margin:0;padding:0}
body[data-page=share] #page-share,body[data-page=receive] #page-receive{display:grid;grid-template-columns:minmax(0,1fr) 380px}
body[data-page=transfer] #page-transfer{display:flex;flex-direction:column}
.list{overflow:auto;min-width:0;min-height:0}
.bar{display:flex;gap:10px;align-items:center;padding:8px 12px;border-bottom:1px solid var(--line);min-height:41px}
.label{font-size:12px;font-weight:600;text-transform:uppercase;letter-spacing:.04em;color:var(--dim);white-space:nowrap}
.sub{color:var(--dim);font-size:12px}
.mono{font-family:var(--mono)}
.empty{padding:48px 24px;text-align:center;color:var(--dim)}
table.files{width:100%;border-collapse:collapse;table-layout:fixed}
table.files th{position:sticky;top:0;z-index:1;background:var(--bg);text-align:left;font-weight:600;color:var(--dim);font-size:12px;text-transform:uppercase;letter-spacing:.04em;padding:7px 12px;border-bottom:1px solid var(--line)}
table.files td{padding:7px 12px;border-bottom:1px solid var(--line);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
table.files .num{text-align:right;font-variant-numeric:tabular-nums}
table.files td.num{color:var(--dim);font-size:13px}
table.files .sz{width:84px}
table.files .dt{width:140px}
table.files .ck{width:34px;padding-right:0}
table.files .addr{width:190px}
table.files td.mono{font-size:13px}
table.files tbody tr:hover{background:var(--hover)}
table.files tr.sel,table.files tr.sel:hover{background:var(--sel)}
table.pick tbody tr,.pane table.files tbody tr{cursor:pointer;user-select:none}
.ico{width:15px;height:15px;vertical-align:-3px;margin-right:8px;color:var(--dim)}
tr.dir .nm{font-weight:600}
aside{border-left:1px solid var(--line);background:var(--panel);overflow:auto;padding:16px;min-width:0;overflow-wrap:anywhere}
aside h2{margin:0 0 2px;font-size:18px}
.stat{display:flex;gap:28px;margin:12px 0 2px;flex-wrap:wrap}
.stat div{color:var(--dim);font-size:12px}
.stat b{display:block;font-size:20px;color:var(--text)}
.stat .pin b{font-family:var(--mono);letter-spacing:.14em;font-size:26px}
.section{font-size:12px;font-weight:600;text-transform:uppercase;letter-spacing:.04em;color:var(--dim);margin:20px 0 6px}
.field{margin:12px 0}
.field>label{display:block;font-weight:600;margin-bottom:3px}
.field input,.field select,.field textarea{width:100%}
.choices{margin:12px 0}
.choices .flabel{display:block;font-weight:600;margin-bottom:3px}
.choices .check{margin:7px 0}
.hint{color:var(--dim);font-size:12px;margin:3px 0 0}
.check{display:flex;gap:9px;align-items:flex-start;margin:12px 0;cursor:pointer}
.check input{margin:3px 0 0;flex:none}
.check .hint{display:block;margin:0}
.row{display:flex;gap:6px}
.row input{flex:1;min-width:0}
.row-btns{display:flex;gap:8px;flex-wrap:wrap;margin-top:18px}
.seg{display:flex;gap:6px;margin:14px 0 4px}
.dot{width:8px;height:8px;border-radius:50%;background:var(--ok);display:inline-block;flex:none}
.state{display:flex;gap:6px;align-items:center;font-size:12px;font-weight:600;color:var(--dim);text-transform:uppercase;letter-spacing:.04em;margin-bottom:4px}
.badge{display:inline-flex;align-items:center;gap:3px;font-size:11px;font-weight:700;line-height:1;padding:3px 5px;border-radius:3px;text-transform:uppercase;letter-spacing:.03em}
.badge svg{width:11px;height:11px;flex:none}
.badge.low{background:var(--low-fill);color:var(--low-ink)}
.badge.out{background:var(--out-fill);color:var(--out-ink)}
.lowtxt{color:var(--low)}
.linkrow{display:grid;grid-template-columns:minmax(0,1fr) auto;gap:14px;align-items:start}
.url{font:13px/1.4 var(--mono);overflow-wrap:anywhere;margin-bottom:8px}
.linkrow img{width:120px;height:120px;display:block;background:#fff;padding:6px;border:1px solid var(--line);border-radius:4px;image-rendering:pixelated}
table.log{width:100%;border-collapse:collapse}
table.log td{padding:5px 4px;font-size:12px;border-bottom:1px solid var(--line);vertical-align:top;overflow-wrap:anywhere}
table.log td:first-child{color:var(--dim);font-variant-numeric:tabular-nums;width:1%;white-space:nowrap;padding-right:10px}
table.log tr:last-child td{border-bottom:0}
.app>footer{display:flex;gap:6px;align-items:center;padding:4px 16px;color:var(--dim);font-size:12px;border-top:1px solid var(--line);background:var(--panel);white-space:nowrap;overflow:hidden;flex:none}
.app>footer span:last-child{overflow:hidden;text-overflow:ellipsis}
.error{margin:10px 0 0;font-size:13px}

.connbar{display:flex;gap:10px;align-items:center;padding:8px 16px;border-bottom:1px solid var(--line);flex:none;min-height:45px}
.connbar>span{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.connbar .on-line{display:flex;gap:6px;align-items:center}
.panes{flex:1;min-height:0;display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1fr)}
.pane{display:flex;flex-direction:column;min-height:0;min-width:0;background:var(--panel)}
.pane+.pane{border-left:1px solid var(--line)}
.pane.drop{outline:2px dashed var(--accent);outline-offset:-3px}
.pane-head{display:flex;gap:6px;align-items:center;padding:8px 12px;border-bottom:1px solid var(--line)}
.pane-head .label{margin-right:4px}
.pane-head input{flex:1;min-width:0;font:12px var(--mono);padding:4px 7px}
.pane-list{flex:1;overflow:auto;min-height:0}
.pane table.files th{background:var(--panel)}
.pane-foot{display:flex;gap:6px;align-items:center;padding:8px 12px;border-top:1px solid var(--line);flex-wrap:wrap}
.pane-msg{padding:32px 16px;color:var(--dim);text-align:center}
.files .dirbtn{background:none;border:0;padding:0;color:var(--text);font-weight:600;cursor:pointer;max-width:calc(100% - 23px);overflow:hidden;text-overflow:ellipsis;white-space:nowrap;text-align:left;vertical-align:bottom;border-radius:2px}
.files .dirbtn:hover{text-decoration:underline}
.queue{flex:none;border-top:1px solid var(--line);background:var(--panel);max-height:200px;overflow:auto}
.queue .bar{position:sticky;top:0;background:var(--panel);z-index:1}
.queue h3{margin:0;font-size:14px}
table.q{width:100%;border-collapse:collapse;table-layout:fixed;font-size:13px}
table.q td{padding:6px 12px;border-bottom:1px solid var(--line);white-space:nowrap;overflow:hidden;text-overflow:ellipsis;vertical-align:middle}
table.q .dirn{width:100px;font-size:12px;font-weight:600;color:var(--dim);text-transform:uppercase;letter-spacing:.04em}
table.q .mt{width:150px}
table.q .st{width:140px;text-align:right;color:var(--dim);font-variant-numeric:tabular-nums}
table.q .act{width:100px;text-align:right;text-overflow:clip}
table.q tr.has-err td{border-bottom:0}
table.q tr.err td{padding-top:0;color:var(--out);font-size:12px;white-space:normal}
.meter{height:4px;background:var(--track);border-radius:2px;overflow:hidden}
.meter i{display:block;height:100%;width:0;background:var(--ok);border-radius:2px}

dialog{border:1px solid var(--line);border-radius:6px;background:var(--panel);color:var(--text);padding:0;width:min(480px,92vw);max-height:88vh;overflow-wrap:anywhere}
dialog::backdrop{background:rgba(0,0,0,.35)}
dialog form{padding:18px 20px}
dialog h3{margin:0 0 10px;font-size:16px}
.two{display:grid;grid-template-columns:1fr 1fr;gap:10px}
.two.port{grid-template-columns:minmax(0,1fr) 96px}
.two .field{margin:0 0 12px}
.dlg-btns{display:flex;gap:8px;align-items:center;margin-top:18px}
.fp{font:12px/1.5 var(--mono);overflow-wrap:anywhere;background:var(--bg);border:1px solid var(--line);border-radius:4px;padding:8px 10px;margin:8px 0}
.recent{display:flex;flex-wrap:wrap;gap:6px}
.recent .item{display:inline-flex;border:1px solid var(--line);border-radius:4px;overflow:hidden}
.recent .item button{border:0;border-radius:0;font-size:13px;padding:3px 9px}
.recent .item button+button{border-left:1px solid var(--line);color:var(--dim)}
.plain-list{list-style:none;margin:6px 0 0;padding:0}
.plain-list li{display:flex;justify-content:space-between;align-items:center;gap:10px;padding:6px 0;border-top:1px solid var(--line);font-size:13px}
.plain-list li:last-child{border-bottom:1px solid var(--line)}
.logbox{max-height:150px;overflow:auto;border:1px solid var(--line);border-radius:4px;padding:2px 8px}
#tnew{width:100%;min-height:56px}
.plain-list li.tmsg{align-items:flex-start}
.tmsg>div{min-width:0}
.ttext{white-space:pre-wrap;overflow-wrap:anywhere;max-height:8em;overflow:auto;margin-top:2px}
#toast{position:fixed;bottom:36px;left:50%;transform:translateX(-50%);background:var(--text);color:var(--bg);padding:8px 14px;border-radius:4px;max-width:80vw;display:none;z-index:20}
#toast.show{display:block}
#toast.err{background:var(--out-fill);color:var(--out-ink)}
#offline{position:fixed;inset:0;background:rgba(0,0,0,.45);display:none;place-items:center;z-index:30;padding:16px}
#offline.show{display:grid}
#offline>div{background:var(--panel);border:1px solid var(--line);border-radius:6px;padding:18px 20px;max-width:420px}

@media (max-width:760px){
  body{overflow:auto}
  .app{height:auto;min-height:100%}
  .app>header{flex-wrap:wrap}
  body[data-page=share] #page-share,body[data-page=receive] #page-receive{grid-template-columns:1fr}
  .list{max-height:45vh}
  aside{border-left:0;border-top:1px solid var(--line)}
  .panes{grid-template-columns:1fr}
  .pane{height:360px}
  .pane+.pane{border-left:0;border-top:1px solid var(--line)}
  table.files .dt,table.q .mt{display:none}
}
</style></head>
<body data-page="share">
<svg width="0" height="0" style="position:absolute" aria-hidden="true">
<symbol id="i-folder" viewBox="0 0 16 16"><path d="M1.75 3.5h4.1l1.6 1.6h6.8v7.4H1.75z" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linejoin="round"/></symbol>
<symbol id="i-file" viewBox="0 0 16 16"><path d="M3.75 1.75h5.5l3 3v9.5h-8.5zM9.25 1.75v3h3" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linejoin="round"/></symbol>
</svg>
<div id="intro" aria-hidden="true" title="{{t "Click to skip"}}">
<svg viewBox="0 0 420 190">
<defs><clipPath id="sea"><rect x="96" y="100" width="228" height="40"/></clipPath></defs>
<g>
<rect class="screen" x="18" y="40" width="78" height="54" rx="5"/>
<rect class="pc" x="18" y="40" width="78" height="54" rx="5"/>
<path class="pc" d="M57 94v14M40 110h34"/>
<path class="file" d="M44 58h12l4 4h14v18H44z"/>
</g>
<g>
<rect class="screen to" x="324" y="40" width="78" height="54" rx="5"/>
<rect class="pc" x="324" y="40" width="78" height="54" rx="5"/>
<path class="pc" d="M363 94v14M346 110h34"/>
<path class="landed" d="M350 58h12l4 4h14v18H350z"/>
</g>
<g clip-path="url(#sea)"><g class="waves">
<path class="wave" d="M80 122q10-7 20 0t20 0 20 0 20 0 20 0 20 0 20 0 20 0 20 0 20 0 20 0 20 0 20 0"/>
<path class="wave" d="M60 134q10-7 20 0t20 0 20 0 20 0 20 0 20 0 20 0 20 0 20 0 20 0 20 0 20 0 20 0 20 0"/>
</g></g>
<g class="ferry"><g class="bob">
<rect class="stack" x="124" y="90" width="7" height="12" rx="1.5"/>
<rect class="cabin" x="112" y="100" width="30" height="13" rx="2"/>
<path class="hull" d="M101 113h52l-7 11h-39z"/>
<path class="file cargo" d="M120 103h5l1.5 1.5h6v6.5h-12.5z"/>
</g></g>
<text class="name" x="210" y="172" text-anchor="middle">Ferry</text>
</svg>
</div>

<div class="app">
<header>
<h1><svg class="logo" viewBox="0 0 32 32" aria-hidden="true"><rect width="32" height="32" rx="6"/><path d="M11 7.5v17M11 7.5h11M11 16h8"/></svg>Ferry</h1>
<nav aria-label="{{t "Pages"}}" style="display:contents">
<button type="button" data-go="share" class="on" aria-current="page">{{t "Share"}}</button>
<button type="button" data-go="receive">{{t "Receive"}}</button>
<button type="button" data-go="transfer">{{t "Transfer files"}}</button>
</nav>
<span class="grow"></span>
<button type="button" id="open-settings">{{t "Settings"}}</button>
</header>

<div class="banner" id="update" hidden><span id="update-text"></span>
<button type="button" class="primary" id="update-go">{{t "Restart to update"}}</button><button type="button" id="update-later">{{t "Later"}}</button></div>

<main class="page" id="page-share">
<div class="list">
<div class="bar"><span class="label" id="preview-label">{{t "What visitors see"}}</span><span class="sub grow" id="preview-count"></span><button type="button" class="small" id="preview-refresh">{{t "Refresh"}}</button></div>
<div id="preview"></div>
</div>
<aside>
<div id="setup">
<h2 id="setup-title">{{t "Share a folder"}}</h2>
<div class="sub">{{t "Anyone with the link and the PIN can open it in a browser."}}</div>
<p class="hint" id="stopped" hidden></p>
<div class="seg"><button type="button" data-mode="files">{{t "A folder"}}</button><button type="button" data-mode="site">{{t "A website"}}</button></div>
<div id="files-opts">
<div class="field"><label for="folder">{{t "Folder"}}</label>
<div class="row"><input type="text" id="folder" placeholder="{{t "Choose a folder, or paste its path"}}"><button type="button" id="browse">{{t "Browse"}}</button></div></div>
<div class="choices" role="radiogroup" aria-labelledby="access-label"><span class="flabel" id="access-label">{{t "Visitors can"}}</span>
<label class="check"><input type="radio" name="access" value="view"><span>{{t "Open and download files"}}</span></label>
<label class="check"><input type="radio" name="access" value="upload"><span>{{t "Open, download and upload files"}}<span class="hint">{{t "Nothing in the folder is ever replaced by an upload."}}</span></span></label>
<label class="check"><input type="radio" name="access" value="drop"><span>{{t "Only upload files"}}<span class="hint">{{t "They cannot see what is in the folder. Handy for collecting photos from a group."}}</span></span></label>
</div>
<label class="check"><input type="checkbox" id="keeppin"><span>{{t "Keep the same PIN when sharing starts again"}}<span class="hint">{{t "Needed if another computer keeps a copy of this folder up to date."}}</span></span></label>
</div>
<div id="site-opts" hidden>
<div class="field"><label for="target">{{t "Port your website is running on"}}</label>
<input type="number" id="target" min="1" max="65535" style="width:140px">
<p class="hint">{{t "Start the website on this computer first. Common ports: 3000, 5173, 8000."}}</p></div>
</div>
<label class="check"><input type="checkbox" id="internet"><span>{{t "Also allow access from outside this Wi-Fi"}}<span class="hint">{{t "Gives a free link that works anywhere. Visitors still need the PIN."}}</span></span></label>
<div class="field"><label for="stopafter">{{t "Stop sharing by itself"}}</label>
<select id="stopafter" style="width:auto">
<option value="0">{{t "Never, I will stop it"}}</option>
<option value="15">{{t "After 15 minutes"}}</option>
<option value="60">{{t "After 1 hour"}}</option>
<option value="240">{{t "After 4 hours"}}</option>
<option value="1440">{{t "After 1 day"}}</option>
</select></div>
<div class="field"><label for="limit">{{t "Speed limit"}}</label>
<select id="limit" style="width:auto">
<option value="0">{{t "No limit"}}</option>
<option value="1">{{t "1 MB a second"}}</option>
<option value="5">{{t "5 MB a second"}}</option>
<option value="10">{{t "10 MB a second"}}</option>
<option value="25">{{t "25 MB a second"}}</option>
</select>
<p class="hint">{{t "For everyone together. Use it if sharing slows down the internet for others at home."}}</p></div>
<p class="error" role="alert" id="err" hidden></p>
<div class="row-btns"><button type="button" class="primary" id="start">{{t "Start sharing"}}</button></div>
</div>

<div id="live" hidden>
<div class="state"><span class="dot"></span>{{t "Sharing now"}}</div>
<h2 id="live-name"></h2>
<div class="sub mono" id="what"></div>
<div class="stat"><div class="pin">{{t "PIN"}}<b id="pin"></b></div><div id="uploads-stat">{{t "Uploads"}}<b id="uploads-val"></b></div><div id="ends-stat" hidden>{{t "Stops in"}}<b id="ends-val"></b></div></div>
<p class="hint">{{t "Visitors type the PIN when they open the link."}}</p>
<div id="links"></div>
<p class="hint" id="net" hidden></p>
<p class="hint" style="margin-top:10px">{{t "Scanning a code logs in without the PIN, so only show codes to people you trust. Keep this computer awake while sharing."}}</p>
<div class="section">{{t "Visitors"}}</div>
<table class="log"><tbody id="visitors"></tbody></table>
<div id="text-box">
<div class="section">{{t "Text"}}</div>
<textarea id="tnew" rows="2" maxlength="10000" placeholder="{{t "Paste a link or a note to show visitors"}}"></textarea>
<div class="row-btns" style="margin-top:6px"><button type="button" class="small primary" id="tsend">{{t "Send"}}</button><button type="button" class="small" id="tclear" hidden>{{t "Clear all"}}</button></div>
<p class="hint">{{t "Visitors see texts on their page and, if they can upload, can send you some back. Everyone with the PIN can read them. They are gone when sharing stops."}}</p>
<ul class="plain-list" id="texts"></ul>
</div>
<div class="section">{{t "Recent activity"}}</div>
<table class="log"><tbody id="log"></tbody></table>
<div class="row-btns"><button type="button" class="danger" id="stop">{{t "Stop sharing"}}</button></div>
</div>
</aside>
</main>

<main class="page" id="page-receive">
<div class="list">
<div class="bar"><span class="label">{{t "Computers on this Wi-Fi"}}</span><span class="sub grow" id="found-sum"></span><button type="button" class="small" id="find">{{t "Look again"}}</button></div>
<table class="files pick" id="found-table" hidden><thead><tr><th style="width:30%">{{t "Computer"}}</th><th>{{t "Shared folder"}}</th><th class="addr">{{t "Address"}}</th></tr></thead><tbody id="found"></tbody></table>
<div class="empty" id="found-empty">{{t "Ferry looks for other computers sharing a folder on this Wi-Fi."}}</div>
</div>
<aside>
<div id="receive-setup">
<h2>{{t "Keep a folder up to date"}}</h2>
<div class="sub">{{t "Copies a folder shared by another Ferry computer and keeps it the same."}}</div>
<div class="field"><label for="server">{{t "Address of the other computer"}}</label>
<input type="text" id="server" class="mono" placeholder="{{t "For example 192.168.1.20:8080"}}" autocomplete="off" spellcheck="false">
<p class="hint">{{t "Pick a computer from the list, or type the address shown in the Ferry window on it. Both computers need to be on the same Wi-Fi."}}</p></div>
<div class="field"><label for="rfolder">{{t "Folder to keep up to date"}}</label>
<div class="row"><input type="text" id="rfolder" placeholder="{{t "Choose a folder, or paste its path"}}"><button type="button" id="rbrowse">{{t "Browse"}}</button></div></div>
<div class="field"><label for="rpin">{{t "PIN from the other computer"}}</label>
<input type="text" id="rpin" class="mono" inputmode="numeric" autocomplete="off" maxlength="12" style="width:140px"></div>
<p class="hint">{{t "Files in this folder are kept the same as on the other computer, so changes you make to them here are overwritten. Files removed there move to a folder called .ferry-removed here. Files you put in this folder yourself are left alone."}}</p>
<p class="error" role="alert" id="rerr" hidden></p>
<div class="row-btns"><button type="button" class="primary" id="rstart">{{t "Start receiving"}}</button></div>
</div>

<div id="mirror-live" hidden>
<div class="state" id="mirror-state"></div>
<h2 id="mirror-name"></h2>
<div class="sub mono" id="mirror-what"></div>
<div class="stat"><div>{{t "Files there"}}<b id="m-files"></b></div><div>{{t "Updated"}}<b id="m-changed"></b></div><div>{{t "Moved aside"}}<b id="m-removed"></b></div></div>
<p class="hint" id="mirror-status"></p>
<div class="row-btns"><button type="button" class="danger" id="mirror-stop">{{t "Stop receiving"}}</button></div>
<div id="removed-box" hidden>
<div class="section">{{t "Replaced and removed"}}</div>
<p class="hint" style="margin-top:0">{{t "Files Ferry moved aside in this folder. Restore puts one back. They are cleared out after 30 days unless you change that in Settings."}}</p>
<ul class="plain-list" id="removed-list"></ul>
</div>
</div>
</aside>
</main>

<main class="page" id="page-transfer">
<div class="connbar">
<span class="grow sub" id="conn-off">{{t "Copy files to and from an FTP or SFTP server, like a website host, a NAS drive or a Raspberry Pi."}}</span>
<span class="grow on-line" id="conn-on" hidden><span class="dot"></span><span>{{t "Connected to"}} <b id="clabel"></b> <span class="sub" id="cproto-label"></span></span></span>
<button type="button" class="primary small" id="open-connect">{{t "Connect to a server"}}</button>
<button type="button" class="small" id="disconnect" hidden>{{t "Disconnect"}}</button>
</div>
<div class="panes">
<div class="pane" id="pane-local" data-side="local">
<div class="pane-head"><span class="label">{{t "This computer"}}</span><button type="button" class="small" data-act="up" title="{{t "Folder above"}}">{{t "Up"}}</button><input type="text" data-act="path" spellcheck="false" aria-label="{{t "Folder on this computer"}}"><button type="button" class="small" data-act="refresh">{{t "Refresh"}}</button></div>
<div class="pane-list"></div>
<div class="pane-foot"><button type="button" class="small" data-act="mkdir">{{t "New folder"}}</button><button type="button" class="small" data-act="rename">{{t "Rename"}}</button><button type="button" class="small danger" data-act="delete">{{t "Delete"}}</button><span class="sub grow count" style="text-align:right"></span><button type="button" class="primary small" data-act="send">{{t "Upload to server"}}</button></div>
</div>
<div class="pane" id="pane-remote" data-side="remote">
<div class="pane-head"><span class="label">{{t "Server"}}</span><button type="button" class="small" data-act="up" title="{{t "Folder above"}}">{{t "Up"}}</button><input type="text" data-act="path" spellcheck="false" aria-label="{{t "Folder on the server"}}"><button type="button" class="small" data-act="refresh">{{t "Refresh"}}</button></div>
<div class="pane-list"></div>
<div class="pane-foot"><button type="button" class="small" data-act="mkdir">{{t "New folder"}}</button><button type="button" class="small" data-act="rename">{{t "Rename"}}</button><button type="button" class="small danger" data-act="delete">{{t "Delete"}}</button><span class="sub grow count" style="text-align:right"></span><button type="button" class="primary small" data-act="send">{{t "Download here"}}</button></div>
</div>
</div>
<div class="queue" id="xfer-queue" hidden>
<div class="bar"><h3>{{t "Transfers"}}</h3><span class="sub grow" id="q-sum"></span><button type="button" class="small" id="q-resume" hidden>{{t "Resume all"}}</button><button type="button" class="small" id="q-cancel">{{t "Cancel all"}}</button><button type="button" class="small" id="q-clear">{{t "Clear finished"}}</button></div>
<table class="q"><tbody id="queue"></tbody></table>
</div>
</main>

<footer id="foot"></footer>
</div>

<dialog id="settings"><form method="dialog">
<div style="display:flex;gap:10px;align-items:baseline"><h3 class="grow">{{t "Settings"}}</h3><span class="sub" id="prefs-saved"></span></div>
<div{{if lt (len .Languages) 2}} hidden{{end}}><!-- shown once there is more than English -->
<div class="section" style="margin-top:4px">{{t "Language"}}</div>
<div class="field"><select id="language" style="width:auto" aria-label="{{t "Language"}}"><option value="">{{t "Same as this computer"}}</option>{{range .Languages}}<option value="{{.code}}">{{.name}}</option>{{end}}</select></div>
</div>
<div class="section">{{t "Starting Ferry"}}</div>
{{if .ShareMenu}}<label class="check"><input type="checkbox" id="sharemenu"><span>{{t "Show Share with Ferry when I right-click a folder"}}<span class="hint">{{t "In File Explorer. On Windows 11 it is under Show more options."}}</span></span></label>{{end}}
{{if .Mac}}<p class="hint">{{t "To share a folder from Finder, right-click it and choose Quick Actions or Services, then Share with Ferry."}}</p>{{end}}
<label class="check"><input type="checkbox" id="openatlogin"><span>{{t "Open Ferry when I sign in to this computer"}}<span class="hint">{{t "Ferry opens its window when you sign in, so it is ready to share."}}</span></span></label>
<div class="section">{{t "Notifications"}}</div>
<p class="hint">{{t "Ferry tells you in a notification, unless its window is in front."}}</p>
<label class="check"><input type="checkbox" data-note="uploads"><span>{{t "Someone sends you files"}}</span></label>
<label class="check"><input type="checkbox" data-note="texts"><span>{{t "Someone sends you a text"}}</span></label>
<label class="check"><input type="checkbox" data-note="transfers"><span>{{t "Transfers that took a while are finished"}}</span></label>
<label class="check"><input type="checkbox" data-note="update"><span>{{t "An update is ready to install"}}</span></label>
<div class="section">{{t "Updates"}}</div>
<div style="display:flex;gap:8px;align-items:center"><span class="grow">{{t "This is Ferry {version}." "version" .Version}}</span>
<button type="button" class="small" id="check">{{t "Check for updates"}}</button><button type="button" class="small primary" id="check-install" hidden>{{t "Restart to update"}}</button></div>
<p class="hint" id="check-status"></p>
<label class="check"><input type="checkbox" id="autoupdate"><span>{{t "Check for updates automatically"}}<span class="hint">{{t "When Ferry opens and every 6 hours while it runs. Nothing is installed until you choose to restart."}}</span></span></label>
<div class="section">{{t "Network"}}</div>
<label class="check"><input type="checkbox" id="findable"><span>{{t "Let other computers on this Wi-Fi find this one"}}<span class="hint">{{t "Only while you share a folder. They still need the PIN to open it."}}</span></span></label>
<div class="field"><label for="port">{{t "Sharing port"}}</label>
<input type="number" id="port" min="1024" max="65535" placeholder="{{t "Automatic"}}" style="width:160px">
<p class="hint">{{t "Leave empty to pick one automatically. Set a port if you want the address for this computer to stay the same each time. Used the next time sharing starts."}}</p></div>
<p class="error" role="alert" id="prefs-err" hidden></p>
<div class="section">{{t "Receiving"}}</div>
<label class="check"><input type="checkbox" id="keepremoved"><span>{{t "Keep replaced and removed files forever"}}<span class="hint">{{t "Otherwise files in .ferry-removed are cleared out after 30 days."}}</span></span></label>
<div class="section">{{t "Transfer files"}}</div>
<div class="field"><label for="parallel">{{t "Transfers at the same time"}}</label>
<select id="parallel" style="width:auto"><option value="1">1</option><option value="2">2</option><option value="3">3</option></select>
<p class="hint">{{t "More at once is often faster with many small files. Some servers only allow one connection; Ferry notices and slows down by itself."}}</p></div>
<div class="section">{{t "Trusted servers"}}</div>
<p class="hint">{{t "Servers you chose to trust on the Transfer files page. Remove one if its owner tells you its key or certificate changed."}}</p>
<ul class="plain-list" id="trusted"></ul>
<div class="section">{{t "Activity"}}</div>
<div class="logbox"><table class="log"><tbody id="all-log"></tbody></table></div>
<div class="section">{{t "About"}}</div>
<p class="hint">{{t "Ferry keeps its settings on this computer only."}} <a href="https://github.com/S1xinch/Ferry---Local-File-Sharing/releases" target="_blank" rel="noopener">{{t "See what changed in each version"}}</a>. {{t "Something not working, or an idea?"}} <a href="https://github.com/S1xinch/Ferry---Local-File-Sharing/issues/new/choose" target="_blank" rel="noopener">{{t "Tell me on GitHub"}}</a>.</p>
<div style="display:flex;gap:8px;align-items:center"><span class="grow hint" style="margin:0">{{t "Reporting a problem? Copy the details and paste them into your message. Login codes and your user folder name are left out."}}</span><button type="button" class="small" id="copy-details">{{t "Copy details"}}</button></div>
<div class="dlg-btns"><button type="button" class="danger" id="quit">{{t "Quit Ferry"}}</button><span class="grow"></span><button class="primary" value="done">{{t "Done"}}</button></div>
</form></dialog>

<dialog id="connect-dlg"><form id="cform" autocomplete="off">
<h3>{{t "Connect to a server"}}</h3>
<div class="field"><label for="cproto">{{t "Kind of server"}}</label>
<select id="cproto">
<option value="sftp">{{t "SFTP (SSH)"}}</option>
<option value="ftpes">{{t "FTP over TLS"}}</option>
<option value="ftps">{{t "FTPS (implicit TLS)"}}</option>
<option value="ftp">{{t "FTP, not encrypted"}}</option>
</select>
<p class="hint" id="cproto-hint"></p></div>
<div class="two port"><div class="field"><label for="chost">{{t "Server"}}</label><input type="text" id="chost" placeholder="ftp.example.com" spellcheck="false"></div>
<div class="field"><label for="cport">{{t "Port"}}</label><input type="number" id="cport" min="1" max="65535" placeholder="22"></div></div>
<div class="two"><div class="field"><label for="cuser">{{t "User name"}}</label><input type="text" id="cuser" spellcheck="false" autocapitalize="off"></div>
<div class="field"><label for="cpass">{{t "Password"}}</label><input type="password" id="cpass"></div></div>
<label class="check"><input type="checkbox" id="cremember"><span>{{t "Remember password"}}<span class="hint" id="cremember-hint">{{t "Kept in this computer's own password store, not in Ferry's files."}}</span></span></label>
<div id="recent-box" hidden><div class="section" style="margin-top:4px">{{t "Recent connections"}}</div>
<div class="recent" id="recent"></div>
<p class="hint" style="margin-top:6px">{{t "Ferry remembers the server, user name and last folder. A connection marked Saved connects in one click."}}</p></div>
<p class="error" role="alert" id="connect-err" hidden></p>
<div class="dlg-btns"><span class="grow"></span><button type="button" id="connect-cancel">{{t "Cancel"}}</button><button type="submit" class="primary" id="connect">{{t "Connect"}}</button></div>
</form></dialog>

<dialog id="trust-dlg"><form method="dialog">
<h3 id="trust-title">{{t "New server"}}</h3>
<p id="trust-text" style="margin:0"></p>
<div class="fp" id="trust-fp"></div>
<p class="hint">{{t "Only trust it if this is the server you meant to reach. Ferry remembers your answer and warns you if this ever changes."}}</p>
<div class="dlg-btns"><span class="grow"></span><button type="button" id="trust-no">{{t "Cancel"}}</button><button type="button" class="primary" id="trust-yes">{{t "Trust and connect"}}</button></div>
</form></dialog>

<dialog id="ask"><form onsubmit="return false">
<h3 id="ask-title"></h3>
<p id="ask-text" style="margin:0;white-space:pre-line"></p>
<input type="text" id="ask-input" spellcheck="false" style="width:100%;margin-top:10px" aria-labelledby="ask-title" hidden>
<div class="dlg-btns"><span class="grow"></span><button type="button" id="ask-no">{{t "Cancel"}}</button><button type="button" id="ask-ok">{{t "OK"}}</button></div>
</form></dialog>

<div id="toast" role="status" aria-live="polite"></div>
<div id="offline"><div><b>{{t "Ferry is not running"}}</b><p id="offline-text" style="margin:6px 0 0"></p></div></div>

<script>
var $ = function (id) { return document.getElementById(id); };
var version = {{.Version}};
// Text in the window's language; see i18n.go. T("{n} files", {n: 3}).
var WORDS = {{words}};
function T(s, v) {
  var o = WORDS[s] || s;
  if (v) Object.keys(v).forEach(function (k) { o = o.split("{" + k + "}").join(v[k]); });
  return o;
}
function Tn(n, one, many) { return n === 1 ? T(one) : T(many, {n: n}); }
var mode = "files", formFilled = false, firstRender = true, lastLinks = "", running = false, receiving = false, last = null;
var previewFolder = "", closing = "", laterVersion = "", lastActivity = "", visitorsKey = "", textsKey = "", lastTextId = -1;
var BADGE_LOW = '<span class="badge low"><svg viewBox="0 0 12 12" aria-hidden="true"><path d="M6 1.2L11.2 10.5H0.8Z" fill="currentColor" opacity=".25"/><path d="M6 4.3v3M6 8.9v.1" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"/></svg>' + T("Waiting") + '</span>';
var ICON_OUT = '<svg viewBox="0 0 12 12" aria-hidden="true"><circle cx="6" cy="6" r="5.5" fill="currentColor" opacity=".25"/><path d="M3.8 3.8l4.4 4.4M8.2 3.8L3.8 8.2" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"/></svg>';

function cap(s) { return s ? s.charAt(0).toUpperCase() + s.slice(1) : ""; }
function el(tag, cls, text) { var e = document.createElement(tag); if (cls) e.className = cls; if (text) e.textContent = text; return e; }
function base(p) { var parts = String(p || "").split(/[\\\/]/).filter(Boolean); return parts.length ? parts[parts.length - 1] : String(p || ""); }
function ico(dir) {
  var ns = "http://www.w3.org/2000/svg", s = document.createElementNS(ns, "svg"), u = document.createElementNS(ns, "use");
  s.setAttribute("class", "ico"); s.setAttribute("aria-hidden", "true");
  u.setAttribute("href", dir ? "#i-folder" : "#i-file");
  s.appendChild(u);
  return s;
}

function call(path, body) {
  return fetch(path, {
    method: body === undefined && path.indexOf("/api/state") === 0 ? "GET" : "POST",
    headers: {"X-Ferry": "1", "Content-Type": "application/json"},
    body: body === undefined ? undefined : JSON.stringify(body)
  }).then(function (r) {
    return r.json().then(function (j) { if (!r.ok) throw new Error(T(cap(j.error)) || T("Something went wrong")); return j; });
  });
}

var toastTimer = null;
function toast(msg, err) {
  var t = $("toast");
  t.textContent = cap(msg);
  t.className = err ? "show err" : "show";
  clearTimeout(toastTimer);
  toastTimer = setTimeout(function () { t.className = ""; }, err ? 6000 : 2200);
}

// Links to websites open in the person's own browser, not inside the window.
document.addEventListener("click", function (ev) {
  var a = ev.target.closest && ev.target.closest("a[target=_blank]");
  if (!a) return;
  ev.preventDefault();
  call("/api/open", {url: a.href}).catch(function () { window.open(a.href); });
});

function offline(msg) { $("offline-text").textContent = msg; $("offline").classList.add("show"); }

// ask shows a question inside the window. It resolves to true, or the typed
// text when o.value is set, for OK, and to null for Cancel or Escape.
function ask(o) {
  return new Promise(function (done) {
    var d = $("ask"), input = $("ask-input"), ok = $("ask-ok"), typed = o.value !== undefined;
    // The answer is settled here rather than on the dialog's close event,
    // which Chrome does not always fire when the dialog is reused.
    function finish(yes) { if (d.open) d.close(); done(yes ? (typed ? input.value.trim() : true) : null); }
    $("ask-title").textContent = o.title;
    $("ask-text").textContent = o.text || "";
    $("ask-text").hidden = !o.text;
    input.hidden = !typed;
    input.value = o.value || "";
    ok.textContent = o.ok || T("OK");
    ok.className = o.danger ? "danger" : "primary";
    ok.onclick = function () { finish(true); };
    input.onkeydown = function (ev) { if (ev.key === "Enter") { ev.preventDefault(); finish(true); } };
    $("ask-no").onclick = function () { finish(false); };
    d.oncancel = function () { finish(false); };
    d.showModal();
    if (typed) { input.focus(); input.select(); } else ok.focus();
  });
}
function askIf(needed, o) { return needed ? ask(o) : Promise.resolve(true); }

/* ---------- pages ---------- */
var page = "share", visited = {};
function go(p) {
  page = p;
  document.body.dataset.page = p;
  document.querySelectorAll("[data-go]").forEach(function (b) {
    b.classList.toggle("on", b.dataset.go === p);
    if (b.dataset.go === p) b.setAttribute("aria-current", "page"); else b.removeAttribute("aria-current");
  });
  if (p === "transfer") {
    if (!xfer.local.loaded) loadPane("local", "");
    if (xfer.connected && !xfer.remote.loaded) loadPane("remote", "");
  }
  if (p === "receive" && !visited.receive && !receiving) findComputers();
  visited[p] = true;
  if (last) renderFoot(last);
}
document.querySelectorAll("[data-go]").forEach(function (b) { b.onclick = function () { go(b.dataset.go); }; });

function renderFoot(s) {
  var f = $("foot"), parts = [], mr = s.mirror;
  var active = ((s.remote && s.remote.transfers) || []).filter(function (t) { return t.state === "queued" || t.state === "running"; }).length;
  if (s.running) parts.push(s.settings.mode === "site" ? T("Sharing a website") : T("Sharing {name}", {name: base(s.what)}));
  if (mr) parts.push(mr.lastError ? T("Receiving, waiting to reconnect") : T("Receiving into {name}", {name: base(mr.folder)}));
  if (active) parts.push(Tn(active, "1 transfer to go", "{n} transfers to go"));
  if (!parts.length) parts.push(T("Not sharing"));
  parts.push(T("Version {version}", {version: version}));
  if (page === "transfer") parts.push(T("Click to select, double-click a folder to open it, drag files from one side to the other, shift-click for a range"));
  f.textContent = "";
  if (s.running || (mr && !mr.lastError)) f.appendChild(el("span", "dot"));
  f.appendChild(el("span", "", parts.join(" \u00a0|\u00a0 ")));
}

/* ---------- share ---------- */
function setMode(m) {
  mode = m;
  document.querySelectorAll(".seg button").forEach(function (b) {
    b.classList.toggle("on", b.dataset.mode === m);
    b.setAttribute("aria-pressed", b.dataset.mode === m ? "true" : "false");
  });
  $("files-opts").hidden = m !== "files";
  $("site-opts").hidden = m !== "site";
  $("setup-title").textContent = m === "site" ? T("Share a website") : T("Share a folder");
  showPreview();
}
document.querySelectorAll(".seg button").forEach(function (b) { b.onclick = function () { setMode(b.dataset.mode); }; });

function showError(id, msg) { $(id).textContent = cap(msg); $(id).hidden = !msg; }

// access is what visitors can do with a shared folder: view, upload or drop.
function access() { var r = document.querySelector("input[name=access]:checked"); return r ? r.value : "upload"; }
function setAccess(v) { document.querySelectorAll("input[name=access]").forEach(function (r) { r.checked = r.value === v; }); }
document.querySelectorAll("input[name=access]").forEach(function (r) { r.onchange = function () { showPreview(true); }; });

function browseInto(button, input, done) {
  button.disabled = true;
  call("/api/pick", {}).then(function (r) { if (r.folder) { input.value = r.folder; if (done) done(); } })
    .catch(function (e) { toast(e.message, true); })
    .finally(function () { button.disabled = false; });
}
function folderChanged() { previewFolder = $("folder").value.trim().replace(/^["']+|["']+$/g, ""); showPreview(); }
$("browse").onclick = function () { browseInto($("browse"), $("folder"), folderChanged); };
$("folder").onchange = folderChanged;
$("target").onchange = function () { showPreview(); };
$("preview-refresh").onclick = function () { showPreview(true); };

// The list shows what visitors will see: the folder being shared, or the one
// chosen in the form.
var previewKey = "", previewSeq = 0;
function showPreview(force) {
  var site = running ? last.settings.mode === "site" : mode === "site";
  var folder = running ? last.what : previewFolder;
  var port = running ? last.settings.target : parseInt($("target").value, 10) || 0;
  var key = site ? "site:" + port : "folder:" + folder;
  // In a drop box visitors see none of this, but it is still useful here.
  var drop = !site && (running ? !!last.settings.dropOnly : access() === "drop");
  $("preview-label").textContent = drop ? T("In this folder") : T("What visitors see");
  if (!force && key === previewKey) return;
  previewKey = key;
  var box = $("preview"), seq = ++previewSeq;
  function message(text) { box.textContent = ""; box.appendChild(el("div", "empty", text)); $("preview-count").textContent = ""; }
  $("preview-refresh").hidden = site;
  if (site) { message(port ? T("Visitors see the website running on port {port} of this computer.", {port: port}) : T("Type the port your website is running on.")); return; }
  if (!folder) { message(T("Choose a folder to see what visitors will see.")); return; }
  call("/api/local/list", {path: folder, name: ""}).then(function (l) {
    if (seq !== previewSeq) return;
    var es = l.entries || [];
    $("preview-count").textContent = Tn(es.length, "1 item", "{n} items") + (drop ? T(", visitors cannot see them") : "");
    if (!es.length) { box.textContent = ""; box.appendChild(el("div", "empty", T("This folder is empty."))); return; }
    var table = el("table", "files"), head = el("thead"), hr = el("tr"), body = el("tbody");
    [[T("Name"), ""], [T("Size"), "sz num"], [T("Modified"), "dt num"]].forEach(function (h) { hr.appendChild(el("th", h[1], h[0])); });
    head.appendChild(hr);
    table.appendChild(head);
    es.forEach(function (e) {
      var tr = el("tr", e.dir ? "dir" : ""), nm = el("td", "nm");
      nm.appendChild(ico(e.dir));
      nm.appendChild(document.createTextNode(e.name));
      nm.title = e.name;
      tr.appendChild(nm);
      tr.appendChild(el("td", "num", e.dir ? "" : fmtSize(e.size)));
      tr.appendChild(el("td", "num dt", fmtDate(e.mod)));
      body.appendChild(tr);
    });
    table.appendChild(body);
    box.textContent = "";
    box.appendChild(table);
  }).catch(function (e) {
    if (seq === previewSeq) message(cap(e.message));
  });
}

$("start").onclick = function () {
  showError("err", "");
  $("start").disabled = true;
  var acc = access();
  call("/api/start", {
    mode: mode, folder: $("folder").value, target: parseInt($("target").value, 10) || 0,
    uploads: acc !== "view", dropOnly: acc === "drop", internet: $("internet").checked, keepPin: $("keeppin").checked,
    stopAfter: parseInt($("stopafter").value, 10) || 0,
    limit: parseInt($("limit").value, 10) || 0
  }).then(refresh).catch(function (e) { showError("err", e.message); })
    .finally(function () { $("start").disabled = false; });
};
$("stop").onclick = function () { call("/api/stop", {}).then(function () { formFilled = false; refresh(); }); };

// copyText puts text on the clipboard and says done; it returns whether it worked.
function copyText(text, done) {
  function fallback() {
    var t = el("textarea"); t.value = text; document.body.appendChild(t); t.select();
    var ok = false;
    try { ok = document.execCommand("copy"); } catch (e) {}
    t.remove();
    if (!ok) throw new Error("copy failed");
  }
  var p = navigator.clipboard && navigator.clipboard.writeText ? navigator.clipboard.writeText(text).catch(fallback) : Promise.resolve().then(fallback);
  return p.then(function () { if (done) toast(done); return true; },
    function () { toast(T("Could not copy. Select it and copy it yourself."), true); return false; });
}
function copyLink(url) { copyText(url, T("Link copied")); }

// linkify adds text to box with web addresses as links.
function linkify(box, text) {
  text.split(/(https?:\/\/[^\s<>"]+)/).forEach(function (part, i) {
    if (i % 2) { var a = el("a", "", part); a.href = part; a.target = "_blank"; a.rel = "noopener"; box.appendChild(a); }
    else if (part) box.appendChild(document.createTextNode(part));
  });
}

// fmtLeft turns seconds into "45 min" or "3 h 10 min".
function fmtLeft(sec) {
  var m = Math.ceil(sec / 60);
  if (m < 60) return T("{m} min", {m: m});
  return m % 60 ? T("{h} h {m} min", {h: Math.floor(m / 60), m: m % 60}) : T("{h} h", {h: Math.floor(m / 60)});
}

function renderVisitors(list) {
  var key = JSON.stringify(list);
  if (key === visitorsKey) return;
  visitorsKey = key;
  var body = $("visitors");
  body.textContent = "";
  if (!list.length) list = [{seen: "", device: T("Nobody has opened it yet.")}];
  list.slice(0, 10).forEach(function (v) {
    var tr = el("tr");
    tr.appendChild(el("td", "", cap(v.seen)));
    tr.appendChild(el("td", "", v.ip ? v.device + " (" + v.ip + ")" : v.device));
    body.appendChild(tr);
  });
}

function renderTexts(list) {
  $("tclear").hidden = !list.length;
  // Say so when a visitor sends something, but not for texts already there.
  var newest = list.length ? list[0].id : 0;
  if (lastTextId >= 0 && newest > lastTextId && !list[0].host) toast(T("New text from {name}", {name: list[0].from}));
  lastTextId = newest;
  var key = list.map(function (t) { return t.id; }).join(",");
  if (key === textsKey) return;
  textsKey = key;
  var box = $("texts");
  box.textContent = "";
  list.forEach(function (t) {
    var li = el("li", "tmsg"), left = el("div"), body = el("div", "ttext");
    left.appendChild(el("div", "sub", (t.host ? T("You") : t.from) + ", " + t.time));
    linkify(body, t.text);
    left.appendChild(body);
    var copy = el("button", "small", T("Copy"));
    copy.type = "button";
    copy.onclick = function () { copyText(t.text, T("Text copied")); };
    li.appendChild(left);
    li.appendChild(copy);
    box.appendChild(li);
  });
}

function sendText() {
  var v = $("tnew").value;
  if (!v.trim()) { $("tnew").focus(); return; }
  $("tsend").disabled = true;
  call("/api/text", {text: v}).then(function () { $("tnew").value = ""; return refresh(); })
    .catch(function (e) { toast(e.message, true); })
    .finally(function () { $("tsend").disabled = false; });
}
$("tsend").onclick = sendText;
$("tnew").onkeydown = function (ev) { if (ev.key === "Enter" && (ev.ctrlKey || ev.metaKey)) { ev.preventDefault(); sendText(); } };
$("tclear").onclick = function () {
  ask({title: T("Clear all texts?"), text: T("Visitors will not see them any more."), ok: T("Clear all"), danger: true})
    .then(function (yes) { if (yes) call("/api/text/clear", {}).then(refresh); });
};

function renderLinks(links) {
  var key = JSON.stringify(links.map(function (l) { return l.url; }));
  if (key === lastLinks) return;
  lastLinks = key;
  var box = $("links");
  box.textContent = "";
  links.forEach(function (l) {
    box.appendChild(el("div", "section", T(l.label)));
    var row = el("div", "linkrow"), left = el("div");
    left.appendChild(el("div", "url", l.url));
    var copy = el("button", "small", T("Copy link"));
    copy.type = "button";
    copy.onclick = function () { copyLink(l.url); };
    left.appendChild(copy);
    row.appendChild(left);
    var img = el("img");
    img.src = l.qr;
    img.alt = T("QR code for the {label} link", {label: T(l.label)});
    row.appendChild(img);
    box.appendChild(row);
  });
}

function drawLog(tbody, lines, n) {
  tbody.textContent = "";
  if (!lines.length) lines = [T("Nothing yet.")];
  lines.slice(0, n).forEach(function (line) {
    var i = line.indexOf("  "), tr = el("tr");
    tr.appendChild(el("td", "", i > 0 ? line.slice(0, i) : ""));
    tr.appendChild(el("td", "", i > 0 ? line.slice(i + 2) : line));
    tbody.appendChild(tr);
  });
}

/* ---------- receive ---------- */
var found = [];
function findComputers() {
  $("find").disabled = true;
  $("found-sum").textContent = T("Looking...");
  call("/api/discover", {}).then(function (r) { found = r.computers || []; drawFound(); })
    .catch(function (e) { found = []; drawFound(cap(e.message)); })
    .finally(function () { $("find").disabled = false; });
}
$("find").onclick = findComputers;

function drawFound(errMsg) {
  var n = found.length, body = $("found");
  $("found-sum").textContent = errMsg ? "" : n ? Tn(n, "1 computer found", "{n} computers found") : T("None found");
  $("found-table").hidden = !n;
  $("found-empty").hidden = !!n;
  $("found-empty").textContent = errMsg || T("No Ferry computers answered. Check that both are on the same Wi-Fi, that the other one is sharing a folder, and that its firewall lets Ferry in. You can also type the address shown on the other computer.");
  body.textContent = "";
  found.forEach(function (c) {
    var tr = el("tr", $("server").value.trim() === c.addr ? "sel" : "");
    tr.appendChild(el("td", "", c.name));
    var f = el("td", "", c.folder);
    f.title = c.folder;
    tr.appendChild(f);
    tr.appendChild(el("td", "mono", c.addr));
    tr.onclick = function () { $("server").value = c.addr; drawFound(); $("rpin").focus(); };
    // Reachable with the keyboard too: Tab to the row, Enter or Space picks it.
    tr.tabIndex = 0;
    tr.setAttribute("role", "button");
    tr.setAttribute("aria-label", T("Receive from {name}, {folder}", {name: c.name, folder: c.folder}));
    tr.onkeydown = function (ev) { if (ev.key === "Enter" || ev.key === " ") { ev.preventDefault(); tr.onclick(); } };
    body.appendChild(tr);
  });
}

$("rbrowse").onclick = function () { browseInto($("rbrowse"), $("rfolder")); };
$("rstart").onclick = function () {
  showError("rerr", "");
  var b = $("rstart");
  b.disabled = true;
  b.textContent = T("Connecting...");
  call("/api/start", {mode: "receive", server: $("server").value, mirrorFolder: $("rfolder").value, receivePin: $("rpin").value})
    .then(function () { $("rpin").value = ""; return refresh(); })
    .catch(function (e) { showError("rerr", e.message); })
    .finally(function () { b.disabled = false; b.textContent = T("Start receiving"); });
};
$("mirror-stop").onclick = function () { call("/api/mirror/stop", {}).then(refresh); };

function renderMirror(mr) {
  receiving = !!mr;
  $("receive-setup").hidden = !!mr;
  $("mirror-live").hidden = !mr;
  if (!mr) return;
  $("mirror-state").innerHTML = mr.lastError ? BADGE_LOW : '<span class="dot"></span>' + T("Receiving now");
  $("mirror-name").textContent = base(mr.folder);
  $("mirror-what").textContent = T("From {server} into {folder}", {server: mr.server, folder: mr.folder});
  $("m-files").textContent = mr.lastSync ? mr.files : "-";
  $("m-changed").textContent = mr.lastSync ? mr.changed : "-";
  $("m-removed").textContent = mr.lastSync ? mr.removed : "-";
  var st = $("mirror-status");
  st.className = mr.lastError ? "hint lowtxt" : "hint";
  st.textContent = mr.lastError ? T("Waiting to reconnect: {why}", {why: mr.lastError})
    : mr.lastSync ? T("Last checked {time}. Updated and moved aside count the files changed at that check.", {time: mr.lastSync})
    : T("Connecting...");
  if (mr.lastSync !== removedKey) { removedKey = mr.lastSync; loadRemoved(); }
}

// The files receive mode moved into .ferry-removed, each with Restore.
var removedKey = null;
function loadRemoved() {
  call("/api/mirror/removed", {}).then(function (j) {
    var files = j.files || [], ul = $("removed-list");
    $("removed-box").hidden = !files.length;
    ul.textContent = "";
    files.forEach(function (f) {
      var li = el("li"), info = el("span", "grow");
      info.appendChild(el("span", "", f.path));
      info.appendChild(el("span", "sub", " " + f.when + ", " + fmtSize(f.size)));
      var b = el("button", "small", T("Restore"));
      b.type = "button";
      b.setAttribute("aria-label", T("Restore {name}", {name: f.path}));
      b.onclick = function () {
        b.disabled = true;
        call("/api/mirror/restore", {stamp: f.stamp, path: f.path}).then(function (r) {
          toast(r.path === f.path ? T("Restored {name}", {name: f.path}) : T("Restored as {name}, because the other computer still has a file called {other}", {name: r.path, other: base(f.path)}));
          loadRemoved();
        }).catch(function (e) { b.disabled = false; toast(e.message, true); });
      };
      li.appendChild(info);
      li.appendChild(b);
      ul.appendChild(li);
    });
  }).catch(function () {});
}

/* ---------- updates, settings, quit ---------- */
$("quit").onclick = function () {
  askIf(running || receiving || xfer.busy, {title: T("Quit Ferry?"), text: T("Quitting stops sharing, receiving and any transfers."), ok: T("Quit Ferry"), danger: true})
    .then(function (yes) {
      if (!yes) return;
      closing = T("Ferry has closed. You can close this window.");
      call("/api/quit", {}).finally(function () { offline(closing); });
    });
};

$("update-go").onclick = function () {
  askIf(running, {title: T("Update now?"), text: T("Updating restarts Ferry and stops sharing."), ok: T("Restart to update")})
    .then(function (yes) { if (yes) updateNow(); });
};
function updateNow() {
  $("update-go").disabled = true;
  closing = T("Ferry is restarting with the new version. Its window will open in a moment.");
  call("/api/update", {}).then(function () { offline(closing); }).catch(function (e) {
    $("update-go").disabled = false;
    // A network error here means Ferry closed partway through.
    var msg = e instanceof TypeError
      ? T("Ferry closed while updating. Open Ferry again. If it still shows the old version, download the new one from GitHub.")
      : cap(e.message);
    closing = e instanceof TypeError ? msg : "";
    $("update-text").textContent = msg;
    $("check-status").textContent = msg;
  });
}
$("update-later").onclick = function () { laterVersion = (last && last.update.version) || ""; $("update").hidden = true; };

var prefsFilled = false, savedTimer = null;
$("open-settings").onclick = function () { $("settings").showModal(); };

// Copy details: the version and recent log lines, for a bug report.
$("copy-details").onclick = function () {
  call("/api/details", {}).then(function (j) { return copyText(j.text, T("Details copied. Paste them into your message on GitHub.")); })
    .catch(function (e) { toast(e.message, true); });
};

$("check").onclick = function () {
  $("check").disabled = true;
  $("check-status").textContent = T("Checking...");
  call("/api/update/check", {}).then(refresh).catch(function (e) {
    $("check").disabled = false;
    $("check-status").textContent = cap(e.message);
  });
};
$("check-install").onclick = function () { $("update-go").onclick(); };

function savePrefs() {
  $("prefs-err").hidden = true;
  var port = $("port").value.trim();
  return call("/api/prefs", {
    autoUpdate: $("autoupdate").checked,
    hidden: !$("findable").checked,
    keepRemoved: $("keepremoved").checked,
    openAtLogin: $("openatlogin").checked,
    transfers: parseInt($("parallel").value, 10) || 0,
    quiet: quietNotes(),
    language: $("language").value,
    hideShareMenu: $("sharemenu") ? !$("sharemenu").checked : false,
    port: port ? parseInt(port, 10) || -1 : 0
  }).then(function () {
    $("prefs-saved").textContent = T("Saved");
    clearTimeout(savedTimer);
    savedTimer = setTimeout(function () { $("prefs-saved").textContent = ""; }, 1500);
  }).catch(function (e) {
    $("prefs-err").textContent = cap(e.message);
    $("prefs-err").hidden = false;
    throw e;
  });
}
function savePrefsQuiet() { savePrefs().catch(function () {}); }
$("autoupdate").onchange = savePrefsQuiet;
$("findable").onchange = savePrefsQuiet;
$("keepremoved").onchange = savePrefsQuiet;
$("openatlogin").onchange = function () {
  savePrefs().catch(function () { $("openatlogin").checked = !$("openatlogin").checked; });
};
$("port").onchange = savePrefsQuiet;
$("parallel").onchange = savePrefsQuiet;
// A new language needs the window drawn again in it.
if ($("sharemenu")) $("sharemenu").onchange = function () {
  savePrefs().catch(function () { $("sharemenu").checked = !$("sharemenu").checked; });
};
$("language").onchange = function () { savePrefs().then(function () { location.replace("/"); }).catch(function () {}); };
function noteBoxes() { return Array.prototype.slice.call(document.querySelectorAll("[data-note]")); }
function quietNotes() {
  var q = {};
  noteBoxes().forEach(function (b) { if (!b.checked) q[b.dataset.note] = true; });
  return q;
}
noteBoxes().forEach(function (b) { b.onchange = savePrefsQuiet; });

function renderSettings(s) {
  var p = s.settings.prefs || {};
  if (!prefsFilled) {
    $("autoupdate").checked = !!p.autoUpdate;
    $("findable").checked = !p.hidden;
    $("keepremoved").checked = !!p.keepRemoved;
    $("openatlogin").checked = !!p.openAtLogin;
    $("port").value = p.port || "";
    $("parallel").value = String(p.transfers || 2);
    $("language").value = p.language || "";
    if ($("sharemenu")) $("sharemenu").checked = !p.hideShareMenu;
    noteBoxes().forEach(function (b) { b.checked = !(p.quiet || {})[b.dataset.note]; });
    prefsFilled = true;
  }
  var u = s.update || {};
  $("check").disabled = !!u.checking || !!u.ready;
  $("check-install").hidden = !u.ready;
  $("check-status").textContent = u.status || "";
}

/* ---------- transfer files ---------- */
var xfer = {
  connected: false, label: "", busy: false, wasBusy: false,
  recentKey: "", trustedKey: "", pendingTrust: null,
  local: {path: "", up: "", entries: [], sel: {}, anchor: -1, loaded: false},
  remote: {path: "", up: "", entries: [], sel: {}, anchor: -1, loaded: false}
};
var protoHints = {
  sftp: T("Works with most Linux servers, NAS drives and Raspberry Pis. Leave the password empty to use your SSH key."),
  ftpes: T("Regular FTP with the connection encrypted. The best choice for most web hosts."),
  ftps: T("An older way of encrypting FTP. Use it if your host says “implicit”."),
  ftp: T("Nothing is encrypted, including your password. Only use this on your own network.")
};
var protoNames = {sftp: "SFTP", ftpes: T("FTP over TLS"), ftps: T("FTPS, implicit TLS"), ftp: T("FTP, not encrypted")};
var defaultPorts = {sftp: 22, ftpes: 21, ftps: 990, ftp: 21};

function xerr(msg) { if (msg) toast(msg, true); }
function connErr(msg) { showError("connect-err", msg); }

function protoChanged() {
  var p = $("cproto").value;
  $("cport").placeholder = defaultPorts[p];
  $("cproto-hint").textContent = protoHints[p];
}
$("cproto").onchange = protoChanged;
protoChanged();

$("open-connect").onclick = function () {
  connErr("");
  $("connect-dlg").showModal();
  ($("chost").value ? $("cpass") : $("chost")).focus();
};
$("connect-cancel").onclick = function () { $("connect-dlg").close(); };

function connectNow(trust) {
  connErr("");
  var btn = $("connect");
  btn.disabled = true;
  btn.textContent = T("Connecting...");
  var body = {
    protocol: $("cproto").value, host: $("chost").value.trim(),
    port: parseInt($("cport").value, 10) || 0, user: $("cuser").value.trim(),
    password: $("cpass").value, trust: trust || "", remember: $("cremember").checked
  };
  return call("/api/remote/connect", body).then(function (r) {
    if (r.needsTrust) {
      xfer.pendingTrust = r.fingerprint;
      var ssh = r.kind === "ssh";
      $("trust-title").textContent = T("New server");
      $("trust-text").textContent = ssh
        ? T("This is the first time Ferry has connected to {host}. To be sure it is the right server, you can compare its key fingerprint with the one shown by the server's owner or control panel.", {host: r.host})
        : T("{host} uses a certificate that no known authority vouches for. That is normal for home servers and NAS drives, but check the fingerprint if you can.", {host: r.host});
      $("trust-fp").textContent = r.fingerprint;
      $("trust-dlg").showModal();
      return;
    }
    $("trust-dlg").close();
    $("connect-dlg").close();
    $("cpass").value = "";
    if (r.warning) toast(T(cap(r.warning)), true);
    xfer.remote.loaded = false;
    return refresh().then(function () { loadPane("remote", r.path); });
  }).catch(function (e) { connErr(e.message); })
    .finally(function () { btn.disabled = false; btn.textContent = T("Connect"); });
}
$("cform").onsubmit = function (ev) { ev.preventDefault(); connectNow(""); };
$("trust-yes").onclick = function () { $("trust-dlg").close(); connectNow(xfer.pendingTrust); };
$("trust-no").onclick = function () { $("trust-dlg").close(); xfer.pendingTrust = null; };

$("disconnect").onclick = function () {
  askIf(xfer.busy, {title: T("Disconnect?"), text: T("Transfers are still running. Disconnecting cancels them."), ok: T("Disconnect"), danger: true})
    .then(function (yes) { if (yes) call("/api/remote/disconnect", {}).then(refresh); });
};

function fillFromRecent(r) {
  $("cproto").value = r.protocol;
  protoChanged();
  $("chost").value = r.host;
  $("cport").value = r.port === defaultPorts[r.protocol] ? "" : r.port;
  $("cuser").value = r.user;
  $("cpass").value = "";
  $("cpass").placeholder = r.saved ? T("Saved") : "";
  $("cremember").checked = !!r.saved;
  connErr("");
  // With a saved password there is nothing to type, so connect straight away.
  if (r.saved) { connectNow(""); return; }
  $("cpass").focus();
}

function renderRecent(list) {
  var key = JSON.stringify(list.map(function (r) { return r.key + (r.saved ? "+" : ""); }));
  if (key === xfer.recentKey) return;
  xfer.recentKey = key;
  var box = $("recent");
  box.textContent = "";
  $("recent-box").hidden = !list.length;
  list.forEach(function (r) {
    var item = el("span", "item");
    var pick = el("button", "", r.label + (r.saved ? " (" + T("Saved") + ")" : ""));
    pick.type = "button";
    pick.title = r.saved ? T("Connect with the saved password") : T("Fill in this connection");
    pick.onclick = function () { fillFromRecent(r); };
    var x = el("button", "", "×");
    x.type = "button";
    x.title = T("Forget {name}", {name: r.label});
    x.setAttribute("aria-label", x.title);
    x.onclick = function () { call("/api/remote/forget", {key: r.key}).then(refresh); };
    item.appendChild(pick);
    item.appendChild(x);
    box.appendChild(item);
  });
}

function fmtSize(n) {
  if (n < 1024) return n + " B";
  var u = ["KB", "MB", "GB", "TB"], i = -1;
  do { n /= 1024; i++; } while (n >= 1024 && i < u.length - 1);
  return (n < 10 ? n.toFixed(1) : Math.round(n)) + " " + u[i];
}
function fmtDate(s) {
  if (!s || s.indexOf("0001-") === 0) return "";
  var d = new Date(s);
  if (isNaN(d)) return "";
  var now = new Date();
  var same = d.getFullYear() === now.getFullYear();
  return d.toLocaleDateString(undefined, same ? {day: "numeric", month: "short"} : {day: "numeric", month: "short", year: "numeric"})
    + (same ? " " + d.toLocaleTimeString(undefined, {hour: "2-digit", minute: "2-digit"}) : "");
}

function pane(side) { return $("pane-" + side); }
function q(side, act) { return pane(side).querySelector("[data-act=" + act + "]"); }

function paneMessage(side, msg) {
  var list = pane(side).querySelector(".pane-list");
  list.textContent = "";
  list.appendChild(el("div", "pane-msg", msg));
}

function loadPane(side, p, name) {
  var url = side === "local" ? "/api/local/list" : "/api/remote/list";
  var body = side === "local" ? {path: p, name: name || ""} : {path: name ? joinRemote(p, name) : p};
  if (side === "remote" && !xfer.connected) { paneMessage("remote", T("Connect to a server to see its files.")); return Promise.resolve(); }
  return call(url, body).then(function (l) {
    var st = xfer[side];
    var keep = st.path === l.path ? st.sel : {};
    st.path = l.path; st.up = l.up; st.entries = l.entries || []; st.loaded = true; st.anchor = -1;
    st.sel = {};
    st.entries.forEach(function (e) { if (keep[e.name]) st.sel[e.name] = true; });
    drawPane(side);
  }).catch(function (e) {
    if (!xfer[side].loaded) paneMessage(side, cap(e.message));
    else xerr(e.message);
  });
}

function joinRemote(dir, name) { return (dir === "/" ? "" : dir.replace(/\/+$/, "")) + "/" + name; }

function selected(side) {
  var st = xfer[side];
  return st.entries.filter(function (e) { return st.sel[e.name]; });
}

function updateButtons(side) {
  var st = xfer[side], n = selected(side).length, other = side === "local" ? "remote" : "local";
  var files = st.entries.length;
  pane(side).querySelector(".count").textContent = !st.loaded ? "" : n ? T("{n} selected", {n: n}) : Tn(files, "1 item", "{n} items");
  var canSend = n > 0 && xfer.connected && xfer[other].loaded && xfer.local.path !== ":drives";
  q(side, "send").disabled = !canSend;
  q(side, "up").disabled = !st.up;
  var here = side === "remote" ? xfer.connected : st.loaded && st.path !== ":drives";
  q(side, "mkdir").disabled = !here;
  q(side, "rename").disabled = !here || n !== 1;
  q(side, "delete").disabled = !here || n === 0;
}

function drawPane(side) {
  var st = xfer[side];
  var input = q(side, "path");
  // Redrawing replaces the rows; keep keyboard focus on the same row.
  var focusAt = Array.prototype.indexOf.call(pane(side).querySelectorAll(".pane-list input[type=checkbox]"), document.activeElement);
  if (document.activeElement !== input) {
    input.value = st.path === ":drives" ? T("Drives") : st.path;
    input.scrollLeft = input.scrollWidth; // keep the folder's own name in view
  }
  var list = pane(side).querySelector(".pane-list");
  list.textContent = "";
  if (!st.entries.length) {
    list.appendChild(el("div", "pane-msg", T("This folder is empty.")));
    updateButtons(side);
    return;
  }
  var table = el("table", "files");
  var head = el("thead");
  var hr = el("tr");
  [["", "ck"], [T("Name"), ""], [T("Size"), "sz num"], [T("Modified"), "dt num"]].forEach(function (h) { hr.appendChild(el("th", h[1], h[0])); });
  head.appendChild(hr);
  table.appendChild(head);
  var body = el("tbody");
  st.entries.forEach(function (e, i) {
    var tr = el("tr", (e.dir ? "dir " : "") + (st.sel[e.name] ? "sel" : ""));
    tr.draggable = true;
    var ck = el("td", "ck");
    var box = document.createElement("input");
    box.type = "checkbox";
    box.checked = !!st.sel[e.name];
    box.setAttribute("aria-label", T("Select {name}", {name: e.name}));
    box.onclick = function (ev) { ev.stopPropagation(); toggle(side, i, ev.shiftKey, true); };
    box.onkeydown = function (ev) { rowKey(side, i, e, ev); };
    ck.appendChild(box);
    var nm = el("td", "nm");
    nm.appendChild(ico(e.dir));
    if (e.dir) {
      var b = el("button", "dirbtn", e.name);
      b.type = "button";
      b.title = T("Open {name}", {name: e.name});
      b.onclick = function (ev) { ev.stopPropagation(); openFolder(side, e.name); };
      nm.appendChild(b);
    } else {
      nm.appendChild(document.createTextNode(e.name));
      nm.title = e.name;
    }
    tr.appendChild(ck);
    tr.appendChild(nm);
    tr.appendChild(el("td", "num", e.dir ? "" : fmtSize(e.size)));
    tr.appendChild(el("td", "num dt", fmtDate(e.mod)));
    tr.onclick = function (ev) { toggle(side, i, ev.shiftKey, ev.ctrlKey || ev.metaKey); };
    tr.ondblclick = function () { if (e.dir) openFolder(side, e.name); };
    tr.ondragstart = function (ev) {
      if (!st.sel[e.name]) { st.sel = {}; st.sel[e.name] = true; drawPane(side); }
      ev.dataTransfer.setData("text/x-ferry", side);
      ev.dataTransfer.effectAllowed = "copy";
    };
    body.appendChild(tr);
  });
  table.appendChild(body);
  list.appendChild(table);
  updateButtons(side);
  if (focusAt >= 0) {
    var again = list.querySelectorAll("input[type=checkbox]");
    if (again.length) again[Math.min(focusAt, again.length - 1)].focus();
  }
}

// rowKey moves around a file list with the keyboard: up and down go to the
// next row, Enter opens a folder, Delete deletes what is selected.
function rowKey(side, i, e, ev) {
  var boxes = pane(side).querySelectorAll(".pane-list input[type=checkbox]");
  if (ev.key === "ArrowDown" || ev.key === "ArrowUp") {
    ev.preventDefault();
    var next = boxes[i + (ev.key === "ArrowDown" ? 1 : -1)];
    if (next) next.focus();
  } else if (ev.key === "Enter" && e.dir) {
    ev.preventDefault();
    openFolder(side, e.name);
  } else if ((ev.key === "Delete" || ev.key === "Backspace") && !q(side, "delete").disabled) {
    ev.preventDefault();
    q(side, "delete").onclick();
  }
}

// toggle selects a row: a plain click picks just it, ctrl/cmd or the
// checkbox adds or removes it, and shift picks a range.
function toggle(side, i, range, add) {
  var st = xfer[side], name = st.entries[i].name;
  if (range && st.anchor >= 0) {
    var a = Math.min(st.anchor, i), b = Math.max(st.anchor, i);
    if (!add) st.sel = {};
    for (var k = a; k <= b; k++) st.sel[st.entries[k].name] = true;
  } else if (add) {
    if (st.sel[name]) delete st.sel[name]; else st.sel[name] = true;
    st.anchor = i;
  } else {
    var only = st.sel[name] && Object.keys(st.sel).length === 1;
    st.sel = {};
    if (!only) st.sel[name] = true;
    st.anchor = i;
  }
  drawPane(side);
}

function openFolder(side, name) { loadPane(side, xfer[side].path, name); }

function send(from) {
  var to = from === "local" ? "remote" : "local";
  var items = selected(from).map(function (e) { return {name: e.name, dir: e.dir, size: e.size, mod: e.mod}; });
  if (!items.length) return;
  var there = {};
  xfer[to].entries.forEach(function (e) { there[e.name] = true; });
  var clash = items.filter(function (e) { return there[e.name]; }).map(function (e) { return e.name; });
  var list = clash.slice(0, 5).join(", ") + (clash.length > 5 ? T(" and {n} more", {n: clash.length - 5}) : "");
  askIf(clash.length, {title: T("Replace files?"), text: T("Already there: {names}.", {names: list}) + "\n" + T("Files with the same name are overwritten."), ok: T("Replace")})
    .then(function (yes) {
      if (!yes) return;
      call("/api/transfer", {
        up: from === "local", localDir: xfer.local.path, remoteDir: xfer.remote.path, items: items
      }).then(function () { xfer[from].sel = {}; drawPane(from); refresh(); })
        .catch(function (e) { xerr(e.message); });
    });
}

["local", "remote"].forEach(function (side) {
  var p = pane(side);
  q(side, "up").onclick = function () { if (xfer[side].up) loadPane(side, xfer[side].up); };
  q(side, "refresh").onclick = function () { loadPane(side, xfer[side].path); };
  q(side, "path").onkeydown = function (ev) {
    if (ev.key === "Enter") { ev.preventDefault(); loadPane(side, this.value.trim()); this.blur(); }
    if (ev.key === "Escape") { this.value = xfer[side].path; this.blur(); }
  };
  q(side, "send").onclick = function () { send(side); };
  p.ondragover = function (ev) {
    if (ev.dataTransfer.types.indexOf("text/x-ferry") < 0) return;
    ev.preventDefault();
    p.classList.add("drop");
  };
  p.ondragleave = function (ev) { if (!p.contains(ev.relatedTarget)) p.classList.remove("drop"); };
  p.ondrop = function (ev) {
    p.classList.remove("drop");
    var from = ev.dataTransfer.getData("text/x-ferry");
    if (!from || from === side) return;
    ev.preventDefault();
    send(from);
  };
});

// New folder, rename and delete work the same on both sides. On this
// computer, delete moves things to the Recycle Bin or Trash.
["local", "remote"].forEach(function (side) {
  var where = side === "local" ? T("on this computer") : T("on the server");
  var api = "/api/" + side + "/";
  function reload() { loadPane(side, xfer[side].path); }
  q(side, "mkdir").onclick = function () {
    ask({title: T("New folder"), text: T("Name of the new folder {where}.", {where: where}), value: "", ok: T("Create")}).then(function (name) {
      if (!name) return;
      call(api + "mkdir", {dir: xfer[side].path, name: name}).then(reload).catch(function (e) { xerr(e.message); });
    });
  };
  q(side, "rename").onclick = function () {
    var e = selected(side)[0];
    if (!e) return;
    ask({title: T("Rename"), text: T("New name for {name}.", {name: e.name}), value: e.name, ok: T("Rename")}).then(function (to) {
      if (!to || to === e.name) return;
      call(api + "rename", {dir: xfer[side].path, from: e.name, to: to}).then(reload).catch(function (err) { xerr(err.message); });
    });
  };
  q(side, "delete").onclick = function () {
    var items = selected(side);
    if (!items.length) return;
    var dirs = items.filter(function (e) { return e.dir; }).length;
    var what = items.length === 1 ? "“" + items[0].name + "”" : T("{n} items", {n: items.length});
    var inside = dirs ? T("Folders are deleted with everything inside them.") + " " : "";
    var text = side === "local" ? inside + T("You can get it back from the {trash}.", {trash: trashName()}) : inside + T("This cannot be undone.");
    ask({title: T("Delete {what} {where}?", {what: what, where: where}), text: text, ok: T("Delete"), danger: true}).then(function (yes) {
      if (!yes) return;
      var dir = xfer[side].path, list = items.map(function (e) { return {name: e.name, dir: e.dir}; });
      call(api + "delete", {dir: dir, items: list}).then(function (r) {
        var left = (r && r.noTrash) || [];
        if (!left.length) { reload(); return; }
        // The Recycle Bin or Trash could not take these, for example on a USB drive.
        var names = left.slice(0, 5).join(", ") + (left.length > 5 ? T(" and {n} more", {n: left.length - 5}) : "");
        return ask({title: T("Delete for good?"), text: T("{names} cannot go to the {trash}. Delete for good instead? This cannot be undone.", {names: names, trash: trashName()}), ok: T("Delete for good"), danger: true})
          .then(function (sure) {
            if (!sure) { reload(); return; }
            return call(api + "delete", {dir: dir, forever: true, items: left.map(function (n) { return {name: n}; })}).then(reload);
          });
      }).catch(function (err) { xerr(err.message); });
    });
  };
});
function trashName() { return /Win/.test(navigator.platform) ? T("Recycle Bin") : T("Trash"); }

$("q-cancel").onclick = function () { call("/api/transfer/cancel", {id: 0}).then(refresh); };
function resumeTransfer(id) {
  call("/api/transfer/resume", {id: id}).then(refresh).catch(function (e) { toast(cap(e.message)); });
}
$("q-resume").onclick = function () { resumeTransfer(0); };
$("q-clear").onclick = function () { call("/api/transfer/clear", {}).then(refresh); };

function renderQueue(list) {
  var box = $("queue");
  box.textContent = "";
  var active = 0, done = 0, failed = 0, bytes = 0, total = 0, stopped = 0;
  list.forEach(function (t) {
    if (t.state === "queued" || t.state === "running") active++;
    if (t.state === "done" && !t.dir) done++;
    if (t.state === "failed") failed++;
    if (t.resumable && !t.dir) stopped++;
    if (!t.dir && (t.state === "queued" || t.state === "running")) { total += t.size; bytes += t.done; }
  });
  $("xfer-queue").hidden = !list.length;
  $("q-cancel").disabled = !active;
  $("q-resume").hidden = stopped < 2;
  $("q-clear").disabled = active === list.length;
  var sum = [];
  if (active) sum.push(T("{n} to go", {n: active}) + (total ? ", " + T("{size} left", {size: fmtSize(Math.max(total - bytes, 0))}) : ""));
  if (done) sum.push(T("{n} done", {n: done}));
  if (failed) sum.push(T("{n} failed", {n: failed}));
  $("q-sum").textContent = sum.join(" \u00a0|\u00a0 ");
  // Running and waiting first, then the most recent finished ones.
  var order = list.filter(function (t) { return t.state === "running"; })
    .concat(list.filter(function (t) { return t.state === "queued"; }).slice(0, 50))
    .concat(list.filter(function (t) {
      // A finished folder adds nothing once its files are listed.
      return t.state !== "running" && t.state !== "queued" && !(t.dir && t.state === "done");
    }).reverse().slice(0, 100));
  order.forEach(function (t) {
    var tr = el("tr", t.error ? "has-err" : "");
    tr.appendChild(el("td", "dirn", t.up ? T("Upload") : T("Download")));
    var nm = el("td", "", t.name + (t.dir ? "/" : ""));
    nm.title = t.name;
    tr.appendChild(nm);
    var pct = t.state === "done" ? 100 : t.size ? Math.min(100, Math.round(t.done / t.size * 100)) : 0;
    var mt = el("td", "mt");
    if (t.state === "failed") {
      var badge = el("span", "badge out");
      badge.innerHTML = ICON_OUT;
      badge.appendChild(document.createTextNode(T("Failed")));
      mt.appendChild(badge);
    } else if (t.state !== "cancelled") {
      var bar = el("div", "meter"), fill = el("i");
      fill.style.width = pct + "%";
      bar.appendChild(fill);
      mt.appendChild(bar);
    }
    tr.appendChild(mt);
    var label = {queued: T("Waiting"), done: T("Done"), failed: t.size ? fmtSize(t.size) : "", cancelled: T("Cancelled")}[t.state];
    if (t.state === "running") label = t.dir ? T("Reading folder") : t.size ? T("{pct}% of {size}", {pct: pct, size: fmtSize(t.size)}) : fmtSize(t.done);
    else if (t.state === "done" && !t.dir && t.size) label = T("Done, {size}", {size: fmtSize(t.size)});
    tr.appendChild(el("td", "st", label));
    var act = el("td", "act");
    if (t.state === "queued" || t.state === "running") {
      var c = el("button", "small", T("Cancel"));
      c.type = "button";
      c.onclick = function () { call("/api/transfer/cancel", {id: t.id}).then(refresh); };
      act.appendChild(c);
    } else if (t.resumable) {
      var r = el("button", "small", T("Resume"));
      r.type = "button";
      r.title = T("Carry on from where it stopped");
      r.onclick = function () { resumeTransfer(t.id); };
      act.appendChild(r);
    }
    tr.appendChild(act);
    box.appendChild(tr);
    if (t.error) {
      var er = el("tr", "err"), msg = el("td", "", cap(t.error));
      er.appendChild(el("td"));
      msg.colSpan = 4;
      er.appendChild(msg);
      box.appendChild(er);
    }
  });
  xfer.busy = active > 0;
  if (xfer.wasBusy && !xfer.busy) {
    // Show what just arrived on either side.
    if (xfer.local.loaded) loadPane("local", xfer.local.path);
    if (xfer.remote.loaded) loadPane("remote", xfer.remote.path);
  }
  xfer.wasBusy = xfer.busy;
}

function renderTrusted(ids) {
  var key = JSON.stringify(ids);
  if (key === xfer.trustedKey) return;
  xfer.trustedKey = key;
  var box = $("trusted");
  box.textContent = "";
  if (!ids.length) { box.appendChild(el("li", "", T("None yet."))); return; }
  ids.forEach(function (id) {
    var sp = id.indexOf(" ");
    var kind = id.slice(0, sp), where = id.slice(sp + 1);
    var li = el("li");
    li.appendChild(el("span", "", kind === "ssh" ? T("SFTP key for {host}", {host: where}) : T("Certificate for {host}", {host: where})));
    var b = el("button", "small", T("Remove"));
    b.type = "button";
    b.onclick = function () { call("/api/remote/untrust", {id: id}).then(refresh); };
    li.appendChild(b);
    box.appendChild(li);
  });
}

function renderRemote(r) {
  if (!r) return;
  var wasConnected = xfer.connected;
  xfer.connected = r.connected;
  $("conn-on").hidden = !r.connected;
  $("conn-off").hidden = r.connected;
  $("open-connect").hidden = r.connected;
  $("disconnect").hidden = !r.connected;
  if (r.connected) {
    $("clabel").textContent = r.label;
    $("cproto-label").textContent = protoNames[r.protocol] || "";
    if (page === "transfer" && (!wasConnected || r.label !== xfer.label) && !xfer.remote.loaded) loadPane("remote", r.path);
  } else if (wasConnected || !xfer.remote.loaded) {
    xfer.remote = {path: "", up: "", entries: [], sel: {}, anchor: -1, loaded: false};
    q("remote", "path").value = "";
    paneMessage("remote", T("Connect to a server to see its files."));
    updateButtons("remote");
  }
  xfer.label = r.label || "";
  renderRecent(r.recent || []);
  renderTrusted(r.trusted || []);
  renderQueue(r.transfers || []);
  if (xfer.local.loaded) updateButtons("local");
}
setInterval(function () { if (xfer.busy) refresh(); }, 600);

/* ---------- state ---------- */
function render(s) {
  last = s;
  running = s.running;
  if (!formFilled) {
    var st = s.settings;
    $("folder").value = st.folder || "";
    previewFolder = st.folder || "";
    $("target").value = st.target || 3000;
    setAccess(st.dropOnly ? "drop" : st.uploads ? "upload" : "view");
    $("stopafter").value = String(st.stopAfter || 0);
    if (!$("stopafter").value) $("stopafter").value = "0";
    $("limit").value = String(st.limit || 0);
    if (!$("limit").value) $("limit").value = "0";
    $("internet").checked = !!st.internet;
    $("keeppin").checked = !!st.keepPin;
    if (!$("server").value) $("server").value = st.server || "";
    if (!$("rfolder").value) $("rfolder").value = st.mirrorFolder || "";
    setMode(st.mode === "site" ? "site" : "files");
    formFilled = true;
  }
  if (firstRender) {
    firstRender = false;
    if (!s.running && (s.mirror || s.settings.mode === "receive")) go("receive");
  }
  $("setup").hidden = s.running;
  $("live").hidden = !s.running;
  if (s.running) {
    var site = s.settings.mode === "site";
    $("live-name").textContent = site ? T("Website on port {port}", {port: s.settings.target}) : base(s.what);
    $("what").textContent = site ? T("Visitors see the website running on this computer.") : s.what;
    $("pin").textContent = s.pin;
    $("uploads-stat").hidden = site;
    $("uploads-val").textContent = s.settings.dropOnly ? T("Only uploads") : s.settings.uploads ? T("Allowed") : T("Off");
    $("ends-stat").hidden = !s.endsIn;
    if (s.endsIn) {
      $("ends-val").textContent = fmtLeft(s.endsIn);
      $("ends-stat").title = T("Sharing stops by itself at {time}", {time: s.endsAt});
    }
    $("text-box").hidden = site;
    renderVisitors(s.visitors || []);
    renderTexts(s.texts || []);
    renderLinks(s.links || []);
    $("net").textContent = s.internetStatus || "";
    $("net").hidden = !s.internetStatus;
  } else {
    lastLinks = "";
    lastTextId = -1;
  }
  $("stopped").textContent = s.running ? "" : s.stopped || "";
  $("stopped").hidden = s.running || !s.stopped;
  // Refresh the list when something happens, like a visitor uploading a file.
  var top = s.activity[0] || "";
  showPreview(s.running && top !== lastActivity && top.indexOf("Received ") >= 0);
  if (top !== lastActivity) {
    lastActivity = top;
    drawLog($("log"), s.activity, 5);
    drawLog($("all-log"), s.activity, 30);
  }
  renderMirror(s.mirror);
  renderSettings(s);
  if (s.offer) offerShare(s.offer);
  renderRemote(s.remote);
  var u = s.update || {};
  $("update").hidden = !u.ready || laterVersion === u.version;
  if (u.ready && !$("update-go").disabled) $("update-text").textContent = T("Ferry {version} is downloaded. Restart Ferry to switch to it. Your settings are kept.", {version: u.version});
  renderFoot(s);
}

// "Share with Ferry" on a folder: show it ready to share, and ask first.
function offerShare(o) {
  call("/api/offer/seen", {id: o.id}).catch(function () {});
  var name = base(o.folder);
  if (running || receiving) { toast(T("Stop what Ferry is doing first, then share {name}.", {name: name}), true); return; }
  go("share");
  setMode("files");
  $("folder").value = o.folder;
  folderChanged();
  ask({title: T("Share {name}?", {name: name}), text: T("Anyone with the link and the PIN can open it. Check what visitors can do on the right, or start now."), ok: T("Start sharing")})
    .then(function (yes) { if (yes) $("start").click(); });
}

function refresh() {
  return call("/api/state" + (document.hasFocus() && !document.hidden ? "?focus=1" : "")).then(function (s) {
    if (!closing) $("offline").classList.remove("show");
    render(s);
  }).catch(function () { offline(closing || T("Ferry has closed. Open Ferry again to keep sharing.")); });
}

(function intro() {
  var params = new URLSearchParams(location.search);
  if (!params.has("intro")) return;
  history.replaceState(null, "", "/");
  if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
  var box = $("intro"), app = document.querySelector(".app"), done = false;
  function finish() {
    if (done) return;
    done = true;
    box.classList.add("out");
    app.classList.add("enter");
    setTimeout(function () { box.classList.remove("play"); }, 460);
  }
  box.classList.add("play");
  box.onclick = finish;
  setTimeout(function () { box.classList.add("arrived"); }, 1900);
  setTimeout(finish, 2600);
})();
refresh();
setInterval(refresh, 1500);
</script>
</body></html>{{end}}
`
