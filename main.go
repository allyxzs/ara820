package main

// CLI do ARA 820 · Arquitetura Conceitual: demo, grafico, serve,
// planta, programa, memorial.

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const ajuda = `ARA 820 · Arquitetura Conceitual — conceitos de espaços, plantas e renders
Ateliê de maquetes local: programa de necessidades, planta esquemática,
áreas e índices, insolação por orientação e memorial em Markdown.

Uso:
  ara820 demo                 demonstração fixa (offline, determinística)
  ara820 programa [opções]    programa de necessidades + índices + insolação
  ara820 planta [opções]      planta baixa esquemática em SVG
  ara820 memorial [opções]    memorial conceitual em Markdown
  ara820 grafico [caminho]    gera o SVG da demo (padrão: assets/grafico.svg)
  ara820 serve [porta]        ateliê em http://127.0.0.1:8200/
  ara820 help                 esta ajuda

Opções de programa/planta/memorial:
  --quartos N        número de quartos (1–6, padrão 3)
  --sem-suite        sem suíte principal
  --terreno M2       área do terreno (padrão 300)
  --largura M        largura do lote (padrão 12)
  --saida caminho    salva a planta/memorial em arquivo (senão imprime)

Exemplos:
  ara820 programa --quartos 4 --terreno 360
  ara820 planta --quartos 3 --saida planta.svg
  ara820 memorial --saida memorial.md

Nada sai da sua máquina: o servidor escuta só em 127.0.0.1.
Estudo conceitual — não substitui projeto de arquiteto(a).
Só a stdlib do Go, sem dependências.`

type opcoes struct {
	quartos  int
	semSuite bool
	terreno  float64
	largura  float64
	saida    string
}

func lerOpcoes(args []string) opcoes {
	fs := flag.NewFlagSet("ara820", flag.ContinueOnError)
	o := opcoes{}
	fs.IntVar(&o.quartos, "quartos", DemoQuartos, "")
	fs.BoolVar(&o.semSuite, "sem-suite", false, "")
	fs.Float64Var(&o.terreno, "terreno", DemoAreaTerreno, "")
	fs.Float64Var(&o.largura, "largura", DemoLarguraLote, "")
	fs.StringVar(&o.saida, "saida", "", "")
	// aceita vírgula decimal nos números
	for i, a := range args {
		if strings.Contains(a, ",") {
			if _, err := strconv.ParseFloat(strings.Replace(a, ",", ".", 1), 64); err == nil {
				args[i] = strings.Replace(a, ",", ".", 1)
			}
		}
	}
	_ = fs.Parse(args)
	return o
}

func salvarOuImprimir(saida, conteudo, rotulo string) int {
	if saida == "" {
		fmt.Print(conteudo)
		return 0
	}
	if err := os.WriteFile(saida, []byte(conteudo), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "não consegui salvar %s: %v\n", rotulo, err)
		return 1
	}
	fmt.Printf("%s salvo em %s\n", rotulo, saida)
	return 0
}

func main() {
	args := os.Args[1:]
	comando := "help"
	if len(args) > 0 {
		comando = args[0]
	}
	resto := []string{}
	if len(args) > 1 {
		resto = args[1:]
	}
	switch comando {
	case "demo":
		fmt.Print(DemoTexto())
	case "programa":
		o := lerOpcoes(resto)
		amb := Programa(o.quartos, !o.semSuite)
		idx := CalcularIndices(amb, o.terreno)
		ret := Planta(amb, o.largura)
		larg, prof := Dimensoes(ret)
		fmt.Printf("Programa de necessidades — %d quartos%s, terreno %s m² (lote %s m de frente)\n",
			o.quartos, map[bool]string{true: " com suíte", false: ""}[!o.semSuite],
			fmt1(o.terreno), fmt1(o.largura))
		for _, a := range amb {
			nota, veredito := AvaliacaoSol(a)
			fmt.Printf("  %-22s %6s m² · %-10s · janela %s (%s m², iluminação %s%%) · sol %s h · %s (%s)\n",
				a.Nome, fmt1(a.Area), a.Tipo, a.Orientacao, fmt1(a.Janela),
				fmt1(IluminacaoAmbiente(a)*100), fmt1(SolDireto(a.Orientacao)), veredito, fmt1(nota))
		}
		fmt.Printf("\nÁrea útil %s m² · construída estimada %s m² (+12%% paredes) · aproveitamento %s%%\n",
			fmt1(idx.AreaUtil), fmt1(idx.AreaConstruida), fmt1(idx.Aproveitamento*100))
		fmt.Printf("Iluminação média %s%% · nota de insolação %s de 10 · implantação %s × %s m\n",
			fmt1(idx.Iluminacao*100), fmt1(NotaInsolacao(amb)), fmt1(larg), fmt1(prof))
	case "planta":
		o := lerOpcoes(resto)
		svg := PlantaSVG(Programa(o.quartos, !o.semSuite), o.largura,
			fmt.Sprintf("Planta esquemática — %d quartos", o.quartos))
		os.Exit(salvarOuImprimir(o.saida, svg, "Planta"))
	case "memorial":
		o := lerOpcoes(resto)
		md := Memorial(Programa(o.quartos, !o.semSuite), o.terreno, o.largura)
		os.Exit(salvarOuImprimir(o.saida, md, "Memorial"))
	case "grafico":
		caminho := "assets/grafico.svg"
		if len(resto) > 0 {
			caminho = resto[0]
		}
		if err := os.WriteFile(caminho, []byte(GraficoSVG()), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "não consegui salvar o gráfico: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Gráfico salvo em %s\n", caminho)
	case "serve":
		porta := PortaPadrao
		if len(resto) > 0 {
			if p, err := strconv.Atoi(resto[0]); err == nil {
				porta = p
			}
		}
		if err := servir(porta); err != nil {
			fmt.Fprintf(os.Stderr, "não consegui subir o ateliê na porta %d: %v\n", porta, err)
			os.Exit(1)
		}
	case "--version", "version":
		fmt.Println("ara820 1.0.0")
	case "help", "--help", "-h":
		fmt.Println(ajuda)
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s\n", comando, ajuda)
		os.Exit(1)
	}
}
