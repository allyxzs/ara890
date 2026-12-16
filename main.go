package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const ajuda = `ARA 890 Origami & Papercraft — uma folha quadrada e as duas mãos.

Uso:
  ara890 demo                          demonstração determinística (10 tsurus)
  ara890 planejar <projeto.json>       tempo, tamanho final e passos do projeto
  ara890 modelos                       catálogo da mesa
  ara890 diagrama <modelo> [saida.svg] diagrama de dobras passo a passo
  ara890 caixa <c> <l> <a> [--aba 1] [--svg caixa.svg]
                                       planificação papercraft de caixa aberta
  ara890 grafico [arquivo]             tempo por modelo em SVG
  ara890 serve [--porta 8900]          mesa de dobrar em 127.0.0.1:8900
  ara890 --version | --help

O projeto é JSON: {"modelo":"tsuru","papelCm":15,"experiencia":"iniciante",
"quantidade":10} — veja exemplo/projeto-demo.json.
`

func valorFlag(args []string, nome string) (string, bool) {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == nome {
			return args[i+1], true
		}
	}
	return "", false
}

func escreverArquivo(caminho, conteudo string) error {
	if pasta := filepath.Dir(caminho); pasta != "." && pasta != "" {
		if err := os.MkdirAll(pasta, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(caminho, []byte(conteudo), 0o644)
}

func rodar(args []string) error {
	comando := "demo"
	if len(args) > 0 {
		comando = args[0]
		args = args[1:]
	}
	switch comando {
	case "demo":
		fmt.Print(RelatorioDemo())
	case "planejar":
		if len(args) < 1 {
			return fmt.Errorf("uso: ara890 planejar <projeto.json>")
		}
		fonte, err := os.ReadFile(args[0])
		if err != nil {
			return fmt.Errorf("não consegui ler %s: %w", args[0], err)
		}
		var projeto Projeto
		if err := json.Unmarshal(fonte, &projeto); err != nil {
			return fmt.Errorf("JSON inválido em %s: %w", args[0], err)
		}
		plano, err := Planejar(projeto)
		if err != nil {
			return err
		}
		fmt.Print(RelatorioPlano(plano))
	case "modelos":
		for _, m := range Modelos() {
			fmt.Printf("%-10s %-16s dificuldade %d · %d dobras · %s\n",
				m.ID, m.Nome, m.Dificuldade, len(m.Passos), m.Descricao)
		}
	case "diagrama":
		if len(args) < 1 {
			return fmt.Errorf("uso: ara890 diagrama <modelo> [saida.svg]")
		}
		modelo, err := BuscarModelo(args[0])
		if err != nil {
			return err
		}
		svg := DiagramaSVG(modelo)
		if len(args) > 1 {
			if err := escreverArquivo(args[1], svg); err != nil {
				return err
			}
			fmt.Printf("diagrama do %s escrito em %s\n", modelo.Nome, args[1])
		} else {
			fmt.Print(svg)
		}
	case "caixa":
		if len(args) < 3 {
			return fmt.Errorf("uso: ara890 caixa <comprimento> <largura> <altura> [--aba 1] [--svg caixa.svg]")
		}
		medidas := make([]float64, 3)
		for i := 0; i < 3; i++ {
			v, err := strconv.ParseFloat(strings.Replace(args[i], ",", ".", 1), 64)
			if err != nil {
				return fmt.Errorf("medida inválida: %q", args[i])
			}
			medidas[i] = v
		}
		aba := 1.0
		if texto, ok := valorFlag(args, "--aba"); ok {
			v, err := strconv.ParseFloat(strings.Replace(texto, ",", ".", 1), 64)
			if err != nil {
				return fmt.Errorf("aba inválida: %q", texto)
			}
			aba = v
		}
		planificacao, err := PlanificarCaixa(medidas[0], medidas[1], medidas[2], aba)
		if err != nil {
			return err
		}
		fmt.Printf("Caixa aberta de %.1f×%.1f×%.1f cm, abas de %.1f cm\n",
			planificacao.Comprimento, planificacao.Largura, planificacao.Altura, planificacao.Aba)
		fmt.Printf("Folha a recortar: %.1f×%.1f cm · área líquida %.1f cm² · cabe numa A4: %s\n",
			planificacao.FolhaLargura, planificacao.FolhaAltura, planificacao.AreaLiquidaCm2,
			map[bool]string{true: "sim", false: "não"}[planificacao.CabeA4])
		for _, peca := range planificacao.Pecas {
			fmt.Printf("  %-18s em (%.1f, %.1f), %.1f×%.1f cm\n",
				peca.Nome, peca.X, peca.Y, peca.Largura, peca.Altura)
		}
		if saida, ok := valorFlag(args, "--svg"); ok {
			if err := escreverArquivo(saida, planificacao.SVG()); err != nil {
				return err
			}
			fmt.Printf("planificação escrita em %s\n", saida)
		}
	case "grafico":
		arquivo := "assets/grafico.svg"
		if len(args) > 0 {
			arquivo = args[0]
		}
		if err := escreverArquivo(arquivo, GraficoSVG()); err != nil {
			return err
		}
		fmt.Printf("gráfico escrito em %s\n", arquivo)
	case "serve":
		porta := portaPadrao
		if texto, ok := valorFlag(args, "--porta"); ok {
			v, err := strconv.Atoi(texto)
			if err != nil || v < 1 || v > 65535 {
				return fmt.Errorf("porta inválida: %q", texto)
			}
			porta = v
		}
		return servir(porta)
	case "--version", "-V":
		fmt.Printf("ARA 890 Origami & Papercraft %s\n", versao)
	case "--help", "-h", "help":
		fmt.Print(ajuda)
	default:
		return fmt.Errorf("comando desconhecido: %s\n\n%s", comando, ajuda)
	}
	return nil
}

func main() {
	if err := rodar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
