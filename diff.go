package main

import (
	"fmt"
	"sort"
)

// Change is one difference between two spec versions.
type Change struct {
	Kind     string `json:"tipo"`
	Breaking bool   `json:"quebra_contrato"`
	Detail   string `json:"detalhe"`
}

// DiffReport is spec A × spec B.
type DiffReport struct {
	Changes     []Change `json:"mudancas"`
	Breaking    int      `json:"quebras"`
	NonBreaking int      `json:"compativeis"`
	Compatible  bool     `json:"compativel"`
}

// DiffSpecs compares two specs and classifies each change.
//
// Breaking: rota removida, método removido, parâmetro obrigatório novo,
// parâmetro que virou obrigatório, tipo de parâmetro alterado,
// código de resposta removido.
// Compatible: rota/método novo, parâmetro opcional novo, parâmetro
// removido, parâmetro que deixou de ser obrigatório, resposta nova.
func DiffSpecs(a, b *Spec) DiffReport {
	var changes []Change
	add := func(kind string, breaking bool, format string, args ...any) {
		changes = append(changes, Change{Kind: kind, Breaking: breaking, Detail: fmt.Sprintf(format, args...)})
	}
	aOps := a.OperationMap()
	bOps := b.OperationMap()
	aPaths := map[string]bool{}
	bPaths := map[string]bool{}
	for _, p := range a.Paths() {
		aPaths[p] = true
	}
	for _, p := range b.Paths() {
		bPaths[p] = true
	}

	// Removed paths / methods.
	for _, op := range a.Operations {
		if _, ok := bOps[op.Key()]; ok {
			continue
		}
		if !bPaths[op.Path] {
			add("rota_removida", true, "%s sumiu do contrato", op.Key())
		} else {
			add("metodo_removido", true, "%s foi removido (a rota continua com outros métodos)", op.Key())
		}
	}
	// Added paths / methods.
	for _, op := range b.Operations {
		if _, ok := aOps[op.Key()]; ok {
			continue
		}
		if !aPaths[op.Path] {
			add("rota_nova", false, "%s entrou no contrato", op.Key())
		} else {
			add("metodo_novo", false, "%s foi adicionado a uma rota existente", op.Key())
		}
	}
	// Parameter and response changes on surviving operations.
	for _, opA := range a.Operations {
		opB, ok := bOps[opA.Key()]
		if !ok {
			continue
		}
		paramsA := map[string]Parameter{}
		for _, p := range opA.Parameters {
			paramsA[p.In+"/"+p.Name] = p
		}
		paramsB := map[string]Parameter{}
		for _, p := range opB.Parameters {
			paramsB[p.In+"/"+p.Name] = p
		}
		for key, pB := range paramsB {
			pA, existed := paramsA[key]
			if !existed {
				if pB.Required {
					add("parametro_obrigatorio_novo", true,
						"%s: parâmetro obrigatório novo %q (%s) — clientes antigos não o enviam", opA.Key(), pB.Name, pB.In)
				} else {
					add("parametro_opcional_novo", false,
						"%s: parâmetro opcional novo %q (%s)", opA.Key(), pB.Name, pB.In)
				}
				continue
			}
			if !pA.Required && pB.Required {
				add("parametro_virou_obrigatorio", true,
					"%s: parâmetro %q (%s) era opcional e virou obrigatório", opA.Key(), pB.Name, pB.In)
			}
			if pA.Required && !pB.Required {
				add("parametro_deixou_de_ser_obrigatorio", false,
					"%s: parâmetro %q (%s) deixou de ser obrigatório", opA.Key(), pB.Name, pB.In)
			}
			if pA.Type != "" && pB.Type != "" && pA.Type != pB.Type {
				add("tipo_alterado", true,
					"%s: parâmetro %q (%s) mudou de tipo %s → %s", opA.Key(), pB.Name, pB.In, pA.Type, pB.Type)
			}
		}
		for key, pA := range paramsA {
			if _, ok := paramsB[key]; !ok {
				add("parametro_removido", false,
					"%s: parâmetro %q (%s) foi removido", opA.Key(), pA.Name, pA.In)
			}
		}
		respB := map[string]bool{}
		for _, c := range opB.Responses {
			respB[c] = true
		}
		for _, c := range opA.Responses {
			if !respB[c] {
				add("resposta_removida", true, "%s: resposta %s foi removida", opA.Key(), c)
			}
		}
		respA := map[string]bool{}
		for _, c := range opA.Responses {
			respA[c] = true
		}
		for _, c := range opB.Responses {
			if !respA[c] {
				add("resposta_nova", false, "%s: resposta %s foi adicionada", opA.Key(), c)
			}
		}
	}

	// Breaking first, then kind, then detail — fully deterministic.
	sort.Slice(changes, func(i, j int) bool {
		if changes[i].Breaking != changes[j].Breaking {
			return changes[i].Breaking
		}
		if changes[i].Kind != changes[j].Kind {
			return changes[i].Kind < changes[j].Kind
		}
		return changes[i].Detail < changes[j].Detail
	})
	rep := DiffReport{Changes: changes}
	if rep.Changes == nil {
		rep.Changes = []Change{}
	}
	for _, c := range changes {
		if c.Breaking {
			rep.Breaking++
		} else {
			rep.NonBreaking++
		}
	}
	rep.Compatible = rep.Breaking == 0
	return rep
}
