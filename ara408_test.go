package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func mustSpec(t *testing.T, s string) *Spec {
	t.Helper()
	spec, err := ParseSpec([]byte(s))
	if err != nil {
		t.Fatalf("ParseSpec: %v", err)
	}
	return spec
}

// --- spec JSON ---

func TestParseExampleV1(t *testing.T) {
	s := mustSpec(t, exampleSpecV1)
	if s.Title != "API da Loja" || s.Version != "1.0.0" {
		t.Errorf("info = %q v%q", s.Title, s.Version)
	}
	if len(s.Operations) != 6 {
		t.Errorf("operações = %d, esperado 6", len(s.Operations))
	}
	if got := s.Paths(); len(got) != 4 {
		t.Errorf("paths = %v", got)
	}
}

func TestParseParamsAndResponses(t *testing.T) {
	s := mustSpec(t, exampleSpecV1)
	op := s.OperationMap()["GET /usuarios"]
	if len(op.Parameters) != 2 {
		t.Fatalf("params = %+v", op.Parameters)
	}
	// Sorted by in/name: busca, limite.
	if op.Parameters[0].Name != "busca" || op.Parameters[1].Name != "limite" {
		t.Errorf("ordem dos params: %+v", op.Parameters)
	}
	if op.Parameters[1].Type != "integer" || op.Parameters[1].Required {
		t.Errorf("limite: %+v", op.Parameters[1])
	}
	post := s.OperationMap()["POST /usuarios"]
	if strings.Join(post.Responses, ",") != "201,422" {
		t.Errorf("respostas POST = %v", post.Responses)
	}
}

func TestPathParamAlwaysRequired(t *testing.T) {
	s := mustSpec(t, `{"paths":{"/x/{id}":{"get":{"parameters":[
		{"name":"id","in":"path","schema":{"type":"string"}}]}}}}`)
	p := s.Operations[0].Parameters[0]
	if !p.Required {
		t.Error("parâmetro de path deve ser obrigatório mesmo sem required:true")
	}
}

func TestPathLevelParametersShared(t *testing.T) {
	s := mustSpec(t, `{"paths":{"/x":{
		"parameters":[{"name":"tenant","in":"header","required":true}],
		"get":{},"post":{"parameters":[{"name":"tenant","in":"header","required":false}]}}}}`)
	ops := s.OperationMap()
	if len(ops["GET /x"].Parameters) != 1 || !ops["GET /x"].Parameters[0].Required {
		t.Errorf("GET herdou errado: %+v", ops["GET /x"].Parameters)
	}
	if ops["POST /x"].Parameters[0].Required {
		t.Error("POST deveria sobrescrever o parâmetro compartilhado")
	}
}

func TestParseErrors(t *testing.T) {
	for _, bad := range []string{"", "  ", "{quebrado", `{"info":{}}`, `{"paths":{}}`} {
		if _, err := ParseSpec([]byte(bad)); err == nil {
			t.Errorf("spec %q deveria falhar", bad)
		}
	}
}

func TestNormalizePath(t *testing.T) {
	cases := map[string]string{
		"usuarios":       "/usuarios",
		"/usuarios/":     "/usuarios",
		"/usuarios/:id":  "/usuarios/{id}",
		"/usuarios/<id>": "/usuarios/{id}",
		"//a//b":         "/a/b",
		"/busca?q=1":     "/busca",
		"":               "/",
		"/":              "/",
		"/usuarios/{id}": "/usuarios/{id}",
	}
	for in, want := range cases {
		if got := NormalizePath(in); got != want {
			t.Errorf("NormalizePath(%q) = %q, esperado %q", in, got, want)
		}
	}
}

func TestJoinPaths(t *testing.T) {
	if got := JoinPaths("/api", "/usuarios"); got != "/api/usuarios" {
		t.Error(got)
	}
	if got := JoinPaths("", "x"); got != "/x" {
		t.Error(got)
	}
	if got := JoinPaths("/api/", "x"); got != "/api/x" {
		t.Error(got)
	}
}

// --- YAML subset ---

func TestParseYAMLExample(t *testing.T) {
	s := mustSpec(t, exampleSpecYAML)
	if s.Title != "API da Loja" || len(s.Operations) != 2 {
		t.Fatalf("yaml: %+v", s)
	}
	op := s.OperationMap()["GET /usuarios"]
	if len(op.Parameters) != 1 || op.Parameters[0].Type != "integer" {
		t.Errorf("param yaml: %+v", op.Parameters)
	}
	if strings.Join(op.Responses, ",") != "200" {
		t.Errorf("respostas yaml: %v", op.Responses)
	}
}

func TestYAMLErrors(t *testing.T) {
	if _, err := ParseSpec([]byte("openapi: 3.0.3\ninfo:\n  title: X\n")); err == nil {
		t.Error("YAML sem paths deveria falhar")
	}
}

// --- scan patterns ---

func keys(routes []Route) []string {
	var out []string
	for _, r := range routes {
		out = append(out, r.Key())
	}
	return out
}

func TestScanPatterns(t *testing.T) {
	cases := []struct {
		name, code, file, want string
	}{
		{"go mux método", `mux.HandleFunc("GET /usuarios/{id}", h)`, "a.go", "GET /usuarios/{id}"},
		{"go clássico", `http.HandleFunc("/saude", h)`, "a.go", "* /saude"},
		{"gin", `r.POST("/pedidos", h)`, "a.go", "POST /pedidos"},
		{"chi", `router.Get("/itens", h)`, "a.go", "GET /itens"},
		{"express", `app.get('/metricas', h);`, "a.js", "GET /metricas"},
		{"express router param", "router.delete('/usuarios/:id', h);", "a.js", "DELETE /usuarios/{id}"},
		{"fastapi", `@router.post("/login")`, "a.py", "POST /login"},
		{"flask route", `@app.route('/itens', methods=['GET', 'POST'])`, "a.py", "GET /itens"},
		{"spring get", `@GetMapping("/usuarios")`, "A.java", "GET /usuarios"},
		{"spring value", `@PostMapping(value = "/pedidos")`, "A.java", "POST /pedidos"},
		{"rails", `  get '/saude', to: 'saude#show'`, "routes.rb", "GET /saude"},
		{"laravel", `Route::put('/itens/{id}', $h);`, "web.php", "PUT /itens/{id}"},
		{"aspnet", `[HttpPatch("/itens/{id}")]`, "A.cs", "PATCH /itens/{id}"},
		{"django", `path('usuarios/', views.lista)`, "urls.py", "* /usuarios"},
	}
	for _, c := range cases {
		got := keys(ScanText(c.code, c.file))
		found := false
		for _, k := range got {
			if k == c.want {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: rotas %v não contêm %q", c.name, got, c.want)
		}
	}
}

func TestFlaskRouteTwoMethods(t *testing.T) {
	got := keys(ScanText(`@app.route('/itens', methods=['GET', 'POST'])`, "a.py"))
	if strings.Join(got, ",") != "GET /itens,POST /itens" {
		t.Errorf("flask: %v", got)
	}
}

func TestFlaskRouteDefaultGET(t *testing.T) {
	got := keys(ScanText(`@app.route('/itens')`, "a.py"))
	if len(got) != 1 || got[0] != "GET /itens" {
		t.Errorf("flask padrão: %v", got)
	}
}

func TestSpringPrefix(t *testing.T) {
	code := "@RequestMapping(\"/api\")\npublic class C {\n  @GetMapping(\"/usuarios\")\n}"
	got := keys(ScanText(code, "C.java"))
	if len(got) != 1 || got[0] != "GET /api/usuarios" {
		t.Errorf("prefixo spring: %v", got)
	}
}

func TestScanSourceLocation(t *testing.T) {
	routes := ScanText("\n\napp.get('/x', h);", "rotas.js")
	if len(routes) != 1 || routes[0].Source != "rotas.js:3" {
		t.Errorf("fonte: %+v", routes)
	}
}

func TestScanFolder(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "main.go"), `mux.HandleFunc("GET /a", h)`)
	mustWrite(t, filepath.Join(dir, "web.js"), `app.post('/b', h);`)
	mustWrite(t, filepath.Join(dir, "leiame.txt"), `app.get('/ignorar', h);`)
	if err := os.MkdirAll(filepath.Join(dir, "node_modules", "x"), 0o755); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(dir, "node_modules", "x", "y.js"), `app.get('/vendor', h);`)
	routes, files, err := ScanFolder(dir)
	if err != nil {
		t.Fatal(err)
	}
	if files != 2 {
		t.Errorf("arquivos lidos = %d, esperado 2", files)
	}
	if strings.Join(keys(routes), ",") != "GET /a,POST /b" {
		t.Errorf("rotas: %v", keys(routes))
	}
}

func TestScanFolderErrors(t *testing.T) {
	if _, _, err := ScanFolder(filepath.Join(t.TempDir(), "nada")); err == nil {
		t.Error("pasta inexistente deveria falhar")
	}
	f := filepath.Join(t.TempDir(), "arquivo.go")
	mustWrite(t, f, "package x")
	if _, _, err := ScanFolder(f); err == nil {
		t.Error("arquivo no lugar de pasta deveria falhar")
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// --- comparação spec × código ---

func TestCompareExample(t *testing.T) {
	spec := mustSpec(t, exampleSpecV1)
	rep := CompareSpecRoutes(spec, ScanText(exampleCode, "exemplo"))
	if len(rep.Matched) != 4 {
		t.Errorf("coincidentes = %v", rep.Matched)
	}
	if len(rep.RoutesNoContract) != 1 || rep.RoutesNoContract[0].Key() != "GET /metricas" {
		t.Errorf("sem contrato: %+v", rep.RoutesNoContract)
	}
	if strings.Join(rep.ContractNoRoute, ",") != "DELETE /usuarios/{id},GET /pedidos" {
		t.Errorf("sem rota: %v", rep.ContractNoRoute)
	}
	if rep.Clean() {
		t.Error("exemplo tem divergências de propósito")
	}
	if rep.CoveragePercent < 66.6 || rep.CoveragePercent > 66.7 {
		t.Errorf("cobertura = %f", rep.CoveragePercent)
	}
}

func TestCompareCleanAndWildcard(t *testing.T) {
	spec := mustSpec(t, `{"paths":{"/saude":{"get":{},"post":{}}}}`)
	rep := CompareSpecRoutes(spec, []Route{{Method: "", Path: "/saude", Source: "a.go:1"}})
	if !rep.Clean() || len(rep.Matched) != 2 {
		t.Errorf("curinga deveria casar GET e POST: %+v", rep)
	}
}

func TestCompareWildcardNoContract(t *testing.T) {
	spec := mustSpec(t, `{"paths":{"/saude":{"get":{}}}}`)
	rep := CompareSpecRoutes(spec, []Route{{Method: "", Path: "/outra"}})
	if len(rep.RoutesNoContract) != 1 || len(rep.ContractNoRoute) != 1 {
		t.Errorf("%+v", rep)
	}
}

// --- diff ---

func TestDiffExample(t *testing.T) {
	rep := DiffSpecs(mustSpec(t, exampleSpecV1), mustSpec(t, exampleSpecV2))
	if rep.Compatible {
		t.Error("v2 quebra o contrato de propósito")
	}
	// Quebras: método removido (DELETE), obrigatório novo (tenant),
	// virou obrigatório (busca), tipo alterado (limite), resposta removida (422).
	if rep.Breaking != 5 {
		t.Errorf("quebras = %d (%+v)", rep.Breaking, rep.Changes)
	}
	// Compatíveis: rota nova (/relatorios), opcional novo (ordenacao).
	if rep.NonBreaking != 2 {
		t.Errorf("compatíveis = %d (%+v)", rep.NonBreaking, rep.Changes)
	}
	kinds := map[string]bool{}
	for _, c := range rep.Changes {
		kinds[c.Kind] = true
	}
	for _, want := range []string{"metodo_removido", "parametro_obrigatorio_novo",
		"parametro_virou_obrigatorio", "tipo_alterado", "resposta_removida",
		"rota_nova", "parametro_opcional_novo"} {
		if !kinds[want] {
			t.Errorf("faltou tipo %s em %v", want, kinds)
		}
	}
}

func TestDiffIdentical(t *testing.T) {
	s := mustSpec(t, exampleSpecV1)
	rep := DiffSpecs(s, s)
	if !rep.Compatible || len(rep.Changes) != 0 {
		t.Errorf("idênticas: %+v", rep)
	}
}

func TestDiffRouteRemovedVsMethodRemoved(t *testing.T) {
	a := mustSpec(t, `{"paths":{"/a":{"get":{}},"/b":{"get":{},"post":{}}}}`)
	b := mustSpec(t, `{"paths":{"/b":{"get":{}}}}`)
	rep := DiffSpecs(a, b)
	kinds := map[string]int{}
	for _, c := range rep.Changes {
		kinds[c.Kind]++
	}
	if kinds["rota_removida"] != 1 || kinds["metodo_removido"] != 1 || rep.Breaking != 2 {
		t.Errorf("%+v", rep.Changes)
	}
}

func TestDiffCompatibleOnly(t *testing.T) {
	a := mustSpec(t, `{"paths":{"/a":{"get":{"parameters":[
		{"name":"q","in":"query","required":true,"schema":{"type":"string"}}]}}}}`)
	b := mustSpec(t, `{"paths":{"/a":{"get":{"parameters":[
		{"name":"q","in":"query","required":false,"schema":{"type":"string"}}],
		"responses":{"200":{}}}}}}`)
	rep := DiffSpecs(a, b)
	if !rep.Compatible || rep.NonBreaking != 2 {
		t.Errorf("%+v", rep.Changes)
	}
}

func TestDiffParamRemoved(t *testing.T) {
	a := mustSpec(t, `{"paths":{"/a":{"get":{"parameters":[{"name":"q","in":"query"}]}}}}`)
	b := mustSpec(t, `{"paths":{"/a":{"get":{}}}}`)
	rep := DiffSpecs(a, b)
	if len(rep.Changes) != 1 || rep.Changes[0].Kind != "parametro_removido" || rep.Changes[0].Breaking {
		t.Errorf("%+v", rep.Changes)
	}
}

func TestDiffBreakingFirst(t *testing.T) {
	rep := DiffSpecs(mustSpec(t, exampleSpecV1), mustSpec(t, exampleSpecV2))
	seenCompatible := false
	for _, c := range rep.Changes {
		if !c.Breaking {
			seenCompatible = true
		}
		if c.Breaking && seenCompatible {
			t.Error("quebras devem vir antes das compatíveis")
		}
	}
}

// --- HTTP ---

func doReq(t *testing.T, method, path, body string) (int, map[string]any) {
	t.Helper()
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, path, nil)
	} else {
		r = httptest.NewRequest(method, path, strings.NewReader(body))
	}
	w := httptest.NewRecorder()
	NewHandler().ServeHTTP(w, r)
	var decoded map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &decoded)
	return w.Code, decoded
}

func TestHTTPIndexAndHealth(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	NewHandler().ServeHTTP(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "ARA") ||
		!strings.Contains(w.Body.String(), "selado") {
		t.Errorf("index: %d", w.Code)
	}
	code, body := doReq(t, "GET", "/api/health", "")
	if code != 200 || body["ok"] != true {
		t.Errorf("health: %d %v", code, body)
	}
}

func TestHTTPExamples(t *testing.T) {
	code, body := doReq(t, "GET", "/api/exemplos", "")
	if code != 200 || body["spec_v1"] == "" || body["codigo"] == "" {
		t.Errorf("exemplos: %d", code)
	}
}

func TestHTTPScanAndDiff(t *testing.T) {
	payload, _ := json.Marshal(map[string]string{"spec": exampleSpecV1, "codigo": exampleCode})
	code, body := doReq(t, "POST", "/api/scan", string(payload))
	if code != 200 {
		t.Fatalf("scan HTTP %d: %v", code, body)
	}
	rep := body["relatorio"].(map[string]any)
	if rep["cobertura_percentual"].(float64) < 66 || rep["cobertura_percentual"].(float64) > 67 {
		t.Errorf("cobertura HTTP: %v", rep["cobertura_percentual"])
	}
	payload, _ = json.Marshal(map[string]string{"a": exampleSpecV1, "b": exampleSpecV2})
	code, body = doReq(t, "POST", "/api/diff", string(payload))
	if code != 200 || body["relatorio"].(map[string]any)["quebras"].(float64) != 5 {
		t.Errorf("diff HTTP: %d %v", code, body)
	}
}

func TestHTTPErrors(t *testing.T) {
	cases := []struct {
		method, path, body string
		want               int
	}{
		{"GET", "/nao-existe", "", 404},
		{"POST", "/api/health", "{}", 405},
		{"GET", "/api/scan", "", 405},
		{"DELETE", "/api/diff", "", 405},
		{"POST", "/api/scan", "{quebrado", 400},
		{"POST", "/api/scan", `{"codigo":"x"}`, 400},
		{"POST", "/api/scan", `{"spec":"{quebrado","codigo":""}`, 400},
		{"POST", "/api/diff", `{"a":"{}"}`, 400},
		{"POST", "/", "{}", 405},
	}
	for _, c := range cases {
		code, body := doReq(t, c.method, c.path, c.body)
		if code != c.want {
			t.Errorf("%s %s = %d, esperado %d", c.method, c.path, code, c.want)
		}
		if body["erro"] == nil {
			t.Errorf("%s %s sem campo erro", c.method, c.path)
		}
	}
}

// --- gráfico e demo ---

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(), ChartSVG()
	if a != b {
		t.Error("gráfico não determinístico")
	}
	for _, want := range []string{"<svg", "820", "460", "ARA 408", "66,7%"} {
		if !strings.Contains(a, want) {
			t.Errorf("gráfico sem %q", want)
		}
	}
}

func TestDemoNumbers(t *testing.T) {
	scan, diff := DemoNumbers()
	if len(scan.Matched) != 4 || diff.Breaking != 5 || diff.NonBreaking != 2 {
		t.Errorf("demo: scan=%+v diff=%+v", scan, diff)
	}
}

func TestRunExitCodes(t *testing.T) {
	if run([]string{"help"}) != 0 || run([]string{"--version"}) != 0 ||
		run([]string{"demo"}) != 0 || run([]string{"grafico"}) != 0 {
		t.Error("comandos bons deveriam sair 0")
	}
	if run(nil) != 2 || run([]string{"desconhecido"}) != 2 ||
		run([]string{"scan"}) != 2 || run([]string{"diff", "um"}) != 2 ||
		run([]string{"serve", "abc"}) != 2 {
		t.Error("erros de uso deveriam sair 2")
	}
}

func TestRunScanDiffFiles(t *testing.T) {
	dir := t.TempDir()
	code := filepath.Join(dir, "codigo")
	if err := os.MkdirAll(code, 0o755); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(code, "main.go"), `mux.HandleFunc("GET /saude", h)`)
	specPath := filepath.Join(dir, "spec.json")
	mustWrite(t, specPath, `{"info":{"title":"T","version":"1"},"paths":{"/saude":{"get":{}}}}`)
	if run([]string{"scan", code, specPath}) != 0 {
		t.Error("scan limpo deveria sair 0")
	}
	spec2 := filepath.Join(dir, "spec2.json")
	mustWrite(t, spec2, `{"info":{"title":"T","version":"2"},"paths":{"/outra":{"get":{}}}}`)
	if run([]string{"scan", code, spec2}) != 1 {
		t.Error("scan divergente deveria sair 1")
	}
	if run([]string{"diff", specPath, specPath}) != 0 {
		t.Error("diff idêntico deveria sair 0")
	}
	if run([]string{"diff", "--json", specPath, spec2}) != 1 {
		t.Error("diff com quebra deveria sair 1")
	}
	if run([]string{"scan", code, filepath.Join(dir, "nada.json")}) != 2 {
		t.Error("spec inexistente deveria sair 2")
	}
}
