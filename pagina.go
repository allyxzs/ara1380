package main

const Pagina = `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1380 — Cultural Genealogy Curator</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:#141007;color:#f5f1e8;padding:20px}
.wrap{max-width:980px;margin:auto;display:grid;gap:16px}.card{background:rgba(255,255,255,.07);backdrop-filter:blur(14px);border:1px solid rgba(255,255,255,.16);border-radius:24px;padding:22px;box-shadow:0 18px 50px #0008}
h1{font-size:clamp(28px,6vw,52px);margin:8px 0}.accent{color:#c9a227}button,select{border:0;border-radius:999px;padding:11px 18px;font-weight:700;cursor:pointer}
button{background:linear-gradient(90deg,#c9a227,#e8cf7a);color:#141414}select{background:#222;color:#fff}
textarea{width:100%;min-height:170px;border-radius:16px;padding:14px;background:#0008;color:#fff;border:1px solid #fff3}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px}.big{font-size:42px;font-weight:800;color:#c9a227}
.row{display:flex;gap:10px;flex-wrap:wrap;align-items:center;justify-content:space-between}.item{display:flex;justify-content:space-between;gap:12px;flex-wrap:wrap;padding:10px 0;border-bottom:1px solid #fff2}
.hero{border:3px double #c9a227;text-align:center}.frames{display:flex;gap:12px;justify-content:center;flex-wrap:wrap}.frame{width:64px;height:84px;border:4px solid #c9a227;border-radius:8px;background:linear-gradient(160deg,#e8cf7a,#0006)}</style></head><body><main class="wrap">
<section class="card hero"><div class="frames"><div class="frame"></div><div class="frame"></div><div class="frame"></div></div><div class="row"><span class="accent">ARA 1380 · 127.0.0.1:13800</span>
<label><span data-i18n="langLabel"></span> <select id="lang"><option value="en">EN</option><option value="pt">PT</option><option value="es">ES</option></select></label></div>
<h1 data-i18n="title"></h1><p data-i18n="subtitle"></p></section>
<section class="card"><label data-i18n="inputLabel"></label><p data-i18n="hint"></p><textarea id="input"></textarea>
<div class="row"><button id="demo" data-i18n="demoBtn"></button><button id="run" data-i18n="runBtn"></button><span id="status"></span></div></section>
<section class="card"><h2 data-i18n="results"></h2><div class="grid">
<div><div class="big" id="count">–</div><span data-i18n="count"></span></div>
<div><div class="big" id="average">–</div><span data-i18n="average"></span></div>
<div><div class="big" id="top" style="font-size:22px">–</div><span data-i18n="top"></span></div></div>
<h3 data-i18n="items"></h3><div id="items"></div><h3 data-i18n="warnings"></h3><ul id="warnings"></ul></section>
<footer class="card" data-i18n="footer"></footer></main>
<script>
const I18N={"en": {"title": "Cultural Genealogy Curator", "subtitle": "Selects and contextualizes cultural genealogy collections — Old gold frames for the stories families keep.", "demoBtn": "Load demo", "runBtn": "Analyze", "inputLabel": "Input JSON", "results": "Results", "score": "Score", "items": "Items", "warnings": "Warnings", "footer": "Local and private: runs only on 127.0.0.1, no external network.", "langLabel": "Language", "hint": "Paste JSON or load the fixed offline demo.", "error": "Could not analyze. Check the JSON.", "ready": "Ready.", "average": "Average", "top": "Top item", "count": "Count"}, "pt": {"title": "Curador de Genealogia Cultural", "subtitle": "Seleciona e contextualiza acervos de genealogia cultural — Molduras de ouro velho para as histórias que as famílias guardam.", "demoBtn": "Carregar demo", "runBtn": "Analisar", "inputLabel": "JSON de entrada", "results": "Resultados", "score": "Pontuação", "items": "Itens", "warnings": "Avisos", "footer": "Local e privado: roda só em 127.0.0.1, sem rede externa.", "langLabel": "Idioma", "hint": "Cole o JSON ou carregue a demo fixa offline.", "error": "Não foi possível analisar. Confira o JSON.", "ready": "Pronto.", "average": "Média", "top": "Item principal", "count": "Quantidade"}, "es": {"title": "Curador de Genealogía Cultural", "subtitle": "Selecciona y contextualiza acervos de genealogía cultural — Marcos de oro viejo para las historias que guardan las familias.", "demoBtn": "Cargar demo", "runBtn": "Analizar", "inputLabel": "JSON de entrada", "results": "Resultados", "score": "Puntuación", "items": "Elementos", "warnings": "Avisos", "footer": "Local y privado: funciona solo en 127.0.0.1, sin red externa.", "langLabel": "Idioma", "hint": "Pega el JSON o carga la demo fija sin conexión.", "error": "No se pudo analizar. Revisa el JSON.", "ready": "Listo.", "average": "Promedio", "top": "Elemento principal", "count": "Cantidad"}};
const DEMO={"items": [{"title": "Retrato de casamento, 1924", "family": "Almeida", "period": "1920s", "source": "álbum familiar", "provenance": 90, "condition": 80, "context": 85}, {"title": "Carta de travessia", "family": "Rossi", "period": "1910s", "source": "baú da família", "provenance": 75, "condition": 60, "context": 95}, {"title": "Foto sem legenda", "family": "Desconhecida", "period": "?", "source": "feira de antiguidades", "provenance": 30, "condition": 70, "context": 20}]};
let lang=localStorage.getItem("ara1380-lang")||"en"; if(!I18N[lang])lang="en";
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;document.getElementById("lang").value=lang;
document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
document.getElementById("status").textContent=I18N[lang].ready;}
document.getElementById("lang").addEventListener("change",e=>{lang=e.target.value;localStorage.setItem("ara1380-lang",lang);apply();});
document.getElementById("demo").onclick=()=>{document.getElementById("input").value=JSON.stringify(DEMO,null,2);run();};
async function run(){try{const r=await fetch("/api/curate",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
if(!r.ok)throw new Error(r.status);const d=await r.json();
document.getElementById("count").textContent=d.summary.count;document.getElementById("average").textContent=d.summary.average_score;
document.getElementById("top").textContent=d.summary.top;
document.getElementById("items").innerHTML=d.items.map(i=>'<div class="item"><span>'+i.name+'<br><small>'+i.detail+'</small></span><b class="accent">'+I18N[lang].score+': '+i.score+'</b></div>').join("");
document.getElementById("warnings").innerHTML=d.warnings.map(w=>"<li>"+w+"</li>").join("");
document.getElementById("status").textContent=I18N[lang].ready;}catch(e){document.getElementById("status").textContent=I18N[lang].error;}}
document.getElementById("run").onclick=run;apply();
</script></body></html>`
