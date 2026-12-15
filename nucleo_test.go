package main

import (
	"math"
	"strings"
	"testing"
)

func perto(t *testing.T, nome string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %v, esperado %v (±%v)", nome, got, want, tol)
	}
}

func TestProgramaDemo(t *testing.T) {
	amb := DemoAmbientes()
	if len(amb) != 11 {
		t.Fatalf("demo tem %d ambientes, esperado 11", len(amb))
	}
	if amb[0].Nome != "Sala de estar/jantar" || amb[0].Area != 28 {
		t.Errorf("sala da demo = %+v", amb[0])
	}
	temSuite := false
	for _, a := range amb {
		if a.Nome == "Suíte principal" {
			temSuite = true
		}
	}
	if !temSuite {
		t.Error("demo deveria ter suíte principal")
	}
}

func TestProgramaEscalaComQuartos(t *testing.T) {
	if got := len(Programa(1, false)); got != 8 {
		t.Errorf("1 quarto sem suíte: %d ambientes, esperado 8", got)
	}
	if got := len(Programa(6, true)); got != 14 {
		t.Errorf("6 quartos com suíte: %d ambientes, esperado 14", got)
	}
	// limites são presos em 1..6
	if len(Programa(0, false)) != len(Programa(1, false)) {
		t.Error("quartos=0 deveria virar 1")
	}
	if len(Programa(99, true)) != len(Programa(6, true)) {
		t.Error("quartos=99 deveria virar 6")
	}
}

func TestIndicesDemo(t *testing.T) {
	idx := CalcularIndices(DemoAmbientes(), 300)
	perto(t, "área útil", idx.AreaUtil, 114.3, 0.05)
	perto(t, "área construída", idx.AreaConstruida, 128.0, 0.1)
	perto(t, "aproveitamento", idx.Aproveitamento*100, 42.7, 0.1)
	perto(t, "iluminação média", idx.Iluminacao*100, 21.6, 0.1)
	if idx.Ambientes != 11 {
		t.Errorf("ambientes = %d", idx.Ambientes)
	}
}

func TestPlantaRetangulosProporcionais(t *testing.T) {
	amb := DemoAmbientes()
	ret := Planta(amb, 12)
	if len(ret) != len(amb) {
		t.Fatalf("planta tem %d retângulos, esperado %d", len(ret), len(amb))
	}
	for _, r := range ret {
		perto(t, "área de "+r.Ambiente.Nome, r.Largura*r.Altura, r.Ambiente.Area, 0.01)
		if r.X < 0 || r.Y < 0 || r.X+r.Largura > 12.01 {
			t.Errorf("%s fora do lote: x=%.2f largura=%.2f", r.Ambiente.Nome, r.X, r.Largura)
		}
	}
	larg, prof := Dimensoes(ret)
	perto(t, "implantação largura", larg, 11.3, 0.15)
	perto(t, "implantação profundidade", prof, 13.5, 0.15)
	// setor social vem antes do íntimo (frente da casa)
	if ret[0].Ambiente.Tipo != "social" {
		t.Errorf("primeiro ambiente da planta é %s (%s)", ret[0].Ambiente.Nome, ret[0].Ambiente.Tipo)
	}
}

func TestPlantaSVGEGraficoDeterministicos(t *testing.T) {
	svg := PlantaSVG(DemoAmbientes(), 12, "Planta teste")
	for _, trecho := range []string{"<svg", "Sala de estar/jantar", ">N<", "5 m"} {
		if !strings.Contains(svg, trecho) {
			t.Errorf("planta SVG sem %q", trecho)
		}
	}
	if svg != PlantaSVG(DemoAmbientes(), 12, "Planta teste") {
		t.Error("planta SVG não é determinística")
	}
	g := GraficoSVG()
	if !strings.Contains(g, `width="820" height="460"`) {
		t.Error("grafico.svg deveria ser 820x460")
	}
	if g != GraficoSVG() {
		t.Error("grafico.svg não é determinístico")
	}
}

func TestInsolacaoPorOrientacao(t *testing.T) {
	if SolDireto("N") != 6.5 || SolDireto("S") != 1.5 || SolDireto("L") != 4.5 {
		t.Error("horas de sol por orientação mudaram")
	}
	quartoLeste := Ambiente{Nome: "Quarto", Area: 11, Janela: 2.4, Orientacao: "L", Permanencia: 8}
	nota, veredito := AvaliacaoSol(quartoLeste)
	perto(t, "nota quarto leste", nota, 7.4, 0.01)
	if veredito != "boa" {
		t.Errorf("veredito = %q", veredito)
	}
	cozinhaSul := Ambiente{Nome: "Cozinha", Area: 11.4, Janela: 1.8, Orientacao: "S", Permanencia: 3}
	if nota, _ := AvaliacaoSol(cozinhaSul); nota >= 3 {
		t.Errorf("cozinha ao sul deveria pontuar baixo, nota %v", nota)
	}
	perto(t, "nota de insolação demo", NotaInsolacao(DemoAmbientes()), 7.4, 0.05)
}

func TestIluminacaoAmbiente(t *testing.T) {
	sala := DemoAmbientes()[0]
	perto(t, "iluminação sala", IluminacaoAmbiente(sala)*100, 17.1, 0.1)
	if IluminacaoAmbiente(Ambiente{}) != 0 {
		t.Error("ambiente sem área deveria ter iluminação 0")
	}
}

func TestMemorialMarkdown(t *testing.T) {
	md := Memorial(DemoAmbientes(), 300, 12)
	for _, trecho := range []string{
		"# Memorial conceitual", "114,3 m²", "42,7%", "Suíte principal",
		"não substitui projeto",
	} {
		if !strings.Contains(md, trecho) {
			t.Errorf("memorial sem %q", trecho)
		}
	}
}

func TestDemoDeterministicaComValoresChave(t *testing.T) {
	d := DemoTexto()
	if d != DemoTexto() {
		t.Fatal("demo não é determinística")
	}
	for _, trecho := range []string{
		"11 ambientes", "Área útil 114,3 m²", "construída estimada 128,0 m²",
		"aproveitamento 42,7%", "nota de insolação 7,4 de 10",
		"implantação esquemática 11,3 × 13,5 m",
	} {
		if !strings.Contains(d, trecho) {
			t.Errorf("demo sem %q", trecho)
		}
	}
}
