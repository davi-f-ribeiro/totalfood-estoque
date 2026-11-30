#pragma once

// Páginas web — identidade visual TotalFood
// (cores, raio, componentes e textos de docs/guia-de-estilo-frontend.md, versão 2,
//  seção 8, do repositório totalfood-estoque). O bloco :root é cópia do de app.css.
//  A fonte Barlow não é embutida: sem ela no aparelho, vale a fonte do sistema.
//
// Montagem de cada página no firmware:
//   HEAD_A + título + HEAD_B + PAGE_x_A + COMMON_JS + PAGE_x_B

static const char HEAD_A[] = R"HTML(<!doctype html><html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><meta name="theme-color" content="#ffffff">
<link rel="icon" href="/logo.png"><title>)HTML";

static const char HEAD_B[] = R"HTML( · Etiquetas</title>
<style>
:root{
/* Mesmas variáveis e valores de app.css (guia de estilo, seções 2 e 8). Mudou lá, mude aqui. */
--brand-primary:#80bb04;--brand-primary-hover:#74aa04;--brand-primary-active:#699a03;
--text-primary:#000;--text-secondary:#3d3d3d;--text-muted:#5c5c5c;
--surface:#fff;--surface-secondary:#f3f3f3;--background:#fff;--border:#dadada;--border-strong:#8a8a8a;
--success:#1f6f43;--warning:#8a5a00;--danger:#b42318;
--radius-sm:4px}
*{box-sizing:border-box}
body{margin:0;background:var(--background);color:var(--text-primary);font:16px/1.45 Barlow,system-ui,-apple-system,"Segoe UI",Roboto,sans-serif}
.top{position:sticky;top:0;z-index:5;display:flex;align-items:center;justify-content:space-between;gap:12px;
height:64px;padding:0 16px;background:var(--surface);border-bottom:1px solid var(--border)}
.brand{display:flex;align-items:center;gap:12px;color:inherit;text-decoration:none;min-width:0}
.brand img{display:block;height:40px;width:auto}
.brand-copy{display:flex;flex-direction:column;padding-left:12px;border-left:1px solid var(--border)}
.brand-copy strong{font-size:1rem;font-weight:600;line-height:1.2}
.brand-copy small{display:none}
main{max-width:720px;margin:0 auto;padding:24px 16px 32px}
@media(max-width:767px){main{padding:16px}}
h1{font-size:1.75rem;font-weight:600;line-height:1.15;margin:0 0 8px}
h2{font-size:1.125rem;font-weight:600;line-height:1.3;margin:0 0 12px}
.hint{font-size:.875rem;color:var(--text-muted);margin:0 0 16px}
.panel{padding:0 0 24px;margin-bottom:24px;border-bottom:1px solid var(--border)}
.panel:last-of-type{border-bottom:0}
label{display:flex;flex-direction:column;gap:6px;font-size:.875rem;font-weight:400;color:var(--text-muted);margin:0 0 16px}
label.check{flex-direction:row;align-items:center;gap:10px;font-size:1rem;font-weight:400;color:var(--text-primary);min-height:44px}
label .hint{margin:0;font-weight:400}
input,textarea{width:100%;font:inherit;font-size:1rem;font-weight:400;color:var(--text-primary);background:var(--surface);
border:1px solid var(--border-strong);border-radius:var(--radius-sm);min-height:48px;padding:10px 12px}
input[type=checkbox]{width:22px;height:22px;min-height:0;margin:0;accent-color:var(--text-primary)}
input[type=file]{padding:10px}
input.qty{font-size:1.25rem;font-weight:600;max-width:160px}
textarea{font:14px/1.45 ui-monospace,Consolas,monospace;min-height:360px;resize:vertical}
input:focus,textarea:focus,button:focus-visible,a:focus-visible{outline:3px solid var(--text-primary);outline-offset:2px}
button,.button{display:inline-flex;align-items:center;justify-content:center;gap:8px;min-height:48px;padding:10px 16px;
font:inherit;font-weight:600;border-radius:var(--radius-sm);border:1px solid var(--brand-primary);background:var(--brand-primary);
color:var(--text-primary);cursor:pointer;text-decoration:none}
button:hover,.button:hover{background:var(--brand-primary-hover);border-color:var(--brand-primary-hover)}
button:active,.button:active{background:var(--brand-primary-active)}
.secondary{background:var(--surface);color:var(--text-primary);border-color:var(--border-strong)}
.secondary:hover{background:var(--surface-secondary);border-color:var(--border-strong)}
.danger{background:var(--surface);color:var(--danger);border-color:var(--danger)}
.danger:hover{background:var(--surface-secondary);border-color:var(--danger)}
button:disabled,button:disabled:hover{background:var(--surface-secondary);color:var(--text-muted);border-color:var(--border);cursor:default}
.block{width:100%}
.actions{display:flex;flex-wrap:wrap;gap:8px}
.fields{display:grid;gap:0 12px}
@media(min-width:600px){.fields{grid-template-columns:1fr 1fr}.fields .wide{grid-column:1/-1}}
/* Situação escrita, sem pílula nem bolinha. */
.status{display:inline-flex;align-items:center;min-height:32px;font-size:.875rem;font-weight:600;white-space:nowrap;color:var(--text-secondary)}
.status.ok{color:var(--success)}
.status.warn{color:var(--warning)}
.status.err{color:var(--danger)}
/* Avisos em texto, sem caixa. */
.operation-feedback{margin:12px 0 0;font-size:1rem;color:var(--text-muted)}
.operation-feedback.loading{color:var(--text-muted)}
.operation-feedback.success{color:var(--success)}
.operation-feedback.warning{color:var(--warning)}
.operation-feedback.error{color:var(--danger);font-weight:600}
.links{display:flex;flex-wrap:wrap;justify-content:center;gap:4px 8px;margin-top:24px}
.text-action{display:inline-flex;align-items:center;min-height:44px;padding:0 8px;color:var(--text-primary);font-weight:400;text-decoration:underline;text-underline-offset:3px}
.chips{display:flex;flex-wrap:wrap;gap:8px}
.chip{font:14px ui-monospace,Consolas,monospace;padding:4px 8px;background:var(--surface-secondary);color:var(--text-primary)}
.meta{font-size:.875rem;color:var(--text-muted);margin:12px 0 0}
progress{width:100%;height:10px;margin-top:12px;accent-color:var(--text-primary)}
textarea.list-edit{font:inherit;font-size:1rem;line-height:1.5;min-height:180px}
.tabs{display:flex;margin:0 0 16px;border-bottom:1px solid var(--border)}
.tabs .tab{flex:1;min-height:44px;padding:8px 12px;margin-bottom:-1px;background:transparent;border:0;border-bottom:2px solid transparent;border-radius:0;color:var(--text-secondary);font-weight:400}
.tabs .tab:hover{background:var(--surface-secondary)}
.tabs .tab[aria-selected=true]{background:transparent;color:var(--text-primary);border-bottom-color:var(--text-primary);font-weight:600}
/* Abas de página (Imprimir etiqueta / Fila TotalFood): sublinhado mais grosso
   que o do seletor de tipo de etiqueta. */
.page-tabs{display:flex;margin:-4px 0 20px;border-bottom:1px solid var(--border)}
.page-tabs a{flex:1;display:flex;align-items:center;justify-content:center;min-height:48px;padding:8px 12px;margin-bottom:-1px;border-bottom:3px solid transparent;color:var(--text-secondary);font-weight:400;text-decoration:none;text-align:center}
.page-tabs a[aria-current=page]{color:var(--text-primary);border-bottom-color:var(--text-primary);font-weight:600}
[hidden]{display:none!important}
</style></head><body>
<header class="top">
  <a class="brand" href="/"><img src="/logo.png" alt="TotalFood" width="94" height="40">
  <span class="brand-copy"><strong>Etiquetas</strong><small>Qualidade todo dia!</small></span></a>
  <span id="st" class="status" role="status" aria-live="polite" hidden></span>
</header>
)HTML";

// JS comum: status da impressora no cabeçalho, avisos e envio de formulários
static const char COMMON_JS[] = R"JS(
const $=id=>document.getElementById(id);
function feedback(el,state,msg){el.hidden=!msg;el.className='operation-feedback'+(state?' '+state:'');el.textContent=msg||''}
async function post(url,data){
  try{const r=await fetch(url,{method:'POST',body:new URLSearchParams(data||{})});
    try{return await r.json()}catch(e){return{ok:false,msg:r.status===401?'Digite o usuário e a senha de administrador.':'Não foi possível concluir. Tente de novo.'}}
  }catch(e){return{ok:false,msg:'Sem conexão com o equipamento. Confira o Wi-Fi e tente de novo.'}}
}
const ST={pronta:['Impressora pronta','ok'],desconectada:['Impressora desconectada','err'],
sem_papel:['Sem etiquetas','warn'],pausada:['Impressora pausada','warn'],cabeca_aberta:['Tampa aberta','warn']};
async function status(){
  const el=$('st');
  try{const j=await (await fetch('/api/status')).json();
    const s=j.updating?['Atualizando o sistema','warn']:(ST[j.printer]||[j.printer,'warn']);
    el.textContent=s[0];el.className='status '+s[1];el.hidden=false;
    if(window.onStatus)onStatus(j);
  }catch(e){el.textContent='Sem conexão';el.className='status err';el.hidden=false}
}
status();setInterval(()=>{if(!document.hidden)status()},5000);
document.addEventListener('visibilitychange',()=>{if(!document.hidden)status()});
)JS";

// ----------------------------------------------------------------------------
//  Imprimir
// ----------------------------------------------------------------------------
static const char PAGE_INDEX_A[] = R"HTML(
<main>
<nav class="page-tabs" aria-label="Páginas"><a href="/" aria-current="page">Imprimir etiqueta</a><a href="/fila">Fila TotalFood</a></nav>
<h1>Imprimir etiqueta</h1>
<p id="sub" class="hint">Preencha os dados do produto e escolha a quantidade.</p>
<div class="tabs" role="tablist" aria-label="Tipo de etiqueta">
  <button type="button" class="tab" role="tab" data-tipo="camara" aria-selected="true">Câmara fria</button>
  <button type="button" class="tab" role="tab" data-tipo="despacho" aria-selected="false">Despacho</button>
</div>
<form id="f" autocomplete="off">
  <section class="panel">
    <div id="fields" class="fields"><p class="hint">Carregando campos…</p></div>
  </section>
  <section class="panel">
    <label>Quantidade<input id="copias" name="copias" class="qty" type="number" min="1" max="999" value="1" inputmode="numeric" required></label>
    <div id="dividirBox" hidden>
      <label class="check"><input type="checkbox" id="dividir" name="dividir" value="1" checked>Dividir o peso entre as etiquetas</label>
      <p class="hint">Ex.: 100 KG em 5 etiquetas sai 20 KG em cada uma, marcadas "1 de 5" a "5 de 5".</p>
    </div>
    <button id="go" class="block">Imprimir</button>
    <p id="fb" class="operation-feedback" role="status" aria-live="polite" hidden></p>
  </section>
</form>
<nav class="links" aria-label="Administração">
  <a class="text-action" href="/config">Configurações</a>
  <a class="text-action" href="/template">Modelo da etiqueta</a>
  <a class="text-action" href="/update">Atualizar sistema</a>
</nav>
</main>
<script>)HTML";

static const char PAGE_INDEX_B[] = R"HTML(
const LABELS={produto:'Produto',val_original:'Validade original',manipulacao:'Manipulação',validade:'Validade',
peso_liq:'Peso líquido',lote:'Lote',sif:'SIF',responsavel:'Responsável',
hora_manipulacao:'Hora da manipulação',hora_validade:'Hora da validade',destino:'Destino'};
const HINTS={peso_liq:'Exemplo: 100 KG ou 100,5 KG',manipulacao:'Preenchida com a data de hoje.',
hora_manipulacao:'Preenchida com a hora atual.',destino:'Escolha da lista ou digite um destino novo.'};
const SUBS={camara:'Preencha os dados do produto e escolha a quantidade.',
despacho:'Etiqueta de despacho: destino, produto em destaque, manipulação, validade e peso.'};
const WIDE=['produto','responsavel','destino'];
const DATES=['val_original','manipulacao','validade'];
const TODAY=['manipulacao'];
const NOW=['hora_manipulacao'];
const NAO_GUARDA=['manipulacao','hora_manipulacao'];   // data e hora são sempre as do momento
const isDate=n=>DATES.includes(n)||n.startsWith('data');
const isTime=n=>n.startsWith('hora');
const nowHM=()=>{const d=new Date();return pad(d.getHours())+':'+pad(d.getMinutes())};
let tipo='camara';
try{const t=localStorage.getItem('tipo');if(t==='camara'||t==='despacho')tipo=t}catch(e){}
const label=n=>LABELS[n]||n.replace(/_/g,' ').replace(/^./,c=>c.toUpperCase());
const pad=n=>String(n).padStart(2,'0');
const todayISO=()=>{const d=new Date();return d.getFullYear()+'-'+pad(d.getMonth()+1)+'-'+pad(d.getDate())};
const toISO=b=>{const m=/^(\d{2})\/(\d{2})\/(\d{4})$/.exec(b||'');return m?m[3]+'-'+m[2]+'-'+m[1]:''};
const toBR=i=>{const m=/^(\d{4})-(\d{2})-(\d{2})$/.exec(i||'');return m?m[3]+'/'+m[2]+'/'+m[1]:i};
// Últimos valores digitados ficam neste navegador, separados por tipo de etiqueta
const campoKey=t=>'etq.campos.'+t;
function lerCampos(t){try{return JSON.parse(localStorage.getItem(campoKey(t))||'{}')||{}}catch(e){return{}}}
function guardarCampos(t,d){try{localStorage.setItem(campoKey(t),JSON.stringify(d))}catch(e){}}
function dividirPadrao(){try{return localStorage.getItem('etq.dividir')!=='0'}catch(e){return true}}
function guardarDividir(v){try{localStorage.setItem('etq.dividir',v?'1':'0')}catch(e){}}

function selectTab(t){
  tipo=t;
  try{localStorage.setItem('tipo',t)}catch(e){}
  document.querySelectorAll('.tab').forEach(b=>b.setAttribute('aria-selected',b.dataset.tipo===t?'true':'false'));
  $('sub').textContent=SUBS[t];
  feedback($('fb'),'','');
  load();
}
document.querySelectorAll('.tab').forEach(b=>b.addEventListener('click',()=>selectTab(b.dataset.tipo)));

// A divisão do peso só existe com mais de uma etiqueta
function ajustaDividir(){$('dividirBox').hidden=(parseInt($('copias').value,10)||1)<2}
$('copias').addEventListener('input',ajustaDividir);

// Validade não pode ser antes da manipulação: o calendário não deixa escolher data menor
function ajustaValidade(){
  const m=$('fields').querySelector('[name=manipulacao]'),v=$('fields').querySelector('[name=validade]');
  if(m&&v)v.min=m.value||'';
}
['input','change'].forEach(ev=>$('fields').addEventListener(ev,e=>{if(e.target.name==='manipulacao')ajustaValidade()}));

async function load(){
  const box=$('fields'),guardado=lerCampos(tipo);
  box.innerHTML='<p class="hint">Carregando campos…</p>';
  try{
    const j=await (await fetch('/api/fields?tipo='+tipo)).json();
    box.innerHTML='';
    if(!j.fields.length){box.innerHTML='<p class="hint">O modelo não tem campos para preencher. Ajuste o modelo em Modelo da etiqueta.</p>'}
    for(const f of j.fields){
      const l=document.createElement('label');if(WIDE.includes(f.n))l.className='wide';
      l.append(label(f.n));
      const i=document.createElement('input');i.name=f.n;
      const g=guardado[f.n]||'';
      if(isDate(f.n)){i.type='date';i.value=TODAY.includes(f.n)?todayISO():g}
      else if(isTime(f.n)){i.type='time';i.value=NOW.includes(f.n)?nowHM():(g||nowHM())}
      else{i.type='text';i.value=g}
      l.append(i);
      if(f.n==='destino'){                       // sugestões da lista de destinos
        const dl=document.createElement('datalist');dl.id='dl-destinos';i.setAttribute('list',dl.id);l.append(dl);
        fetch('/api/destinos').then(r=>r.json()).then(d=>{for(const v of d.destinos){const o=document.createElement('option');o.value=v;dl.append(o)}}).catch(()=>{});
      }
      if(HINTS[f.n]){const h=document.createElement('span');h.className='hint';h.textContent=HINTS[f.n];l.append(h)}
      box.append(l);
    }
    $('copias').value=guardado.copias||1;
    ajustaValidade();
    ajustaDividir();
  }catch(e){box.innerHTML='<p class="hint">Não foi possível carregar os campos. Confira a conexão e recarregue a página.</p>'}
}

$('f').addEventListener('submit',async ev=>{
  ev.preventDefault();
  const b=$('go'),fb=$('fb');
  const m=$('fields').querySelector('[name=manipulacao]'),v=$('fields').querySelector('[name=validade]');
  if(m&&v&&m.value&&v.value&&v.value<m.value){
    feedback(fb,'error','A validade não pode ser anterior à data de manipulação.');v.focus();return}
  b.disabled=true;b.textContent='Enviando…';feedback(fb,'loading','Enviando para a impressora…');
  const d={tipo},guardar={};
  for(const i of ev.target.querySelectorAll('input')){
    if(i.type==='checkbox'){if(i.checked)d[i.name]='1';continue}
    d[i.name]=i.type==='date'?toBR(i.value):i.value;
    if(!NAO_GUARDA.includes(i.name))guardar[i.name]=i.value;
  }
  guardarDividir($('dividir').checked);
  const j=await post('/api/print',d);
  if(j.ok)guardarCampos(tipo,guardar);
  feedback(fb,j.ok?(j.msg.includes('Atenção')?'warning':'success'):'error',j.msg||'Não foi possível imprimir. Tente de novo.');
  b.disabled=false;b.textContent='Imprimir';status();
});

$('dividir').checked=dividirPadrao();
selectTab(tipo);
</script></body></html>)HTML";

// ----------------------------------------------------------------------------
//  Fila TotalFood (aba própria, sem senha: rede interna fechada)
// ----------------------------------------------------------------------------
static const char PAGE_QUEUE_A[] = R"HTML(
<main>
<nav class="page-tabs" aria-label="Páginas"><a href="/">Imprimir etiqueta</a><a href="/fila" aria-current="page">Fila TotalFood</a></nav>
<h1>Fila TotalFood</h1>
<p class="hint">Etiquetas lançadas no estoque (caixas e testes) ficam salvas no servidor. Elas só são impressas quando alguém aperta o botão abaixo.</p>
<section class="panel" aria-labelledby="filaTitle">
  <h2 id="filaTitle">Buscar e imprimir</h2>
  <p class="hint">Imprime, em ordem, todas as etiquetas pendentes desta impressora.</p>
  <button id="wmsPull" type="button" class="block">Buscar e imprimir etiquetas</button>
  <p id="wmsFeedback" class="operation-feedback" role="status" aria-live="polite" hidden></p>
</section>
<nav class="links" aria-label="Administração">
  <a class="text-action" href="/config">Configurações</a>
</nav>
</main>
<script>)HTML";

static const char PAGE_QUEUE_B[] = R"HTML(
let wmsTimer=0;
async function wmsProgress(){
  try{
    const j=await(await fetch('/api/queue/status',{cache:'no-store'})).json();
    feedback($('wmsFeedback'),j.busy?'loading':'success',j.message+(j.printed?' · '+j.printed+' enviada(s)':''));
    if(j.busy)wmsTimer=setTimeout(wmsProgress,1200);
    else{$('wmsPull').disabled=false;status();}
  }catch(e){$('wmsPull').disabled=false;feedback($('wmsFeedback'),'error','Não foi possível consultar o ESP32.')}
}
$('wmsPull').addEventListener('click',async()=>{
  if(wmsTimer)clearTimeout(wmsTimer);
  $('wmsPull').disabled=true;
  feedback($('wmsFeedback'),'loading','Iniciando consulta manual...');
  const r=await post('/api/queue/pull',{});
  if(!r.ok){$('wmsPull').disabled=false;feedback($('wmsFeedback'),'error',r.msg);return;}
  wmsProgress();
});
// Se a fila já estiver em andamento (ex.: página recarregada), acompanha.
fetch('/api/queue/status',{cache:'no-store'}).then(r=>r.json()).then(j=>{
  if(j.busy){$('wmsPull').disabled=true;wmsProgress();}
}).catch(()=>{});
</script></body></html>)HTML";

// ----------------------------------------------------------------------------
//  Configurações
// ----------------------------------------------------------------------------
static const char PAGE_CONFIG_A[] = R"HTML(
<main>
<h1>Configurações</h1>
<p class="hint">Rede, senha e manutenção da impressora.</p>
<p id="warn" class="operation-feedback warning" hidden>A senha de administrador ainda é a padrão. Digite uma senha nova em Senha de administrador.</p>
<form id="f">
<section class="panel"><h2>Rede</h2>
  <label>Nome de acesso
    <input id="host" name="host" required maxlength="31" autocapitalize="off" spellcheck="false">
    <span class="hint">Endereço: <b>http://<span id="hp">etiqueta</span>.local</b>. Use letras minúsculas, números e hífen.</span></label>
  <label class="check"><input type="checkbox" id="raw9100" name="raw9100" value="1">Impressão direta pelo computador (porta 9100)</label>
</section>
<section class="panel"><h2>Senha de administrador</h2>
  <label>Senha nova
    <input id="admin_pass" name="admin_pass" type="password" minlength="6" autocomplete="new-password">
    <span class="hint">Usuário: admin. Deixe em branco para manter a senha atual. Vale para configurações, modelo e atualização.</span></label>
</section>
<section class="panel"><h2>Integração MQTT</h2>
  <label class="check"><input type="checkbox" id="mqtt_en" name="mqtt_en" value="1">Receber impressões por MQTT</label>
  <div class="fields">
    <label>Servidor<input id="mqtt_host" name="mqtt_host" placeholder="192.168.1.10" autocapitalize="off"></label>
    <label>Porta<input id="mqtt_port" name="mqtt_port" type="number" min="1" max="65535"></label>
    <label>Usuário<input id="mqtt_user" name="mqtt_user" autocapitalize="off"></label>
    <label>Senha<input id="mqtt_pass" name="mqtt_pass" type="password" autocomplete="new-password"><span class="hint">Deixe em branco para manter.</span></label>
    <label class="wide">Identificação<input id="dev_id" name="dev_id" autocapitalize="off"><span class="hint">Tópicos: zebra/identificação/print, /response e /status.</span></label>
  </div>
</section>
<section class="panel"><h2>Fila de etiquetas do TotalFood</h2>
  <p class="hint">A busca será manual, pelo botão na página inicial. Sem MQTT ou consulta periódica ao Render.</p>
  <label>Endereço HTTPS do sistema
    <input id="wms_url" name="wms_url" type="url" placeholder="https://seu-wms.onrender.com" autocapitalize="off" autocomplete="off">
  </label>
  <label>Token da impressora (gerado no WMS)
    <input id="wms_token" name="wms_token" type="password" autocomplete="new-password" placeholder="Deixe vazio para manter o atual">
    <span id="wmsPaired" class="hint">Ainda não pareado.</span>
  </label>
</section>
<button class="block">Salvar e reiniciar</button>
<p id="fb" class="operation-feedback" role="status" aria-live="polite" hidden></p>
</form>
<section class="panel" style="margin-top:24px"><h2>Confirmação pendente da fila</h2>
  <p class="hint">Use só se a página inicial avisar que o WMS recusou ou não recebeu a confirmação da última etiqueta. Antes, confira no WMS se ela saiu.</p>
  <button type="button" class="secondary" id="wmsDiscard">Descartar confirmação pendente</button>
  <p id="fbDiscard" class="operation-feedback" role="status" aria-live="polite" hidden></p>
</section>
<section class="panel"><h2>Destinos do despacho</h2>
  <label>Destinos sugeridos
    <textarea id="destinos" class="list-edit" spellcheck="false"></textarea>
    <span class="hint">Um destino por linha. Aparecem como sugestão no campo Destino. Destinos novos digitados na impressão entram aqui sozinhos.</span></label>
  <button type="button" class="secondary" id="saveDest">Salvar destinos</button>
  <p id="fbDest" class="operation-feedback" role="status" aria-live="polite" hidden></p>
</section>
<section class="panel"><h2>Impressora</h2>
  <div class="actions">
    <button class="secondary" data-cmd="calibrar">Calibrar etiquetas</button>
    <button class="secondary" data-cmd="config">Imprimir relatório da impressora</button>
  </div>
  <p id="fbCmd" class="operation-feedback" role="status" aria-live="polite" hidden></p>
  <p id="info" class="meta"></p>
</section>
<section class="panel"><h2>Equipamento</h2>
  <div class="actions">
    <a class="button secondary" href="/update">Atualizar sistema</a>
    <button class="secondary" id="restart">Reiniciar</button>
    <button class="danger" id="wifireset">Configurar outro Wi-Fi</button>
  </div>
  <p id="fbSys" class="operation-feedback" role="status" aria-live="polite" hidden></p>
</section>
<nav class="links"><a class="text-action" href="/">Voltar para impressão</a></nav>
</main>
<script>)HTML";

static const char PAGE_CONFIG_B[] = R"HTML(
async function load(){
  try{
    const c=await (await fetch('/api/config')).json();
    for(const k of ['host','mqtt_host','mqtt_port','mqtt_user','dev_id','wms_url'])$(k).value=c[k]||'';
    $('wmsPaired').textContent=c.wms_paired?'Token já configurado. Deixe o campo vazio para manter.':'Informe o token gerado no WMS.';
    $('raw9100').checked=c.raw9100;$('mqtt_en').checked=c.mqtt_en;$('hp').textContent=c.host;
    $('warn').hidden=!c.default_pass;
  }catch(e){feedback($('fb'),'error','Não foi possível carregar as configurações. Recarregue a página.')}
  try{const d=await (await fetch('/api/destinos')).json();$('destinos').value=d.destinos.join('\n')}
  catch(e){feedback($('fbDest'),'error','Não foi possível carregar os destinos. Recarregue a página.')}
}
$('wmsDiscard').addEventListener('click',async()=>{
  if(!confirm('Descartar a confirmação pendente? A etiqueta não será reimpressa.'))return;
  feedback($('fbDiscard'),'loading','Descartando…');
  const j=await post('/api/queue/discard',{});feedback($('fbDiscard'),j.ok?'success':'error',j.msg)});
$('saveDest').addEventListener('click',async()=>{
  feedback($('fbDest'),'loading','Salvando…');
  const j=await post('/api/destinos',{lista:$('destinos').value});feedback($('fbDest'),j.ok?'success':'error',j.msg)});
window.onStatus=s=>{
  $('info').textContent='Impressora '+s.vidpid+' · IP '+s.ip+' · Wi-Fi '+s.rssi+' dBm · versão '+s.fw+(s.ota_pending?' (em teste)':'');
};
$('host').addEventListener('input',e=>$('hp').textContent=e.target.value||'…');
$('f').addEventListener('submit',async e=>{
  e.preventDefault();const d={};
  for(const i of e.target.querySelectorAll('input'))if(i.type!=='checkbox'||i.checked)d[i.name]=i.value;
  feedback($('fb'),'loading','Salvando…');
  const j=await post('/api/config',d);feedback($('fb'),j.ok?'success':'error',j.msg);
  if(j.ok)setTimeout(()=>location.href='http://'+$('host').value+'.local/config',10000);
});
document.querySelectorAll('[data-cmd]').forEach(b=>b.addEventListener('click',async()=>{
  feedback($('fbCmd'),'loading','Enviando…');
  const j=await post('/api/command',{c:b.dataset.cmd});feedback($('fbCmd'),j.ok?'success':'error',j.msg)}));
$('restart').addEventListener('click',async()=>{
  const j=await post('/api/restart');feedback($('fbSys'),j.ok?'success':'error',j.msg);
  if(j.ok)setTimeout(()=>location.reload(),15000)});
$('wifireset').addEventListener('click',async()=>{
  if(!confirm('Apagar o Wi-Fi salvo? O equipamento vai criar a rede Etiqueta-Setup para configurar outro Wi-Fi.'))return;
  const j=await post('/api/wifireset');feedback($('fbSys'),j.ok?'success':'error',j.msg)});
load();
</script></body></html>)HTML";

// ----------------------------------------------------------------------------
//  Modelo da etiqueta
// ----------------------------------------------------------------------------
static const char PAGE_TEMPLATE_A[] = R"HTML(
<main>
<h1>Modelo da etiqueta</h1>
<p class="hint">Marque os dados que mudam a cada impressão como %nome%. A quantidade vem da tela de impressão.</p>
<div class="tabs" role="tablist" aria-label="Tipo de etiqueta">
  <button type="button" class="tab" role="tab" data-tipo="camara" aria-selected="true">Câmara fria</button>
  <button type="button" class="tab" role="tab" data-tipo="despacho" aria-selected="false">Despacho</button>
</div>
<section class="panel"><h2>Campos encontrados</h2><div id="chips" class="chips"></div>
<p id="auto" class="meta" hidden>Os campos %produto_y%, %produto_h%, %produto_w%, %produto_linhas%, %destino_y%, %destino_h% e %destino_w% são calculados automaticamente pelo tamanho do nome do produto e do destino.</p></section>
<section class="panel">
  <label>Código ZPL<textarea id="z" spellcheck="false" autocapitalize="off"></textarea></label>
  <div class="actions">
    <button id="save">Salvar modelo</button>
    <button id="reset" class="danger">Restaurar modelo padrão</button>
  </div>
  <p id="fb" class="operation-feedback" role="status" aria-live="polite" hidden></p>
</section>
<nav class="links"><a class="text-action" href="/">Voltar para impressão</a></nav>
</main>
<script>)HTML";

static const char PAGE_TEMPLATE_B[] = R"HTML(
const z=$('z');
const AUTO=['produto_y','produto_h','produto_w','produto_linhas','destino_y','destino_h','destino_w'];
let tipo='camara';
try{const t=localStorage.getItem('tipo');if(t==='camara'||t==='despacho')tipo=t}catch(e){}
function selectTab(t){
  tipo=t;
  try{localStorage.setItem('tipo',t)}catch(e){}
  document.querySelectorAll('.tab').forEach(b=>b.setAttribute('aria-selected',b.dataset.tipo===t?'true':'false'));
  feedback($('fb'),'','');
  load();
}
document.querySelectorAll('.tab').forEach(b=>b.addEventListener('click',()=>selectTab(b.dataset.tipo)));
function chips(){
  const s=new Set();let auto=false;
  for(const m of z.value.matchAll(/%([A-Za-z0-9_]{1,32})%/g)){if(AUTO.includes(m[1]))auto=true;else s.add(m[1])}
  $('auto').hidden=!auto;
  const c=$('chips');c.innerHTML='';
  if(!s.size){const p=document.createElement('p');p.className='hint';p.textContent='Nenhum campo encontrado. Marque os dados variáveis como %nome%.';c.append(p);return}
  for(const n of s){const e=document.createElement('span');e.className='chip';e.textContent='%'+n+'%';c.append(e)}
}
async function load(){
  z.value='';
  try{z.value=await (await fetch('/api/template?tipo='+tipo)).text();chips()}
  catch(e){feedback($('fb'),'error','Não foi possível carregar o modelo. Recarregue a página.')}
}
z.addEventListener('input',chips);
$('save').addEventListener('click',async()=>{
  feedback($('fb'),'loading','Salvando…');
  const j=await post('/api/template',{tipo,zpl:z.value});feedback($('fb'),j.ok?'success':'error',j.msg)});
$('reset').addEventListener('click',async()=>{
  const nome=tipo==='despacho'?'Despacho':'Câmara fria';
  if(!confirm('Substituir o modelo '+nome+' pelo modelo padrão? As alterações feitas aqui serão perdidas.'))return;
  const j=await post('/api/template/reset',{tipo});feedback($('fb'),j.ok?'success':'error',j.msg);if(j.ok)load()});
selectTab(tipo);
</script></body></html>)HTML";

// ----------------------------------------------------------------------------
//  Atualizar sistema
// ----------------------------------------------------------------------------
static const char PAGE_UPDATE_A[] = R"HTML(
<main>
<h1>Atualizar sistema</h1>
<p class="hint">Escolha o arquivo .bin gerado pela Arduino IDE em Sketch › Exportar binário compilado.</p>
<section class="panel">
  <p id="ver" class="meta" style="margin:0 0 16px"></p>
  <form id="f">
    <label>Arquivo da atualização<input id="bin" type="file" accept=".bin" required></label>
    <button id="go" class="block">Enviar atualização</button>
    <progress id="pg" max="100" value="0" hidden></progress>
    <p id="fb" class="operation-feedback" role="status" aria-live="polite" hidden></p>
  </form>
  <p class="meta">As configurações, o Wi-Fi e o modelo da etiqueta são mantidos. Se a versão nova não funcionar, o equipamento volta sozinho para a versão anterior.</p>
</section>
<nav class="links"><a class="text-action" href="/config">Voltar para configurações</a></nav>
</main>
<script>)HTML";

static const char PAGE_UPDATE_B[] = R"HTML(
window.onStatus=s=>{
  $('ver').textContent='Versão instalada: '+s.fw+(s.ota_pending?' (em teste, confirmada após 1 minuto funcionando)':'');
  if(!s.idle&&!$('go').dataset.busy)feedback($('fb'),'warning','A impressora está imprimindo. Aguarde terminar para atualizar.');
};
$('f').addEventListener('submit',e=>{
  e.preventDefault();
  const f=$('bin').files[0],fb=$('fb'),b=$('go'),pg=$('pg');
  if(!f||!f.name.toLowerCase().endsWith('.bin')){feedback(fb,'error','Escolha um arquivo .bin.');return}
  if(!confirm('Atualizar o sistema com '+f.name+'? A impressão fica indisponível por cerca de 30 segundos.'))return;
  const fd=new FormData();fd.append('firmware',f,f.name);
  const x=new XMLHttpRequest();x.open('POST','/api/update');
  b.disabled=true;b.dataset.busy='1';b.textContent='Enviando…';pg.hidden=false;pg.value=0;
  feedback(fb,'loading','Enviando a atualização. Não feche esta página.');
  x.upload.onprogress=ev=>{if(ev.lengthComputable)pg.value=ev.loaded/ev.total*100};
  x.onload=()=>{
    let j;try{j=JSON.parse(x.responseText)}catch(err){j={ok:false,msg:'Não foi possível concluir a atualização. Tente de novo.'}}
    feedback(fb,j.ok?'success':'error',j.msg);
    if(j.ok){b.textContent='Reiniciando…';setTimeout(()=>location.href='/',25000)}
    else{b.disabled=false;delete b.dataset.busy;b.textContent='Enviar atualização';pg.hidden=true}
  };
  x.onerror=()=>{feedback(fb,'error','A conexão caiu durante o envio. Confira o Wi-Fi e tente de novo.');
    b.disabled=false;delete b.dataset.busy;b.textContent='Enviar atualização';pg.hidden=true};
  x.send(fd);
});
</script></body></html>)HTML";
