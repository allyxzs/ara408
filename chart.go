package main

import "fmt"

// DemoNumbers runs the embedded example end to end.
func DemoNumbers() (ScanReport, DiffReport) {
	v1, _ := ParseSpec([]byte(exampleSpecV1))
	v2, _ := ParseSpec([]byte(exampleSpecV2))
	routes := ScanText(exampleCode, "exemplo")
	return CompareSpecRoutes(v1, routes), DiffSpecs(v1, v2)
}

// ChartSVG renders the deterministic demo chart (assets/grafico.svg).
func ChartSVG() string {
	scan, diff := DemoNumbers()
	type bar struct {
		label string
		value int
		color string
	}
	bars := []bar{
		{"coincidentes (spec × código)", len(scan.Matched), "#2e6b4f"},
		{"rotas sem contrato", len(scan.RoutesNoContract), "#b8860b"},
		{"contrato sem rota", len(scan.ContractNoRoute), "#8a3324"},
		{"quebras v1 → v2", diff.Breaking, "#8a3324"},
		{"mudanças compatíveis v1 → v2", diff.NonBreaking, "#2e6b4f"},
	}
	max := 1
	for _, b := range bars {
		if b.value > max {
			max = b.value
		}
	}
	const (
		w     = 820
		h     = 460
		left  = 300
		right = 760
		top   = 92
		rowH  = 62
		barH  = 34
	)
	s := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">
<rect width="%d" height="%d" fill="#f7f1e3"/>
<rect x="14" y="14" width="%d" height="%d" fill="none" stroke="#8a3324" stroke-width="2"/>
<rect x="20" y="20" width="%d" height="%d" fill="none" stroke="#8a3324" stroke-width="0.7"/>
<text x="410" y="52" text-anchor="middle" font-family="Georgia,serif" font-size="24" fill="#2b2118">ARA 408 — Contrato</text>
<text x="410" y="76" text-anchor="middle" font-family="Georgia,serif" font-size="13" font-style="italic" fill="#6b5a44">exemplo embutido: API da Loja v1 × código e v1 → v2</text>
`, w, h, w, h, w, h, w-28, h-28, w-40, h-40)
	for i, b := range bars {
		y := top + i*rowH
		bw := (right - left) * b.value / max
		if b.value > 0 && bw < 4 {
			bw = 4
		}
		s += fmt.Sprintf(`<text x="%d" y="%d" text-anchor="end" font-family="Georgia,serif" font-size="14" fill="#2b2118">%s</text>
<rect x="%d" y="%d" width="%d" height="%d" fill="%s"/>
<text x="%d" y="%d" font-family="Georgia,serif" font-size="16" font-weight="bold" fill="#2b2118">%d</text>
`, left-12, y+barH/2+5, b.label, left, y, bw, barH, b.color, left+bw+10, y+barH/2+6, b.value)
	}
	s += fmt.Sprintf(`<text x="410" y="%d" text-anchor="middle" font-family="Georgia,serif" font-size="12" fill="#6b5a44">cobertura do exemplo: %s%% das operações do contrato têm rota no código</text>
</svg>
`, h-34, pctBR(scan.CoveragePercent))
	return s
}
