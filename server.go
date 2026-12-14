package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"erro": msg})
}

// NewHandler builds the whole web surface (also used by tests).
func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleIndex)
	mux.HandleFunc("/api/health", handleHealth)
	mux.HandleFunc("/api/exemplos", handleExamples)
	mux.HandleFunc("/api/scan", handleScan)
	mux.HandleFunc("/api/diff", handleDiff)
	return mux
}

func methodGuard(w http.ResponseWriter, r *http.Request, allowed string) bool {
	if r.Method != allowed {
		w.Header().Set("Allow", allowed)
		writeError(w, http.StatusMethodNotAllowed, "método "+r.Method+" não permitido aqui; use "+allowed)
		return false
	}
	return true
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		writeError(w, http.StatusNotFound, "página não encontrada: "+r.URL.Path)
		return
	}
	if !methodGuard(w, r, http.MethodGet) {
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = io.WriteString(w, indexHTML)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	if !methodGuard(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "servico": "ara408-contrato", "versao": version,
		"endereco": "127.0.0.1:4080",
	})
}

func handleExamples(w http.ResponseWriter, r *http.Request) {
	if !methodGuard(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"spec_v1": exampleSpecV1, "spec_v2": exampleSpecV2,
		"codigo": exampleCode, "spec_yaml": exampleSpecYAML,
	})
}

type scanRequest struct {
	Spec   string `json:"spec"`
	Codigo string `json:"codigo"`
}

func decodeBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil || len(body) == 0 {
		writeError(w, http.StatusBadRequest, "corpo JSON vazio ou ilegível")
		return false
	}
	if err := json.Unmarshal(body, dst); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
		return false
	}
	return true
}

func handleScan(w http.ResponseWriter, r *http.Request) {
	if !methodGuard(w, r, http.MethodPost) {
		return
	}
	var req scanRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if req.Spec == "" {
		writeError(w, http.StatusBadRequest, "campo \"spec\" é obrigatório")
		return
	}
	spec, err := ParseSpec([]byte(req.Spec))
	if err != nil {
		writeError(w, http.StatusBadRequest, "spec inválida: "+err.Error())
		return
	}
	routes := ScanText(req.Codigo, "codigo-colado")
	rep := CompareSpecRoutes(spec, routes)
	writeJSON(w, http.StatusOK, map[string]any{
		"contrato":  map[string]any{"titulo": spec.Title, "versao": spec.Version, "operacoes": spec.Operations},
		"rotas":     routes,
		"relatorio": rep,
	})
}

type diffRequest struct {
	A string `json:"a"`
	B string `json:"b"`
}

func handleDiff(w http.ResponseWriter, r *http.Request) {
	if !methodGuard(w, r, http.MethodPost) {
		return
	}
	var req diffRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if req.A == "" || req.B == "" {
		writeError(w, http.StatusBadRequest, "campos \"a\" e \"b\" são obrigatórios")
		return
	}
	a, err := ParseSpec([]byte(req.A))
	if err != nil {
		writeError(w, http.StatusBadRequest, "spec A inválida: "+err.Error())
		return
	}
	b, err := ParseSpec([]byte(req.B))
	if err != nil {
		writeError(w, http.StatusBadRequest, "spec B inválida: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"relatorio": DiffSpecs(a, b)})
}

// Serve runs the local-only web UI.
func Serve(port int) error {
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	fmt.Printf("ARA 408 Contrato — cartório aberto em http://%s (só nesta máquina; Ctrl+C encerra)\n", addr)
	return http.ListenAndServe(addr, NewHandler())
}
