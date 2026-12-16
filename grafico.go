package main

import (
	"fmt"
	"strings"
)

// GraficoSVG: tempo estimado por modelo na mão iniciante (papel de
// 15 cm), gerado pelo próprio código, determinístico byte a byte.
func GraficoSVG() string {
	modelos := Modelos()
	tempos := make([]float64, len(modelos))
	maior := 0.0
	for i, m := range modelos {
		t, _ := TempoMinutos(m, "iniciante")
		tempos[i] = t
		if t > maior {
			maior = t
		}
	}
	largura, altura := 820, 460
	x0, x1 := 220.0, 720.0
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"0 0 %d %d\">\n", largura, altura, largura, altura)
	fmt.Fprintf(&b, "<rect width=\"%d\" height=\"%d\" fill=\"#f7f1e3\"/>\n", largura, altura)
	b.WriteString("<text x=\"48\" y=\"46\" font-family=\"Georgia,serif\" font-size=\"22\" fill=\"#4a3421\">ARA 890 · Origami &amp; Papercraft — tempo por modelo</text>\n")
	b.WriteString("<text x=\"48\" y=\"72\" font-family=\"Georgia,serif\" font-size=\"14\" fill=\"#8a7355\">mão iniciante, papel de 15 cm · a barra é o tempo estimado de uma peça</text>\n")
	topo, passo := 104.0, 52.0
	for i, m := range modelos {
		y := topo + float64(i)*passo
		w := tempos[i] / maior * (x1 - x0)
		cor := coresPapel[i%len(coresPapel)]
		// mini-folha dobrada como marcador
		fmt.Fprintf(&b, "<polygon points=\"48,%.0f 74,%.0f 74,%.0f 48,%.0f\" fill=\"%s\" stroke=\"#8a7355\"/>\n", y-18, y-18, y+8, y+8, cor)
		fmt.Fprintf(&b, "<polygon points=\"48,%.0f 74,%.0f 74,%.0f\" fill=\"#00000022\"/>\n", y+8, y-18, y+8)
		fmt.Fprintf(&b, "<text x=\"86\" y=\"%.0f\" font-family=\"Georgia,serif\" font-size=\"15\" fill=\"#4a3421\">%s</text>\n", y, escaparXML(m.Nome))
		fmt.Fprintf(&b, "<text x=\"86\" y=\"%.0f\" font-family=\"Georgia,serif\" font-size=\"12\" fill=\"#8a7355\">dificuldade %d · %d dobras</text>\n", y+16, m.Dificuldade, len(m.Passos))
		fmt.Fprintf(&b, "<rect x=\"%.0f\" y=\"%.0f\" width=\"%.1f\" height=\"24\" rx=\"4\" fill=\"%s\" stroke=\"#8a7355\"/>\n", x0, y-18, w, cor)
		fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%.0f\" font-family=\"monospace\" font-size=\"14\" fill=\"#4a3421\">~%.0f min</text>\n", x0+w+10, y, tempos[i])
	}
	b.WriteString("<text x=\"48\" y=\"432\" font-family=\"Georgia,serif\" font-size=\"13\" fill=\"#8a7355\">a mão intermediária leva cerca de 60% desse tempo; a avançada, 35% — a prática dobra o relógio também</text>\n")
	b.WriteString("</svg>\n")
	return b.String()
}
