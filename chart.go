package main

import (
	"fmt"
	"math"
	"strings"
)

// DemoNumbers runs the embedded example end to end.
func DemoNumbers() (ScanReport, DiffReport) {
	v1, _ := ParseSpec([]byte(exampleSpecV1))
	v2, _ := ParseSpec([]byte(exampleSpecV2))
	routes := ScanText(exampleCode, "exemplo")
	return CompareSpecRoutes(v1, routes), DiffSpecs(v1, v2)
}

// sealPoints returns the serrated outline of the embossed gold seal.
func sealPoints(cx, cy, outer, inner float64, teeth int) string {
	pts := make([]string, 0, teeth*2)
	for i := 0; i < teeth*2; i++ {
		r := outer
		if i%2 == 1 {
			r = inner
		}
		a := math.Pi*float64(i)/float64(teeth) - math.Pi/2
		pts = append(pts, fmt.Sprintf("%.1f,%.1f", cx+r*math.Cos(a), cy+r*math.Sin(a)))
	}
	return strings.Join(pts, " ")
}

// ChartSVG renders the deterministic demo chart (assets/grafico.svg) as a
// miniature escritura: letterhead sheet on the notary's desk, numbered
// clauses, blue-ink values, signature line with rubric and the serrated
// gold embossed seal overlapping the frame.
func ChartSVG() string {
	scan, diff := DemoNumbers()
	type bar struct {
		label string
		value int
		color string
	}
	bars := []bar{
		{"Cláusula 1ª — coincidentes", len(scan.Matched), "#27543f"},
		{"Cláusula 2ª — rotas sem contrato", len(scan.RoutesNoContract), "#9a7414"},
		{"Cláusula 3ª — contrato sem rota", len(scan.ContractNoRoute), "#8c1d12"},
		{"Rescisões v1 → v2 (quebras)", diff.Breaking, "#8c1d12"},
		{"Aditamentos v1 → v2 (compatíveis)", diff.NonBreaking, "#27543f"},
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
		left  = 378 // onde começam os traços de tinta
		right = 648
		top   = 148
		rowH  = 42
		barH  = 22
	)
	s := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">
<defs><radialGradient id="ouro" cx="38%%" cy="32%%" r="78%%">
<stop offset="0%%" stop-color="#f6df9a"/><stop offset="45%%" stop-color="#dcb95e"/>
<stop offset="78%%" stop-color="#b98f2e"/><stop offset="100%%" stop-color="#8a6414"/>
</radialGradient></defs>
<rect width="%d" height="%d" fill="#38261a"/>
<rect x="30" y="14" width="760" height="432" fill="#faf4e3" stroke="#a98f5f"/>
<rect x="44" y="28" width="732" height="404" fill="none" stroke="#7a5c2e" stroke-width="2.4"/>
<rect x="50" y="34" width="720" height="392" fill="none" stroke="#b39b67" stroke-width="0.8"/>
<g transform="translate(382,38) scale(0.28)">
<path d="M100 8 L168 28 V92 C168 138 138 166 100 184 C62 166 32 138 32 92 V28 Z" fill="#6d1f16" stroke="#7a5c2e" stroke-width="5"/>
<g stroke="#f3e7c8" stroke-width="5" fill="none" stroke-linecap="round">
<path d="M100 42 V126"/><path d="M56 60 H144"/>
<path d="M56 60 L40 92 M56 60 L72 92 M144 60 L128 92 M144 60 L160 92"/>
<path d="M38 92 a18 9 0 0 0 36 0 M126 92 a18 9 0 0 0 36 0"/>
<path d="M78 140 H122 M100 126 V140"/></g></g>
<text x="410" y="110" text-anchor="middle" font-family="Georgia,serif" font-size="13" letter-spacing="4" fill="#6d1f16">CARTÓRIO DE CONTRATOS DE API</text>
<text x="410" y="136" text-anchor="middle" font-family="Georgia,serif" font-size="21" letter-spacing="2" fill="#26201a">ARA 408 — Contrato · escritura do exemplo</text>
`, w, h, w, h, w, h)
	for i, b := range bars {
		y := top + i*rowH
		bw := (right - left) * b.value / max
		if b.value > 0 && bw < 4 {
			bw = 4
		}
		s += fmt.Sprintf(`<text x="%d" y="%d" text-anchor="end" font-family="Georgia,serif" font-size="14.5" fill="#26201a">%s</text>
<line x1="366" y1="%d" x2="374" y2="%d" stroke="#a98f5f" stroke-width="2" stroke-dasharray="0.1 4" stroke-linecap="round"/>
<rect x="%d" y="%d" width="%d" height="%d" fill="%s" opacity="0.88"/>
<text x="%d" y="%d" font-family="Georgia,serif" font-size="17" font-style="italic" font-weight="bold" fill="#1d3fae">%d</text>
`, left-16, y+barH/2+5, b.label, y+barH/2+4, y+barH/2+4, left, y, bw, barH, b.color, left+bw+12, y+barH/2+6, b.value)
	}
	s += fmt.Sprintf(`<text x="84" y="372" font-family="Georgia,serif" font-size="13.5" fill="#443a2c">Cobertura lavrada: <tspan font-style="italic" font-weight="bold" fill="#1d3fae">%s%%</tspan> das operações do contrato têm rota no código.</text>
<path d="M96 404 C120 384 130 410 146 394 C160 381 168 407 186 394 C198 386 206 400 222 392" fill="none" stroke="#1d3fae" stroke-width="2.2" stroke-linecap="round"/>
<line x1="84" y1="412" x2="240" y2="412" stroke="#443a2c"/>
<text x="162" y="426" text-anchor="middle" font-family="Georgia,serif" font-size="10.5" letter-spacing="2" fill="#7a6a4d">O TABELIÃO</text>
<g transform="rotate(-8 706 378)">
<polygon points="%s" fill="url(#ouro)" stroke="#7c5a10" stroke-width="1.2"/>
<circle cx="706" cy="378" r="38" fill="none" stroke="#fff3cf" stroke-width="1.4" opacity="0.65"/>
<circle cx="706" cy="378" r="35" fill="none" stroke="#8a6414"/>
<circle cx="706" cy="378" r="21" fill="none" stroke="#8a6414" stroke-width="0.9"/>
<text x="706" y="376" text-anchor="middle" font-family="Georgia,serif" font-size="17" fill="#5f430a">408</text>
<text x="706" y="391" text-anchor="middle" font-family="Georgia,serif" font-size="7.5" letter-spacing="1.6" fill="#5f430a">SELADO</text>
</g>
</svg>
`, pctBR(scan.CoveragePercent), sealPoints(706, 378, 48, 44, 36))
	return s
}
