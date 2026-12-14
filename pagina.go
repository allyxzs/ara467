package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

// Estação de telégrafo antiga: fita de papel perfurada com os campos como
// furos numerados, manipulador Morse de latão que faz a fita avançar,
// formulário de telegrama pautado e isoladores de vidro nos fios.
// 100% offline: sem CDN, sem fontes externas.

func paginaInicial(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"erro":"não encontrado"}` + "\n"))
		return
	}
	if r.Method != http.MethodGet {
		metodoErrado(w, "GET")
		return
	}
	dados, _ := json.Marshal(relatorioDemo())
	html := strings.Replace(paginaHTML, "__DADOS__", string(dados), 1)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(html))
}

const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 467 · Protocolo — estação de telégrafo</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; font-family: Georgia, "Times New Roman", serif; color:#3a2c1c;
    background:
      repeating-linear-gradient(90deg, #4a3826 0 118px, #42311f 118px 122px),
      #4a3826; }
  .mesa { max-width:1060px; margin:0 auto; padding:26px 20px 60px; }
  header { display:flex; justify-content:space-between; align-items:flex-end; gap:16px; flex-wrap:wrap; }
  .placa { background:#2e2114; color:#e8d9b0; border:3px double #a98f5f; padding:12px 20px; }
  .placa h1 { margin:0; font-size:30px; letter-spacing:2px; font-variant:small-caps; }
  .placa p { margin:2px 0 0; font-style:italic; color:#cbb483; }
  .carimbo-data { color:#e8d9b0; border:2px solid #8e2f22; color:#e5a08f; padding:6px 12px;
    transform:rotate(-3deg); font-variant:small-caps; letter-spacing:1px; background:rgba(46,33,20,.55); }
  /* fios com isoladores de vidro */
  .fios { position:relative; height:44px; margin:18px 0 4px; }
  .fios svg { width:100%; height:44px; display:block; }
  /* bobina + fita perfurada */
  .aparelho { background:linear-gradient(#5d4630,#4e3a26); border:1px solid #2e2114;
    box-shadow:0 10px 24px rgba(0,0,0,.45), inset 0 1px 0 #7a5c3d; padding:18px 18px 8px; }
  .janela-fita { overflow:hidden; background:#241a0f; border:2px inset #2e2114; padding:14px 0; }
  .fita { display:flex; gap:0; width:max-content; transition:transform .45s cubic-bezier(.3,1.4,.5,1);
    background:#f7efdb; border-top:1px dashed #c9b48a; border-bottom:1px dashed #c9b48a; padding:10px 14px; }
  .furo { width:64px; text-align:center; cursor:pointer; background:none; border:none; font:inherit; padding:0; }
  .furo .buraco { width:30px; height:30px; margin:0 auto; border-radius:50%;
    background:radial-gradient(circle at 40% 35%, #6b573c, #241a0f 70%);
    box-shadow:inset 0 2px 5px #000, 0 1px 0 #fff8; display:flex; align-items:center; justify-content:center;
    color:#f7efdb; font-size:13px; font-weight:bold; }
  .furo .rotulo { display:block; margin-top:5px; font-size:11px; color:#6b573c; word-break:break-all; }
  .furo.quebrado .buraco { background:radial-gradient(circle at 40% 35%, #c0533a, #5f1d12 72%); }
  .furo.selecionado .buraco { outline:3px solid #8e2f22; outline-offset:2px; }
  .furo:hover .rotulo { color:#8e2f22; text-decoration:underline; }
  /* manipulador Morse */
  .bancada { display:flex; gap:26px; align-items:center; flex-wrap:wrap; padding:14px 4px 10px; }
  .manipulador { background:none; border:none; cursor:pointer; padding:0; font:inherit; text-align:center; }
  .manipulador svg { display:block; }
  .manipulador .alavanca { transform-origin:38px 62px; transition:transform .07s; }
  .manipulador:active .alavanca, .manipulador.pressionado .alavanca { transform:rotate(4.5deg); }
  .manipulador span { color:#e8d9b0; font-variant:small-caps; letter-spacing:1px; font-size:13px; }
  .bobina { text-align:center; color:#e8d9b0; font-variant:small-caps; font-size:13px; letter-spacing:1px; }
  .resumo { color:#efe3c8; font-size:16px; }
  .resumo b { color:#f3c96b; }
  label.som { color:#e8d9b0; font-size:14px; cursor:pointer; }
  /* formulário de telegrama */
  .telegrama { margin-top:24px; background:
      repeating-linear-gradient(#f7efdb 0 30px, #e7d9b8 30px 31px), #f7efdb;
    border:1px solid #c9b48a; box-shadow:0 8px 20px rgba(0,0,0,.4); padding:20px 26px 26px; position:relative; }
  .telegrama:before { content:"TELEGRAMA"; position:absolute; top:14px; right:22px; letter-spacing:6px;
    color:#a98f5f; font-size:20px; font-variant:small-caps; }
  .telegrama h2 { margin:0 0 4px; font-variant:small-caps; letter-spacing:1px; }
  .telegrama .linha { line-height:31px; }
  .telegrama .carimbo { display:inline-block; border:2px solid #8e2f22; color:#8e2f22; padding:0 8px;
    transform:rotate(-2deg); font-variant:small-caps; letter-spacing:1px; margin-right:8px; }
  .telegrama .carimbo.medio { border-color:#c08a1e; color:#8a5f10; }
  .telegrama .carimbo.baixo { border-color:#5d6b4f; color:#43513a; }
  .telegrama code { font-family:"Courier New", monospace; background:#efe3c8; padding:0 4px; }
  .achado { border-bottom:1px dotted #c9b48a; padding:6px 0; cursor:pointer; }
  .achado:hover { background:rgba(201,180,138,.18); }
  .achado .detalhe { display:none; }
  .achado.aberto .detalhe { display:block; }
  form.auditar { margin-top:22px; background:#f7efdb; border:1px solid #c9b48a; padding:16px 22px;
    box-shadow:0 8px 20px rgba(0,0,0,.4); }
  form.auditar label { display:block; margin:8px 0 2px; font-variant:small-caps; letter-spacing:1px; }
  form.auditar input { width:100%; padding:7px 9px; font:inherit; background:#fffdf4; border:1px solid #a98f5f; }
  form.auditar button { margin-top:12px; font:inherit; font-variant:small-caps; letter-spacing:1px;
    background:#8e2f22; color:#f7efdb; border:2px outset #c0533a; padding:8px 20px; cursor:pointer; }
  .erro { color:#8e2f22; font-weight:bold; }
  footer { color:#cbb483; text-align:center; margin-top:26px; font-style:italic; }
</style>
</head>
<body>
<div class="mesa">
  <header>
    <div class="placa">
      <h1>ARA 467 · Protocolo</h1>
      <p>Campo numerado, contrato respeitado.</p>
    </div>
    <div class="carimbo-data" id="carimboData">recebido na estação</div>
  </header>

  <div class="fios" aria-hidden="true">
    <svg viewBox="0 0 1000 44" preserveAspectRatio="none">
      <path d="M0,8 Q250,30 500,12 T1000,10" fill="none" stroke="#1d1409" stroke-width="2"/>
      <path d="M0,22 Q250,42 500,26 T1000,24" fill="none" stroke="#1d1409" stroke-width="2"/>
      <g fill="#7fb3a3" stroke="#3f6b5e">
        <path d="M118,4 l10,0 l-2,12 l-6,0 z"/><path d="M488,4 l10,0 l-2,12 l-6,0 z"/><path d="M858,4 l10,0 l-2,12 l-6,0 z"/>
      </g>
    </svg>
  </div>

  <section class="aparelho" aria-label="Aparelho de telégrafo com a fita dos campos">
    <div class="janela-fita"><div class="fita" id="fita"></div></div>
    <div class="bancada">
      <button class="manipulador" id="manipulador" type="button" aria-label="Pressionar o manipulador para avançar a fita">
        <svg width="190" height="92" viewBox="0 0 190 92" aria-hidden="true">
          <rect x="14" y="74" width="162" height="12" rx="3" fill="#3a2a18"/>
          <rect x="14" y="70" width="162" height="6" fill="#5d4630"/>
          <circle cx="160" cy="66" r="7" fill="#c9a227" stroke="#7a5c14"/>
          <rect x="152" y="66" width="16" height="8" fill="#8a6d1f"/>
          <g class="alavanca">
            <rect x="34" y="56" width="122" height="7" rx="3" fill="#c9a227" stroke="#7a5c14"/>
            <ellipse cx="158" cy="50" rx="17" ry="9" fill="#2e2114"/>
            <rect x="150" y="52" width="16" height="6" fill="#2e2114"/>
          </g>
          <circle cx="38" cy="62" r="8" fill="#8a6d1f" stroke="#5d4a10"/>
          <rect x="30" y="62" width="16" height="10" fill="#6b573c"/>
        </svg>
        <span>manipulador — avance a fita</span>
      </button>
      <div class="bobina">
        <svg width="76" height="76" viewBox="0 0 76 76" aria-hidden="true">
          <circle cx="38" cy="38" r="34" fill="#f7efdb" stroke="#a98f5f" stroke-width="3"/>
          <circle cx="38" cy="38" r="24" fill="none" stroke="#c9b48a" stroke-width="2"/>
          <circle cx="38" cy="38" r="14" fill="none" stroke="#c9b48a" stroke-width="2"/>
          <circle cx="38" cy="38" r="5" fill="#8a6d1f"/>
        </svg>
        <div>bobina da fita</div>
      </div>
      <p class="resumo" id="resumo"></p>
      <label class="som"><input type="checkbox" id="som"> som do manipulador (desligado por padrão)</label>
    </div>
  </section>

  <section class="telegrama" aria-label="Formulário de telegrama com os achados">
    <h2 id="tituloTelegrama">Despacho da demo — loja.v1 antes → depois</h2>
    <div class="linha" id="detalheCampo">Clique num furo da fita para ler o campo no formulário.</div>
    <div id="achados"></div>
  </section>

  <form class="auditar" id="formAuditar">
    <h2 style="margin:0;font-variant:small-caps;letter-spacing:1px">Transmitir outra pasta</h2>
    <label for="pasta">Pasta com .proto (ou com subpastas antes/ e depois/)</label>
    <input id="pasta" name="pasta" placeholder="/caminho/para/schemas">
    <label for="antes">…ou versão anterior</label>
    <input id="antes" name="antes" placeholder="/caminho/antes">
    <label for="depois">versão nova</label>
    <input id="depois" name="depois" placeholder="/caminho/depois">
    <button type="submit">Auditar nesta estação</button>
    <p class="erro" id="erro" role="alert"></p>
  </form>

  <footer>Estação local 127.0.0.1:4670 — nenhum telegrama sai desta máquina.</footer>
</div>

<script>
const dadosIniciais = __DADOS__;
let relatorio = dadosIniciais;
let deslocamento = 0;
const fita = document.getElementById('fita');
const resumo = document.getElementById('resumo');
const achadosEl = document.getElementById('achados');
const detalhe = document.getElementById('detalheCampo');
document.getElementById('carimboData').textContent =
  'recebido ' + new Date().toLocaleDateString('pt-BR');

function esc(s){return String(s).replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));}

function camposQuebrados(){
  const nomes = new Set();
  for (const a of relatorio.achados) nomes.add(a.alvo);
  return nomes;
}

function desenhar(){
  const quebrados = camposQuebrados();
  fita.innerHTML = '';
  deslocamento = 0;
  fita.style.transform = 'translateX(0)';
  for (const campo of relatorio.campos){
    const alvo = campo.mensagem.split('.').pop() + '.' + campo.nome;
    const quebrado = [...quebrados].some(a => a.endsWith('.' + campo.nome) || a === alvo);
    const b = document.createElement('button');
    b.type = 'button';
    b.className = 'furo' + (quebrado ? ' quebrado' : '');
    b.innerHTML = '<span class="buraco">' + campo.numero + '</span><span class="rotulo">' + esc(campo.nome) + '</span>';
    b.title = campo.mensagem + '.' + campo.nome + ' = ' + campo.numero + ' (' + campo.tipo + ')';
    b.addEventListener('click', () => mostrarCampo(campo, b));
    fita.appendChild(b);
  }
  const inv = relatorio.inventario;
  resumo.innerHTML = 'nota <b>' + relatorio.nota + '/100</b> · ' + esc(relatorio.veredito) +
    '<br>' + inv.mensagens + ' mensagens · ' + inv.campos + ' campos · ' + inv.rpcs + ' rpcs · ' +
    relatorio.achados.length + ' achados';
  achadosEl.innerHTML = '';
  if (!relatorio.achados.length){
    achadosEl.innerHTML = '<p class="linha">Nenhum achado: a fita passou limpa. STOP.</p>';
  }
  for (const a of relatorio.achados){
    const div = document.createElement('div');
    div.className = 'achado';
    div.innerHTML = '<span class="carimbo ' + esc(a.severidade) + '">' + esc(a.severidade) + ' · ' + esc(a.compat) + '</span>' +
      '<code>' + esc(a.regra) + '</code> ' + esc(a.alvo) + ' <small>(' + esc(a.arquivo) + ':' + a.linha + ')</small>' +
      '<div class="detalhe">' + esc(a.detalhe) + '<br><i>correção:</i> ' + esc(a.correcao) + '</div>';
    div.addEventListener('click', () => div.classList.toggle('aberto'));
    achadosEl.appendChild(div);
  }
}

function mostrarCampo(campo, botao){
  document.querySelectorAll('.furo.selecionado').forEach(el => el.classList.remove('selecionado'));
  botao.classList.add('selecionado');
  const relacionados = relatorio.achados.filter(a => a.alvo.endsWith('.' + campo.nome));
  detalhe.innerHTML = 'CAMPO <code>' + esc(campo.mensagem) + '.' + esc(campo.nome) + ' = ' + campo.numero + '</code>' +
    ' · tipo <code>' + esc(campo.tipo) + '</code> · ' + esc(campo.rotulo) +
    ' · json <code>' + esc(campo.json_name) + '</code> · ' + esc(campo.arquivo) + ':' + campo.linha +
    (relacionados.length ? ' · ' + relacionados.length + ' achado(s) neste campo — abra no despacho abaixo.' : ' · sem achados neste campo. STOP.');
}

let audio = null;
function clique(){
  if (!document.getElementById('som').checked) return;
  audio = audio || new (window.AudioContext || window.webkitAudioContext)();
  const o = audio.createOscillator(), g = audio.createGain();
  o.type = 'square'; o.frequency.value = 1400;
  g.gain.setValueAtTime(0.08, audio.currentTime);
  g.gain.exponentialRampToValueAtTime(0.001, audio.currentTime + 0.05);
  o.connect(g).connect(audio.destination);
  o.start(); o.stop(audio.currentTime + 0.06);
}

document.getElementById('manipulador').addEventListener('click', () => {
  clique();
  const janela = document.querySelector('.janela-fita').clientWidth;
  const largura = fita.scrollWidth;
  const maximo = Math.max(0, largura - janela + 28);
  deslocamento = deslocamento >= maximo ? 0 : Math.min(maximo, deslocamento + 192);
  fita.style.transform = 'translateX(' + (-deslocamento) + 'px)';
});

document.getElementById('formAuditar').addEventListener('submit', async (ev) => {
  ev.preventDefault();
  const erro = document.getElementById('erro');
  erro.textContent = '';
  const corpo = {
    pasta: document.getElementById('pasta').value.trim(),
    antes: document.getElementById('antes').value.trim(),
    depois: document.getElementById('depois').value.trim()
  };
  try {
    const resp = await fetch('/api/scan', {method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify(corpo)});
    const dados = await resp.json();
    if (!resp.ok) throw new Error(dados.erro || ('HTTP ' + resp.status));
    relatorio = dados;
    document.getElementById('tituloTelegrama').textContent = 'Despacho — ' + dados.origem;
    detalhe.textContent = 'Clique num furo da fita para ler o campo no formulário.';
    desenhar();
  } catch (e) {
    erro.textContent = 'A linha caiu: ' + e.message;
  }
});

desenhar();
</script>
</body>
</html>
`
