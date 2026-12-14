package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Parameter is one OpenAPI parameter (query, path, header or cookie).
type Parameter struct {
	Name     string `json:"nome"`
	In       string `json:"em"`
	Required bool   `json:"obrigatorio"`
	Type     string `json:"tipo,omitempty"`
}

// Operation is one method+path pair declared in a spec.
type Operation struct {
	Method     string      `json:"metodo"`
	Path       string      `json:"caminho"`
	Parameters []Parameter `json:"parametros,omitempty"`
	Responses  []string    `json:"respostas,omitempty"`
	Summary    string      `json:"resumo,omitempty"`
}

// Key is the canonical identity of an operation.
func (o Operation) Key() string { return o.Method + " " + o.Path }

// Spec is a parsed OpenAPI document reduced to what the contract checks need.
type Spec struct {
	Title      string      `json:"titulo,omitempty"`
	Version    string      `json:"versao,omitempty"`
	Operations []Operation `json:"operacoes"`
}

var httpMethods = map[string]bool{
	"GET": true, "POST": true, "PUT": true, "PATCH": true,
	"DELETE": true, "HEAD": true, "OPTIONS": true, "TRACE": true,
}

var (
	reColonParam = regexp.MustCompile(`:([A-Za-z_][A-Za-z0-9_]*)`)
	reAngleParam = regexp.MustCompile(`<([A-Za-z_][A-Za-z0-9_]*)>`)
	reSlashDup   = regexp.MustCompile(`/+`)
)

// NormalizePath canonicalises a route path: leading slash, no trailing
// slash (except root), :id and <id> become {id}, duplicate slashes folded.
func NormalizePath(p string) string {
	p = strings.TrimSpace(p)
	if i := strings.IndexAny(p, "?#"); i >= 0 {
		p = p[:i]
	}
	if p == "" {
		return "/"
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	p = reColonParam.ReplaceAllString(p, "{$1}")
	p = reAngleParam.ReplaceAllString(p, "{$1}")
	p = reSlashDup.ReplaceAllString(p, "/")
	if len(p) > 1 {
		p = strings.TrimSuffix(p, "/")
	}
	return p
}

// JoinPaths joins a class/router prefix with a sub-path.
func JoinPaths(prefix, p string) string {
	if prefix == "" || prefix == "/" {
		return NormalizePath(p)
	}
	return NormalizePath(strings.TrimSuffix(prefix, "/") + "/" + strings.TrimPrefix(p, "/"))
}

func sortOperations(ops []Operation) {
	sort.Slice(ops, func(i, j int) bool {
		if ops[i].Path != ops[j].Path {
			return ops[i].Path < ops[j].Path
		}
		return ops[i].Method < ops[j].Method
	})
	for i := range ops {
		sort.Slice(ops[i].Parameters, func(a, b int) bool {
			if ops[i].Parameters[a].In != ops[i].Parameters[b].In {
				return ops[i].Parameters[a].In < ops[i].Parameters[b].In
			}
			return ops[i].Parameters[a].Name < ops[i].Parameters[b].Name
		})
		sort.Strings(ops[i].Responses)
	}
}

// ParseSpec auto-detects JSON vs the documented YAML subset.
func ParseSpec(data []byte) (*Spec, error) {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return nil, fmt.Errorf("spec vazia")
	}
	if strings.HasPrefix(trimmed, "{") {
		return ParseSpecJSON(data)
	}
	return ParseSpecYAML(string(data))
}

// --- JSON ---

type jsonParam struct {
	Name     string `json:"name"`
	In       string `json:"in"`
	Required bool   `json:"required"`
	Schema   *struct {
		Type string `json:"type"`
	} `json:"schema"`
}

type jsonOperation struct {
	Summary    string                     `json:"summary"`
	Parameters []jsonParam                `json:"parameters"`
	Responses  map[string]json.RawMessage `json:"responses"`
}

type jsonSpec struct {
	Info struct {
		Title   string `json:"title"`
		Version string `json:"version"`
	} `json:"info"`
	Paths map[string]map[string]json.RawMessage `json:"paths"`
}

// ParseSpecJSON parses an OpenAPI 3 / Swagger 2 JSON document.
func ParseSpecJSON(data []byte) (*Spec, error) {
	var raw jsonSpec
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("JSON inválido: %w", err)
	}
	if raw.Paths == nil {
		return nil, fmt.Errorf("spec sem objeto \"paths\"")
	}
	spec := &Spec{Title: raw.Info.Title, Version: raw.Info.Version}
	for path, item := range raw.Paths {
		// Path-level parameters apply to every operation under the path.
		var shared []Parameter
		if rawParams, ok := item["parameters"]; ok {
			var ps []jsonParam
			if err := json.Unmarshal(rawParams, &ps); err == nil {
				shared = convertParams(ps)
			}
		}
		for key, rawOp := range item {
			method := strings.ToUpper(key)
			if !httpMethods[method] {
				continue
			}
			var op jsonOperation
			if err := json.Unmarshal(rawOp, &op); err != nil {
				return nil, fmt.Errorf("operação %s %s inválida: %w", method, path, err)
			}
			merged := mergeParams(shared, convertParams(op.Parameters))
			responses := make([]string, 0, len(op.Responses))
			for code := range op.Responses {
				responses = append(responses, code)
			}
			spec.Operations = append(spec.Operations, Operation{
				Method: method, Path: NormalizePath(path),
				Parameters: merged, Responses: responses, Summary: op.Summary,
			})
		}
	}
	if len(spec.Operations) == 0 {
		return nil, fmt.Errorf("spec sem nenhuma operação (paths vazio ou sem métodos HTTP)")
	}
	sortOperations(spec.Operations)
	return spec, nil
}

func convertParams(ps []jsonParam) []Parameter {
	out := make([]Parameter, 0, len(ps))
	for _, p := range ps {
		if p.Name == "" {
			continue
		}
		in := p.In
		if in == "" {
			in = "query"
		}
		typ := ""
		if p.Schema != nil {
			typ = p.Schema.Type
		}
		// Path parameters are always required in OpenAPI.
		required := p.Required || in == "path"
		out = append(out, Parameter{Name: p.Name, In: in, Required: required, Type: typ})
	}
	return out
}

func mergeParams(shared, own []Parameter) []Parameter {
	seen := map[string]bool{}
	var out []Parameter
	for _, p := range own {
		seen[p.In+"/"+p.Name] = true
		out = append(out, p)
	}
	for _, p := range shared {
		if !seen[p.In+"/"+p.Name] {
			out = append(out, p)
		}
	}
	return out
}

// --- YAML subset ---
//
// Documented subset (2-space indentation, no anchors/flow maps except
// simple scalars):
//
//	info:
//	  title: Minha API
//	  version: 1.0.0
//	paths:
//	  /usuarios:
//	    get:
//	      summary: Lista
//	      parameters:
//	        - name: limite
//	          in: query
//	          required: false
//	          schema:
//	            type: integer
//	      responses:
//	        '200':
//	          description: ok
//
// Anything outside this shape is ignored or reported as an empty spec;
// full YAML belongs in JSON (convert with any OpenAPI tool first).

func yamlScalar(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, " #"); i >= 0 && !strings.HasPrefix(s, "'") && !strings.HasPrefix(s, "\"") {
		s = strings.TrimSpace(s[:i])
	}
	s = strings.Trim(s, "'\"")
	return s
}

func indentOf(line string) int {
	n := 0
	for n < len(line) && line[n] == ' ' {
		n++
	}
	return n
}

// ParseSpecYAML parses the documented YAML subset described above.
func ParseSpecYAML(text string) (*Spec, error) {
	spec := &Spec{}
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	section := ""      // "info" | "paths" | ""
	var cur *Operation // operation being filled
	inParams := false
	inResponses := false
	inSchema := false
	var curParam *Parameter

	flushParam := func() {
		if cur != nil && curParam != nil && curParam.Name != "" {
			if curParam.In == "" {
				curParam.In = "query"
			}
			if curParam.In == "path" {
				curParam.Required = true
			}
			cur.Parameters = append(cur.Parameters, *curParam)
		}
		curParam = nil
	}
	flushOp := func() {
		flushParam()
		if cur != nil {
			spec.Operations = append(spec.Operations, *cur)
		}
		cur = nil
		inParams, inResponses, inSchema = false, false, false
	}

	for _, raw := range lines {
		if strings.TrimSpace(raw) == "" || strings.HasPrefix(strings.TrimSpace(raw), "#") {
			continue
		}
		ind := indentOf(raw)
		content := strings.TrimSpace(raw)

		if ind == 0 {
			flushOp()
			key := strings.TrimSuffix(content, ":")
			switch key {
			case "info":
				section = "info"
			case "paths":
				section = "paths"
			default:
				section = ""
			}
			continue
		}
		if section == "info" && ind == 2 {
			if k, v, ok := strings.Cut(content, ":"); ok {
				switch strings.TrimSpace(k) {
				case "title":
					spec.Title = yamlScalar(v)
				case "version":
					spec.Version = yamlScalar(v)
				}
			}
			continue
		}
		if section != "paths" {
			continue
		}
		switch {
		case ind == 2 && strings.HasSuffix(content, ":"):
			// New path; remember it on a pending operation template.
			flushOp()
			path := yamlScalar(strings.TrimSuffix(content, ":"))
			cur = &Operation{Path: NormalizePath(path)} // method filled next
		case ind == 4 && strings.HasSuffix(content, ":") && cur != nil:
			method := strings.ToUpper(strings.TrimSuffix(content, ":"))
			if httpMethods[method] {
				if cur.Method != "" {
					path := cur.Path
					flushOp()
					cur = &Operation{Path: path}
				}
				cur.Method = method
				inParams, inResponses, inSchema = false, false, false
			}
		case cur == nil || cur.Method == "":
			continue
		case ind == 6:
			flushParam()
			inSchema = false
			switch {
			case content == "parameters:":
				inParams, inResponses = true, false
			case content == "responses:":
				inResponses, inParams = true, false
			case strings.HasPrefix(content, "summary:"):
				cur.Summary = yamlScalar(strings.TrimPrefix(content, "summary:"))
				inParams, inResponses = false, false
			default:
				inParams, inResponses = false, false
			}
		case inParams && strings.HasPrefix(content, "- "):
			flushParam()
			inSchema = false
			curParam = &Parameter{}
			applyYAMLParamField(curParam, strings.TrimPrefix(content, "- "))
		case inParams && curParam != nil && content == "schema:":
			inSchema = true
		case inParams && curParam != nil && inSchema && strings.HasPrefix(content, "type:"):
			curParam.Type = yamlScalar(strings.TrimPrefix(content, "type:"))
		case inParams && curParam != nil:
			applyYAMLParamField(curParam, content)
		case inResponses && ind == 8 && strings.HasSuffix(content, ":"):
			code := yamlScalar(strings.TrimSuffix(content, ":"))
			if _, err := strconv.Atoi(code); err == nil {
				cur.Responses = append(cur.Responses, code)
			}
		}
	}
	flushOp()
	// Drop path templates that never got a method.
	ops := spec.Operations[:0]
	for _, op := range spec.Operations {
		if op.Method != "" {
			ops = append(ops, op)
		}
	}
	spec.Operations = ops
	if len(spec.Operations) == 0 {
		return nil, fmt.Errorf("spec YAML sem operações no subconjunto suportado (paths/métodos com indentação de 2 espaços)")
	}
	sortOperations(spec.Operations)
	return spec, nil
}

func applyYAMLParamField(p *Parameter, field string) {
	k, v, ok := strings.Cut(field, ":")
	if !ok {
		return
	}
	switch strings.TrimSpace(k) {
	case "name":
		p.Name = yamlScalar(v)
	case "in":
		p.In = yamlScalar(v)
	case "required":
		p.Required = yamlScalar(v) == "true"
	case "type": // tolerate inline type outside schema:
		p.Type = yamlScalar(v)
	}
}

// OperationMap indexes operations by "METHOD /path".
func (s *Spec) OperationMap() map[string]Operation {
	m := make(map[string]Operation, len(s.Operations))
	for _, op := range s.Operations {
		m[op.Key()] = op
	}
	return m
}

// Paths returns the sorted distinct paths in the spec.
func (s *Spec) Paths() []string {
	seen := map[string]bool{}
	var out []string
	for _, op := range s.Operations {
		if !seen[op.Path] {
			seen[op.Path] = true
			out = append(out, op.Path)
		}
	}
	sort.Strings(out)
	return out
}
