package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1492 — Light Pollution Action Plan</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 85% -10%,#3a2a05,transparent),radial-gradient(800px 500px at 0% 110%,#1e1b4b,transparent),#0b0a14;color:#fef9ec}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;gap:6px;flex-wrap:wrap;background:rgba(255,255,255,.07);border:1px solid rgba(251,191,36,.35);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#fde68a;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#fbbf24,#f59e0b);color:#2a1a00}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#d6c9a8;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(251,191,36,.22);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.4)}
.street{position:relative;height:340px;border-radius:20px;overflow:hidden;background:linear-gradient(#070716 0 68%,#17131f 68% 100%);border:1px solid rgba(255,255,255,.12)}
.star{position:absolute;width:3px;height:3px;border-radius:50%;background:#fff;opacity:.75}
.lamp{position:absolute;bottom:0;width:110px;margin-left:-55px;text-align:center;cursor:pointer;background:none;border:0;color:inherit;padding:0}
.pole{display:block;width:6px;height:170px;margin:0 auto;background:linear-gradient(#4b4458,#241f31);border-radius:3px}
.head{display:block;width:34px;height:14px;margin:0 auto -4px;background:#2b2438;border:2px solid #fbbf24;border-radius:8px 8px 4px 4px;position:relative;z-index:2}
.bulb{display:block;width:16px;height:16px;margin:-8px auto 0;border-radius:50%;background:#fde68a;box-shadow:0 0 34px 16px rgba(251,191,36,.75);position:relative;z-index:2}
.cone{display:block;width:110px;height:150px;margin:-6px auto 0;background:linear-gradient(rgba(251,191,36,.5),rgba(251,191,36,.02));clip-path:polygon(42% 0,58% 0,100% 100%,0 100%)}
.halo{display:block;position:absolute;left:50%;top:-46px;width:120px;height:90px;margin-left:-60px;border-radius:50%;background:radial-gradient(rgba(251,191,36,.55),transparent 70%)}
.lamp small{display:block;margin-top:6px;font-size:11px;color:#fde68a;line-height:1.25;overflow-wrap:anywhere}
.lamp.sel .head{border-color:#fff}.lamp.sel small{color:#fff;font-weight:800}
.grid{display:grid;grid-template-columns:1fr minmax(280px,400px);gap:18px;margin-top:18px}
@media(max-width:860px){.grid{grid-template-columns:1fr}.street{height:320px}}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.05);border:1px solid rgba(251,191,36,.2);border-radius:20px;padding:16px}
.kpi b{font-size:30px;display:block;color:#fbbf24}.kpi span{color:#d6c9a8;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.row{display:flex;flex-wrap:wrap;gap:8px 12px;justify-content:space-between;padding:12px 15px;border-radius:16px;background:rgba(255,255,255,.05);margin-top:10px;border-left:6px solid #fbbf24}
.row.E{border-color:#ef4444}.row.D{border-color:#fb923c}.row.A{border-color:#34d399}.row.B{border-color:#a3e635}
.chip{display:inline-block;background:rgba(251,191,36,.16);border:1px solid rgba(251,191,36,.4);color:#fde68a;border-radius:999px;padding:2px 10px;font-size:12px;margin:2px 2px 0 0}
textarea{width:100%;min-height:130px;border-radius:16px;border:1px solid rgba(251,191,36,.35);background:#100d1c;color:#fef9ec;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,#fbbf24,#f59e0b);color:#2a1a00;cursor:pointer;margin-top:12px}
.note{color:#c9bb96;font-size:14px;line-height:1.55;margin-top:18px}.big{font-size:56px;font-weight:800;line-height:1;color:#fbbf24}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1492</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card"><h2 data-i18n="street"></h2><p class="note" data-i18n="streethint"></p>
<div class="street" id="street"></div>
<p><span data-i18n="selected"></span>: <strong id="selname">–</strong> · <span id="seldetail"></span></p></section>
<div class="grid">
<section class="card"><h2 data-i18n="plan"></h2><div id="rows"></div></section>
<section class="card"><h2 data-i18n="indicators"></h2><div class="kpis">
<div class="kpi"><span data-i18n="meanscore"></span><b id="k-score">–</b></div>
<div class="kpi"><span data-i18n="wasted"></span><b id="k-waste">–</b></div>
<div class="kpi"><span data-i18n="needaction"></span><b id="k-need">–</b></div>
<div class="kpi"><span data-i18n="projection"></span><b id="k-proj">–</b></div></div>
<p class="note"><span data-i18n="worst"></span>: <strong id="worst">–</strong></p>
<p class="note" data-i18n="scoring"></p></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="audit"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Light Pollution Action Plan",subtitle:"A streetlamp glow audit for homes and cities: score every fixture, see the light thrown at the sky, and get a prioritized fix plan — local and private.",street:"Streetlamp glow audit",streethint:"Glow halo = wasted upward light. Tap a lamp to inspect it; the worst offenders glow widest.",selected:"Selected fixture",plan:"Action plan, worst first",indicators:"Indicators",meanscore:"Mean score /100",wasted:"Wasted upward lm",needaction:"Need action",projection:"Plan waste cut",worst:"Worst fixture",scoring:"Scoring penalizes upward light, weak shielding, blue-rich color above 2700K and long hours; existing dimming earns points back.",try:"Audit your fixtures",tryhint:"Paste JSON like the example ({\"fixtures\":[...]}) and audit locally.",audit:"Audit",limits:"Honest limits: a local planning aid from data you provide. It does not replace municipal lighting codes, electrical professionals or official dark-sky certification; check local rules before changing public lighting.",score:"score",wastedlm:"wasted lm",keep:"keep as is",ok:"Audit updated.",err:"Invalid JSON or fixtures.",shield:"shield it",redirect:"redirect downward",warm:"warmer lamp ≤3000K",dim:"dim after peak",curfew:"curfew / timer"},
pt:{title:"Plano de Ação contra Poluição Luminosa",subtitle:"Auditoria do brilho dos postes para casas e cidades: pontue cada luminária, veja a luz jogada no céu e receba um plano de correção priorizado — local e privado.",street:"Auditoria do brilho dos postes",streethint:"Halo de brilho = luz desperdiçada para cima. Toque num poste para inspecionar; os piores brilham mais largo.",selected:"Luminária selecionada",plan:"Plano de ação, piores primeiro",indicators:"Indicadores",meanscore:"Nota média /100",wasted:"Lúmens desperdiçados p/ cima",needaction:"Precisam de ação",projection:"Corte de desperdício do plano",worst:"Pior luminária",scoring:"A nota penaliza luz para cima, blindagem fraca, cor azulada acima de 2700K e muitas horas; redução já aplicada devolve pontos.",try:"Audite suas luminárias",tryhint:"Cole JSON como o exemplo ({\"fixtures\":[...]}) e audite localmente.",audit:"Auditar",limits:"Limites honestos: ajuda local de planejamento a partir dos dados que você fornece. Não substitui códigos municipais de iluminação, profissionais de elétrica nem certificação oficial de céu escuro; confira as regras locais antes de alterar iluminação pública.",score:"nota",wastedlm:"lm desperdiçados",keep:"manter como está",ok:"Auditoria atualizada.",err:"JSON ou luminárias inválidas.",shield:"blindar",redirect:"redirecionar para baixo",warm:"lâmpada mais quente ≤3000K",dim:"reduzir após o pico",curfew:"horário de desligar"},
es:{title:"Plan de Acción contra la Contaminación Lumínica",subtitle:"Auditoría del resplandor de las farolas para hogares y ciudades: puntúa cada luminaria, ve la luz lanzada al cielo y recibe un plan de corrección priorizado — local y privado.",street:"Auditoría del resplandor de farolas",streethint:"Halo de resplandor = luz desperdiciada hacia arriba. Toca una farola para inspeccionarla; las peores brillan más ancho.",selected:"Luminaria seleccionada",plan:"Plan de acción, peores primero",indicators:"Indicadores",meanscore:"Nota media /100",wasted:"Lúmenes desperdiciados hacia arriba",needaction:"Necesitan acción",projection:"Recorte de desperdicio del plan",worst:"Peor luminaria",scoring:"La nota penaliza la luz hacia arriba, el apantallamiento débil, el color azulado sobre 2700K y las muchas horas; la atenuación ya aplicada devuelve puntos.",try:"Audita tus luminarias",tryhint:"Pega JSON como el ejemplo ({\"fixtures\":[...]}) y audita localmente.",audit:"Auditar",limits:"Límites honestos: ayuda local de planificación a partir de los datos que aportas. No sustituye los códigos municipales de alumbrado, a los profesionales eléctricos ni la certificación oficial de cielo oscuro; revisa las normas locales antes de cambiar el alumbrado público.",score:"nota",wastedlm:"lm desperdiciados",keep:"mantener como está",ok:"Auditoría actualizada.",err:"JSON o luminarias no válidos.",shield:"apantallarla",redirect:"redirigir hacia abajo",warm:"lámpara más cálida ≤3000K",dim:"atenuar tras el pico",curfew:"horario de apagado"}};
let lang=localStorage.getItem("ara1492-lang")||"en"; if(!I18N[lang])lang="en";
let data=null, sel=0;
function esc(s){return String(s).replace(/[&<>"]/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c]));}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const d=data,t=I18N[lang],max=Math.max(1,...d.reports.map(r=>r.wasted_lumens));
 let stars="";for(let i=0;i<46;i++){stars+='<span class="star" style="left:'+((i*73)%97)+'%;top:'+((i*37)%52)+'%"></span>';}
 document.getElementById("street").innerHTML=stars+d.reports.slice(0,6).map((r,i)=>{
  const g=0.25+0.75*r.wasted_lumens/max, x=10+i*(80/Math.max(1,Math.min(6,d.reports.length)-1||1));
  return '<button class="lamp'+(i===sel?" sel":"")+'" data-i="'+i+'" style="left:'+x+'%"><span class="halo" style="opacity:'+g.toFixed(2)+';transform:scale('+(0.6+g).toFixed(2)+')"></span><span class="head"></span><span class="bulb" style="opacity:'+(0.45+0.55*g).toFixed(2)+'"></span><span class="cone" style="opacity:'+g.toFixed(2)+'"></span><span class="pole" style="height:64px"></span><small>'+esc(r.name)+'<br>'+r.grade+" · "+r.score.toFixed(0)+"</small></button>";}).join("");
 document.querySelectorAll(".lamp").forEach(b=>b.onclick=()=>{sel=+b.dataset.i;render();});
 const r=d.reports[Math.min(sel,d.reports.length-1)];
 document.getElementById("selname").textContent=r.name;
 document.getElementById("seldetail").textContent=t.score+" "+r.score.toFixed(1)+" ["+r.grade+"] · "+Math.round(r.wasted_lumens)+" "+t.wastedlm+" · "+r.color_temp_k+"K · ↑"+r.upward_percent+"%";
 document.getElementById("k-score").textContent=d.mean_score.toFixed(1);
 document.getElementById("k-waste").textContent=Math.round(d.wasted_lumens).toLocaleString();
 document.getElementById("k-need").textContent=d.needing_action+"/"+d.count;
 document.getElementById("k-proj").textContent="-"+d.projected_waste_cut_percent.toFixed(0)+"%";
 document.getElementById("worst").textContent=d.worst_fixture;
 document.getElementById("rows").innerHTML=d.reports.map(r=>'<div class="row '+r.grade+'"><div><strong>'+esc(r.name)+'</strong><br>'+(r.actions.length?r.actions.map(a=>'<span class="chip">'+t[a]+"</span>").join(""):'<span class="chip">'+t.keep+"</span>")+'</div><span>'+t.score+" <b>"+r.score.toFixed(0)+" ["+r.grade+"]</b><br>"+Math.round(r.wasted_lumens)+" "+t.wastedlm+"</span></div>").join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1492-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/audit",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); sel=0; render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({fixtures:[{name:"Central Avenue streetlamp",lumens:12000,shielding:"unshielded",color_temp_k:4000,upward_percent:35,hours_per_night:12,dimming_percent:0}]},null,2);
apply();
</script></body></html>`
