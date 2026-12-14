package main

// Embedded examples: spec v1, spec v2 (with breaking changes on purpose)
// and a small multi-language codebase whose routes mostly honour v1.

const exampleSpecV1 = `{
  "openapi": "3.0.3",
  "info": {"title": "API da Loja", "version": "1.0.0"},
  "paths": {
    "/saude": {
      "get": {"summary": "Saúde do serviço", "responses": {"200": {"description": "ok"}}}
    },
    "/usuarios": {
      "get": {
        "summary": "Lista usuários",
        "parameters": [
          {"name": "limite", "in": "query", "required": false, "schema": {"type": "integer"}},
          {"name": "busca", "in": "query", "required": false, "schema": {"type": "string"}}
        ],
        "responses": {"200": {"description": "lista"}}
      },
      "post": {"summary": "Cria usuário", "responses": {"201": {"description": "criado"}, "422": {"description": "inválido"}}}
    },
    "/usuarios/{id}": {
      "get": {
        "summary": "Detalha usuário",
        "parameters": [{"name": "id", "in": "path", "required": true, "schema": {"type": "integer"}}],
        "responses": {"200": {"description": "usuário"}, "404": {"description": "não achou"}}
      },
      "delete": {
        "summary": "Remove usuário",
        "parameters": [{"name": "id", "in": "path", "required": true, "schema": {"type": "integer"}}],
        "responses": {"204": {"description": "removido"}}
      }
    },
    "/pedidos": {
      "get": {"summary": "Lista pedidos", "responses": {"200": {"description": "lista"}}}
    }
  }
}
`

const exampleSpecV2 = `{
  "openapi": "3.0.3",
  "info": {"title": "API da Loja", "version": "2.0.0"},
  "paths": {
    "/saude": {
      "get": {"summary": "Saúde do serviço", "responses": {"200": {"description": "ok"}}}
    },
    "/usuarios": {
      "get": {
        "summary": "Lista usuários",
        "parameters": [
          {"name": "limite", "in": "query", "required": false, "schema": {"type": "string"}},
          {"name": "busca", "in": "query", "required": true, "schema": {"type": "string"}},
          {"name": "tenant", "in": "query", "required": true, "schema": {"type": "string"}},
          {"name": "ordenacao", "in": "query", "required": false, "schema": {"type": "string"}}
        ],
        "responses": {"200": {"description": "lista"}}
      },
      "post": {"summary": "Cria usuário", "responses": {"201": {"description": "criado"}}}
    },
    "/usuarios/{id}": {
      "get": {
        "summary": "Detalha usuário",
        "parameters": [{"name": "id", "in": "path", "required": true, "schema": {"type": "integer"}}],
        "responses": {"200": {"description": "usuário"}, "404": {"description": "não achou"}}
      }
    },
    "/pedidos": {
      "get": {"summary": "Lista pedidos", "responses": {"200": {"description": "lista"}}}
    },
    "/relatorios": {
      "get": {"summary": "Relatórios", "responses": {"200": {"description": "lista"}}}
    }
  }
}
`

// Example code: Go + Express + Flask in one text for the web demo.
// Deliberate divergences vs v1: GET /metricas has no contract;
// DELETE /usuarios/{id} and GET /pedidos are in the contract only.
const exampleCode = `// servidor.go
mux.HandleFunc("GET /saude", saude)
mux.HandleFunc("GET /usuarios", listarUsuarios)
mux.HandleFunc("POST /usuarios", criarUsuario)
mux.HandleFunc("GET /usuarios/{id}", detalharUsuario)

// rotas.js
app.get('/metricas', metricas);

// app.py
# (nenhuma rota nova aqui)
`

const exampleSpecYAML = `openapi: 3.0.3
info:
  title: API da Loja
  version: 1.0.0
paths:
  /saude:
    get:
      summary: Saúde do serviço
      responses:
        '200':
          description: ok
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
`
