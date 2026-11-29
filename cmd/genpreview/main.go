// Command genpreview writes the complete local artifact set: the 15 SVG
// assets in both theme modes, one README per sample, a static gallery that
// works from disk, and a manifest describing every generated surface.
package main

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"readkit/internal/core"
	"readkit/internal/web"
)

type previewFile struct {
	Sample string `json:"sample"`
	Mode   string `json:"mode"`
	Asset  string `json:"asset"`
	File   string `json:"file"`
}

type manifest struct {
	Service string            `json:"service"`
	Version string            `json:"version"`
	Samples []string          `json:"samples"`
	Presets []core.PresetMeta `json:"presets"`
	Assets  []string          `json:"assets"`
	Formats []string          `json:"formats"`
	Modes   []string          `json:"modes"`
	Files   []previewFile     `json:"files"`
	Gallery string            `json:"gallery"`
	LiveAPI string            `json:"liveApi"`
}

func main() {
	root := "."
	if len(os.Args) > 1 && strings.TrimSpace(os.Args[1]) != "" {
		root = os.Args[1]
	}
	assetDir := filepath.Join(root, "assets")
	outDir := filepath.Join(root, "preview_out")
	must(os.MkdirAll(assetDir, 0o755))
	must(os.MkdirAll(outDir, 0o755))

	samples := core.Samples()
	names := sortedKeys(samples)
	assetNames := web.AssetNames()
	modes := []string{"dark", "light"}
	presets := core.Presets()

	files := make([]previewFile, 0, len(names)*len(modes)*len(assetNames))
	demo := samples["readkit"]

	badges := map[string]badge{
		"license-badge.svg": {"license", "MIT", "#7FB896"},
		"version-badge.svg": {"version", "v1.0.0", "#A5834F"},
		"status-badge.svg":  {"status", "stable", "#6E7FFF"},
		"routes-badge.svg":  {"routes", "17", "#E2B77A"},
	}
	for file, b := range badges {
		must(os.WriteFile(filepath.Join(assetDir, file), []byte(badgeSVG(b)), 0o644))
	}

	for _, mode := range modes {
		for _, name := range assetNames {
			svg := web.Asset(web.WithMode(demo, core.Mode(mode)), name)
			suffix := ""
			if mode == "light" {
				suffix = "-light"
			}
			file := name + suffix + ".svg"
			must(os.WriteFile(filepath.Join(assetDir, file), []byte(svg), 0o644))
			files = append(files, previewFile{Sample: "readkit", Mode: mode, Asset: name, File: "assets/" + file})
		}
	}

	for _, sample := range names {
		p := samples[sample]
		sampleDir := filepath.Join(outDir, sample)
		sampleAssets := filepath.Join(sampleDir, "assets")
		must(os.MkdirAll(sampleAssets, 0o755))
		must(os.WriteFile(filepath.Join(sampleDir, "README.md"), []byte(p.Markdown()), 0o644))
		for _, mode := range modes {
			for _, name := range assetNames {
				svg := web.Asset(web.WithMode(p, core.Mode(mode)), name)
				suffix := ""
				if mode == "light" {
					suffix = "-light"
				}
				file := name + suffix + ".svg"
				must(os.WriteFile(filepath.Join(sampleAssets, file), []byte(svg), 0o644))
				files = append(files, previewFile{Sample: sample, Mode: mode, Asset: name, File: "preview_out/" + sample + "/assets/" + file})
			}
		}
	}

	gallery := staticGallery(names, assetNames, modes)
	must(os.WriteFile(filepath.Join(outDir, "index.html"), []byte(gallery), 0o644))
	must(os.WriteFile(filepath.Join(outDir, "gallery.html"), []byte(gallery), 0o644))

	data := manifest{
		Service: "readkit", Version: core.Version, Samples: names,
		Presets: presets, Assets: assetNames, Formats: core.ExportFormats,
		Modes: modes, Files: files, Gallery: "preview_out/index.html",
		LiveAPI: "GET /gallery (todos os presets, com estado em URL)",
	}
	raw, err := json.MarshalIndent(data, "", "  ")
	must(err)
	must(os.WriteFile(filepath.Join(outDir, "manifest.json"), append(raw, '\n'), 0o644))

	fmt.Printf("readkit: %d samples, %d assets, %d modes, %d SVGs\n",
		len(names), len(assetNames), len(modes), len(files))
}

func webAsset(p core.Project, name string, mode core.Mode) string {
	return web.Asset(web.WithMode(p, mode), name)
}

type badge struct {
	label string
	value string
	color string
}

func badgeSVG(b badge) string {
	labelW := len(b.label)*7 + 22
	valueW := len(b.value)*7 + 22
	w := labelW + valueW
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d 28" width="%d" height="28" role="img" aria-label="%s: %s">`+
		`<rect width="%d" height="28" rx="5" fill="#201912"/>`+
		`<path d="M5 0h%dv28H5a5 5 0 0 1-5-5V5a5 5 0 0 1 5-5z" fill="#2C241D"/>`+
		`<path d="M%d 0h%da5 5 0 0 1 5 5v18a5 5 0 0 1-5 5h-%dz" fill="%s"/>`+
		`<text x="%d" y="18.5" fill="#A79B8C" font-family="ui-monospace,Menlo,monospace" font-size="11" text-anchor="middle">%s</text>`+
		`<text x="%d" y="18.5" fill="#F5F1EA" font-family="ui-monospace,Menlo,monospace" font-size="11" font-weight="600" text-anchor="middle">%s</text>`+
		`</svg>`,
		w, w, html.EscapeString(b.label), html.EscapeString(b.value),
		w, labelW, labelW, valueW, w-5, b.color,
		labelW/2, html.EscapeString(b.label), labelW+valueW/2, html.EscapeString(b.value))
}

func staticGallery(samples, assets, modes []string) string {
	var b strings.Builder
	b.WriteString(`<!doctype html>
<html lang="pt-br">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>readkit · galeria local</title>
<style>
:root{color-scheme:dark;--bg:#0b0d12;--surface:#12161f;--line:#222a38;--text:#e8ecf5;--muted:#8d97aa;--accent:#7c8cff}
*{box-sizing:border-box}
body{margin:0;background:radial-gradient(900px 500px at 12% -10%,#1b2440 0%,transparent 60%),var(--bg);color:var(--text);font:14px/1.5 ui-sans-serif,system-ui,-apple-system,"Segoe UI",sans-serif}
header{padding:32px clamp(18px,5vw,64px) 18px;border-bottom:1px solid var(--line)}
.eyebrow{font:600 10px/1 ui-monospace,SFMono-Regular,Menlo,monospace;letter-spacing:.18em;text-transform:uppercase;color:var(--accent)}
h1{margin:10px 0 6px;font-size:clamp(26px,4vw,40px);letter-spacing:-.03em}
p{margin:0;color:var(--muted)}
main{padding:22px clamp(18px,5vw,64px) 60px}
.controls{display:grid;grid-template-columns:repeat(auto-fit,minmax(170px,1fr));gap:12px;margin-bottom:18px}
label{display:block;font:600 10px/1 ui-monospace,SFMono-Regular,Menlo,monospace;letter-spacing:.12em;text-transform:uppercase;color:var(--muted)}
select{width:100%;margin-top:8px;padding:10px 12px;border:1px solid var(--line);border-radius:10px;background:var(--surface);color:var(--text);font:inherit}
.preview,.frame{border:1px solid var(--line);border-radius:18px;background:var(--surface);padding:16px}
.preview{min-height:200px;display:grid;place-items:center;overflow:hidden}
.preview svg{display:block;width:100%;height:auto}
.chips{display:flex;flex-wrap:wrap;gap:8px;margin:16px 0}
.chip{border:1px solid var(--line);background:var(--surface);color:var(--muted);border-radius:999px;padding:7px 12px;font:600 11px ui-monospace,SFMono-Regular,Menlo,monospace;cursor:pointer;text-transform:uppercase}
.chip[aria-pressed="true"]{border-color:var(--accent);color:var(--text);box-shadow:0 0 0 2px rgba(124,140,255,.15)}
.note{margin-top:18px;color:var(--muted);font:12px ui-monospace,SFMono-Regular,Menlo,monospace;word-break:break-all}
</style>
</head>
<body>
<header><div class="eyebrow">readkit / local preview</div><h1>Galeria de assets</h1><p>Artefatos gerados por <code>cmd/genpreview</code>. Estado em URL, SVG inline, temas claros e escuros.</p></header>
<main>
  <div class="controls">
    <label>amostra<select id="sample"></select></label>
    <label>modo<select id="mode"></select></label>
    <label>card<select id="asset"></select></label>
  </div>
  <div class="chips" id="chips"></div>
  <div class="preview" id="preview"></div>
  <div class="note" id="link"></div>
</main>
<script>
(function(){
  const samples = `)
	writeStrings(&b, samples)
	b.WriteString(`
  const modes = `)
	writeStrings(&b, modes)
	b.WriteString(`
  const assets = `)
	writeStrings(&b, assets)
	b.WriteString(`
  const $ = id => document.getElementById(id);
  const state = {};
  function fill(el, values){ values.forEach(v=>{const o=document.createElement('option');o.value=v;o.textContent=v;el.appendChild(o);}); }
  fill($('sample'),samples); fill($('mode'),modes); fill($('asset'),assets);
  function readHash(){const h=new URLSearchParams(location.hash.slice(1));state.sample=samples.includes(h.get('sample'))?h.get('sample'):samples[0];state.mode=modes.includes(h.get('mode'))?h.get('mode'):'dark';state.asset=assets.includes(h.get('asset'))?h.get('asset'):assets[0];$('sample').value=state.sample;$('mode').value=state.mode;$('asset').value=state.asset;}
  function show(){
    const h=new URLSearchParams(state);history.replaceState(null,'','#'+h.toString());$('link').textContent=location.href;
    const t=document.querySelector('template[data-sample="'+state.sample+'"][data-mode="'+state.mode+'"][data-asset="'+state.asset+'"]');
    $('preview').replaceChildren(t?t.content.cloneNode(true):document.createTextNode('asset indisponível'));
    document.querySelectorAll('.chip').forEach(c=>c.setAttribute('aria-pressed',String(c.dataset.asset===state.asset)));
  }
  ['sample','mode','asset'].forEach(id=>$(id).addEventListener('change',()=>{state[id]=$(id).value;show();}));
  assets.forEach(a=>{const c=document.createElement('button');c.className='chip';c.dataset.asset=a;c.textContent=a;c.addEventListener('click',()=>{state.asset=a;$('asset').value=a;show();});$('chips').appendChild(c);});
  window.addEventListener('hashchange',()=>{readHash();show();});
  document.addEventListener('DOMContentLoaded',()=>{readHash();show();});
})();
</script>
`)
	for _, sample := range samples {
		for _, mode := range modes {
			for _, asset := range assets {
				p := sampleProject(sample)
				svg := webAsset(p, asset, core.Mode(mode))
				fmt.Fprintf(&b, `<template data-sample="%s" data-mode="%s" data-asset="%s">%s</template>\n`,
					html.EscapeString(sample), html.EscapeString(mode), html.EscapeString(asset), svg)
			}
		}
	}
	b.WriteString(`</body>
</html>
`)
	return b.String()
}

func sampleProject(name string) core.Project {
	return core.Samples()[name]
}

func writeStrings(b *strings.Builder, values []string) {
	fmt.Fprint(b, "[")
	for i, v := range values {
		if i > 0 {
			fmt.Fprint(b, ",")
		}
		fmt.Fprintf(b, "%q", v)
	}
	fmt.Fprint(b, "]")
}

func sortedKeys[T any](m map[string]T) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "genpreview:", err)
		os.Exit(1)
	}
}
