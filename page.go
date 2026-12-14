package main

// indexHTML é a escritura do cartório: uma folha única de papel timbrado
// (brasão, moldura dupla, marca d'água), preâmbulo lavrado, anexos pautados
// para colar spec/código e o resultado redigido como cláusulas numeradas,
// rescisões e aditamentos — fechando com linhas de assinatura, rubricas em
// tinta azul e o selo em relevo dourado de borda serrilhada. Sem tabelas,
// sem cartões: o objeto é o documento. Tudo embutido, offline.
const indexHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 408 — Contrato · Escritura de conferência</title>
<style>
  * { box-sizing:border-box; }
  body { margin:0; padding:34px 14px 56px; color:#26201a;
    font-family:Georgia,"Times New Roman","Liberation Serif",serif;
    /* tampo da mesa do cartório */
    background:
      repeating-linear-gradient(90deg, rgba(0,0,0,.16) 0 2px, transparent 2px 148px),
      repeating-linear-gradient(0deg, rgba(255,235,200,.025) 0 3px, transparent 3px 7px),
      linear-gradient(160deg,#4a3421,#38261a 55%,#2c1d12); }
  .folha { position:relative; max-width:880px; margin:0 auto; padding:52px 72px 46px;
    background:
      radial-gradient(ellipse at 18% 8%, rgba(190,160,105,.16), transparent 55%),
      radial-gradient(ellipse at 88% 92%, rgba(190,160,105,.14), transparent 50%),
      repeating-linear-gradient(0deg, rgba(120,95,55,.022) 0 2px, transparent 2px 5px),
      #faf4e3;
    border:1px solid #a98f5f; outline:3px double #7a5c2e; outline-offset:-14px;
    box-shadow:0 18px 44px rgba(0,0,0,.55), 0 3px 10px rgba(0,0,0,.5); }
  .folha::before { content:""; position:absolute; inset:22px; border:1px solid #b39b67;
    pointer-events:none; }
  /* marca d'água do brasão, no miolo da folha */
  .marca { position:absolute; left:50%; top:46%; width:430px; max-width:80%;
    transform:translate(-50%,-50%); opacity:.055; pointer-events:none; }
  .conteudo { position:relative; }
  /* marcadores do livro, presos na borda direita da folha */
  nav.marcadores { position:absolute; right:-13px; top:210px; display:flex;
    flex-direction:column; gap:10px; z-index:2; }
  nav.marcadores a { writing-mode:vertical-rl; text-decoration:none; font-size:11px;
    letter-spacing:.22em; text-transform:uppercase; color:#f3e7c8; padding:14px 5px;
    background:#6d1f16; border:1px solid #4c130c; box-shadow:2px 2px 5px rgba(0,0,0,.35); }
  nav.marcadores a:nth-child(2) { background:#274a6d; border-color:#162c42; }
  nav.marcadores a:nth-child(3) { background:#7a5c2e; border-color:#543f1c; }
  nav.marcadores a:focus-visible, button:focus-visible, textarea:focus-visible {
    outline:3px solid #1d3fae; outline-offset:2px; }
  header { text-align:center; }
  .brasao { width:104px; height:auto; }
  .timbre { margin:6px 0 0; font-size:12px; letter-spacing:.34em; text-transform:uppercase;
    color:#6d1f16; }
  .timbre-sub { margin:3px 0 0; font-size:11px; letter-spacing:.18em; text-transform:uppercase;
    color:#7a6a4d; }
  h1 { margin:20px 0 0; font-size:31px; font-weight:normal; letter-spacing:.14em;
    text-transform:uppercase; }
  h1 .n { color:#6d1f16; }
  .slogan { margin:6px 0 0; font-style:italic; color:#5d4f38; font-size:16px; }
  .regua { border:0; border-top:3px double #7a5c2e; margin:20px 6px 0; }
  .protocolo { display:flex; align-items:baseline; gap:8px; margin:14px 2px 0;
    font-size:13px; color:#5d4f38; }
  .protocolo .pontos { flex:1; border-bottom:2px dotted #a98f5f; transform:translateY(-3px); }
  /* tinta de caneta esferográfica azul: tudo que foi "preenchido à mão" */
  .caneta { color:#1d3fae; font-style:italic; }
  .caneta-mono { color:#1d3fae; font-family:"Courier New",monospace; font-size:.94em;
    font-style:normal; }
  .preambulo { margin:22px 2px 0; text-align:justify; line-height:1.75; font-size:16.5px;
    hyphens:auto; }
  .preambulo::first-letter { font-size:2.6em; float:left; line-height:.82;
    padding:4px 10px 0 0; color:#6d1f16; }
  .parte { font-variant:small-caps; letter-spacing:.05em; font-weight:bold; }
  .ato { margin-top:38px; }
  .ato-cabeca { text-align:center; }
  .ato-cabeca .romano { font-size:12px; letter-spacing:.4em; text-transform:uppercase;
    color:#6d1f16; }
  h2 { margin:6px 0 0; font-size:22px; font-weight:normal; letter-spacing:.08em;
    text-transform:uppercase; }
  .ato-cabeca p { margin:10px auto 0; max-width:640px; text-align:justify;
    line-height:1.65; color:#443a2c; font-size:15px; }
  .ornamento { text-align:center; color:#7a5c2e; letter-spacing:1.2em; margin:26px 0 0;
    font-size:13px; }
  /* anexos: folhas pautadas juntadas ao processo, com furos de arquivo */
  .anexo { position:relative; margin:22px 0 0 14px; padding:14px 18px 12px 44px;
    background:
      radial-gradient(circle at 17px 52px, #e9dfc6 0 6px, #b7a37c 7px, transparent 8px),
      radial-gradient(circle at 17px calc(100% - 52px), #e9dfc6 0 6px, #b7a37c 7px, transparent 8px),
      #fffdf2;
    border:1px solid #c4b28a; box-shadow:3px 4px 0 rgba(122,92,46,.18);
    transform:rotate(-.25deg); }
  .anexo.par { transform:rotate(.3deg); }
  .anexo::before { content:""; position:absolute; top:0; bottom:0; left:34px;
    border-left:1px solid rgba(178,84,74,.55); }
  .anexo label { display:block; font-size:12px; letter-spacing:.24em; text-transform:uppercase;
    color:#6d1f16; margin:0 0 8px; }
  .anexo label .caneta { letter-spacing:.02em; text-transform:none; font-size:14px; }
  textarea { width:100%; height:196px; resize:vertical; border:0; padding:2px 4px;
    font-family:"Courier New",monospace; font-size:12.5px; line-height:24px; color:#232a4d;
    background:repeating-linear-gradient(0deg, transparent 0 23px, rgba(90,120,180,.28) 23px 24px)
      #fffdf2; }
  .acoes { margin:24px 0 0; display:flex; align-items:center; gap:18px; flex-wrap:wrap; }
  /* botão-carimbo: tinta azul, borda dupla, levemente torto como carimbo de verdade */
  button.carimbo { font:inherit; cursor:pointer; background:transparent; color:#1d3fae;
    border:3px double #1d3fae; border-radius:50%/58%; padding:13px 30px;
    letter-spacing:.16em; text-transform:uppercase; font-size:13.5px; font-weight:bold;
    transform:rotate(-2deg); }
  button.carimbo:hover { background:rgba(29,63,174,.07); transform:rotate(-2deg) scale(1.03); }
  button.juntar { font:inherit; cursor:pointer; background:none; border:0; padding:4px 2px;
    color:#5d4f38; font-style:italic; text-decoration:underline dotted #a98f5f;
    text-underline-offset:4px; }
  .resumo { font-size:15px; }
  /* o resultado é redigido como cláusulas, não como tabela */
  .lavrado { margin-top:8px; }
  .clausula { margin:20px 2px 0; text-align:justify; line-height:1.7; font-size:15.5px; }
  .clausula > strong { font-variant:small-caps; letter-spacing:.06em; color:#26201a; }
  .clausula .num { color:#6d1f16; }
  ol.alineas { margin:8px 0 0; padding-left:44px; line-height:1.85; font-size:15px; }
  ol.alineas li::marker { font-style:italic; color:#6d1f16; }
  .nota-lavrado { font-style:italic; color:#5d4f38; }
  .rescisao strong { color:#8c1d12; }
  .carimbo-rescisao { display:inline-block; margin-left:10px; padding:1px 10px;
    border:2px solid #8c1d12; border-radius:3px; color:#8c1d12; font-size:11px;
    letter-spacing:.24em; text-transform:uppercase; transform:rotate(-2.5deg);
    vertical-align:2px; }
  .aditamento strong { color:#27543f; }
  .veredito { display:inline-block; margin-top:22px; padding:8px 22px; font-size:16px;
    letter-spacing:.26em; text-transform:uppercase; transform:rotate(-1.6deg); }
  .veredito.ok { color:#27543f; border:3px double #27543f; }
  .veredito.mau { color:#8c1d12; border:3px double #8c1d12; }
  .erro { margin-top:20px; padding:10px 14px; border:1px solid #8c1d12; color:#6d1f16;
    background:rgba(140,29,18,.06); font-style:italic; }
  /* encerramento: assinaturas, rubricas e o selo em relevo */
  .encerramento { margin-top:44px; }
  .encerramento > p { text-align:justify; line-height:1.75; font-size:15.5px; margin:0 2px; }
  .assinaturas { position:relative; display:grid; grid-template-columns:1fr 1fr 1fr;
    gap:34px; margin:64px 6px 0; }
  .assinatura { text-align:center; position:relative; }
  .assinatura svg.rubrica { position:absolute; left:50%; bottom:34px; width:128px;
    transform:translateX(-50%) rotate(-3deg); }
  .assinatura .linha { border-top:1px solid #443a2c; padding-top:7px; font-size:13px;
    letter-spacing:.14em; text-transform:uppercase; color:#443a2c; }
  .assinatura .cargo { font-size:12px; font-style:italic; color:#7a6a4d; margin-top:2px;
    text-transform:none; letter-spacing:0; }
  .assinatura .x { position:absolute; left:2px; bottom:30px; color:#1d3fae; font-size:15px; }
  .selo-relevo { position:absolute; right:-6px; bottom:-58px; width:172px; height:172px;
    transform:rotate(-8deg); filter:drop-shadow(2px 4px 5px rgba(80,55,10,.45)); }
  footer { margin-top:104px; border-top:3px double #7a5c2e; padding-top:12px;
    display:flex; justify-content:space-between; gap:10px; flex-wrap:wrap;
    font-size:12.5px; color:#7a6a4d; }
  @media (max-width:760px) {
    .folha { padding:40px 30px 40px; }
    nav.marcadores { display:none; }
    .assinaturas { grid-template-columns:1fr; gap:58px; margin-right:90px; }
    .selo-relevo { width:132px; height:132px; right:-16px; }
    h1 { font-size:24px; }
  }
</style>
</head>
<body>
<main class="folha">
  <svg class="marca" viewBox="0 0 200 200" aria-hidden="true"><g fill="none" stroke="#7a5c2e" stroke-width="2">
    <path d="M100 14 L168 34 V96 C168 142 138 170 100 188 C62 170 32 142 32 96 V34 Z"/>
    <path d="M100 44 V132 M58 66 H142 M58 66 L42 98 H74 Z M142 66 L126 98 H158 Z M76 148 H124"/>
  </g></svg>

  <nav class="marcadores" aria-label="Índice da escritura">
    <a href="#ato-primeiro">Ato primeiro</a>
    <a href="#ato-segundo">Ato segundo</a>
    <a href="#encerramento">Assinaturas</a>
  </nav>

  <div class="conteudo">
  <header>
    <svg class="brasao" viewBox="0 0 200 216" role="img"
         aria-label="Brasão do cartório: escudo com a balança da conferência e faixa com o número 408">
      <path d="M100 8 L168 28 V92 C168 138 138 166 100 184 C62 166 32 138 32 92 V28 Z"
            fill="#6d1f16" stroke="#7a5c2e" stroke-width="4"/>
      <path d="M100 20 L156 37 V92 C156 130 132 154 100 170 C68 154 44 130 44 92 V37 Z"
            fill="none" stroke="#d9b96a" stroke-width="1.6"/>
      <g stroke="#f3e7c8" stroke-width="3.4" fill="none" stroke-linecap="round">
        <path d="M100 42 V126"/><path d="M56 60 H144"/>
        <path d="M56 60 L40 92 M56 60 L72 92 M144 60 L128 92 M144 60 L160 92"/>
        <path d="M38 92 a18 9 0 0 0 36 0 M126 92 a18 9 0 0 0 36 0"/>
        <path d="M78 140 H122 M100 126 V140"/>
      </g>
      <circle cx="100" cy="42" r="5" fill="#d9b96a"/>
      <path d="M30 178 h140 l-12 16 12 16 H30 l12-16 z" fill="#7a5c2e"/>
      <text x="100" y="201" text-anchor="middle" font-family="Georgia,serif" font-size="17"
            letter-spacing="5" fill="#faf4e3">408</text>
    </svg>
    <p class="timbre">Cartório de Contratos de API</p>
    <p class="timbre-sub">Livro 408 · Folha única · Fé pública local</p>
    <h1>Escritura de Conferência<br><span class="n">ARA 408</span> — Contrato</h1>
    <p class="slogan">Assinado, selado, conferido.</p>
    <hr class="regua">
    <p class="protocolo"><span>Protocolo nº <span class="caneta">408/2026</span></span>
      <span class="pontos"></span>
      <span>lavrado em <span class="caneta">127.0.0.1:4080</span></span>
      <span class="pontos"></span>
      <span>nenhuma cópia sai desta máquina</span></p>
  </header>

  <p class="preambulo">Saibam quantos esta escritura virem que, nesta data, compareceram,
  de um lado, a especificação OpenAPI, doravante denominada <span class="parte">o Contrato</span>,
  e, de outro lado, o código-fonte onde as rotas são registradas, doravante denominado
  <span class="parte">o Código</span>; e por eles foi dito que vêm conferir, cláusula por
  cláusula, se o que foi prometido na escritura é o que o Código de fato cumpre — e, em
  havendo nova versão, lavrar o aditamento apontando, como <span class="parte">rescisões</span>,
  tudo aquilo que quebra o pactuado. Juntam-se os anexos, confere-se e selam-se as folhas,
  tudo localmente, sem que documento algum deixe esta máquina.</p>

  <section class="ato" id="ato-primeiro" aria-labelledby="titulo-ato-1">
    <div class="ato-cabeca">
      <span class="romano">Ato primeiro</span>
      <h2 id="titulo-ato-1">O contrato confere com o código?</h2>
      <p>Junte aos autos, no Anexo A, a especificação (JSON, ou o subconjunto YAML
      documentado no README) e, no Anexo B, o código onde as rotas são registradas —
      <span class="caneta-mono">http.HandleFunc</span>, <span class="caneta-mono">app.get</span>,
      <span class="caneta-mono">router.post</span>, <span class="caneta-mono">@GetMapping</span>,
      <span class="caneta-mono">@app.route</span> e parentes. Lavrado o ato, o resultado
      sai redigido em cláusulas numeradas, com os valores preenchidos à caneta azul.</p>
    </div>

    <div class="anexo">
      <label for="spec">Anexo A — junta-se a especificação <span class="caneta">(o contrato)</span></label>
      <textarea id="spec" spellcheck="false"></textarea>
    </div>
    <div class="anexo par">
      <label for="codigo">Anexo B — junta-se o código <span class="caneta">(as rotas registradas)</span></label>
      <textarea id="codigo" spellcheck="false"></textarea>
    </div>

    <div class="acoes">
      <button class="carimbo" onclick="conferirScan()">Conferir e selar</button>
      <button class="juntar" onclick="carregarExemplos()">rejuntar o exemplo da API da Loja</button>
      <span class="resumo caneta" id="scan-resumo"></span>
    </div>
    <div class="lavrado" id="scan-resultado" aria-live="polite"></div>
  </section>

  <p class="ornamento" aria-hidden="true">✦ ✦ ✦</p>

  <section class="ato" id="ato-segundo" aria-labelledby="titulo-ato-2">
    <div class="ato-cabeca">
      <span class="romano">Ato segundo</span>
      <h2 id="titulo-ato-2">A nova versão rescinde o contrato?</h2>
      <p>Comparem-se duas versões da especificação, juntadas nos Anexos C e D. Rota ou
      método removido, parâmetro obrigatório novo e tipo alterado lavram-se como
      <b>rescisões</b>; o restante entra como <b>aditamento</b> compatível, sem
      necessidade de versão maior da API.</p>
    </div>

    <div class="anexo">
      <label for="spec-a">Anexo C — versão vigente <span class="caneta">(A)</span></label>
      <textarea id="spec-a" spellcheck="false"></textarea>
    </div>
    <div class="anexo par">
      <label for="spec-b">Anexo D — versão proposta <span class="caneta">(B)</span></label>
      <textarea id="spec-b" spellcheck="false"></textarea>
    </div>

    <div class="acoes">
      <button class="carimbo" onclick="conferirDiff()">Lavrar o aditamento</button>
      <button class="juntar" onclick="carregarExemplos()">rejuntar o exemplo da API da Loja</button>
      <span class="resumo caneta" id="diff-resumo"></span>
    </div>
    <div class="lavrado" id="diff-resultado" aria-live="polite"></div>
  </section>

  <section class="encerramento" id="encerramento" aria-labelledby="titulo-encerramento">
    <p class="ornamento" aria-hidden="true">✦ ✦ ✦</p>
    <h2 id="titulo-encerramento" style="text-align:center;margin-top:18px">Encerramento</h2>
    <p style="margin-top:14px">E, por estarem assim justos e contratados, lavrou-se o
    presente instrumento, que, lido e achado conforme, vai assinado pelas partes e pelo
    tabelião, com o selo em relevo aposto ao pé desta folha. Nada mais continha a
    escritura, da qual bem e fielmente se extraiu a presente conferência — em Go, só
    biblioteca padrão, rodando local e privada.</p>

    <div class="assinaturas">
      <div class="assinatura">
        <span class="x" aria-hidden="true">×</span>
        <svg class="rubrica" viewBox="0 0 140 44" aria-hidden="true"><path
          d="M6 34 C26 4 34 40 48 16 C60 -2 66 38 84 18 C98 4 104 30 134 12"
          fill="none" stroke="#1d3fae" stroke-width="2.4" stroke-linecap="round"/></svg>
        <div class="linha">A Especificação</div>
        <div class="cargo">parte contratante — promete as rotas</div>
      </div>
      <div class="assinatura">
        <span class="x" aria-hidden="true">×</span>
        <svg class="rubrica" viewBox="0 0 140 44" aria-hidden="true"><path
          d="M8 28 C20 38 30 6 44 22 C56 36 64 8 80 24 C94 38 112 14 132 26"
          fill="none" stroke="#1d3fae" stroke-width="2.4" stroke-linecap="round"/></svg>
        <div class="linha">O Código</div>
        <div class="cargo">parte contratada — registra as rotas</div>
      </div>
      <div class="assinatura">
        <span class="x" aria-hidden="true">×</span>
        <svg class="rubrica" viewBox="0 0 140 44" aria-hidden="true"><path
          d="M10 36 C34 2 44 42 62 14 C76 -4 84 34 102 16 C114 5 122 24 132 18"
          fill="none" stroke="#1d3fae" stroke-width="2.4" stroke-linecap="round"/></svg>
        <div class="linha">O Tabelião</div>
        <div class="cargo">ARA 408 — confere, você assina</div>
      </div>

      <svg class="selo-relevo" viewBox="0 0 200 200" role="img"
           aria-label="Selo em relevo dourado do cartório: conferido e selado, ARA 408">
        <defs>
          <radialGradient id="ouro" cx="38%" cy="32%" r="78%">
            <stop offset="0%" stop-color="#f6df9a"/><stop offset="45%" stop-color="#dcb95e"/>
            <stop offset="78%" stop-color="#b98f2e"/><stop offset="100%" stop-color="#8a6414"/>
          </radialGradient>
          <path id="arco-selo" d="M100,100 m-62,0 a62,62 0 1,1 124,0 a62,62 0 1,1 -124,0"/>
        </defs>
        <polygon fill="url(#ouro)" stroke="#7c5a10" stroke-width="1.4" points="100.0,3.0 107.0,11.3 115.2,4.2 120.8,13.5 130.0,7.7 134.1,17.8 144.0,13.6 146.5,24.1 157.0,21.5 157.8,32.3 168.6,31.4 167.7,42.2 178.5,43.0 175.9,53.5 186.4,56.0 182.2,65.9 192.3,70.0 186.5,79.2 195.8,84.8 188.7,93.0 197.0,100.0 188.7,107.0 195.8,115.2 186.5,120.8 192.3,130.0 182.2,134.1 186.4,144.0 175.9,146.5 178.5,157.0 167.7,157.8 168.6,168.6 157.8,167.7 157.0,178.5 146.5,175.9 144.0,186.4 134.1,182.2 130.0,192.3 120.8,186.5 115.2,195.8 107.0,188.7 100.0,197.0 93.0,188.7 84.8,195.8 79.2,186.5 70.0,192.3 65.9,182.2 56.0,186.4 53.5,175.9 43.0,178.5 42.2,167.7 31.4,168.6 32.3,157.8 21.5,157.0 24.1,146.5 13.6,144.0 17.8,134.1 7.7,130.0 13.5,120.8 4.2,115.2 11.3,107.0 3.0,100.0 11.3,93.0 4.2,84.8 13.5,79.2 7.7,70.0 17.8,65.9 13.6,56.0 24.1,53.5 21.5,43.0 32.3,42.2 31.4,31.4 42.2,32.3 43.0,21.5 53.5,24.1 56.0,13.6 65.9,17.8 70.0,7.7 79.2,13.5 84.8,4.2 93.0,11.3"/>
        <circle cx="100" cy="100" r="80" fill="none" stroke="#fff3cf" stroke-width="1.6" opacity=".65"/>
        <circle cx="100" cy="100" r="76" fill="none" stroke="#8a6414" stroke-width="1.4"/>
        <circle cx="100" cy="100" r="47" fill="none" stroke="#8a6414" stroke-width="1.2"/>
        <text font-family="Georgia,serif" font-size="12.5" letter-spacing="3.5" fill="#5f430a">
          <textPath href="#arco-selo">CONFERIDO E SELADO · FÉ PÚBLICA LOCAL ·</textPath></text>
        <text x="100" y="98" text-anchor="middle" font-family="Georgia,serif" font-size="30"
              fill="#5f430a">408</text>
        <text x="100" y="120" text-anchor="middle" font-family="Georgia,serif" font-size="11"
              letter-spacing="3" fill="#5f430a">CONTRATO</text>
      </svg>
    </div>
  </section>

  <footer>
    <span>Livro 408 · folha única · ARA 408 Contrato</span>
    <span class="caneta">o tabelião confere, você assina.</span>
  </footer>
  </div>
</main>
<script>
function esc(s){ return String(s).replace(/[&<>"']/g, c =>
  ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c])); }
const ORDINAIS = ['1ª','2ª','3ª','4ª','5ª','6ª','7ª','8ª','9ª','10ª'];
function ordinal(n){ return ORDINAIS[n-1] || (n+'ª'); }
async function postJSON(url, corpo){
  const r = await fetch(url, {method:'POST',
    headers:{'Content-Type':'application/json'}, body:JSON.stringify(corpo)});
  const dados = await r.json().catch(()=>({erro:'resposta ilegível'}));
  if(!r.ok) throw new Error(dados.erro || ('HTTP '+r.status));
  return dados;
}
function alineas(itens){
  if(!itens.length) return ' <span class="nota-lavrado">Nada consta nesta cláusula.</span>';
  return '<ol class="alineas" type="a">'+itens.map(i=>'<li>'+i+'</li>').join('')+'</ol>';
}
function clausula(n, titulo, corpo, classe){
  return '<div class="clausula '+(classe||'')+'"><strong><span class="num">Cláusula '+
    ordinal(n)+' —</span> '+esc(titulo)+'</strong> '+corpo+'</div>';
}
async function conferirScan(){
  const alvo = document.getElementById('scan-resultado');
  try{
    const d = await postJSON('/api/scan', {
      spec: document.getElementById('spec').value,
      codigo: document.getElementById('codigo').value});
    const r = d.relatorio, limpo = !r.rotas_sem_contrato.length && !r.contrato_sem_rota.length;
    const pct = r.cobertura_percentual.toFixed(1).replace('.',',');
    document.getElementById('scan-resumo').textContent =
      'lavrado: '+r.coincidentes.length+' de '+r.operacoes_no_contrato+' conferem ('+pct+'%)';
    alvo.innerHTML =
      clausula(1, 'das operações que conferem',
        'constam do Contrato e acham-se registradas no Código, em número de '+
        '<span class="caneta">'+r.coincidentes.length+'</span>:'+
        alineas(r.coincidentes.map(x=>'<span class="caneta-mono">'+esc(x)+'</span> '+
          '<span class="nota-lavrado">— confere, rubrique-se.</span>')))+
      clausula(2, 'das rotas sem contrato',
        'registradas no Código, porém fora da escritura, em número de '+
        '<span class="caneta">'+r.rotas_sem_contrato.length+'</span>:'+
        alineas(r.rotas_sem_contrato.map(x=>'<span class="caneta-mono">'+
          esc((x.metodo||'*')+' '+x.caminho)+'</span>'+
          (x.fonte ? ' <span class="nota-lavrado">(lavrado em '+esc(x.fonte)+')</span>' : ''))))+
      clausula(3, 'do contrato sem rota',
        'prometidas na escritura, porém ausentes do Código, em número de '+
        '<span class="caneta">'+r.contrato_sem_rota.length+'</span>:'+
        alineas(r.contrato_sem_rota.map(x=>'<span class="caneta-mono">'+esc(x)+'</span>')))+
      clausula(4, 'da cobertura e do veredito',
        'a cobertura apurada é de <span class="caneta">'+pct+'%</span> das '+
        '<span class="caneta">'+r.operacoes_no_contrato+'</span> operações do Contrato, '+
        'diante de <span class="caneta">'+r.rotas_no_codigo+'</span> rotas registradas '+
        'no Código.')+
      '<span class="veredito '+(limpo?'ok':'mau')+'">'+(limpo?'Confere':'Divergências')+'</span>';
  }catch(e){ alvo.innerHTML = '<div class="erro">Não se lavrou: '+esc(e.message)+'</div>'; }
}
async function conferirDiff(){
  const alvo = document.getElementById('diff-resultado');
  try{
    const d = await postJSON('/api/diff', {
      a: document.getElementById('spec-a').value,
      b: document.getElementById('spec-b').value});
    const r = d.relatorio;
    const rescisoes = (r.mudancas||[]).filter(m=>m.quebra_contrato);
    const aditamentos = (r.mudancas||[]).filter(m=>!m.quebra_contrato);
    document.getElementById('diff-resumo').textContent =
      'lavrado: '+r.quebras+' rescisão(ões), '+r.compativeis+' aditamento(s)';
    alvo.innerHTML =
      clausula(1, 'das rescisões',
        'mudanças que quebram o pactuado e exigem versão maior da API, em número de '+
        '<span class="caneta">'+rescisoes.length+'</span>:'+
        alineas(rescisoes.map((m,i)=>'<b>Rescisão nº '+(i+1)+'</b> '+
          '<span class="caneta-mono">'+esc(m.tipo)+'</span> — '+esc(m.detalhe)+
          '<span class="carimbo-rescisao">Rescindida</span>')), 'rescisao')+
      clausula(2, 'dos aditamentos compatíveis',
        'mudanças que não quebram o pactuado, em número de '+
        '<span class="caneta">'+aditamentos.length+'</span>:'+
        alineas(aditamentos.map((m,i)=>'<b>Aditamento nº '+(i+1)+'</b> '+
          '<span class="caneta-mono">'+esc(m.tipo)+'</span> — '+esc(m.detalhe))), 'aditamento')+
      clausula(3, 'do veredito',
        r.compativel
          ? 'a versão proposta <span class="caneta">não rescinde</span> o Contrato; '+
            'pode ser lavrada sem versão maior.'
          : 'a versão proposta <span class="caneta">rescinde</span> o Contrato em '+
            '<span class="caneta">'+r.quebras+'</span> ponto(s); exige-se versão maior da API.')+
      '<span class="veredito '+(r.compativel?'ok':'mau')+'">'+
        (r.compativel?'Compatível':'Quebra o contrato')+'</span>';
  }catch(e){ alvo.innerHTML = '<div class="erro">Não se lavrou: '+esc(e.message)+'</div>'; }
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
