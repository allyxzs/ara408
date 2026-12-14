package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const version = "1.0.0"

const usage = `ARA 408 — Contrato · Assinado, selado, conferido.
Contratos de API conferidos localmente: OpenAPI × rotas do código e
versão × versão (breaking changes). Go, só biblioteca padrão, sem rede.

Uso:
  bin/ara408 demo                       exemplo embutido (determinístico)
  bin/ara408 scan <pasta> <spec>        rotas do código × contrato
  bin/ara408 scan --json <pasta> <spec> o mesmo, em JSON
  bin/ara408 diff <specA> <specB>       breaking changes entre versões
  bin/ara408 diff --json <specA> <specB>
  bin/ara408 serve [porta]              web em 127.0.0.1:4080 (padrão)
  bin/ara408 grafico                    SVG do exemplo (stdout)
  bin/ara408 help                       esta ajuda
  bin/ara408 --version                  versão

Códigos de saída: 0 = confere/compatível · 1 = divergência ou quebra ·
2 = erro de uso ou de leitura. Spec: OpenAPI JSON ou subconjunto YAML
documentado no README.
`

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	if len(args) == 0 {
		fmt.Print(usage)
		return 2
	}
	switch args[0] {
	case "demo":
		return cmdDemo()
	case "scan":
		return cmdScan(args[1:])
	case "diff":
		return cmdDiff(args[1:])
	case "serve":
		port := 4080
		if len(args) > 1 {
			p, err := strconv.Atoi(args[1])
			if err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "porta inválida:", args[1])
				return 2
			}
			port = p
		}
		if err := Serve(port); err != nil {
			fmt.Fprintln(os.Stderr, "erro ao servir:", err)
			return 2
		}
		return 0
	case "grafico":
		fmt.Print(ChartSVG())
		return 0
	case "help", "--help", "-h":
		fmt.Print(usage)
		return 0
	case "--version", "version":
		fmt.Println("ara408", version)
		return 0
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], usage)
		return 2
	}
}

func pctBR(v float64) string {
	return strings.Replace(fmt.Sprintf("%.1f", v), ".", ",", 1)
}

func printScanReport(rep ScanReport) {
	fmt.Printf("Operações no contrato: %d · rotas no código: %d · coincidentes: %d (cobertura %s%%)\n",
		rep.SpecOps, rep.CodeRoutes, len(rep.Matched), pctBR(rep.CoveragePercent))
	if len(rep.Matched) > 0 {
		fmt.Println("\nCoincidentes:")
		for _, k := range rep.Matched {
			fmt.Println("  ✓", k)
		}
	}
	if len(rep.RoutesNoContract) > 0 {
		fmt.Println("\nRotas sem contrato (no código, fora da escritura):")
		for _, r := range rep.RoutesNoContract {
			fmt.Printf("  ! %s  (%s)\n", r.Key(), r.Source)
		}
	}
	if len(rep.ContractNoRoute) > 0 {
		fmt.Println("\nContrato sem rota (na escritura, fora do código):")
		for _, k := range rep.ContractNoRoute {
			fmt.Println("  !", k)
		}
	}
	if rep.Clean() {
		fmt.Println("\nVeredito: CONFERE — contrato e código dizem a mesma coisa.")
	} else {
		fmt.Println("\nVeredito: DIVERGÊNCIAS — lavre o aditamento ou corrija o código.")
	}
}

func printDiffReport(rep DiffReport) {
	if len(rep.Changes) == 0 {
		fmt.Println("Nenhuma mudança: as duas versões dizem a mesma coisa.")
	}
	for _, c := range rep.Changes {
		mark := "compatível"
		if c.Breaking {
			mark = "QUEBRA    "
		}
		fmt.Printf("  [%s] %s — %s\n", mark, c.Kind, c.Detail)
	}
	fmt.Printf("\nTotal: %d quebra(s), %d mudança(s) compatível(is).\n", rep.Breaking, rep.NonBreaking)
	if rep.Compatible {
		fmt.Println("Veredito: COMPATÍVEL — clientes antigos seguem atendidos.")
	} else {
		fmt.Println("Veredito: QUEBRA O CONTRATO — exige versão maior da API.")
	}
}

func cmdDemo() int {
	v1, _ := ParseSpec([]byte(exampleSpecV1))
	v2, _ := ParseSpec([]byte(exampleSpecV2))
	routes := ScanText(exampleCode, "exemplo")
	fmt.Println("ARA 408 — Contrato · Assinado, selado, conferido.")
	fmt.Printf("Exemplo embutido: %s v%s × código de exemplo; depois v%s → v%s.\n",
		v1.Title, v1.Version, v1.Version, v2.Version)
	fmt.Println("\n== Cláusula primeira: contrato × código ==")
	printScanReport(CompareSpecRoutes(v1, routes))
	fmt.Println("\n== Cláusula segunda: versão × versão ==")
	printDiffReport(DiffSpecs(v1, v2))
	return 0
}

func splitJSONFlag(args []string) (bool, []string) {
	var rest []string
	jsonOut := false
	for _, a := range args {
		if a == "--json" {
			jsonOut = true
		} else {
			rest = append(rest, a)
		}
	}
	return jsonOut, rest
}

func readSpecFile(path string) (*Spec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	spec, err := ParseSpec(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return spec, nil
}

func emitJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func cmdScan(args []string) int {
	jsonOut, rest := splitJSONFlag(args)
	if len(rest) != 2 {
		fmt.Fprintln(os.Stderr, "uso: bin/ara408 scan [--json] <pasta-do-codigo> <spec.json|spec.yaml>")
		return 2
	}
	spec, err := readSpecFile(rest[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		return 2
	}
	routes, files, err := ScanFolder(rest[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		return 2
	}
	rep := CompareSpecRoutes(spec, routes)
	if jsonOut {
		emitJSON(map[string]any{
			"contrato": spec.Title, "versao": spec.Version,
			"arquivos_lidos": files, "rotas": routes, "relatorio": rep,
		})
	} else {
		fmt.Printf("Contrato: %s v%s · pasta %s (%d arquivos de código lidos)\n\n",
			strings.TrimSpace(spec.Title), spec.Version, rest[0], files)
		printScanReport(rep)
	}
	if rep.Clean() {
		return 0
	}
	return 1
}

func cmdDiff(args []string) int {
	jsonOut, rest := splitJSONFlag(args)
	if len(rest) != 2 {
		fmt.Fprintln(os.Stderr, "uso: bin/ara408 diff [--json] <specA> <specB>")
		return 2
	}
	a, err := readSpecFile(rest[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		return 2
	}
	b, err := readSpecFile(rest[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		return 2
	}
	rep := DiffSpecs(a, b)
	if jsonOut {
		emitJSON(map[string]any{"relatorio": rep})
	} else {
		fmt.Printf("Aditamento: %s v%s → v%s\n\n", a.Title, a.Version, b.Version)
		printDiffReport(rep)
	}
	if rep.Compatible {
		return 0
	}
	return 1
}
