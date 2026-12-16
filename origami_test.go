package main

import (
	"os"
	"strings"
	"testing"
)

func TestCatalogoTemModelosComPassos(t *testing.T) {
	if len(Modelos()) < 6 {
		t.Fatalf("catálogo pequeno demais: %d modelos", len(Modelos()))
	}
	for _, m := range Modelos() {
		if len(m.Passos) < 5 {
			t.Errorf("%s com só %d passos", m.ID, len(m.Passos))
		}
		if m.Dificuldade < 1 || m.Dificuldade > 5 {
			t.Errorf("%s com dificuldade fora de 1–5: %d", m.ID, m.Dificuldade)
		}
		for _, p := range m.Passos {
			if p.Titulo == "" || p.Instrucao == "" || p.Dobra == "" {
				t.Errorf("%s tem passo incompleto: %+v", m.ID, p)
			}
		}
	}
}

func TestBuscarModeloDesconhecido(t *testing.T) {
	if _, err := BuscarModelo("dragao"); err == nil {
		t.Fatal("modelo desconhecido deveria dar erro")
	} else if !strings.Contains(err.Error(), "tsuru") {
		t.Fatalf("o erro deveria listar os conhecidos: %v", err)
	}
}

func TestTempoEscalaComExperienciaEDificuldade(t *testing.T) {
	tsuru, _ := BuscarModelo("tsuru")
	aviao, _ := BuscarModelo("aviao")
	iniciante, _ := TempoMinutos(tsuru, "iniciante")
	intermediario, _ := TempoMinutos(tsuru, "intermediario")
	avancado, _ := TempoMinutos(tsuru, "avançado")
	if !(iniciante > intermediario && intermediario > avancado) {
		t.Fatalf("tempo deveria cair com a prática: %.1f %.1f %.1f", iniciante, intermediario, avancado)
	}
	tempoAviao, _ := TempoMinutos(aviao, "intermediario")
	if tempoAviao >= intermediario {
		t.Fatalf("avião (dif. 1) deveria ser mais rápido que o tsuru (dif. 4): %.1f × %.1f", tempoAviao, intermediario)
	}
	if _, err := TempoMinutos(tsuru, "mestre jedi"); err == nil {
		t.Fatal("experiência desconhecida deveria dar erro")
	}
}

func TestTamanhoFinalProporcionalAoPapel(t *testing.T) {
	tsuru, _ := BuscarModelo("tsuru")
	if got := TamanhoFinalCm(tsuru, 15); got != 14.3 {
		t.Fatalf("tsuru em papel de 15 cm: esperado ~14.3 cm, veio %.1f", got)
	}
	caixa, _ := BuscarModelo("caixa-masu")
	if diff := TamanhoFinalCm(caixa, 30) - 2*TamanhoFinalCm(caixa, 15); diff < -0.15 || diff > 0.15 {
		t.Fatalf("dobrar o papel deveria (quase) dobrar a peça, diferença %.2f", diff)
	}
}

func TestPlanejarDemoEAvisos(t *testing.T) {
	plano, err := Planejar(ProjetoDemo())
	if err != nil {
		t.Fatal(err)
	}
	if plano.Modelo != "tsuru" || plano.Quantidade != 10 || plano.Dobras != 7 {
		t.Fatalf("plano da demo inesperado: %+v", plano)
	}
	if plano.TempoTotalMin != plano.TempoPorPecaMin*10 {
		t.Fatalf("tempo total não fecha: %.1f × 10 ≠ %.1f", plano.TempoPorPecaMin, plano.TempoTotalMin)
	}
	if len(plano.Avisos) != 0 {
		t.Fatalf("demo não deveria ter avisos: %v", plano.Avisos)
	}
	pequeno, err := Planejar(Projeto{Modelo: "tsuru", PapelCm: 8, Experiencia: "iniciante", Quantidade: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(pequeno.Avisos) != 1 || !strings.Contains(pequeno.Avisos[0], "pequeno") {
		t.Fatalf("papel pequeno deveria avisar: %v", pequeno.Avisos)
	}
	mil, _ := Planejar(Projeto{Modelo: "tsuru", PapelCm: 15, Experiencia: "avancado", Quantidade: 1000})
	achou := false
	for _, a := range mil.Avisos {
		if strings.Contains(a, "mil tsurus") {
			achou = true
		}
	}
	if !achou {
		t.Fatal("mil tsurus merecem o aviso da lenda")
	}
}

func TestPlanejarValidaEntradas(t *testing.T) {
	casos := []Projeto{
		{Modelo: "tsuru", PapelCm: 2, Quantidade: 1},
		{Modelo: "tsuru", PapelCm: 15, Quantidade: 0},
		{Modelo: "nada", PapelCm: 15, Quantidade: 1},
		{Modelo: "tsuru", PapelCm: 15, Experiencia: "???", Quantidade: 1},
	}
	for _, c := range casos {
		if _, err := Planejar(c); err == nil {
			t.Errorf("projeto inválido aceito: %+v", c)
		}
	}
}

func TestDiagramaSVGTemUmPainelPorPasso(t *testing.T) {
	tsuru, _ := BuscarModelo("tsuru")
	svg := DiagramaSVG(tsuru)
	if !strings.HasPrefix(svg, "<svg") {
		t.Fatal("diagrama não é SVG")
	}
	for _, passo := range tsuru.Passos {
		if !strings.Contains(svg, passo.Titulo) {
			t.Errorf("diagrama sem o passo %q", passo.Titulo)
		}
	}
	if DiagramaSVG(tsuru) != svg {
		t.Fatal("diagrama deveria ser determinístico")
	}
}

func TestPlanificacaoCaixa(t *testing.T) {
	p, err := PlanificarCaixa(8, 6, 4, 1)
	if err != nil {
		t.Fatal(err)
	}
	// folha: largura 2·aba + 2·altura + comprimento = 2+8+8; altura 2·4+6
	if p.FolhaLargura != 18 || p.FolhaAltura != 14 {
		t.Fatalf("folha inesperada: %.1f×%.1f", p.FolhaLargura, p.FolhaAltura)
	}
	if !p.CabeA4 {
		t.Fatal("18×14 deveria caber numa A4")
	}
	if len(p.Pecas) != 9 {
		t.Fatalf("esperadas 9 peças (base, 4 paredes, 4 abas), veio %d", len(p.Pecas))
	}
	// base 48 + laterais 2·(4·6)=48 + frente/trás 2·(8·4)=64 + 4 abas de 4 = 176
	if p.AreaLiquidaCm2 != 176 {
		t.Fatalf("área líquida inesperada: %.1f", p.AreaLiquidaCm2)
	}
	grande, _ := PlanificarCaixa(30, 25, 10, 2)
	if grande.CabeA4 {
		t.Fatal("caixa gigante não deveria caber numa A4")
	}
	if !strings.Contains(p.SVG(), "planificação") {
		t.Fatal("SVG da planificação sem título")
	}
}

func TestPlanificacaoValidaMedidas(t *testing.T) {
	if _, err := PlanificarCaixa(0, 6, 4, 1); err == nil {
		t.Fatal("medida zero deveria dar erro")
	}
	if _, err := PlanificarCaixa(8, 6, 4, 5); err == nil {
		t.Fatal("aba maior que a parede deveria dar erro")
	}
}

func TestDemoDeterministicaEGrafico(t *testing.T) {
	if RelatorioDemo() != RelatorioDemo() {
		t.Fatal("demo deveria ser determinística")
	}
	if !strings.Contains(RelatorioDemo(), "Tsuru") {
		t.Fatal("demo deveria planejar os tsurus")
	}
	g := GraficoSVG()
	if g != GraficoSVG() {
		t.Fatal("gráfico deveria ser determinístico")
	}
	for _, m := range Modelos() {
		if !strings.Contains(g, m.Nome) {
			t.Errorf("gráfico sem o modelo %s", m.Nome)
		}
	}
}

func TestExemploBateComADemo(t *testing.T) {
	fonte, err := os.ReadFile("exemplo/projeto-demo.json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(fonte), `"tsuru"`) {
		t.Fatalf("exemplo inesperado: %s", fonte)
	}
}
