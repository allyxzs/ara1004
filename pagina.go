package main

const paginaHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 1004 — River Lab</title>
<style>
*{box-sizing:border-box}
body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(1100px 600px at 85% -10%,#3b2a6e 0,transparent 55%),radial-gradient(800px 500px at -10% 110%,#1e2a5a 0,transparent 50%),#0d0a1c;color:#ede9fe}
.wrap{max-width:1180px;margin:0 auto;padding:22px 18px 40px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.brand{display:flex;gap:14px;align-items:center;min-width:0}
.badge{width:52px;height:52px;flex:0 0 auto;border-radius:16px;background:linear-gradient(140deg,#7c3aed,#38bdf8);display:grid;place-items:center;font-weight:800;font-size:19px;color:#fff;box-shadow:0 10px 30px #7c3aed55}
h1{margin:0;font-size:clamp(24px,4vw,36px);letter-spacing:-.02em}
.sub{margin:3px 0 0;color:#b3aad6;max-width:640px}
.langs{display:flex;gap:6px;background:#ffffff14;border:1px solid #ffffff22;padding:5px;border-radius:999px;backdrop-filter:blur(8px)}
.langs button{border:0;background:transparent;color:#cdc6ef;padding:8px 16px;border-radius:999px;font-weight:700;cursor:pointer}
.langs button.on{background:linear-gradient(120deg,#8b5cf6,#6d28d9);color:#fff}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,340px),1fr));gap:16px;margin-top:20px}
.card{background:linear-gradient(160deg,#ffffff14,#ffffff08);border:1px solid #ffffff1f;border-radius:22px;padding:20px;backdrop-filter:blur(10px);box-shadow:0 18px 44px #00000055}
.card h2{margin:0 0 14px;font-size:15px;text-transform:uppercase;letter-spacing:.12em;color:#c4b5fd}
.flume{position:relative;height:230px;border-radius:16px;overflow:hidden;background:linear-gradient(#171233,#100c26);border:1px solid #ffffff26}
.bank{position:absolute;bottom:0;width:16%;height:62%;background:linear-gradient(160deg,#4c3a86,#2a2050)}
.bank.l{left:0;border-radius:0 60px 0 0}.bank.r{right:0;border-radius:60px 0 0 0}
.water{position:absolute;left:10%;right:10%;bottom:0;height:38%;background:linear-gradient(180deg,#a78bfacc,#6d28d999 45%,#312e81e6);transition:height .7s ease}
.water:before{content:"";position:absolute;top:-7px;left:0;right:0;height:14px;background:radial-gradient(ellipse 46px 8px at 46px 7px,#c4b5fd 60%,transparent 62%) repeat-x;background-size:92px 14px;opacity:.85}
.gauge{position:absolute;right:18.5%;bottom:0;height:78%;width:3px;background:#f472b6aa}
.gauge span{position:absolute;top:-4px;right:8px;font-size:11px;color:#f9a8d4;white-space:nowrap}
.rain{position:absolute;inset:0;background:repeating-linear-gradient(105deg,transparent 0 26px,#93c5fd33 26px 28px,transparent 28px 54px);opacity:0;transition:opacity .5s}
.sliders{display:grid;gap:12px;margin-top:16px}
.sliders label{display:flex;flex-wrap:wrap;justify-content:space-between;gap:8px;color:#cdc6ef;font-size:14px}
.sliders output{font-weight:800;color:#fff}
input[type=range]{width:100%;accent-color:#8b5cf6}
.presets{display:flex;flex-wrap:wrap;gap:8px;margin-top:16px}
.presets button,.run{border:1px solid #ffffff2b;background:#ffffff12;color:#ede9fe;padding:9px 15px;border-radius:999px;font-weight:700;cursor:pointer}
.presets button:hover{background:#8b5cf644}
.run{width:100%;margin-top:16px;padding:14px;background:linear-gradient(120deg,#8b5cf6,#6d28d9);border:0;color:#fff;font-size:16px}
.fields{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,150px),1fr));gap:12px}
.fields label{display:grid;gap:6px;font-size:13px;color:#b3aad6}
.fields input{background:#0d0a1c99;border:1px solid #ffffff26;border-radius:12px;color:#fff;padding:10px 12px;font-size:15px;width:100%}
.stats{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,150px),1fr));gap:12px}
.stat{background:#0d0a1c80;border:1px solid #ffffff1a;border-radius:16px;padding:14px}
.stat b{display:block;font-size:clamp(22px,3.4vw,32px);letter-spacing:-.02em}
.stat span{color:#a79fc7;font-size:12.5px}
.stat.hot b{color:#f9a8d4}.stat.vio b{color:#c4b5fd}
canvas{width:100%;height:220px;display:block}
.note{margin-top:18px;color:#a79fc7;font-size:13.5px;line-height:1.55}
.err{color:#fda4af;min-height:20px;margin-top:10px;font-weight:600}
footer{margin-top:22px;color:#7c74a3;font-size:12.5px;display:flex;flex-wrap:wrap;gap:8px;justify-content:space-between}
</style>
</head>
<body>
<div class="wrap">
<header>
  <div class="brand"><div class="badge">1004</div>
    <div><h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p></div>
  </div>
  <nav class="langs" aria-label="Language">
    <button type="button" data-lang="en">EN</button>
    <button type="button" data-lang="pt">PT</button>
    <button type="button" data-lang="es">ES</button>
  </nav>
</header>

<div class="grid">
  <section class="card">
    <h2 data-i18n="flume"></h2>
    <div class="flume"><div class="rain" id="rainFx"></div><div class="bank l"></div><div class="bank r"></div><div class="water" id="water"></div><div class="gauge"><span data-i18n="bankfullMark"></span></div></div>
    <div class="sliders">
      <label><span data-i18n="rain"></span><output id="rainOut"></output></label>
      <input type="range" id="rainRange" min="0" max="160" step="1" value="45">
      <label><span data-i18n="depth"></span><output id="depthOut"></output></label>
      <input type="range" id="depthRange" min="0.2" max="4" step="0.1" value="1.8">
    </div>
    <div class="presets">
      <button type="button" data-rain="0" data-i18n="presetDry"></button>
      <button type="button" data-rain="15" data-i18n="presetLight"></button>
      <button type="button" data-rain="45" data-i18n="presetStorm"></button>
      <button type="button" data-rain="110" data-i18n="presetExtreme"></button>
    </div>
  </section>

  <section class="card">
    <h2 data-i18n="channel"></h2>
    <div class="fields">
      <label><span data-i18n="width"></span><input id="width_m" type="number" step="any" value="12"></label>
      <label><span data-i18n="slope"></span><input id="slope" type="number" step="any" value="0.0015"></label>
      <label><span data-i18n="roughness"></span><input id="manning_n" type="number" step="any" value="0.035"></label>
      <label><span data-i18n="duration"></span><input id="duration_h" type="number" step="any" value="6"></label>
      <label><span data-i18n="catchment"></span><input id="catchment_km2" type="number" step="any" value="18"></label>
      <label><span data-i18n="runoff"></span><input id="runoff_coefficient" type="number" step="any" value="0.35"></label>
      <label><span data-i18n="bankfull"></span><input id="bankfull_depth_m" type="number" step="any" value="2.6"></label>
      <label><span data-i18n="d50"></span><input id="d50_mm" type="number" step="any" value="25"></label>
    </div>
    <button class="run" id="runBtn" type="button" data-i18n="run"></button>
    <div class="err" id="err"></div>
    <p class="note" data-i18n="how"></p>
  </section>
</div>

<section class="card" style="margin-top:16px">
  <h2 data-i18n="results"></h2>
  <div class="stats">
    <div class="stat vio"><b id="stVelocity">–</b><span data-i18n="velocity"></span></div>
    <div class="stat"><b id="stDischarge">–</b><span data-i18n="discharge"></span></div>
    <div class="stat hot"><b id="stPeak">–</b><span data-i18n="peak"></span></div>
    <div class="stat hot"><b id="stPeakDepth">–</b><span data-i18n="peakDepth"></span></div>
    <div class="stat"><b id="stFroude">–</b><span data-i18n="froude"></span></div>
    <div class="stat"><b id="stBedload">–</b><span data-i18n="bedload"></span></div>
    <div class="stat vio"><b id="stRisk">–</b><span data-i18n="risk"></span></div>
  </div>
</section>

<section class="card" style="margin-top:16px">
  <h2 data-i18n="hydro"></h2>
  <canvas id="chart" width="1080" height="440"></canvas>
  <p class="note" data-i18n="note"></p>
</section>

<footer><span data-i18n="footer"></span><span>127.0.0.1:10040</span></footer>
</div>
<script>
var I18N = {
en: {"title":"River Lab","subtitle":"A fluvial laboratory bench: dial the rain, watch the flume answer.","flume":"Simulation flume","bankfullMark":"bankfull","rain":"Rainfall (mm)","depth":"Base depth (m)","presetDry":"Dry","presetLight":"Light rain","presetStorm":"Storm","presetExtreme":"Extreme storm","channel":"Channel & catchment","width":"Width (m)","slope":"Slope (m/m)","roughness":"Manning n","duration":"Rain duration (h)","catchment":"Catchment (km2)","runoff":"Runoff coefficient","bankfull":"Bankfull depth (m)","d50":"Sediment d50 (mm)","run":"Run experiment","how":"Manning flow + SCS-style runoff peak + gamma hydrograph. Change any value and run again — everything is computed on your machine.","results":"Experiment results","velocity":"Velocity (m/s)","discharge":"Base discharge (m3/s)","peak":"Peak discharge (m3/s)","peakDepth":"Peak depth (m)","froude":"Froude / regime","bedload":"Bedload capacity (kg/s)","risk":"Flood risk","hydro":"Response curve — hydrograph over 24 h","note":"Simplified educational model: rectangular channel, steady uniform flow, no calibration. It does not replace official agencies or a hydrological study.","footer":"ARA 1004 · local & private · no telemetry","subcritical":"subcritical","critical":"critical","supercritical":"supercritical","low":"low","moderate":"moderate","high":"high","overtopping":"overtopping","error":"Check the values: something is out of range."},
pt: {"title":"Laboratório de Rios","subtitle":"Uma bancada de laboratório fluvial: ajuste a chuva e veja a calha responder.","flume":"Calha de simulação","bankfullMark":"margens plenas","rain":"Chuva (mm)","depth":"Profundidade base (m)","presetDry":"Seco","presetLight":"Chuva leve","presetStorm":"Tempestade","presetExtreme":"Tempestade extrema","channel":"Canal e bacia","width":"Largura (m)","slope":"Declividade (m/m)","roughness":"n de Manning","duration":"Duração da chuva (h)","catchment":"Bacia (km2)","runoff":"Coeficiente de escoamento","bankfull":"Profundidade de margens plenas (m)","d50":"Sedimento d50 (mm)","run":"Rodar experimento","how":"Vazão de Manning + pico de escoamento estilo SCS + hidrograma gama. Mude qualquer valor e rode de novo — tudo é calculado na sua máquina.","results":"Resultados do experimento","velocity":"Velocidade (m/s)","discharge":"Vazão base (m3/s)","peak":"Vazão de pico (m3/s)","peakDepth":"Profundidade de pico (m)","froude":"Froude / regime","bedload":"Capacidade de carga de fundo (kg/s)","risk":"Risco de cheia","hydro":"Curva de resposta — hidrograma em 24 h","note":"Modelo educacional simplificado: canal retangular, escoamento uniforme permanente, sem calibração. Não substitui órgãos oficiais nem estudo hidrológico.","footer":"ARA 1004 · local e privado · sem telemetria","subcritical":"subcrítico","critical":"crítico","supercritical":"supercrítico","low":"baixo","moderate":"moderado","high":"alto","overtopping":"transbordando","error":"Confira os valores: algo está fora da faixa."},
es: {"title":"Laboratorio de Ríos","subtitle":"Una mesa de laboratorio fluvial: ajusta la lluvia y observa cómo responde el canal.","flume":"Canal de simulación","bankfullMark":"cauce lleno","rain":"Lluvia (mm)","depth":"Profundidad base (m)","presetDry":"Seco","presetLight":"Lluvia ligera","presetStorm":"Tormenta","presetExtreme":"Tormenta extrema","channel":"Cauce y cuenca","width":"Ancho (m)","slope":"Pendiente (m/m)","roughness":"n de Manning","duration":"Duración de la lluvia (h)","catchment":"Cuenca (km2)","runoff":"Coeficiente de escorrentía","bankfull":"Profundidad de cauce lleno (m)","d50":"Sedimento d50 (mm)","run":"Ejecutar experimento","how":"Caudal de Manning + pico de escorrentía estilo SCS + hidrograma gamma. Cambia cualquier valor y repite: todo se calcula en tu máquina.","results":"Resultados del experimento","velocity":"Velocidad (m/s)","discharge":"Caudal base (m3/s)","peak":"Caudal pico (m3/s)","peakDepth":"Profundidad pico (m)","froude":"Froude / régimen","bedload":"Capacidad de carga de fondo (kg/s)","risk":"Riesgo de crecida","hydro":"Curva de respuesta — hidrograma en 24 h","note":"Modelo educativo simplificado: cauce rectangular, flujo uniforme permanente, sin calibración. No sustituye a organismos oficiales ni a un estudio hidrológico.","footer":"ARA 1004 · local y privado · sin telemetría","subcritical":"subcrítico","critical":"crítico","supercritical":"supercrítico","low":"bajo","moderate":"moderado","high":"alto","overtopping":"desbordando","error":"Revisa los valores: algo está fuera de rango."}
};
var lang = localStorage.getItem("ara1004-lang") || "en";
if (!I18N[lang]) lang = "en";
var last = null;
function t(k){ return I18N[lang][k] || k; }
function applyLang(){
  document.documentElement.lang = lang === "pt" ? "pt-BR" : lang;
  document.querySelectorAll("[data-i18n]").forEach(function(el){ el.textContent = t(el.getAttribute("data-i18n")); });
  document.querySelectorAll("[data-lang]").forEach(function(b){ b.classList.toggle("on", b.getAttribute("data-lang") === lang); });
  if (last) render(last);
}
document.querySelectorAll("[data-lang]").forEach(function(b){
  b.addEventListener("click", function(){ lang = b.getAttribute("data-lang"); localStorage.setItem("ara1004-lang", lang); applyLang(); });
});
function num(id){ return parseFloat(document.getElementById(id).value); }
function payload(){
  return {width_m:num("width_m"), depth_m:parseFloat(document.getElementById("depthRange").value),
    slope:num("slope"), manning_n:num("manning_n"),
    rainfall_mm:parseFloat(document.getElementById("rainRange").value),
    duration_h:num("duration_h"), catchment_km2:num("catchment_km2"),
    runoff_coefficient:num("runoff_coefficient"), bankfull_depth_m:num("bankfull_depth_m"), d50_mm:num("d50_mm")};
}
function syncOutputs(){
  document.getElementById("rainOut").textContent = document.getElementById("rainRange").value + " mm";
  document.getElementById("depthOut").textContent = Number(document.getElementById("depthRange").value).toFixed(1) + " m";
  document.getElementById("rainFx").style.opacity = Math.min(1, document.getElementById("rainRange").value / 110);
}
function drawChart(hydro){
  var c = document.getElementById("chart"), ctx = c.getContext("2d");
  var W = c.width, H = c.height, pad = 56;
  ctx.clearRect(0,0,W,H);
  var maxQ = 0; hydro.forEach(function(p){ if (p.q_m3s > maxQ) maxQ = p.q_m3s; });
  maxQ *= 1.15;
  ctx.strokeStyle = "#ffffff22"; ctx.fillStyle = "#a79fc7"; ctx.font = "22px system-ui";
  for (var i=0;i<=4;i++){ var y = pad + (H-2*pad)*i/4;
    ctx.beginPath(); ctx.moveTo(pad,y); ctx.lineTo(W-20,y); ctx.stroke();
    ctx.fillText(String(Math.round(maxQ*(1-i/4))), 6, y+7); }
  var grad = ctx.createLinearGradient(0,pad,0,H-pad);
  grad.addColorStop(0,"#a78bfa"); grad.addColorStop(1,"#38bdf8");
  ctx.beginPath();
  hydro.forEach(function(p,i){
    var x = pad + (W-pad-24)*p.hour/24, y = H-pad - (H-2*pad)*p.q_m3s/maxQ;
    if (i===0) ctx.moveTo(x,y); else ctx.lineTo(x,y);
  });
  ctx.strokeStyle = grad; ctx.lineWidth = 5; ctx.lineJoin = "round"; ctx.stroke();
  ctx.lineTo(pad+(W-pad-24), H-pad); ctx.lineTo(pad, H-pad); ctx.closePath();
  ctx.fillStyle = "#8b5cf633"; ctx.fill();
  ctx.fillStyle = "#a79fc7";
  [0,6,12,18,24].forEach(function(h){ ctx.fillText(h+"h", pad+(W-pad-24)*h/24-12, H-14); });
}
function render(r){
  last = r;
  document.getElementById("stVelocity").textContent = r.velocity_ms.toFixed(2);
  document.getElementById("stDischarge").textContent = r.discharge_m3s.toFixed(1);
  document.getElementById("stPeak").textContent = r.peak_discharge_m3s.toFixed(1);
  document.getElementById("stPeakDepth").textContent = r.peak_depth_m.toFixed(2);
  document.getElementById("stFroude").textContent = r.froude.toFixed(2) + " · " + t(r.regime);
  document.getElementById("stBedload").textContent = r.bedload_kg_s.toFixed(3);
  document.getElementById("stRisk").textContent = t(r.flood_risk);
  var ratio = Math.max(0.06, Math.min(0.92, r.bankfull_ratio * 0.78));
  document.getElementById("water").style.height = (ratio*100) + "%";
  drawChart(r.hydrograph);
}
function run(){
  syncOutputs();
  fetch("/api/simulate", {method:"POST", headers:{"Content-Type":"application/json"}, body:JSON.stringify(payload())})
    .then(function(resp){ if(!resp.ok) throw new Error("bad"); return resp.json(); })
    .then(function(r){ document.getElementById("err").textContent = ""; render(r); })
    .catch(function(){ document.getElementById("err").textContent = t("error"); });
}
document.getElementById("runBtn").addEventListener("click", run);
["rainRange","depthRange"].forEach(function(id){
  document.getElementById(id).addEventListener("input", function(){ syncOutputs(); run(); });
});
document.querySelectorAll("[data-rain]").forEach(function(b){
  b.addEventListener("click", function(){ document.getElementById("rainRange").value = b.getAttribute("data-rain"); run(); });
});
applyLang(); syncOutputs(); run();
</script>
</body>
</html>
`
