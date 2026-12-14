# Changelog

## Redesenho de interface — 2026-12-14

- A interface web deixa o esqueleto genérico (cabeçalho + abas + tabelas)
  e vira a escritura do cartório: folha de papel timbrado sobre a mesa,
  brasão com a balança, moldura dupla, marca d'água, preâmbulo lavrado e
  marcadores de livro na borda da folha.
- Spec e código são juntados como anexos pautados (A–D, com furos de
  arquivo e margem vermelha); o resultado é redigido em cláusulas
  numeradas com alíneas, as quebras como rescisões carimbadas e as
  mudanças compatíveis como aditamentos, com valores em tinta azul.
- Encerramento com linhas de assinatura, rubricas e o selo em relevo
  dourado de borda serrilhada (SVG à mão, texto em arco).
- `assets/demo.gif`, `assets/print.png` e `assets/grafico.svg`
  regenerados na nova identidade, com os mesmos valores reais do
  exemplo. Núcleo Go, CLI, API JSON e testes inalterados.

## 1.0.0 — 2026-12-14

- Lançamento inicial do ARA 408 Contrato (família 4xx, ferramenta de
  desenvolvimento local e privada).
- Leitura de OpenAPI em JSON e de um subconjunto YAML documentado
  (paths/métodos/parâmetros/respostas).
- Varredura heurística de rotas no código de uma pasta (Go, Express,
  Flask/FastAPI, Spring, Rails, Laravel, ASP.NET, Django e parentes),
  com rotas sem contrato e contrato sem rota.
- Comparação entre duas versões da spec com detecção de breaking
  changes (rota/método removido, parâmetro obrigatório novo ou que
  virou obrigatório, tipo alterado, resposta removida).
- CLI `bin/ara408` (demo, scan, diff, serve, grafico, help) com saída
  em texto ou JSON e códigos de saída para CI.
- Interface web local em `127.0.0.1:4080` em tema de cartório
  (papel timbrado e selo de cera), API JSON 200/400/404/405.
- Exemplos embutidos (API da Loja v1/v2 + código), demo determinística,
  gráfico SVG gerado, testes com `go test`.
