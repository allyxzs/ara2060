package main

// Trilingual page for ARA 2060 (EN default, PT, ES): vertical farm shelves.
const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 2060 — Food Futures Lab</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,Segoe UI,sans-serif;background:radial-gradient(900px 500px at 12% -10%,#083344,transparent),radial-gradient(800px 500px at 110% 110%,#052e16,transparent),#02141c;color:#f8fafc;min-height:100vh}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#e2e8f0;font-weight:700;cursor:pointer}
.pill button.on{background:#22d3ee;color:#0b1120}
h1{font-size:clamp(30px,5vw,54px);margin:20px 0 4px;line-height:1.05}
.sub{color:#cbd5e1;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);margin-top:18px;box-shadow:0 18px 50px rgba(0,0,0,.35)}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(200px,1fr));gap:14px}
.stat{border-radius:20px;padding:16px;background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.1)}
.stat small{color:#94a3b8;text-transform:uppercase;letter-spacing:.08em}
.stat b{font-size:clamp(26px,4vw,40px);display:block;margin-top:6px;color:#22d3ee}
.row{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;align-items:center;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;cursor:pointer;border:1px solid transparent}
.row.sel{border-color:#22d3ee;background:rgba(255,255,255,.1)}
textarea{width:100%;min-height:130px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:rgba(2,6,23,.7);color:#f8fafc;padding:14px;font-family:ui-monospace,monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:#22d3ee;color:#0b1120;cursor:pointer;margin-top:12px}
.note{color:#94a3b8;font-size:14px;line-height:1.55;margin-top:16px}
.legend{display:flex;flex-wrap:wrap;gap:14px;margin-top:12px;color:#cbd5e1;font-size:14px}
.legend i{width:14px;height:14px;border-radius:4px;display:inline-block;margin-right:6px;vertical-align:-2px}
.shelves{display:grid;grid-template-columns:repeat(auto-fit,minmax(170px,1fr));gap:16px}
.shelf{border:1px solid rgba(255,255,255,.18);border-radius:16px;padding:12px;cursor:pointer;background:rgba(2,20,28,.45)}
.shelf.sel{border-color:#22d3ee;box-shadow:0 0 24px rgba(34,211,238,.35)}
.shelf h4{margin:0 0 10px;font-size:15px}
.level{display:flex;justify-content:space-around;padding:6px 2px 2px;border-bottom:4px solid #22d3ee;border-radius:4px;margin-bottom:8px}
.level i{width:18px;height:18px;border-radius:50% 50% 50% 4px;background:radial-gradient(circle at 35% 35%,#bbf7d0,#22c55e);display:block}
.shelf small{color:#94a3b8}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 12px">ARA 2060</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card"><h2 data-i18n="hero"></h2><div class="shelves" id="shelves"></div></section>
<section class="card"><h2 id="selname">–</h2><div class="grid" id="stats"></div>
<h3 data-i18n="plan"></h3><ul id="actions"></ul></section>
<section class="card"><h2 data-i18n="ranking"></h2><div id="rows"></div></section>
<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input" aria-label="JSON"></textarea><br><button class="btn" id="run" data-i18n="analyze"></button><p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p></div>
<script>
const I18N={"en": {"title": "Food Futures Lab", "subtitle": "Vertical farm shelves for tomorrow's food: compare growing systems by yield, protein, water and energy — private and offline.", "hero": "Vertical farm shelves", "ranking": "System ranking", "plan": "Lab moves", "try": "Test your systems", "tryhint": "Paste JSON like the example ({\"systems\":[...]}) with area, layers and per-kilo water/energy/protein.", "analyze": "Run the lab", "limits": "Honest limits: a local planning lab with simplified factors (protein need 50 g/day, field yield 3 kg/m²·yr). It does not replace agronomists, food-safety rules or nutrition professionals; yields and energy use vary widely by crop, climate and equipment.", "annual": "Harvest kg/yr", "protein": "Protein kg/yr", "people": "People's protein", "water": "Water m³/yr", "energy": "Energy MWh/yr", "score": "Futures score", "layers": "layers", "leading": "leading", "promising": "promising", "emerging": "emerging", "hungry": "resource-hungry", "cut_energy": "Cut lighting/cooling energy", "recycle_water": "Recycle nutrient water", "add_protein_crop": "Add a protein crop (beans, algae, fungi)", "expand_layers": "Expand layers / shelf area", "led_schedule": "Tune LED spectrum and schedule", "nutrient_loop": "Close the nutrient loop", "ok": "Lab updated.", "err": "Invalid JSON or values."}, "pt": {"title": "Laboratório de Futuros da Comida", "subtitle": "Prateleiras de fazenda vertical para a comida de amanhã: compare sistemas de cultivo por rendimento, proteína, água e energia — privado e offline.", "hero": "Prateleiras da fazenda vertical", "ranking": "Ranking de sistemas", "plan": "Movimentos do laboratório", "try": "Teste seus sistemas", "tryhint": "Cole JSON como o exemplo ({\"systems\":[...]}) com área, camadas e água/energia/proteína por quilo.", "analyze": "Rodar o laboratório", "limits": "Limites honestos: laboratório local de planejamento com fatores simplificados (necessidade de proteína 50 g/dia, rendimento de campo 3 kg/m²·ano). Não substitui agrônomos, regras de segurança alimentar nem profissionais de nutrição; rendimentos e consumo de energia variam muito por cultura, clima e equipamento.", "annual": "Colheita kg/ano", "protein": "Proteína kg/ano", "people": "Proteína p/ pessoas", "water": "Água m³/ano", "energy": "Energia MWh/ano", "score": "Nota de futuro", "layers": "camadas", "leading": "líder", "promising": "promissor", "emerging": "emergente", "hungry": "faminto de recursos", "cut_energy": "Cortar energia de luz/refrigeração", "recycle_water": "Reciclar água de nutrientes", "add_protein_crop": "Adicionar cultura proteica (feijão, algas, fungos)", "expand_layers": "Expandir camadas / área", "led_schedule": "Ajustar espectro e horário do LED", "nutrient_loop": "Fechar o ciclo de nutrientes", "ok": "Laboratório atualizado.", "err": "JSON ou valores inválidos."}, "es": {"title": "Laboratorio de Futuros de la Comida", "subtitle": "Estanterías de granja vertical para la comida de mañana: compara sistemas de cultivo por rendimiento, proteína, agua y energía — privado y sin conexión.", "hero": "Estanterías de la granja vertical", "ranking": "Ranking de sistemas", "plan": "Movimientos del laboratorio", "try": "Prueba tus sistemas", "tryhint": "Pega JSON como el ejemplo ({\"systems\":[...]}) con área, capas y agua/energía/proteína por kilo.", "analyze": "Ejecutar el laboratorio", "limits": "Límites honestos: laboratorio local de planificación con factores simplificados (necesidad de proteína 50 g/día, rendimiento de campo 3 kg/m²·año). No sustituye a agrónomos, normas de seguridad alimentaria ni profesionales de nutrición; rendimientos y consumo energético varían mucho según cultivo, clima y equipo.", "annual": "Cosecha kg/año", "protein": "Proteína kg/año", "people": "Proteína p/ personas", "water": "Agua m³/año", "energy": "Energía MWh/año", "score": "Nota de futuro", "layers": "capas", "leading": "líder", "promising": "prometedor", "emerging": "emergente", "hungry": "hambriento de recursos", "cut_energy": "Recortar energía de luz/refrigeración", "recycle_water": "Reciclar agua de nutrientes", "add_protein_crop": "Añadir cultivo proteico (frijol, algas, hongos)", "expand_layers": "Expandir capas / área", "led_schedule": "Ajustar espectro y horario LED", "nutrient_loop": "Cerrar el ciclo de nutrientes", "ok": "Laboratorio actualizado.", "err": "JSON o valores no válidos."}};
let lang=localStorage.getItem("ara2060-lang")||"en"; if(!I18N[lang])lang="en";
let data=null,sel=0;
function render(){const t=I18N[lang],a=data.ranking[sel];
 document.getElementById("shelves").innerHTML=data.ranking.map((r,i)=>{
  let lv="";for(let k=0;k<Math.min(r.layers,8);k++){lv+='<div class="level">'+'<i></i>'.repeat(5)+'</div>';}
  return '<div class="shelf'+(i===sel?" sel":"")+'" data-i="'+i+'"><h4>'+r.name+'</h4>'+lv+'<small>'+r.layers+' '+t.layers+' · '+t.score+' '+r.score.toFixed(1)+'</small></div>';}).join("");
 document.getElementById("selname").textContent=a.name+" · "+t[a.level];
 document.getElementById("stats").innerHTML=[["annual",Math.round(a.annual_kg).toLocaleString()],["protein",a.protein_kg.toFixed(1)],["people",a.people_protein.toFixed(1)],["water",a.water_m3.toFixed(1)],["energy",a.energy_mwh.toFixed(1)],["score",a.score.toFixed(1)]].map(x=>'<div class="stat"><small>'+t[x[0]]+'</small><b>'+x[1]+'</b></div>').join("");
 document.getElementById("actions").innerHTML=a.actions.map(x=>"<li>"+t[x]+"</li>").join("");
 document.getElementById("rows").innerHTML=data.ranking.map((r,i)=>'<div class="row'+(i===sel?" sel":"")+'" data-i="'+i+'"><strong>'+r.name+'</strong><span>'+t.score+' '+r.score.toFixed(1)+' · '+t[r.level]+' · '+Math.round(r.annual_kg).toLocaleString()+' kg</span></div>').join("");
 document.querySelectorAll("[data-i]").forEach(e=>e.onclick=()=>{sel=+e.dataset.i;render();});}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara2060-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/lab",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); sel=0; render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
document.getElementById("input").value=JSON.stringify({"systems": [{"name": "Leafy Greens Tower", "area_m2": 120, "layers": 8, "yield_kg_m2_year": 32, "water_l_per_kg": 12, "energy_kwh_per_kg": 6.5, "protein_g_per_kg": 22}, {"name": "Tomato Shelf", "area_m2": 200, "layers": 4, "yield_kg_m2_year": 28, "water_l_per_kg": 35, "energy_kwh_per_kg": 4.2, "protein_g_per_kg": 9}]},null,2);
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
apply();
</script></body></html>
`
