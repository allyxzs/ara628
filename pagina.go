package main

// paginaHTML é a guarita do sentinela: casinha à esquerda com holofote
// varrendo a noite, radar circular à direita com os sites como pontos
// luminosos, e o livro de ronda embaixo. Sem CDN, sem fonte externa.
const paginaHTML = `<!doctype html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 628 — Sentinela Web</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; font-family: Georgia, 'Times New Roman', serif; color:#e8f3e2;
    background:
      radial-gradient(2px 2px at 12% 18%, #cfe8ff 50%, transparent 51%),
      radial-gradient(1.5px 1.5px at 32% 8%, #fff 50%, transparent 51%),
      radial-gradient(2px 2px at 55% 14%, #cfe8ff 50%, transparent 51%),
      radial-gradient(1.5px 1.5px at 78% 6%, #fff 50%, transparent 51%),
      radial-gradient(2px 2px at 92% 22%, #ffe9b0 50%, transparent 51%),
      radial-gradient(1.5px 1.5px at 66% 28%, #fff 50%, transparent 51%),
      linear-gradient(#071120 0%, #0b1c30 55%, #0e2a1e 100%);
    min-height:100vh; overflow-x:hidden; }
  .lua { position:absolute; top:34px; right:56px; width:52px; height:52px; border-radius:50%;
    background:#f4ecd2; box-shadow:0 0 34px 10px rgba(244,236,210,.35); }
  header { padding:26px 36px 0; position:relative; z-index:3; }
  h1 { margin:0; font-size:34px; letter-spacing:.5px; }
  h1 .num { color:#ffd166; font-family:ui-monospace, Menlo, monospace; }
  .slogan { margin:6px 0 0; color:#b9d2bd; font-style:italic; }
  .aviso { display:inline-block; margin-top:10px; padding:4px 12px; border:1px dashed #ffd166;
    border-radius:20px; color:#ffd166; font-size:13px; font-family:ui-monospace, Menlo, monospace; }
  .cena { position:relative; height:430px; margin-top:6px; }
  /* holofote: cone de luz saindo da guarita, varrendo devagar */
  .holofote { position:absolute; left:196px; top:118px; width:560px; height:190px; z-index:1;
    background:linear-gradient(90deg, rgba(255,233,160,.42), rgba(255,233,160,0) 78%);
    clip-path:polygon(0 46%, 100% 0, 100% 100%, 0 56%);
    transform-origin:0 51%; animation:varrer 9s ease-in-out infinite alternate; pointer-events:none; }
  @keyframes varrer { from { transform:rotate(-13deg);} to { transform:rotate(15deg);} }
  /* a guarita */
  .guarita { position:absolute; left:52px; bottom:64px; width:172px; z-index:2; }
  .telhado { width:0; height:0; margin:0 auto; border-left:102px solid transparent;
    border-right:102px solid transparent; border-bottom:64px solid #5b2d20; position:relative; left:-16px; }
  .parede { background:repeating-linear-gradient(#8a5a36 0 14px, #7c4f2e 14px 16px);
    border:3px solid #4a2f1a; border-top:none; height:168px; position:relative; }
  .janela { position:absolute; top:26px; left:22px; width:62px; height:62px;
    background:linear-gradient(#ffe9a0,#ffc94d); border:4px solid #4a2f1a;
    box-shadow:0 0 26px 6px rgba(255,201,77,.55); }
  .janela::after { content:""; position:absolute; inset:0;
    background:linear-gradient(90deg, transparent 46%, #4a2f1a 46%, #4a2f1a 54%, transparent 54%),
               linear-gradient(transparent 46%, #4a2f1a 46%, #4a2f1a 54%, transparent 54%); }
  .porta { position:absolute; bottom:0; right:20px; width:46px; height:104px;
    background:#4a2f1a; border:3px solid #33200f; }
  .porta::after { content:""; position:absolute; top:50px; left:6px; width:8px; height:8px;
    border-radius:50%; background:#ffd166; }
  .placa { position:absolute; top:-8px; right:-6px; background:#123524; color:#ffd166;
    border:2px solid #ffd166; padding:2px 8px; font-family:ui-monospace, Menlo, monospace;
    font-size:13px; transform:rotate(3deg); }
  .lampada { position:absolute; top:108px; right:-16px; width:18px; height:18px; border-radius:50%;
    background:#fff3c4; box-shadow:0 0 22px 9px rgba(255,233,160,.8); }
  .chao { position:absolute; left:0; right:0; bottom:0; height:64px;
    background:linear-gradient(#123524,#0a2417); border-top:3px solid #1d4a30; }
  .cerca { position:absolute; bottom:56px; left:250px; right:30px; height:26px; opacity:.75;
    background:repeating-linear-gradient(90deg, #3d2a16 0 7px, transparent 7px 46px);
    border-top:5px solid #3d2a16; }
  /* o radar */
  .radar { position:absolute; right:64px; top:6px; width:380px; height:380px; border-radius:50%;
    border:4px solid #2e7d4f; z-index:2;
    background:
      repeating-radial-gradient(circle, transparent 0 46px, rgba(46,125,79,.55) 46px 48px),
      radial-gradient(circle, #0d2b1a 0%, #081a10 78%);
    box-shadow:0 0 44px rgba(46,125,79,.4), inset 0 0 60px rgba(0,0,0,.6); overflow:hidden; }
  .radar::before, .radar::after { content:""; position:absolute; background:rgba(46,125,79,.55); }
  .radar::before { left:50%; top:0; width:2px; height:100%; }
  .radar::after { top:50%; left:0; height:2px; width:100%; }
  .varredura { position:absolute; inset:0; border-radius:50%;
    background:conic-gradient(from 0deg, rgba(123,216,143,.55), rgba(123,216,143,0) 70deg, transparent 360deg);
    animation:girar 5s linear infinite; }
  @keyframes girar { to { transform:rotate(360deg);} }
  .ponto { position:absolute; width:15px; height:15px; border-radius:50%; transform:translate(-50%,-50%);
    border:2px solid #081a10; cursor:pointer; }
  .ponto small { position:absolute; left:18px; top:-4px; white-space:nowrap; color:#cfe8d2;
    font-family:ui-monospace, Menlo, monospace; font-size:12px; text-shadow:0 1px 3px #000; }
  /* livro de ronda */
  .livro { margin:0 36px 40px; background:linear-gradient(#f6eed8,#efe2c4); color:#2c2416;
    border-radius:6px; padding:20px 26px 24px; box-shadow:0 14px 34px rgba(0,0,0,.5);
    border-left:14px solid #5b2d20; position:relative; z-index:3; }
  .livro h2 { margin:0 0 4px; font-size:21px; }
  .resumo { font-family:ui-monospace, Menlo, monospace; font-size:14px; margin-bottom:12px; }
  table { width:100%; border-collapse:collapse; font-size:15px; }
  th, td { text-align:left; padding:7px 8px; border-bottom:1px solid #d8c69a; }
  th { font-variant:small-caps; letter-spacing:.6px; }
  .estado { font-weight:bold; }
  .estavel { color:#1d6b3a; } .atencao { color:#9a6a00; } .critico, .fora { color:#a4161a; }
  .detalhe { font-size:13.5px; color:#57492c; font-family:ui-monospace, Menlo, monospace; }
  textarea { width:100%; min-height:104px; font-family:ui-monospace, Menlo, monospace; font-size:13px;
    background:#fffdf4; border:1px solid #c9b37e; border-radius:4px; padding:10px; }
  button { margin-top:10px; background:#123524; color:#ffd166; border:2px solid #0a2417;
    padding:9px 20px; font-family:Georgia, serif; font-size:16px; border-radius:4px; cursor:pointer; }
  button:hover { background:#1d4a30; }
  .erro { color:#a4161a; font-weight:bold; }
  footer { padding:0 36px 30px; color:#8fae97; font-size:13.5px; position:relative; z-index:3; }
  code { font-family:ui-monospace, Menlo, monospace; }
  @media (max-width: 900px) { .radar { width:290px; height:290px; right:18px; }
    .holofote { display:none; } .cena { height:380px; } }
</style>
</head>
<body>
<div class="lua"></div>
<header>
  <h1><span class="num">ARA 628</span> · Sentinela Web</h1>
  <p class="slogan">A guarita acende o holofote: disponibilidade e mudanças de sites, sem sair da sua máquina.</p>
  <span class="aviso" id="aviso">simulação local — dados fictícios, nenhuma conexão externa</span>
</header>

<section class="cena" aria-label="Guarita com radar">
  <div class="holofote"></div>
  <div class="guarita">
    <div class="telhado"></div>
    <div class="parede">
      <div class="placa">628</div>
      <div class="janela"></div>
      <div class="porta"></div>
      <div class="lampada"></div>
    </div>
  </div>
  <div class="radar" id="radar"><div class="varredura"></div></div>
  <div class="cerca"></div>
  <div class="chao"></div>
</section>

<section class="livro">
  <h2>Livro de ronda</h2>
  <div class="resumo" id="resumo">carregando a ronda…</div>
  <table>
    <thead><tr><th>site</th><th>estado</th><th>uptime</th><th>latência média</th><th>p95</th><th>incidentes</th><th>mudanças de hash</th></tr></thead>
    <tbody id="linhas"></tbody>
  </table>
  <div id="detalhes"></div>
  <h2 style="margin-top:26px">Analisar seu histórico</h2>
  <p>Cole um CSV <code>site,momento,status,ms,hash,bytes</code> (status 0 = sem resposta).
     A análise roda aqui mesmo, no servidor local — nada sai da máquina.</p>
  <textarea id="csv" spellcheck="false">site,momento,status,ms,hash,bytes
meusite.exemplo,2026-12-15 06:00,200,132,abc123,20480
meusite.exemplo,2026-12-15 06:01,200,141,abc123,20480
meusite.exemplo,2026-12-15 06:02,503,0,,0
meusite.exemplo,2026-12-15 06:03,200,128,def456,20910</textarea>
  <br><button id="analisar">Analisar no livro de ronda</button>
  <span class="erro" id="erro"></span>
</section>

<footer>
  Para checar um site de verdade, uma única vez e só na URL que você indicar:
  <code>./bin/ara628 verifica https://exemplo.com palavra</code> ·
  API local: <code>GET /api/health</code>, <code>GET /api/demo</code>, <code>POST /api/analisar</code>
</footer>

<script>
var cores = ['#ffd166', '#7bd88f', '#6ec6ff', '#ff9e7d', '#d3a6ff', '#f4ecd2'];
function esc(s) { return String(s).replace(/[&<>"']/g, function (c) {
  return {'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]; }); }
function pct(v) { return v.toFixed(2).replace('.', ',') + '%'; }
function classe(estado) {
  if (estado === 'estável') return 'estavel';
  if (estado === 'atenção') return 'atencao';
  if (estado === 'fora do ar') return 'fora';
  return 'critico';
}
function mostrar(rel, simulacao) {
  document.getElementById('aviso').textContent = simulacao
    ? 'simulação local — dados fictícios, nenhuma conexão externa'
    : 'seu histórico, analisado localmente — nenhuma conexão externa';
  document.getElementById('resumo').textContent =
    rel.total_registros + ' registros · ' + rel.sites.length + ' site(s) · uptime geral ' +
    pct(rel.uptime_pct) + ' (' + rel.total_ok + '/' + rel.total_registros + ' OK) · ' +
    rel.total_incidentes + ' incidente(s), maior com ' + rel.maior_incidente_registros +
    ' registro(s) · ' + rel.total_mudancas_hash + ' mudança(s) de hash';
  var radar = document.getElementById('radar');
  radar.querySelectorAll('.ponto').forEach(function (p) { p.remove(); });
  var linhas = '', detalhes = '';
  rel.sites.forEach(function (s, i) {
    var ang = (i * 137.5 + 35) * Math.PI / 180;
    var raio = 16 + (100 - s.uptime_pct) * 2.6; if (raio > 44) raio = 44;
    var ponto = document.createElement('div');
    ponto.className = 'ponto';
    ponto.style.left = (50 + raio * Math.cos(ang)) + '%';
    ponto.style.top = (50 + raio * Math.sin(ang)) + '%';
    ponto.style.background = cores[i % cores.length];
    ponto.title = s.site + ' — ' + s.estado + ', uptime ' + pct(s.uptime_pct);
    ponto.innerHTML = '<small>' + esc(s.site) + '</small>';
    radar.appendChild(ponto);
    linhas += '<tr><td>' + esc(s.site) + '</td><td class="estado ' + classe(s.estado) + '">' +
      esc(s.estado) + '</td><td>' + pct(s.uptime_pct) + ' (' + s.ok + '/' + s.total + ')</td><td>' +
      String(s.latencia_media_ms).replace('.', ',') + ' ms</td><td>' + s.latencia_p95_ms +
      ' ms</td><td>' + s.incidentes.length + '</td><td>' + s.mudancas_hash.length + '</td></tr>';
    s.incidentes.forEach(function (inc) {
      detalhes += '<div class="detalhe">⚠ ' + esc(s.site) + ' fora: ' + esc(inc.inicio) + ' → ' +
        esc(inc.fim) + ' (' + inc.registros + ' registro(s), status ' + inc.status.join(', ') + ')</div>';
    });
    s.mudancas_hash.forEach(function (m) {
      detalhes += '<div class="detalhe">✎ ' + esc(s.site) + ' mudou em ' + esc(m.momento) +
        ': hash ' + esc(m.de) + ' → ' + esc(m.para) + '</div>';
    });
  });
  document.getElementById('linhas').innerHTML = linhas;
  document.getElementById('detalhes').innerHTML = detalhes;
}
fetch('/api/demo').then(function (r) { return r.json(); }).then(function (d) {
  mostrar(d.relatorio, true);
}).catch(function () {
  document.getElementById('resumo').textContent = 'não consegui ler /api/demo';
});
document.getElementById('analisar').addEventListener('click', function () {
  var erro = document.getElementById('erro'); erro.textContent = '';
  fetch('/api/analisar', { method: 'POST', headers: {'Content-Type': 'application/json'},
    body: JSON.stringify({ csv: document.getElementById('csv').value }) })
    .then(function (r) { return r.json().then(function (d) { return { ok: r.ok, d: d }; }); })
    .then(function (res) {
      if (!res.ok) { erro.textContent = ' ' + (res.d.erro || 'CSV inválido'); return; }
      mostrar(res.d.relatorio, false);
    }).catch(function () { erro.textContent = ' falha ao falar com o servidor local'; });
});
</script>
</body>
</html>
`
