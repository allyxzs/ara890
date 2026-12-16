package main

// UI-objeto do ARA 890: a mesa de dobrar — tampo de madeira, folhas
// coloridas espalhadas e viradas, um tsuru de papel no centro e a
// fileira de painéis do diagrama embaixo. Tudo inline, sem CDN.

const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 890 · Origami &amp; Papercraft — a mesa de dobrar</title>
<style>
*{box-sizing:border-box}body{margin:0;color:#4a3421;padding:22px;
font-family:Georgia,'Times New Roman',serif;
background:repeating-linear-gradient(0deg,#7d5f40 0 96px,#6f5436 96px 99px)}
.mesa{max-width:1040px;margin:0 auto}
h1{color:#f7f1e3;margin:0 0 2px;font-size:27px;text-shadow:0 2px 3px #0008}
.sub{color:#e8dcc4;font-style:italic;margin-bottom:16px;text-shadow:0 1px 2px #0008}
.palco{position:relative;height:430px;border-radius:10px;overflow:hidden;
background:radial-gradient(ellipse at 50% 42%,#9a7a52,#7d5f40 75%);
box-shadow:inset 0 0 60px #0007,0 18px 36px #0009}
.folha{position:absolute;width:190px;height:190px;box-shadow:0 10px 22px #0008;
border:1px solid #0003}
.folha::after{content:"";position:absolute;inset:0;
background:linear-gradient(135deg,transparent 49.6%,#0002 50%,transparent 50.4%)}
.tsuru{position:absolute;left:50%;top:46%;transform:translate(-50%,-50%);
filter:drop-shadow(0 16px 14px #0009)}
.etiqueta{position:absolute;right:22px;top:22px;width:300px;background:#f3e5c8;
color:#5b4126;border-radius:3px;padding:14px 18px;transform:rotate(1.2deg);
box-shadow:0 8px 18px #0008;font-size:15px;line-height:1.55;
background-image:repeating-linear-gradient(0deg,transparent 0 25px,#c9b18a55 25px 26px)}
.etiqueta h2{margin:0 0 6px;font-size:19px}
.controles{display:flex;gap:16px;flex-wrap:wrap;align-items:end;margin-top:18px;
background:#fffdf6;border-radius:6px;padding:16px 18px;box-shadow:0 10px 22px #0008}
.controles label{font-size:13px;color:#8a7355;display:flex;flex-direction:column;gap:4px}
select,input{background:#fffef9;border:1px solid #d8cbb2;border-radius:4px;
padding:7px;font:inherit;color:#4a3421}
button{background:#2e7d6b;color:#f2fbf7;border:2px solid #1c4f43;border-radius:4px;
padding:10px 20px;font:inherit;font-weight:bold;cursor:pointer;box-shadow:0 4px 0 #1c4f43}
button:active{transform:translateY(3px);box-shadow:0 1px 0 #1c4f43}
.diagrama{display:flex;gap:14px;overflow-x:auto;margin-top:18px;padding-bottom:8px}
.painel{flex:none;width:196px;background:#fffdf6;border-radius:6px;padding:12px;
box-shadow:0 8px 16px #0008;position:relative}
.painel .num{position:absolute;top:8px;left:8px;width:28px;height:28px;border-radius:50%;
background:#b0304f;color:#fff7ea;text-align:center;line-height:28px;font-family:monospace}
.painel .folhinha{height:130px;margin:6px 12px 10px;position:relative;
border:1.5px solid #8a7355;box-shadow:2px 3px 6px #0004}
.painel h3{margin:0 0 4px;font-size:15px}
.painel p{margin:0;font-size:13px;color:#6b543a;line-height:1.45}
.rodape{color:#e8dcc4;font-size:13px;font-style:italic;margin-top:14px;text-shadow:0 1px 2px #0008}
</style></head><body>
<div class="mesa">
 <h1>Mesa de Dobrar · ARA 890 Origami &amp; Papercraft</h1>
 <div class="sub">uma folha quadrada e as duas mãos · 127.0.0.1:8900</div>
 <div class="palco" id="palco">
  <div class="folha" style="left:36px;top:52px;background:#f2c14e;transform:rotate(-9deg)"></div>
  <div class="folha" style="left:120px;top:170px;background:#e88ca0;transform:rotate(7deg)"></div>
  <div class="folha" style="left:250px;top:36px;background:#7fb5a3;transform:rotate(14deg);width:150px;height:150px"></div>
  <div class="folha" style="right:300px;bottom:26px;background:#8fb8dd;transform:rotate(-5deg);width:160px;height:160px"></div>
  <svg class="tsuru" width="340" height="250" viewBox="0 0 340 250" aria-label="Tsuru de papel">
   <polygon points="170,150 40,60 150,190" fill="#e9e2d0" stroke="#8a7355"/>
   <polygon points="170,150 300,60 190,190" fill="#f7f1e3" stroke="#8a7355"/>
   <polygon points="150,190 170,150 190,190 170,215" fill="#d9cdb2" stroke="#8a7355"/>
   <polygon points="170,150 235,80 245,70 190,175" fill="#fffdf6" stroke="#8a7355"/>
   <polygon points="245,70 268,84 238,88" fill="#f2c14e" stroke="#8a7355"/>
   <polygon points="170,150 105,85 95,78 150,175" fill="#e9e2d0" stroke="#8a7355"/>
   <circle cx="240" cy="76" r="3.5" fill="#4a3421"/>
  </svg>
  <div class="etiqueta" id="etiqueta">separando as folhas…</div>
 </div>
 <div class="controles">
  <label>modelo <select id="modelo"></select></label>
  <label>papel (cm de lado) <input id="papel" type="number" value="15" min="5" max="100" style="width:90px"></label>
  <label>sua mão <select id="experiencia">
   <option value="iniciante">iniciante</option>
   <option value="intermediario">intermediária</option>
   <option value="avancado">avançada</option></select></label>
  <label>quantidade <input id="quantidade" type="number" value="10" min="1" max="10000" style="width:90px"></label>
  <button id="dobrar">DOBRAR</button>
 </div>
 <div class="diagrama" id="diagrama"></div>
 <div class="rodape">diagrama imprimível e planificação de caixa saem pela CLI: <code>ara890 diagrama tsuru diagrama.svg</code> · <code>ara890 caixa 8 6 4 --svg caixa.svg</code></div>
</div>
<script>
const $=id=>document.getElementById(id);
const CORES=["#f2c14e","#e88ca0","#7fb5a3","#8fb8dd","#e9e2d0","#d98c5f","#b5a6d9"];
function linhaDobra(tipo){
 const c="stroke:#b0304f;stroke-width:2.5;stroke-dasharray:7 5";
 if(tipo==="vertical")return '<line x1="50%" y1="0" x2="50%" y2="100%" style="'+c+'"/>';
 if(tipo==="horizontal")return '<line x1="0" y1="50%" x2="100%" y2="50%" style="'+c+'"/>';
 if(tipo==="diagonal")return '<line x1="0" y1="100%" x2="100%" y2="0" style="'+c+'"/>';
 if(tipo==="abrir")return '<path d="M20 105 Q65 25 110 105" fill="none" style="stroke:#2e7d6b;stroke-width:3.5"/>';
 if(tipo==="virar")return '<path d="M95 35 A42 42 0 1 1 95 95" fill="none" style="stroke:#2e7d6b;stroke-width:3.5"/>';
 return '<line x1="0" y1="50%" x2="100%" y2="50%" style="'+c+'"/>';
}
function mostrar(p){
 $("etiqueta").innerHTML="<h2>"+p.nome+"</h2>"+
  "dificuldade "+p.dificuldade+" de 5 · "+p.dobras+" dobras por peça<br>"+
  "papel de "+p.papelCm+" cm → peça pronta com <b>~"+p.tamanhoFinalCm.toFixed(1)+" cm</b><br>"+
  "tempo: <b>~"+p.tempoPorPecaMin.toFixed(1)+" min</b> por peça, ~"+
  p.tempoTotalMin.toFixed(0)+" min para "+p.quantidade+"<br>"+
  (p.avisos.length?"<i>"+p.avisos.join("<br>")+"</i>":"boa dobra!");
 $("diagrama").innerHTML=p.passos.map((s,i)=>
  '<div class="painel"><div class="num">'+(i+1)+'</div>'+
  '<div class="folhinha" style="background:'+CORES[i%CORES.length]+'">'+
  '<svg width="100%" height="100%" viewBox="0 0 130 130" preserveAspectRatio="none">'+
  '<polygon points="0,130 130,0 130,130" fill="#00000018"/>'+linhaDobra(s.dobra)+
  '</svg></div><h3>'+s.titulo+"</h3><p>"+s.instrucao+"</p></div>").join("");
}
async function planejar(){
 const r=await fetch("/api/planejar",{method:"POST",
  headers:{"Content-Type":"application/json"},
  body:JSON.stringify({modelo:$("modelo").value,papelCm:+$("papel").value,
   experiencia:$("experiencia").value,quantidade:+$("quantidade").value})});
 const p=await r.json();
 if(p.erro){$("etiqueta").innerHTML="<h2>A folha rasgou</h2>"+p.erro;return;}
 mostrar(p);
}
(async()=>{
 const demo=await (await fetch("/api/demo")).json();
 $("modelo").innerHTML=demo.modelos.map(m=>
  '<option value="'+m.id+'">'+m.nome+" (dif. "+m.dificuldade+")</option>").join("");
 $("modelo").value=demo.plano.modelo;
 mostrar(demo.plano);
})();
$("dobrar").onclick=planejar;
</script></body></html>
`
