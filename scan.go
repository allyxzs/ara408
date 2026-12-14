package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Route is one route found in source code (Method may be "" = any method,
// e.g. a bare http.HandleFunc without a method prefix).
type Route struct {
	Method string `json:"metodo"`
	Path   string `json:"caminho"`
	Source string `json:"fonte,omitempty"` // arquivo:linha
}

// Key is the canonical identity; unknown method shows as *.
func (r Route) Key() string {
	m := r.Method
	if m == "" {
		m = "*"
	}
	return m + " " + r.Path
}

var codeExtensions = map[string]bool{
	".go": true, ".js": true, ".mjs": true, ".cjs": true, ".ts": true,
	".tsx": true, ".jsx": true, ".py": true, ".java": true, ".kt": true,
	".rb": true, ".php": true, ".cs": true, ".rs": true, ".ex": true,
	".exs": true, ".scala": true, ".swift": true,
}

var skipDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, "dist": true,
	"build": true, "target": true, "__pycache__": true, ".venv": true,
	"venv": true, ".idea": true, ".next": true, "coverage": true,
}

// Route patterns. Each captures (method?, path) in some order; the table
// below says which group is which. Heuristic by design: it reads text,
// it does not compile the target project.
type routePattern struct {
	re          *regexp.Regexp
	methodGroup int // 0 = no method captured
	pathGroup   int
	fixedMethod string
}

var routePatterns = []routePattern{
	// Go 1.22 mux: mux.HandleFunc("GET /usuarios/{id}", h)
	{regexp.MustCompile(`HandleFunc\(\s*["` + "`" + `](GET|POST|PUT|PATCH|DELETE|HEAD|OPTIONS)\s+([^"` + "`" + `\s]+)["` + "`" + `]`), 1, 2, ""},
	// Go classic: http.HandleFunc("/saude", h) / mux.Handle("/x", h)
	{regexp.MustCompile(`\bHandle(?:Func)?\(\s*["` + "`" + `](/[^"` + "`" + `\s]*)["` + "`" + `]`), 0, 1, ""},
	// Gin/Echo/Chi style: r.GET("/x", h), router.Post("/x", h)
	{regexp.MustCompile(`\.(GET|POST|PUT|PATCH|DELETE|HEAD|OPTIONS|Get|Post|Put|Patch|Delete|Head|Options)\(\s*["` + "`" + `](/[^"` + "`" + `\s]*)["` + "`" + `]`), 1, 2, ""},
	// Express/Fastify/Koa: app.get('/x'), router.post("/x"), server.delete('/x')
	{regexp.MustCompile(`\b(?:app|router|server|fastify|api|routes?)\.(get|post|put|patch|delete|head|options)\(\s*['"` + "`" + `](/[^'"` + "`" + `\s]*)['"` + "`" + `]`), 1, 2, ""},
	// Flask/FastAPI decorators: @app.get('/x'), @router.post("/x")
	{regexp.MustCompile(`@\w+\.(get|post|put|patch|delete|head|options)\(\s*['"](/[^'"\s]*)['"]`), 1, 2, ""},
	// Spring: @GetMapping("/x"), @PostMapping(value = "/x")
	{regexp.MustCompile(`@(Get|Post|Put|Patch|Delete)Mapping\(\s*(?:value\s*=\s*)?"(/[^"\s]*)"`), 1, 2, ""},
	// Spring generic: @RequestMapping(value="/x", method=RequestMethod.GET)
	{regexp.MustCompile(`@RequestMapping\([^)]*?"(/[^"\s]*)"[^)]*?RequestMethod\.(GET|POST|PUT|PATCH|DELETE)`), 2, 1, ""},
	// Rails routes.rb / Sinatra: get '/x', post "/x"
	{regexp.MustCompile(`^\s*(get|post|put|patch|delete)\s+['"](/[^'"\s]*)['"]`), 1, 2, ""},
	// Laravel: Route::get('/x', ...), Route::post("/x", ...)
	{regexp.MustCompile(`Route::(get|post|put|patch|delete|options)\(\s*['"](/[^'"\s]*)['"]`), 1, 2, ""},
	// ASP.NET: [HttpGet("/x")], [HttpPost("x")]
	{regexp.MustCompile(`\[Http(Get|Post|Put|Patch|Delete)\(\s*"/?([^"\s]*)"`), 1, 2, ""},
}

var (
	// Flask classic: @app.route('/x', methods=['GET', 'POST'])
	reFlaskRoute  = regexp.MustCompile(`@\w+\.route\(\s*['"](/[^'"\s]*)['"]([^)]*)\)`)
	reFlaskMethod = regexp.MustCompile(`['"](GET|POST|PUT|PATCH|DELETE|HEAD|OPTIONS)['"]`)
	// Spring class prefix: @RequestMapping("/api") with no method=
	reSpringPrefix = regexp.MustCompile(`@RequestMapping\(\s*(?:value\s*=\s*)?"(/[^"\s]*)"\s*\)`)
	// Django urls.py: path('usuarios/', view) — method unknown
	reDjangoPath = regexp.MustCompile(`\bpath\(\s*['"]([^'"\s]*)['"]`)
)

// ScanText extracts routes from one source text. source labels file:line.
func ScanText(text, source string) []Route {
	var routes []Route
	prefix := ""
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		loc := fmt.Sprintf("%s:%d", source, i+1)
		if m := reSpringPrefix.FindStringSubmatch(line); m != nil {
			prefix = m[1]
			continue
		}
		if m := reFlaskRoute.FindStringSubmatch(line); m != nil {
			methods := reFlaskMethod.FindAllStringSubmatch(m[2], -1)
			if len(methods) == 0 {
				routes = append(routes, Route{Method: "GET", Path: NormalizePath(m[1]), Source: loc})
			}
			for _, mm := range methods {
				routes = append(routes, Route{Method: mm[1], Path: NormalizePath(m[1]), Source: loc})
			}
			continue
		}
		matched := false
		for _, p := range routePatterns {
			for _, m := range p.re.FindAllStringSubmatch(line, -1) {
				method := p.fixedMethod
				if p.methodGroup > 0 {
					method = strings.ToUpper(m[p.methodGroup])
				}
				path := m[p.pathGroup]
				if prefix != "" && strings.Contains(line, "Mapping") {
					path = JoinPaths(prefix, path)
				} else {
					path = NormalizePath(path)
				}
				routes = append(routes, Route{Method: method, Path: path, Source: loc})
				matched = true
			}
			if matched {
				break // one pattern family per line avoids double-counting
			}
		}
		if !matched && strings.HasSuffix(source, ".py") {
			if m := reDjangoPath.FindStringSubmatch(line); m != nil && m[1] != "" {
				routes = append(routes, Route{Method: "", Path: NormalizePath(m[1]), Source: loc})
			}
		}
	}
	return dedupeRoutes(routes)
}

func dedupeRoutes(routes []Route) []Route {
	seen := map[string]bool{}
	var out []Route
	for _, r := range routes {
		k := r.Key() + "|" + r.Source
		// Same route registered twice keeps the first source only when
		// the source is identical; distinct registrations stay visible
		// in scan output but collapse in comparisons by Key.
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		if out[i].Method != out[j].Method {
			return out[i].Method < out[j].Method
		}
		return out[i].Source < out[j].Source
	})
	return out
}

// ScanFolder walks a folder (skipping vendored/generated dirs, files
// over 1 MiB and unknown extensions) and extracts every route.
func ScanFolder(root string) ([]Route, int, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, 0, err
	}
	if !info.IsDir() {
		return nil, 0, fmt.Errorf("%s não é uma pasta", root)
	}
	var routes []Route
	files := 0
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // unreadable entries are skipped, not fatal
		}
		if d.IsDir() {
			if path != root && skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if !codeExtensions[strings.ToLower(filepath.Ext(d.Name()))] {
			return nil
		}
		fi, err := d.Info()
		if err != nil || fi.Size() > 1<<20 {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			rel = path
		}
		files++
		routes = append(routes, ScanText(string(data), rel)...)
		return nil
	})
	if err != nil {
		return nil, files, err
	}
	return dedupeRoutes(routes), files, nil
}

// ScanReport is spec × code.
type ScanReport struct {
	SpecOps          int      `json:"operacoes_no_contrato"`
	CodeRoutes       int      `json:"rotas_no_codigo"`
	Matched          []string `json:"coincidentes"`
	RoutesNoContract []Route  `json:"rotas_sem_contrato"`
	ContractNoRoute  []string `json:"contrato_sem_rota"`
	CoveragePercent  float64  `json:"cobertura_percentual"`
}

// CompareSpecRoutes checks every spec operation against found routes.
// A route with unknown method matches any method on the same path.
func CompareSpecRoutes(spec *Spec, routes []Route) ScanReport {
	byKey := map[string]bool{}
	byPath := map[string]bool{}
	uniqueRoutes := map[string]Route{}
	for _, r := range routes {
		byKey[r.Key()] = true
		if r.Method == "" {
			byPath[r.Path] = true
		}
		if _, ok := uniqueRoutes[r.Key()]; !ok {
			uniqueRoutes[r.Key()] = r
		}
	}
	rep := ScanReport{SpecOps: len(spec.Operations), CodeRoutes: len(uniqueRoutes)}
	specKeys := map[string]bool{}
	specPaths := map[string]bool{}
	for _, op := range spec.Operations {
		specKeys[op.Key()] = true
		specPaths[op.Path] = true
		if byKey[op.Key()] || byPath[op.Path] {
			rep.Matched = append(rep.Matched, op.Key())
		} else {
			rep.ContractNoRoute = append(rep.ContractNoRoute, op.Key())
		}
	}
	for key, r := range uniqueRoutes {
		if r.Method == "" {
			if !specPaths[r.Path] {
				rep.RoutesNoContract = append(rep.RoutesNoContract, r)
			}
			continue
		}
		if !specKeys[key] {
			rep.RoutesNoContract = append(rep.RoutesNoContract, r)
		}
	}
	sort.Strings(rep.Matched)
	sort.Strings(rep.ContractNoRoute)
	rep.RoutesNoContract = dedupeRoutes(rep.RoutesNoContract)
	if rep.Matched == nil {
		rep.Matched = []string{}
	}
	if rep.ContractNoRoute == nil {
		rep.ContractNoRoute = []string{}
	}
	if rep.RoutesNoContract == nil {
		rep.RoutesNoContract = []Route{}
	}
	if rep.SpecOps > 0 {
		rep.CoveragePercent = float64(len(rep.Matched)) * 100 / float64(rep.SpecOps)
	}
	return rep
}

// Clean reports whether spec and code agree completely.
func (r ScanReport) Clean() bool {
	return len(r.RoutesNoContract) == 0 && len(r.ContractNoRoute) == 0
}
