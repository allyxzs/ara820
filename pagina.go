package main

// UI-objeto do ARA 820: ateliê de maquetes — base de corte quadriculada,
// volumes brancos de papelão, estilete, cola e a planta interativa.
// HTML/CSS/JS inline, sem CDN e sem fonte externa.

const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 820 · Arquitetura Conceitual — ateliê de maquetes</title>
<style>
*{box-sizing:border-box}
body{margin:0;font-family:Georgia,'Times New Roman',serif;color:#3b332a;
background:
 linear-gradient(#00000010 1px,transparent 1px),
 linear-gradient(90deg,#00000010 1px,transparent 1px),
 linear-gradient(#0000001c 1px,transparent 1px),
 linear-gradient(90deg,#0000001c 1px,transparent 1px),
 #b9c8b4;
background-size:24px 24px,24px 24px,120px 120px,120px 120px}
header{padding:20px 30px 6px;display:flex;gap:16px;align-items:baseline;flex-wrap:wrap}
h1{margin:0;font-size:33px;font-weight:normal}h1 b{color:#b3542e}
.sub{font-style:italic;color:#4c4436}
.bancada{display:grid;grid-template-columns:1fr 360px;gap:22px;padding:14px 30px 30px;max-width:1220px;margin:auto}
@media(max-width:900px){.bancada{grid-template-columns:1fr}}
.prancha{background:#f6f1e5;box-shadow:6px 8px 0 #0003;padding:16px;position:relative;transform:rotate(-.4deg)}
.prancha::before{content:"✂ - - - - - - - - - - - - - - - - - -";position:absolute;top:4px;left:14px;color:#a08c66;font-size:13px}
.prancha svg{width:100%;height:auto;display:block;margin-top:10px}
.papelao{background:repeating-linear-gradient(45deg,#d9c39a 0 4px,#d2ba8e 4px 8px);
border:2px solid #a98d5f;box-shadow:5px 6px 0 #0003;padding:16px 18px;margin-bottom:18px;position:relative}
.papelao h2{margin:0 0 10px;font-size:20px;font-weight:normal;color:#7a4a21}
label{font-size:14px}input[type=range]{width:150px;accent-color:#b3542e;vertical-align:middle}
input[type=number]{width:74px;font-family:inherit;padding:4px 6px;border:1px solid #a98d5f;background:#fffdf4}
button{font-family:inherit;font-size:15px;background:#b3542e;color:#fff8ec;border:none;padding:8px 18px;
cursor:pointer;box-shadow:0 3px 0 #7a3517;clip-path:polygon(0 0,100% 0,100% 78%,94% 100%,0 100%)}
button:hover{background:#c4643a}
.volumes{display:flex;gap:8px;align-items:flex-end;height:96px;margin:8px 0 2px}
.volume{background:linear-gradient(135deg,#fffdf6 55%,#e8e0cc 56%);border:1.5px solid #8a7a5c;
box-shadow:4px -4px 0 #d8cdb2;flex:1;position:relative}
.volume span{position:absolute;bottom:-20px;left:0;right:0;text-align:center;font-size:10.5px;color:#4c4436}
table{border-collapse:collapse;font-size:13px;width:100%}
td,th{border-bottom:1px dashed #a98d5f;padding:4px 5px;text-align:left}
th{color:#7a4a21}.num{text-align:right;font-family:ui-monospace,monospace}
.grande{font-size:25px;color:#b3542e}.pequeno{font-size:13px;font-style:italic;color:#5c5342}
.ferramentas{font-size:26px;letter-spacing:8px}
pre{background:#fffdf4;border:1px dashed #a98d5f;padding:10px;overflow:auto;font-size:12px;max-height:300px;white-space:pre-wrap}
footer{text-align:center;padding:0 20px 26px;font-style:italic;color:#3f4a3a;font-size:14px}
</style></head><body>
<header><h1>ARA <b>820</b> · Arquitetura Conceitual</h1>
<span class="sub">conceitos de espaços, plantas e renders — maquete na bancada, estudo na sua máquina</span>
<span class="ferramentas" title="estilete, cola e esquadro">🗡️ 🧴 📐</span></header>
<div class="bancada">
  <section class="prancha" aria-label="Planta baixa esquemática interativa">
    <div id="planta">cortando o papelão…</div>
    <p class="pequeno">retângulos proporcionais às áreas · traço azul = janela (lado da orientação) ·
    arco = porta · passe o mouse nos volumes ao lado para destacar o ambiente</p>
    <div id="indices"></div>
  </section>
  <div>
    <section class="papelao"><h2>🏠 Programa de necessidades</h2>
      <label>Quartos <input type="range" id="quartos" min="1" max="6" value="3">
      <b id="quartosVal">3</b></label><br>
      <label><input type="checkbox" id="suites" checked> suíte principal</label><br>
      <label>Terreno (m²) <input type="number" id="terreno" value="300" min="80" step="10"></label>
      <label>Largura do lote (m) <input type="number" id="largura" value="12" min="8" max="30"></label>
      <p><button onclick="estudar()">Recortar a maquete</button></p>
      <div class="volumes" id="volumes"></div>
      <p class="pequeno" style="margin-top:24px">volumes brancos proporcionais à área de cada ambiente</p>
    </section>
    <section class="papelao"><h2>☀️ Insolação e iluminação</h2>
      <div id="sol"></div>
      <p class="pequeno">modelo simplificado p/ latitude ~-23°: norte recebe sol o ano todo,
      leste pega a manhã, oeste esquenta à tarde</p>
    </section>
    <section class="papelao"><h2>📄 Memorial conceitual</h2>
      <button onclick="memorial()">Gerar memorial (Markdown)</button>
      <pre id="memorialOut" hidden></pre>
    </section>
  </div>
</div>
<footer>ARA 820 · Arquitetura Conceitual — 100% local e privado em 127.0.0.1:8200 · estudo conceitual, não substitui projeto de arquiteto(a)</footer>
<script>
const $=id=>document.getElementById(id);
const br=(v,c=1)=>Number(v).toFixed(c).replace('.',',');
$('quartos').addEventListener('input',e=>$('quartosVal').textContent=e.target.value);
function params(){return new URLSearchParams({quartos:$('quartos').value,
  suites:$('suites').checked?'1':'0',terreno:$('terreno').value,largura:$('largura').value});}
async function estudar(){
  const e=await (await fetch('/api/estudo?'+params())).json();
  $('planta').innerHTML=e.planta_svg;
  const i=e.indices;
  $('indices').innerHTML='<p>Área útil <span class="grande">'+br(i.area_util)+' m²</span> · construída ≈ '+
    br(i.area_construida)+' m² · aproveitamento '+br(i.aproveitamento_pct)+'% do terreno · '+
    i.total_ambientes+' ambientes · implantação '+br(i.implantacao_largura)+' × '+br(i.implantacao_profundidade)+' m</p>';
  const max=Math.max(...e.ambientes.map(a=>a.area));
  $('volumes').innerHTML=e.ambientes.slice(0,7).map(a=>
    '<div class="volume" title="'+a.nome+': '+br(a.area)+' m²" style="height:'+
    Math.max(16,a.area/max*88)+'px"><span>'+a.nome.split(' ')[0]+'</span></div>').join('');
  $('sol').innerHTML='<p>Nota de insolação <span class="grande">'+br(i.nota_insolacao)+'</span> de 10 · '+
    'iluminação média '+br(i.iluminacao_pct)+'%</p><table><tr><th>ambiente</th><th>jan.</th>'+
    '<th class="num">sol</th><th class="num">ilum.</th><th>avaliação</th></tr>'+
    e.ambientes.map(a=>'<tr><td>'+a.nome+'</td><td>'+a.orientacao+'</td><td class="num">'+
      br(a.sol_horas)+' h</td><td class="num">'+br(a.iluminacao_pct)+'%</td><td>'+a.veredito+'</td></tr>').join('')+
    '</table>';
  window._memorial=e.memorial;
}
function memorial(){const p=$('memorialOut');p.hidden=false;p.textContent=window._memorial||'';}
estudar();
</script></body></html>
`
