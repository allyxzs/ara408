package main

const indexHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 408 — Contrato · Cartório de APIs</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; background:#e8dfc9; color:#2b2118;
    font-family: Georgia, "Times New Roman", serif; }
  .folha { max-width:1060px; margin:28px auto 48px; background:#fbf6e9;
    border:1px solid #c9b98f; box-shadow:0 2px 18px rgba(60,45,20,.25);
    padding:38px 48px 44px; position:relative; }
  .folha::before { content:""; position:absolute; inset:10px;
    border:2px solid #8a3324; pointer-events:none; }
  .folha::after { content:""; position:absolute; inset:16px;
    border:.7px solid #8a3324; pointer-events:none; }
  header { text-align:center; border-bottom:3px double #8a3324;
    padding-bottom:18px; margin-bottom:8px; position:relative; }
  .timbre { letter-spacing:.35em; font-size:11px; text-transform:uppercase; color:#8a3324; }
  h1 { margin:8px 0 2px; font-size:40px; font-weight:normal; }
  h1 b { color:#8a3324; }
  .slogan { font-style:italic; color:#6b5a44; margin:2px 0 0; }
  .protocolo { font-size:12px; color:#6b5a44; margin-top:10px;
    font-family:"Courier New",monospace; }
  .selo { position:absolute; right:6px; top:2px; width:104px; height:104px;
    border-radius:50%; background:radial-gradient(circle at 38% 34%, #b04a35, #7e2a1c 68%, #671f13);
    color:#f7e8d8; display:flex; align-items:center; justify-content:center;
    text-align:center; font-size:11px; letter-spacing:.14em; line-height:1.5;
    transform:rotate(-9deg); box-shadow:inset 0 0 0 3px rgba(247,232,216,.35),
    inset 0 0 18px rgba(0,0,0,.45), 0 3px 8px rgba(60,20,10,.4); }
  .selo span { border:1px solid rgba(247,232,216,.6); border-radius:50%;
    width:82px; height:82px; display:flex; align-items:center; justify-content:center;
    padding:8px; }
  nav.abas { display:flex; gap:0; margin:22px 0 0; border-bottom:1px solid #8a3324; }
  nav.abas button { font:inherit; background:#efe5cb; border:1px solid #c9b98f;
    border-bottom:none; padding:9px 20px; cursor:pointer; color:#6b5a44;
    margin-right:6px; border-radius:6px 6px 0 0; }
  nav.abas button.ativa { background:#fbf6e9; color:#8a3324; font-weight:bold;
    box-shadow:inset 0 3px 0 #8a3324; }
  section { padding-top:20px; }
  h2 { font-size:21px; font-weight:normal; border-bottom:1px solid #d8c9a3;
    padding-bottom:6px; }
  h2 .num { color:#8a3324; }
  p.nota { color:#57462f; line-height:1.55; }
  .colunas { display:grid; grid-template-columns:1fr 1fr; gap:18px; }
  @media (max-width:760px){ .colunas{grid-template-columns:1fr}
    .folha{padding:26px 22px} .selo{display:none} }
  label { display:block; font-size:12px; letter-spacing:.12em;
    text-transform:uppercase; color:#8a3324; margin:0 0 6px; }
  textarea { width:100%; height:230px; resize:vertical; padding:10px;
    font-family:"Courier New",monospace; font-size:12.5px; line-height:1.45;
    background:#fffdf4; border:1px solid #c9b98f; color:#2b2118; }
  textarea:focus { outline:2px solid #8a3324; outline-offset:1px; }
  .acoes { margin:16px 0 4px; display:flex; gap:10px; flex-wrap:wrap; align-items:center; }
  button.carimbo { font:inherit; letter-spacing:.08em; cursor:pointer;
    background:#8a3324; color:#fbf6e9; border:2px solid #671f13;
    padding:10px 22px; border-radius:3px; }
  button.carimbo:hover { background:#7e2a1c; }
  button.secundario { font:inherit; cursor:pointer; background:transparent;
    color:#8a3324; border:1px solid #8a3324; padding:9px 16px; border-radius:3px; }
  .resultado { margin-top:18px; }
  .veredito { display:inline-block; border:3px double currentColor;
    padding:6px 18px; letter-spacing:.22em; font-size:15px;
    transform:rotate(-1.5deg); text-transform:uppercase; }
  .veredito.ok { color:#2e6b4f; } .veredito.mau { color:#8a3324; }
  table { width:100%; border-collapse:collapse; margin:14px 0; font-size:14px; }
  th { text-align:left; font-variant:small-caps; letter-spacing:.06em;
    border-bottom:2px solid #8a3324; padding:6px 8px; color:#8a3324; }
  td { border-bottom:1px dotted #c9b98f; padding:6px 8px; vertical-align:top; }
  td.mono, .mono { font-family:"Courier New",monospace; font-size:13px; }
  .quebra { color:#8a3324; font-weight:bold; }
  .compativel { color:#2e6b4f; }
  .erro { background:#f6e3dc; border:1px solid #8a3324; color:#671f13;
    padding:10px 14px; margin-top:14px; }
  footer { margin-top:34px; border-top:3px double #8a3324; padding-top:12px;
    font-size:12.5px; color:#6b5a44; display:flex; justify-content:space-between;
    flex-wrap:wrap; gap:8px; }
  .assinatura { font-style:italic; font-size:17px; color:#2b2118; }
</style>
</head>
<body>
<div class="folha">
  <header>
    <div class="selo"><span>ARA 408<br>CONFERIDO<br>E SELADO</span></div>
    <div class="timbre">Cartório de Contratos de API · Livro 408 · Folha única</div>
    <h1>ARA <b>408</b> — Contrato</h1>
    <p class="slogan">Assinado, selado, conferido.</p>
    <p class="protocolo">protocolo nº 408/2026 · lavrado em 127.0.0.1:4080 · nenhuma cópia sai desta máquina</p>
  </header>

  <nav class="abas">
    <button id="aba-scan" class="ativa" onclick="mostrar('scan')">I · Contrato × código</button>
    <button id="aba-diff" onclick="mostrar('diff')">II · Versão × versão</button>
  </nav>

  <section id="painel-scan">
    <h2><span class="num">Cláusula primeira —</span> o contrato confere com o código?</h2>
    <p class="nota">Cole a especificação OpenAPI (JSON, ou o subconjunto YAML documentado no
    README) e o código onde as rotas são registradas — <span class="mono">http.HandleFunc</span>,
    <span class="mono">app.get</span>, <span class="mono">router.post</span>,
    <span class="mono">@GetMapping</span>, <span class="mono">@app.route</span> e parentes.
    O cartório aponta rotas sem contrato e cláusulas sem rota.</p>
    <div class="colunas">
      <div><label for="spec">Especificação (o contrato)</label>
        <textarea id="spec" spellcheck="false"></textarea></div>
      <div><label for="codigo">Código (as rotas registradas)</label>
        <textarea id="codigo" spellcheck="false"></textarea></div>
    </div>
    <div class="acoes">
      <button class="carimbo" onclick="conferirScan()">Conferir e selar</button>
      <button class="secundario" onclick="carregarExemplos()">Restaurar exemplo</button>
      <span class="nota" id="scan-resumo"></span>
    </div>
    <div class="resultado" id="scan-resultado"></div>
  </section>

  <section id="painel-diff" hidden>
    <h2><span class="num">Cláusula segunda —</span> a nova versão quebra o contrato?</h2>
    <p class="nota">Compare duas versões da especificação. Rota ou método removido,
    parâmetro obrigatório novo e tipo alterado são <b>quebras</b>; o resto é
    aditamento compatível.</p>
    <div class="colunas">
      <div><label for="spec-a">Versão vigente (A)</label>
        <textarea id="spec-a" spellcheck="false"></textarea></div>
      <div><label for="spec-b">Versão proposta (B)</label>
        <textarea id="spec-b" spellcheck="false"></textarea></div>
    </div>
    <div class="acoes">
      <button class="carimbo" onclick="conferirDiff()">Lavrar o aditamento</button>
      <button class="secundario" onclick="carregarExemplos()">Restaurar exemplo</button>
      <span class="nota" id="diff-resumo"></span>
    </div>
    <div class="resultado" id="diff-resultado"></div>
  </section>

  <footer>
    <span>ARA 408 Contrato · Go, só biblioteca padrão · roda local e privado</span>
    <span class="assinatura">— o tabelião confere, você assina.</span>
  </footer>
</div>
<script>
function mostrar(qual){
  document.getElementById('painel-scan').hidden = qual!=='scan';
  document.getElementById('painel-diff').hidden = qual!=='diff';
  document.getElementById('aba-scan').classList.toggle('ativa', qual==='scan');
  document.getElementById('aba-diff').classList.toggle('ativa', qual==='diff');
}
function esc(s){ return String(s).replace(/[&<>"']/g, c =>
  ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c])); }
async function postJSON(url, corpo){
  const r = await fetch(url, {method:'POST',
    headers:{'Content-Type':'application/json'}, body:JSON.stringify(corpo)});
  const dados = await r.json().catch(()=>({erro:'resposta ilegível'}));
  if(!r.ok) throw new Error(dados.erro || ('HTTP '+r.status));
  return dados;
}
function tabela(titulo, cabecalho, linhas){
  if(!linhas.length) return '<h3>'+esc(titulo)+'</h3><p class="nota">Nada consta.</p>';
  return '<h3>'+esc(titulo)+'</h3><table><tr>'+
    cabecalho.map(c=>'<th>'+esc(c)+'</th>').join('')+'</tr>'+
    linhas.join('')+'</table>';
}
async function conferirScan(){
  const alvo = document.getElementById('scan-resultado');
  try{
    const d = await postJSON('/api/scan', {
      spec: document.getElementById('spec').value,
      codigo: document.getElementById('codigo').value});
    const r = d.relatorio, limpo = !r.rotas_sem_contrato.length && !r.contrato_sem_rota.length;
    document.getElementById('scan-resumo').textContent =
      r.coincidentes.length+' de '+r.operacoes_no_contrato+' operações conferem ('+
      r.cobertura_percentual.toFixed(1).replace('.',',')+'%)';
    alvo.innerHTML =
      '<span class="veredito '+(limpo?'ok':'mau')+'">'+(limpo?'Confere':'Divergências')+'</span>'+
      tabela('Rotas sem contrato (no código, fora da escritura)', ['Rota','Fonte'],
        r.rotas_sem_contrato.map(x=>'<tr><td class="mono">'+esc((x.metodo||'*')+' '+x.caminho)+
          '</td><td class="mono">'+esc(x.fonte||'')+'</td></tr>'))+
      tabela('Contrato sem rota (na escritura, fora do código)', ['Operação'],
        r.contrato_sem_rota.map(x=>'<tr><td class="mono">'+esc(x)+'</td></tr>'))+
      tabela('Coincidentes', ['Operação'],
        r.coincidentes.map(x=>'<tr><td class="mono compativel">'+esc(x)+'</td></tr>'));
  }catch(e){ alvo.innerHTML = '<div class="erro">'+esc(e.message)+'</div>'; }
}
async function conferirDiff(){
  const alvo = document.getElementById('diff-resultado');
  try{
    const d = await postJSON('/api/diff', {
      a: document.getElementById('spec-a').value,
      b: document.getElementById('spec-b').value});
    const r = d.relatorio;
    document.getElementById('diff-resumo').textContent =
      r.quebras+' quebra(s), '+r.compativeis+' mudança(s) compatível(is)';
    alvo.innerHTML =
      '<span class="veredito '+(r.compativel?'ok':'mau')+'">'+
        (r.compativel?'Compatível':'Quebra o contrato')+'</span>'+
      tabela('Aditamento lavrado', ['Natureza','Tipo','Detalhe'],
        r.mudancas.map(m=>'<tr><td class="'+(m.quebra_contrato?'quebra':'compativel')+'">'+
          (m.quebra_contrato?'QUEBRA':'compatível')+'</td><td class="mono">'+esc(m.tipo)+
          '</td><td>'+esc(m.detalhe)+'</td></tr>'));
  }catch(e){ alvo.innerHTML = '<div class="erro">'+esc(e.message)+'</div>'; }
}
async function carregarExemplos(){
  const d = await (await fetch('/api/exemplos')).json();
  document.getElementById('spec').value = d.spec_v1;
  document.getElementById('codigo').value = d.codigo;
  document.getElementById('spec-a').value = d.spec_v1;
  document.getElementById('spec-b').value = d.spec_v2;
}
carregarExemplos().then(()=>{ conferirScan(); conferirDiff(); });
</script>
</body>
</html>
`
