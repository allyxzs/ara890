package main

import (
	"fmt"
	"strings"
)

// RelatorioDemo é a demonstração determinística e offline: planeja os
// dez tsurus fictícios do projeto demo e resume o catálogo.
func RelatorioDemo() string {
	plano, err := Planejar(ProjetoDemo())
	if err != nil {
		return "erro na demo: " + err.Error() + "\n"
	}
	var b strings.Builder
	b.WriteString("ARA 890 · Origami & Papercraft — demo determinística\n")
	b.WriteString(RelatorioPlano(plano))
	b.WriteString("Catálogo da mesa:\n")
	for _, m := range Modelos() {
		tempo, _ := TempoMinutos(m, "intermediario")
		fmt.Fprintf(&b, "  %-10s %-16s dificuldade %d · %d dobras · ~%.0f min na mão intermediária\n",
			m.ID, m.Nome, m.Dificuldade, len(m.Passos), tempo)
	}
	return b.String()
}

func RelatorioPlano(p Plano) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s — papel de %.0f cm, mão %s, %d peça(s)\n",
		p.Nome, p.PapelCm, p.Experiencia, p.Quantidade)
	fmt.Fprintf(&b, "Dificuldade %d de 5 · %d dobras por peça · peça pronta com ~%.1f cm\n",
		p.Dificuldade, p.Dobras, p.TamanhoFinalCm)
	fmt.Fprintf(&b, "Tempo: ~%.1f min por peça · ~%.1f min no total · papel: %.0f cm²\n",
		p.TempoPorPecaMin, p.TempoTotalMin, p.AreaPapelCm2)
	for _, aviso := range p.Avisos {
		fmt.Fprintf(&b, "Aviso: %s\n", aviso)
	}
	b.WriteString("Passos:\n")
	for i, passo := range p.Passos {
		fmt.Fprintf(&b, "  %d. %s — %s\n", i+1, passo.Titulo, passo.Instrucao)
	}
	return b.String()
}
