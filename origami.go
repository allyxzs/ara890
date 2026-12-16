package main

import (
	"fmt"
	"math"
	"strings"
)

// Núcleo do ARA 890: catálogo de modelos de origami com os passos de
// dobra, estimativa de tempo por experiência, tamanho final a partir do
// papel, diagrama de dobras em SVG e planificação de caixa papercraft.
// Só biblioteca padrão.

type Passo struct {
	Titulo    string `json:"titulo"`
	Instrucao string `json:"instrucao"`
	// Dobra: vale, montanha, diagonal, vertical, horizontal, abrir, virar.
	Dobra string `json:"dobra"`
}

type Modelo struct {
	ID          string `json:"id"`
	Nome        string `json:"nome"`
	Dificuldade int    `json:"dificuldade"` // 1 (primeira dobra) a 5 (mãos de mestre)
	Descricao   string `json:"descricao"`
	// FatorFinal: maior dimensão da peça pronta ÷ lado do papel.
	FatorFinal float64 `json:"fatorFinal"`
	// PapelMinCm: menor lado de papel recomendado, em cm.
	PapelMinCm float64 `json:"papelMinCm"`
	Passos     []Passo `json:"passos"`
}

var catalogo = []Modelo{
	{
		ID: "aviao", Nome: "Avião dardo", Dificuldade: 1,
		Descricao:  "O clássico da sala de aula: rápido de dobrar, voa longe.",
		FatorFinal: 0.72, PapelMinCm: 15,
		Passos: []Passo{
			{"Marcar o meio", "Dobre o papel ao meio na vertical e desdobre: fica a linha-guia.", "vertical"},
			{"Cantos ao centro", "Leve os dois cantos superiores até a linha do meio.", "diagonal"},
			{"Nova ponta", "Dobre as bordas inclinadas de novo até o centro, afinando a ponta.", "diagonal"},
			{"Fechar ao meio", "Dobre tudo ao meio para fora, com as dobras por dentro.", "vertical"},
			{"Asas", "Dobre cada lado para baixo formando as asas, deixando 1 cm de fuselagem.", "horizontal"},
			{"Ajustar e lançar", "Abra as asas em V raso, confira a simetria e lance com o braço solto.", "abrir"},
		},
	},
	{
		ID: "barco", Nome: "Barco de papel", Dificuldade: 2,
		Descricao:  "O barquinho de jornal que navega em qualquer poça.",
		FatorFinal: 0.68, PapelMinCm: 15,
		Passos: []Passo{
			{"Retângulo ao meio", "Dobre o quadrado ao meio e trabalhe com a dobra para cima.", "horizontal"},
			{"Cantos ao centro", "Leve os cantos superiores ao centro, formando um chapéu.", "diagonal"},
			{"Abas para cima", "Suba as abas inferiores dos dois lados sobre o triângulo.", "horizontal"},
			{"Abrir e achatar", "Abra o chapéu por dentro e achate em losango.", "abrir"},
			{"Pontas para cima", "Suba as pontas inferiores dos dois lados: novo triângulo.", "horizontal"},
			{"Abrir de novo", "Abra e achate outra vez em losango menor.", "abrir"},
			{"Puxar as pontas", "Puxe as pontas laterais para fora até o barco se formar.", "abrir"},
		},
	},
	{
		ID: "caixa-masu", Nome: "Caixa masu", Dificuldade: 2,
		Descricao:  "Caixinha japonesa de tampa, para guardar miudezas e segredos.",
		FatorFinal: 0.35, PapelMinCm: 15,
		Passos: []Passo{
			{"Quatro cantos ao centro", "Leve os quatro cantos ao centro do quadrado (base envelope).", "diagonal"},
			{"Marcar as paredes", "Dobre duas bordas opostas ao centro e desdobre: são as guias das paredes.", "vertical"},
			{"Abrir duas abas", "Desdobre duas abas opostas, mantendo as outras duas fechadas.", "abrir"},
			{"Levantar as paredes", "Levante as bordas laterais e empurre as abas de volta por cima.", "vertical"},
			{"Fechar o fundo", "Abaixe as abas restantes para dentro: a caixa ganha fundo e paredes.", "horizontal"},
			{"Ajustar os cantos", "Acerte os cantos com a unha para a caixa ficar firme.", "virar"},
		},
	},
	{
		ID: "sapo", Nome: "Sapo saltador", Dificuldade: 3,
		Descricao:  "Aperte a traseira e ele pula — corrida de sapos é tradição.",
		FatorFinal: 0.5, PapelMinCm: 15,
		Passos: []Passo{
			{"Base de água", "Dobre as diagonais e colapse o papel na base de água (triângulo).", "diagonal"},
			{"Patas dianteiras", "Suba os cantos da base até o topo, dos dois lados.", "diagonal"},
			{"Dobrar as pontas", "Dobre as pontinhas para fora: são os pezinhos da frente.", "diagonal"},
			{"Corpo ao meio", "Dobre a parte inferior para cima, até perto das patas.", "horizontal"},
			{"A mola", "Dobre a mesma parte de volta para baixo, criando o vinco da mola.", "horizontal"},
			{"Testar o pulo", "Vire o sapo, aperte a mola com o dedo e solte de repente.", "virar"},
		},
	},
	{
		ID: "lirio", Nome: "Lírio", Dificuldade: 4,
		Descricao:  "Flor de pétalas enroladas, bonita em buquê de papel colorido.",
		FatorFinal: 0.55, PapelMinCm: 15,
		Passos: []Passo{
			{"Base preliminar", "Colapse o quadrado na base preliminar (losango com abertura embaixo).", "diagonal"},
			{"Pétalas dobradas", "Leve as bordas inferiores ao centro nos quatro lados (dobra pipa).", "diagonal"},
			{"Achatar as pontas", "Dobre as pontas superiores para baixo e desdobre tudo.", "horizontal"},
			{"Abrir cada pétala", "Levante cada ponta inferior abrindo a pétala até a marca.", "abrir"},
			{"Formar a flor", "Repita nos quatro lados até a flor se abrir em cruz.", "abrir"},
			{"Enrolar as pétalas", "Enrole cada pétala para fora com um lápis, dando curva à flor.", "virar"},
		},
	},
	{
		ID: "tsuru", Nome: "Tsuru (grua)", Dificuldade: 4,
		Descricao:  "A grua da sorte: mil delas, diz a lenda, realizam um desejo.",
		FatorFinal: 0.95, PapelMinCm: 15,
		Passos: []Passo{
			{"Base preliminar", "Dobre as diagonais e colapse na base preliminar, abertura para baixo.", "diagonal"},
			{"Dobra pétala (frente)", "Bordas ao centro, ponta para baixo, desdobre e levante a ponta abrindo a pétala.", "abrir"},
			{"Dobra pétala (verso)", "Vire e repita a dobra pétala: nasce a base do pássaro.", "virar"},
			{"Afinar as pernas", "Leve as bordas inferiores ao centro nos dois lados, afinando as duas pontas.", "diagonal"},
			{"Pescoço e cauda", "Suba as pontas finas em dobra reversa interna, uma para cada lado.", "diagonal"},
			{"A cabeça", "Na ponta do pescoço, faça uma dobra reversa pequena: o bico.", "diagonal"},
			{"As asas", "Dobre as asas para baixo dos dois lados e abra o corpo soprando por baixo.", "horizontal"},
		},
	},
}

// Modelos devolve o catálogo na ordem de dificuldade.
func Modelos() []Modelo { return catalogo }

func BuscarModelo(id string) (Modelo, error) {
	for _, m := range catalogo {
		if m.ID == id {
			return m, nil
		}
	}
	ids := make([]string, len(catalogo))
	for i, m := range catalogo {
		ids[i] = m.ID
	}
	return Modelo{}, fmt.Errorf("modelo desconhecido: %q (conhecidos: %s)", id, strings.Join(ids, ", "))
}

// FatorExperiencia: quanto o tempo de bancada muda com a prática.
func FatorExperiencia(experiencia string) (float64, error) {
	switch strings.ToLower(strings.TrimSpace(experiencia)) {
	case "iniciante":
		return 1.7, nil
	case "intermediario", "intermediário":
		return 1.0, nil
	case "avancado", "avançado":
		return 0.6, nil
	}
	return 0, fmt.Errorf("experiência desconhecida: %q (use iniciante, intermediario ou avancado)", experiencia)
}

// TempoMinutos estima o tempo de uma peça: cada dobra leva
// 1,2 + 0,55×dificuldade minutos na mão intermediária.
func TempoMinutos(m Modelo, experiencia string) (float64, error) {
	fator, err := FatorExperiencia(experiencia)
	if err != nil {
		return 0, err
	}
	porDobra := 1.2 + 0.55*float64(m.Dificuldade)
	return arredondar(float64(len(m.Passos))*porDobra*fator, 1), nil
}

// TamanhoFinalCm: maior dimensão da peça pronta para um papel de lado dado.
func TamanhoFinalCm(m Modelo, papelCm float64) float64 {
	return arredondar(m.FatorFinal*papelCm, 1)
}

func arredondar(v float64, casas int) float64 {
	p := math.Pow(10, float64(casas))
	return math.Round(v*p) / p
}

type Projeto struct {
	Modelo      string  `json:"modelo"`
	PapelCm     float64 `json:"papelCm"`
	Experiencia string  `json:"experiencia"`
	Quantidade  int     `json:"quantidade"`
}

type Plano struct {
	Modelo          string   `json:"modelo"`
	Nome            string   `json:"nome"`
	Dificuldade     int      `json:"dificuldade"`
	Dobras          int      `json:"dobras"`
	PapelCm         float64  `json:"papelCm"`
	Experiencia     string   `json:"experiencia"`
	Quantidade      int      `json:"quantidade"`
	TempoPorPecaMin float64  `json:"tempoPorPecaMin"`
	TempoTotalMin   float64  `json:"tempoTotalMin"`
	TamanhoFinalCm  float64  `json:"tamanhoFinalCm"`
	AreaPapelCm2    float64  `json:"areaPapelCm2"`
	Avisos          []string `json:"avisos"`
	Passos          []Passo  `json:"passos"`
}

func Planejar(p Projeto) (Plano, error) {
	m, err := BuscarModelo(p.Modelo)
	if err != nil {
		return Plano{}, err
	}
	if p.PapelCm < 5 || p.PapelCm > 100 {
		return Plano{}, fmt.Errorf("papel fora do comum: %.1f cm de lado (esperado entre 5 e 100)", p.PapelCm)
	}
	if p.Quantidade < 1 || p.Quantidade > 10000 {
		return Plano{}, fmt.Errorf("quantidade fora do comum: %d (esperado entre 1 e 10000)", p.Quantidade)
	}
	if p.Experiencia == "" {
		p.Experiencia = "intermediario"
	}
	tempo, err := TempoMinutos(m, p.Experiencia)
	if err != nil {
		return Plano{}, err
	}
	avisos := []string{}
	if p.PapelCm < m.PapelMinCm {
		avisos = append(avisos, fmt.Sprintf(
			"papel de %.0f cm é pequeno para o %s (recomendado a partir de %.0f cm): as dobras finas ficam difíceis",
			p.PapelCm, m.Nome, m.PapelMinCm))
	}
	if m.ID == "tsuru" && p.Quantidade >= 1000 {
		avisos = append(avisos, "mil tsurus: pela lenda, um desejo a caminho — guarde-os em fio, de 40 em 40")
	}
	return Plano{
		Modelo: m.ID, Nome: m.Nome, Dificuldade: m.Dificuldade,
		Dobras: len(m.Passos), PapelCm: p.PapelCm, Experiencia: p.Experiencia,
		Quantidade:      p.Quantidade,
		TempoPorPecaMin: tempo,
		TempoTotalMin:   arredondar(tempo*float64(p.Quantidade), 1),
		TamanhoFinalCm:  TamanhoFinalCm(m, p.PapelCm),
		AreaPapelCm2:    arredondar(p.PapelCm*p.PapelCm*float64(p.Quantidade), 1),
		Avisos:          avisos,
		Passos:          m.Passos,
	}, nil
}

// ProjetoDemo é o projeto fictício fixo da demonstração.
func ProjetoDemo() Projeto {
	return Projeto{Modelo: "tsuru", PapelCm: 15, Experiencia: "iniciante", Quantidade: 10}
}

// ---------------------------------------------------------------------------
// Diagrama de dobras em SVG: um painel por passo, com a linha de dobra.
// ---------------------------------------------------------------------------

func linhaDeDobra(dobra string, x, y, lado float64) string {
	cx, cy := x+lado/2, y+lado/2
	switch dobra {
	case "vertical":
		return fmt.Sprintf("<line x1=\"%.0f\" y1=\"%.0f\" x2=\"%.0f\" y2=\"%.0f\" stroke=\"#b0304f\" stroke-width=\"2\" stroke-dasharray=\"7 5\"/>", cx, y, cx, y+lado)
	case "horizontal":
		return fmt.Sprintf("<line x1=\"%.0f\" y1=\"%.0f\" x2=\"%.0f\" y2=\"%.0f\" stroke=\"#b0304f\" stroke-width=\"2\" stroke-dasharray=\"7 5\"/>", x, cy, x+lado, cy)
	case "diagonal":
		return fmt.Sprintf("<line x1=\"%.0f\" y1=\"%.0f\" x2=\"%.0f\" y2=\"%.0f\" stroke=\"#b0304f\" stroke-width=\"2\" stroke-dasharray=\"7 5\"/>", x, y+lado, x+lado, y)
	case "abrir":
		return fmt.Sprintf("<path d=\"M%.0f %.0f Q%.0f %.0f %.0f %.0f\" fill=\"none\" stroke=\"#2e7d6b\" stroke-width=\"3\" marker-end=\"url(#seta)\"/>",
			x+lado*0.2, y+lado*0.8, cx, y+lado*0.25, x+lado*0.8, y+lado*0.8)
	case "virar":
		return fmt.Sprintf("<path d=\"M%.0f %.0f A%.0f %.0f 0 1 1 %.0f %.0f\" fill=\"none\" stroke=\"#2e7d6b\" stroke-width=\"3\" marker-end=\"url(#seta)\"/>",
			cx+lado*0.3, cy-lado*0.18, lado*0.32, lado*0.32, cx+lado*0.3, cy+lado*0.2)
	default: // vale / montanha
		return fmt.Sprintf("<line x1=\"%.0f\" y1=\"%.0f\" x2=\"%.0f\" y2=\"%.0f\" stroke=\"#b0304f\" stroke-width=\"2\" stroke-dasharray=\"10 4 2 4\"/>", x, cy, x+lado, cy)
	}
}

var coresPapel = []string{"#f2c14e", "#e88ca0", "#7fb5a3", "#8fb8dd", "#e9e2d0", "#d98c5f", "#b5a6d9"}

func DiagramaSVG(m Modelo) string {
	colunas := 3
	linhas := (len(m.Passos) + colunas - 1) / colunas
	painelW, painelH := 264, 300
	largura := colunas*painelW + 32
	altura := linhas*painelH + 92
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"0 0 %d %d\">\n", largura, altura, largura, altura)
	b.WriteString("<defs><marker id=\"seta\" markerWidth=\"8\" markerHeight=\"8\" refX=\"6\" refY=\"3\" orient=\"auto\"><path d=\"M0 0 L7 3 L0 6 z\" fill=\"#2e7d6b\"/></marker></defs>\n")
	fmt.Fprintf(&b, "<rect width=\"%d\" height=\"%d\" fill=\"#f7f1e3\"/>\n", largura, altura)
	fmt.Fprintf(&b, "<text x=\"32\" y=\"42\" font-family=\"Georgia,serif\" font-size=\"24\" fill=\"#4a3421\">%s — diagrama de dobras</text>\n", escaparXML(m.Nome))
	fmt.Fprintf(&b, "<text x=\"32\" y=\"66\" font-family=\"Georgia,serif\" font-size=\"14\" fill=\"#8a7355\">dificuldade %d de 5 · %d dobras · tracejado vermelho é a linha de dobra, seta verde é o movimento</text>\n", m.Dificuldade, len(m.Passos))
	for i, passo := range m.Passos {
		px := 16 + (i%colunas)*painelW
		py := 84 + (i/colunas)*painelH
		cor := coresPapel[i%len(coresPapel)]
		fmt.Fprintf(&b, "<rect x=\"%d\" y=\"%d\" width=\"%d\" height=\"%d\" rx=\"8\" fill=\"#fffdf6\" stroke=\"#d8cbb2\"/>\n", px, py, painelW-16, painelH-16)
		// folha de papel do painel
		fx, fy, lado := float64(px+34), float64(py+22), 180.0
		fmt.Fprintf(&b, "<rect x=\"%.0f\" y=\"%.0f\" width=\"%.0f\" height=\"%.0f\" fill=\"%s\" stroke=\"#8a7355\" stroke-width=\"2\"/>\n", fx, fy, lado, lado, cor)
		// dobra sombreada: metade do papel mais escura
		fmt.Fprintf(&b, "<polygon points=\"%.0f,%.0f %.0f,%.0f %.0f,%.0f\" fill=\"#00000022\"/>\n", fx, fy+lado, fx+lado, fy, fx+lado, fy+lado)
		b.WriteString(linhaDeDobra(passo.Dobra, fx, fy, lado) + "\n")
		fmt.Fprintf(&b, "<circle cx=\"%d\" cy=\"%d\" r=\"15\" fill=\"#b0304f\"/>\n", px+26, py+30)
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" font-family=\"monospace\" font-size=\"16\" text-anchor=\"middle\" fill=\"#fff7ea\">%d</text>\n", px+26, py+36, i+1)
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" font-family=\"Georgia,serif\" font-size=\"16\" fill=\"#4a3421\">%s</text>\n", px+16, py+232, escaparXML(passo.Titulo))
		for j, linha := range quebrarTexto(passo.Instrucao, 34) {
			if j >= 3 {
				break
			}
			fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" font-family=\"Georgia,serif\" font-size=\"12.5\" fill=\"#6b543a\">%s</text>\n", px+16, py+252+j*16, escaparXML(linha))
		}
	}
	b.WriteString("</svg>\n")
	return b.String()
}

func quebrarTexto(texto string, largura int) []string {
	palavras := strings.Fields(texto)
	linhas := []string{}
	atual := ""
	for _, p := range palavras {
		if atual != "" && len([]rune(atual))+1+len([]rune(p)) > largura {
			linhas = append(linhas, atual)
			atual = p
		} else if atual == "" {
			atual = p
		} else {
			atual += " " + p
		}
	}
	if atual != "" {
		linhas = append(linhas, atual)
	}
	return linhas
}

func escaparXML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;")
	return r.Replace(s)
}

// ---------------------------------------------------------------------------
// Planificação papercraft: caixa aberta com abas de colagem.
// ---------------------------------------------------------------------------

type Peca struct {
	Nome    string  `json:"nome"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	Largura float64 `json:"largura"`
	Altura  float64 `json:"altura"`
}

type Planificacao struct {
	Comprimento    float64 `json:"comprimento"`
	Largura        float64 `json:"largura"`
	Altura         float64 `json:"altura"`
	Aba            float64 `json:"aba"`
	FolhaLargura   float64 `json:"folhaLargura"`
	FolhaAltura    float64 `json:"folhaAltura"`
	AreaLiquidaCm2 float64 `json:"areaLiquidaCm2"`
	CabeA4         bool    `json:"cabeA4"`
	Pecas          []Peca  `json:"pecas"`
}

// PlanificarCaixa monta a cruz da caixa aberta: base c×l no centro,
// paredes de altura a em volta e abas de colagem nas paredes da frente
// e de trás. Coordenadas em cm a partir do canto superior esquerdo.
func PlanificarCaixa(c, l, a, aba float64) (Planificacao, error) {
	if c <= 0 || l <= 0 || a <= 0 {
		return Planificacao{}, fmt.Errorf("medidas da caixa precisam ser positivas (veio %.1f×%.1f×%.1f)", c, l, a)
	}
	if aba <= 0 || aba > 3 || aba > a {
		return Planificacao{}, fmt.Errorf("aba de colagem fora do comum: %.1f cm (use até a altura da parede, no máximo 3 cm)", aba)
	}
	xBase := aba + a
	yBase := a
	pecas := []Peca{
		{"base", xBase, yBase, c, l},
		{"parede esquerda", aba, yBase, a, l},
		{"parede direita", xBase + c, yBase, a, l},
		{"parede da frente", xBase, 0, c, a},
		{"parede de trás", xBase, yBase + l, c, a},
		{"aba", xBase - aba, 0, aba, a},
		{"aba", xBase + c, 0, aba, a},
		{"aba", xBase - aba, yBase + l, aba, a},
		{"aba", xBase + c, yBase + l, aba, a},
	}
	area := 0.0
	for _, p := range pecas {
		area += p.Largura * p.Altura
	}
	folhaL := 2*aba + 2*a + c
	folhaA := 2*a + l
	cabe := (folhaL <= 21 && folhaA <= 29.7) || (folhaL <= 29.7 && folhaA <= 21)
	return Planificacao{
		Comprimento: c, Largura: l, Altura: a, Aba: aba,
		FolhaLargura: arredondar(folhaL, 2), FolhaAltura: arredondar(folhaA, 2),
		AreaLiquidaCm2: arredondar(area, 1), CabeA4: cabe, Pecas: pecas,
	}, nil
}

func (p Planificacao) SVG() string {
	escala := 34.0 // px por cm
	margem := 46.0
	largura := int(p.FolhaLargura*escala + 2*margem)
	altura := int(p.FolhaAltura*escala + 2*margem + 44)
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"0 0 %d %d\">\n", largura, altura, largura, altura)
	fmt.Fprintf(&b, "<rect width=\"%d\" height=\"%d\" fill=\"#f7f1e3\"/>\n", largura, altura)
	fmt.Fprintf(&b, "<text x=\"%.0f\" y=\"30\" font-family=\"Georgia,serif\" font-size=\"19\" fill=\"#4a3421\">Caixa %.0f×%.0f×%.0f cm — planificação (recorte no contorno, dobre no tracejado)</text>\n",
		margem, p.Comprimento, p.Largura, p.Altura)
	for i, peca := range p.Pecas {
		cor := coresPapel[i%len(coresPapel)]
		if peca.Nome == "aba" {
			cor = "#e9e2d0"
		}
		x, y := margem+peca.X*escala, margem+44+peca.Y*escala
		w, h := peca.Largura*escala, peca.Altura*escala
		fmt.Fprintf(&b, "<rect x=\"%.1f\" y=\"%.1f\" width=\"%.1f\" height=\"%.1f\" fill=\"%s\" stroke=\"#4a3421\" stroke-width=\"1.6\" stroke-dasharray=\"6 4\"/>\n", x, y, w, h, cor)
		if peca.Nome != "aba" {
			fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%.1f\" font-family=\"Georgia,serif\" font-size=\"13\" text-anchor=\"middle\" fill=\"#4a3421\">%s</text>\n",
				x+w/2, y+h/2+4, escaparXML(peca.Nome))
		}
	}
	b.WriteString("</svg>\n")
	return b.String()
}
