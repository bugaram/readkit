package web

import (
	"fmt"
	"html"
	"strings"

	"readkit/internal/core"
)

// GalleryHTML renders the local preview surface. State lives in the URL hash,
// so any sample/preset/mode/asset combination is linkable. SVGs are fetched as
// text and injected inline, keeping the scoped gradient and clip ids intact.
func GalleryHTML(samples []string, presets []core.PresetMeta, assets []string) string {
	var b strings.Builder
	b.WriteString(`<!doctype html>
<html lang="pt-br">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>readkit · galeria de assets</title>
<style>
:root{color-scheme:dark;--bg:#0b0d12;--surface:#12161f;--line:#222a38;--text:#e8ecf5;--muted:#8d97aa;--accent:#7c8cff;--accent2:#a5b4fc}
*{box-sizing:border-box}
body{margin:0;background:radial-gradient(900px 500px at 12% -10%,#1b2440 0%,transparent 60%),var(--bg);color:var(--text);font:14px/1.5 ui-sans-serif,system-ui,-apple-system,"Segoe UI",sans-serif}
a{color:var(--accent2)}
header{padding:34px clamp(18px,5vw,64px) 20px;border-bottom:1px solid var(--line)}
.eyebrow{font:600 10px/1 ui-monospace,SFMono-Regular,Menlo,monospace;letter-spacing:.18em;text-transform:uppercase;color:var(--accent)}
h1{margin:12px 0 6px;font-size:clamp(28px,4.5vw,44px);letter-spacing:-.03em;font-weight:650}
p{margin:0;color:var(--muted);max-width:70ch}
main{padding:24px clamp(18px,5vw,64px) 64px}
.controls{display:grid;grid-template-columns:repeat(auto-fit,minmax(180px,1fr));gap:12px;margin-bottom:20px}
label{display:block;font:600 10px/1 ui-monospace,SFMono-Regular,Menlo,monospace;letter-spacing:.12em;text-transform:uppercase;color:var(--muted)}
select{width:100%;margin-top:8px;padding:10px 12px;border:1px solid var(--line);border-radius:10px;background:var(--surface);color:var(--text);font:inherit;outline:none}
select:focus{border-color:var(--accent);box-shadow:0 0 0 3px rgba(124,140,255,.15)}
.status{font:12px ui-monospace,SFMono-Regular,Menlo,monospace;color:var(--muted);margin:0 0 10px}
.preview{border:1px solid var(--line);border-radius:18px;background:var(--surface);padding:18px;min-height:220px;display:grid;place-items:center;overflow:hidden}
.preview svg{display:block;width:100%;height:auto}
.preview:empty:before{content:"carregando…";color:var(--muted);font:12px ui-monospace,SFMono-Regular,Menlo,monospace}
.grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(220px,1fr));gap:12px;margin-top:20px}
.tile{border:1px solid var(--line);border-radius:14px;background:var(--surface);padding:10px;text-align:left;cursor:pointer;color:inherit;font:inherit;transition:border-color .18s,transform .18s}
.tile:hover{border-color:var(--accent);transform:translateY(-2px)}
.tile[aria-pressed="true"]{border-color:var(--accent);box-shadow:0 0 0 2px rgba(124,140,255,.18)}
.tile img{display:block;width:100%;height:auto;border-radius:8px;background:#0e1117}
.tile span{display:block;margin-top:8px;font:600 11px ui-monospace,SFMono-Regular,Menlo,monospace;color:var(--muted);text-transform:uppercase;letter-spacing:.08em}
footer{margin-top:28px;padding-top:18px;border-top:1px solid var(--line);color:var(--muted);font:12px ui-monospace,SFMono-Regular,Menlo,monospace;word-break:break-all}
</style>
</head>
<body>
<header>
  <div class="eyebrow">readkit / live assets</div>
  <h1>Galeria de personalização</h1>
  <p>Amostra, paleta, modo e card são estado da URL. Cada SVG é injetado inline com ids escopados pelo tema.</p>
</header>
<main>
  <div class="controls">
    <label>amostra<select id="sample"></select></label>
    <label>paleta<select id="preset"></select></label>
    <label>modo<select id="mode"><option value="dark">dark</option><option value="light">light</option><option value="auto">auto</option></select></label>
    <label>card<select id="asset"></select></label>
  </div>
  <div class="status" id="status"></div>
  <div class="preview" id="preview" aria-live="polite"></div>
  <div class="grid" id="grid"></div>
  <footer id="link"></footer>
</main>
<script>
(function(){
  const samples = `)

	writeOptions(&b, samples)
	b.WriteString(`
  const presets = `)
	writePresetOptions(&b, presets)
	b.WriteString(`
  const assets = `)
	writeOptions(&b, assets)
	b.WriteString(`
  const $ = id => document.getElementById(id);
  const state = {sample:'',preset:'',mode:'dark',asset:''};
  let controller = null;

  function fill(select, values){
    values.forEach(v => { const o=document.createElement('option'); o.value=v.id; o.textContent=v.label; select.appendChild(o); });
  }
  fill($('sample'), samples);
  fill($('preset'), presets);
  fill($('asset'), assets);

  function readHash(){
    const h = new URLSearchParams(location.hash.slice(1));
    state.sample = samples.some(v=>v.id===h.get('sample')) ? h.get('sample') : samples[0].id;
    state.preset = presets.some(v=>v.id===h.get('preset')) ? h.get('preset') : presets[0].id;
    state.mode = ['dark','light','auto'].includes(h.get('mode')) ? h.get('mode') : 'dark';
    state.asset = assets.some(v=>v.id===h.get('asset')) ? h.get('asset') : assets[0].id;
    $('sample').value=state.sample; $('preset').value=state.preset;
    $('mode').value=state.mode; $('asset').value=state.asset;
  }
  function writeHash(){
    const h = new URLSearchParams(state);
    history.replaceState(null,'','#'+h.toString());
    $('link').textContent = location.href;
  }
  function assetURL(name){
    return '/api/assets/'+encodeURIComponent(name)+'?sample='+encodeURIComponent(state.sample)+'&preset='+encodeURIComponent(state.preset)+'&mode='+encodeURIComponent(state.mode);
  }
  async function load(){
    if(controller) controller.abort();
    controller = new AbortController();
    const signal = controller.signal;
    const status = $('status'); const preview = $('preview'); const grid = $('grid');
    status.textContent = 'carregando '+assets.length+' cards…';
    preview.textContent=''; grid.textContent='';
    writeHash();
    try{
      const svgs = await Promise.all(assets.map(async v=>{
        const res = await fetch(assetURL(v.id),{signal});
        if(!res.ok) throw new Error(v.id+': HTTP '+res.status);
        return [v.id, await res.text()];
      }));
      const map = Object.fromEntries(svgs);
      const selected = map[state.asset] || svgs[0][1];
      preview.innerHTML = selected;
      assets.forEach(v=>{
        const tile=document.createElement('button');
        tile.className='tile';
        tile.setAttribute('aria-pressed', String(v.id===state.asset));
        const img=document.createElement('img');
        img.alt='card '+v.label;
        img.src='data:image/svg+xml;charset=utf-8,'+encodeURIComponent(map[v.id]);
        const label=document.createElement('span'); label.textContent=v.label;
        tile.appendChild(img); tile.appendChild(label);
        tile.addEventListener('click',()=>{ state.asset=v.id; $('asset').value=v.id; writeHash(); load(); });
        grid.appendChild(tile);
      });
      status.textContent = samples.find(v=>v.id===state.sample).label+' · '+presets.find(v=>v.id===state.preset).label+' · '+state.mode+' · '+assets.length+' assets';
    }catch(err){
      if(err.name!=='AbortError') status.textContent='erro: '+err.message;
    }
  }
  ['sample','preset','mode','asset'].forEach(id=>{
    $(id).addEventListener('change',()=>{ state[id]=$(id).value; load(); });
  });
  window.addEventListener('hashchange',()=>{ readHash(); load(); });
  readHash(); load();
})();
</script>
</body>
</html>
`)
	return b.String()
}

func writeOptions(b *strings.Builder, values []string) {
	fmt.Fprint(b, "[")
	for i, v := range values {
		if i > 0 {
			fmt.Fprint(b, ",")
		}
		fmt.Fprintf(b, "{\"id\":%q,\"label\":%q}", v, strings.ToUpper(v))
	}
	fmt.Fprint(b, "]")
}

func writePresetOptions(b *strings.Builder, presets []core.PresetMeta) {
	fmt.Fprint(b, "[")
	for i, p := range presets {
		if i > 0 {
			fmt.Fprint(b, ",")
		}
		fmt.Fprintf(b, "{\"id\":%q,\"label\":%q}", html.EscapeString(p.ID), html.EscapeString(p.Label))
	}
	fmt.Fprint(b, "]")
}
