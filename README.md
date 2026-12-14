<p align="center">
  <img src="assets/demo.gif" alt="Escritura do ARA 408: cláusulas conferidas e selo em relevo dourado aposto" width="820">
</p>

<p align="center">
  <img src="assets/logo.svg" alt="Logo do ARA 408 — contrato assinado com selo" width="180">
</p>

<h1 align="center">ARA 408 — Contrato</h1>

<p align="center"><i>Assinado, selado, conferido.</i></p>

<p align="center">
  Cartório local de contratos de API: confere a especificação OpenAPI
  contra as rotas que o código realmente registra e lavra o aditamento
  entre duas versões da spec, apontando o que quebra o contrato.
  Go 1.22, só biblioteca padrão, sem rede — nada sai da sua máquina.
</p>

<p align="center">
  <img src="assets/print.png" alt="Folha timbrada do cartório com brasão, cláusulas numeradas e selo serrilhado" width="820">
</p>

## O que ele confere

**Cláusula primeira — contrato × código.** Lê uma spec OpenAPI e varre
uma pasta de código atrás de registros de rota. O relatório separa:

- **coincidentes** — operações do contrato com rota no código;
- **rotas sem contrato** — registradas no código, fora da escritura
  (com `arquivo:linha` de onde foram achadas);
- **contrato sem rota** — prometidas na spec, ausentes do código;
- **cobertura** — percentual das operações do contrato que têm rota.

**Cláusula segunda — versão × versão.** Compara duas specs e classifica
cada mudança:

| Quebra o contrato | Compatível |
|---|---|
| rota removida | rota nova |
| método removido | método novo |
| parâmetro obrigatório novo | parâmetro opcional novo |
| parâmetro que virou obrigatório | parâmetro que deixou de ser obrigatório |
| tipo de parâmetro alterado | parâmetro removido |
| código de resposta removido | código de resposta novo |

## Valores reais do exemplo embutido

A demo usa a "API da Loja" v1 (6 operações) contra um código de exemplo
(5 rotas) e depois o aditamento v1 → v2. Saída real de `bin/ara408 demo`:

```text
Operações no contrato: 6 · rotas no código: 5 · coincidentes: 4 (cobertura 66,7%)

Rotas sem contrato (no código, fora da escritura):
  ! GET /metricas  (exemplo:8)

Contrato sem rota (na escritura, fora do código):
  ! DELETE /usuarios/{id}
  ! GET /pedidos

  [QUEBRA    ] metodo_removido — DELETE /usuarios/{id} foi removido
  [QUEBRA    ] parametro_obrigatorio_novo — GET /usuarios: "tenant" (query)
  [QUEBRA    ] parametro_virou_obrigatorio — GET /usuarios: "busca" (query)
  [QUEBRA    ] resposta_removida — POST /usuarios: resposta 422
  [QUEBRA    ] tipo_alterado — GET /usuarios: "limite" integer → string
  [compatível] parametro_opcional_novo — GET /usuarios: "ordenacao"
  [compatível] rota_nova — GET /relatorios

Total: 5 quebra(s), 2 mudança(s) compatível(is).
Veredito: QUEBRA O CONTRATO — exige versão maior da API.
```

<p align="center">
  <img src="assets/grafico.svg" alt="Gráfico do exemplo: coincidentes, divergências e quebras" width="820">
</p>

## Como rodar

Requer Go 1.22+. Sem dependências externas, sem `go mod download` de rede.

```sh
chmod +x bin/ara408
./bin/ara408 demo                                  # exemplo embutido
./bin/ara408 scan ./meu-projeto openapi.json       # código × contrato
./bin/ara408 scan --json ./meu-projeto openapi.yaml
./bin/ara408 diff openapi-v1.json openapi-v2.json  # breaking changes
./bin/ara408 serve                                 # http://127.0.0.1:4080
make test                                          # go vet + go test
make build                                         # binário em build/ara408
```

Códigos de saída, pensados para CI: `0` confere/compatível, `1`
divergência ou quebra de contrato, `2` erro de uso ou de leitura.

A interface web é a própria escritura do cartório, sobre a mesa: folha
de papel timbrado com brasão, moldura dupla e marca d'água, preâmbulo
lavrado ("Saibam quantos esta escritura virem…"), marcadores de livro na
borda e os exemplos já juntados como anexos pautados (A–D). Não há
tabelas nem cartões: o resultado sai redigido em cláusulas numeradas
("Cláusula 1ª — das operações que conferem", com alíneas), as quebras
viram **rescisões** carimbadas, as mudanças compatíveis viram
**aditamentos**, os valores são preenchidos em tinta azul de
esferográfica e a folha fecha com linhas de assinatura, rubricas e o
selo em relevo dourado de borda serrilhada.

## Formatos de spec

**JSON** — OpenAPI 3 ou Swagger 2: `info`, `paths`, métodos,
`parameters` (inclusive os de nível de path, herdados pelas operações)
e códigos de `responses`.

**YAML** — subconjunto documentado e propositalmente pequeno, com
indentação de 2 espaços:

```yaml
openapi: 3.0.3
info:
  title: API da Loja
  version: 1.0.0
paths:
  /usuarios:
    get:
      summary: Lista usuários
      parameters:
        - name: limite
          in: query
          required: false
          schema:
            type: integer
      responses:
        '200':
          description: lista
```

Âncoras, flow maps e YAML exótico ficam de fora: converta para JSON com
a sua ferramenta de OpenAPI e o cartório aceita sem ressalvas.

## Rotas reconhecidas no código

Varredura heurística por texto (não compila o projeto alvo), nas
extensões `.go .js .ts .py .java .kt .rb .php .cs .rs .ex .scala
.swift` e afins, ignorando `node_modules`, `vendor`, `.git`, `dist`,
`build`, `target` e arquivos acima de 1 MiB:

- **Go** — `mux.HandleFunc("GET /usuarios/{id}", h)`, `http.HandleFunc("/saude", h)`,
  Gin/Echo/Chi: `r.POST("/pedidos", h)`, `router.Get("/itens", h)`;
- **JS/TS** — Express/Fastify: `app.get('/metricas', h)`, `router.delete('/usuarios/:id', h)`;
- **Python** — Flask `@app.route('/x', methods=['GET','POST'])`,
  FastAPI `@router.post("/login")`, Django `path('usuarios/', view)`;
- **Java/Kotlin** — Spring `@GetMapping("/x")`, `@RequestMapping` com
  prefixo de classe e `method=RequestMethod.GET`;
- **Ruby, PHP, C#** — Rails `get '/saude'`, Laravel `Route::put('/x', …)`,
  ASP.NET `[HttpPatch("/x")]`.

Caminhos são normalizados (`:id` e `<id>` viram `{id}`, barra final cai).
Rota sem método conhecido (ex.: `http.HandleFunc` clássico) casa com
qualquer método daquele caminho.

## API JSON local

Servida só em `127.0.0.1:4080`:

| Rota | Método | O que faz |
|---|---|---|
| `/` | GET | folha do cartório (HTML) |
| `/api/health` | GET | `{ok, servico, versao, endereco}` |
| `/api/exemplos` | GET | spec v1, spec v2, código e YAML de exemplo |
| `/api/scan` | POST | `{spec, codigo}` → contrato, rotas e relatório |
| `/api/diff` | POST | `{a, b}` → relatório de mudanças |

Erros em JSON com campo `erro`: `400` corpo/spec inválidos, `404` rota
desconhecida, `405` método errado (com cabeçalho `Allow`).

## Privacidade

Ferramenta da família 4xx: local e privada por desenho. O servidor escuta
apenas em `127.0.0.1`, o CLI lê apenas os arquivos que você apontar,
não há telemetria, conta, nuvem nem chamada de rede — suas specs e seu
código não saem da máquina.

## Testes

```sh
make test   # go vet ./... && go test ./...
```

33 funções de teste (mais os casos em tabela) cobrindo parse JSON/YAML,
normalização de caminhos, cada família de padrão de rota, prefixo do
Spring, varredura de pasta, comparação spec × código, todas as classes
de mudança do diff, a API HTTP (200/400/404/405), códigos de saída do
CLI e o gráfico determinístico.

## Estrutura

```text
ara408/
├── bin/ara408            lançador (build/ara408 se existir, senão go run)
├── main.go               CLI: demo, scan, diff, serve, grafico, help
├── spec.go               OpenAPI JSON + subconjunto YAML
├── scan.go               heurística de rotas + comparação spec × código
├── diff.go               breaking changes entre versões
├── examples.go           API da Loja v1/v2 + código de exemplo
├── server.go             API JSON local (127.0.0.1:4080)
├── page.go               escritura do cartório (HTML/CSS/JS embutidos)
├── chart.go              grafico.svg determinístico
├── ara408_test.go        testes
├── tools/make_gifs.py    gera demo.gif e print.png (Pillow, 820×460)
└── assets/               logo.svg, demo.gif, print.png, grafico.svg
```

## Limitações

- A varredura é heurística por linha: rota montada por concatenação,
  variável ou gerador de código pode escapar (ou aparecer duplicada em
  comentários e strings). Confira o `arquivo:linha` antes de lavrar.
- O diff olha rotas, métodos, parâmetros e códigos de resposta; corpo
  de requisição/resposta, schemas aninhados e `enum` ainda não entram
  na escritura.
- YAML é só o subconjunto acima; para specs grandes, prefira JSON.
- Prefixos de roteador (`app.use('/api', router)`, `include()` do
  Django) não são resolvidos — só o prefixo de classe do Spring.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
