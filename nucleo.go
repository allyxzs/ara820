package main

// Núcleo do ARA 820 · Arquitetura Conceitual: programa de necessidades,
// planta baixa esquemática (SVG), áreas e índices, insolação simplificada
// por orientação e memorial conceitual em Markdown. Só stdlib, offline.

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Ambiente do programa de necessidades.
type Ambiente struct {
	Nome        string
	Area        float64 // m² úteis
	Tipo        string  // social, intimo, servico, circulacao
	Janela      float64 // área de abertura (m²)
	Orientacao  string  // orientação da janela: N, NE, L, SE, S, SO, O, NO
	Permanencia float64 // horas/dia de uso (peso da insolação)
}

// Programa monta o programa de necessidades de uma casa conceitual.
// quartos>=1; areaTerreno em m² (usada nos índices, não muda os ambientes).
func Programa(quartos int, suites bool) []Ambiente {
	if quartos < 1 {
		quartos = 1
	}
	if quartos > 6 {
		quartos = 6
	}
	amb := []Ambiente{
		{"Sala de estar/jantar", 22 + float64(quartos)*2, "social", 4.8, "L", 6},
		{"Cozinha", 9 + float64(quartos)*0.8, "servico", 1.8, "S", 3},
		{"Lavanderia", 4.5, "servico", 0.9, "S", 1},
		{"Banheiro social", 3.6, "servico", 0.6, "O", 1},
	}
	for i := 1; i <= quartos; i++ {
		nome := fmt.Sprintf("Quarto %d", i)
		area := 11.0
		orient := "L"
		if i == 1 && suites {
			nome = "Suíte principal"
			area = 15.5
		}
		if i%2 == 0 {
			orient = "N"
		}
		amb = append(amb, Ambiente{nome, area, "intimo", 2.4, orient, 8})
		if i == 1 && suites {
			amb = append(amb, Ambiente{"Banheiro da suíte", 4.2, "servico", 0.6, "N", 1})
		}
	}
	amb = append(amb,
		Ambiente{"Escritório/estudo", 8.5, "intimo", 2.0, "NE", 5},
		Ambiente{"Varanda", 7.0, "social", 6.0, "L", 2},
		Ambiente{"Circulação", 6 + float64(quartos)*1.2, "circulacao", 0.8, "N", 1},
	)
	return amb
}

// Retangulo posicionado da planta esquemática (metros, origem no canto NO).
type Retangulo struct {
	Ambiente Ambiente
	X, Y     float64
	Largura  float64
	Altura   float64
}

// Planta distribui os ambientes em faixas horizontais (shelf packing):
// cada ambiente vira um retângulo de área proporcional, com proporção
// alvo perto de 1,4:1, dentro da largura útil do lote.
func Planta(ambientes []Ambiente, larguraLote float64) []Retangulo {
	if larguraLote < 8 {
		larguraLote = 8
	}
	// sociais/serviço na frente (topo), íntimos no fundo: ordena por tipo
	ordem := map[string]int{"social": 0, "servico": 1, "circulacao": 2, "intimo": 3}
	ordenados := make([]Ambiente, len(ambientes))
	copy(ordenados, ambientes)
	sort.SliceStable(ordenados, func(i, j int) bool {
		return ordem[ordenados[i].Tipo] < ordem[ordenados[j].Tipo]
	})
	var ret []Retangulo
	x, y, alturaFaixa := 0.0, 0.0, 0.0
	for _, a := range ordenados {
		larg := math.Sqrt(a.Area * 1.4)
		alt := a.Area / larg
		if x+larg > larguraLote && x > 0 {
			y += alturaFaixa
			x, alturaFaixa = 0, 0
		}
		ret = append(ret, Retangulo{a, x, y, larg, alt})
		x += larg
		if alt > alturaFaixa {
			alturaFaixa = alt
		}
	}
	return ret
}

// Dimensoes devolve largura e profundidade ocupadas pela planta.
func Dimensoes(ret []Retangulo) (largura, profundidade float64) {
	for _, r := range ret {
		largura = math.Max(largura, r.X+r.Largura)
		profundidade = math.Max(profundidade, r.Y+r.Altura)
	}
	return
}

// Indices resume áreas e índices do estudo.
type Indices struct {
	AreaUtil       float64
	AreaConstruida float64 // útil + 12% de paredes
	AreaTerreno    float64
	Aproveitamento float64 // construída/terreno
	Iluminacao     float64 // aberturas/área útil (média ponderada)
	Ambientes      int
}

func CalcularIndices(ambientes []Ambiente, areaTerreno float64) Indices {
	var util, aberturas float64
	for _, a := range ambientes {
		util += a.Area
		aberturas += a.Janela
	}
	construida := util * 1.12
	idx := Indices{
		AreaUtil: util, AreaConstruida: construida, AreaTerreno: areaTerreno,
		Ambientes: len(ambientes),
	}
	if areaTerreno > 0 {
		idx.Aproveitamento = construida / areaTerreno
	}
	if util > 0 {
		idx.Iluminacao = aberturas / util
	}
	return idx
}

// IluminacaoAmbiente: razão abertura/piso; referência usual >= 1/8 (12,5%).
func IluminacaoAmbiente(a Ambiente) float64 {
	if a.Area == 0 {
		return 0
	}
	return a.Janela / a.Area
}

// SolDireto estima horas de sol direto na janela por orientação, num
// modelo simplificado para latitude ~-23° (sudeste do Brasil): norte
// recebe sol o ano todo, leste pega a manhã, oeste a tarde quente.
func SolDireto(orientacao string) float64 {
	switch strings.ToUpper(orientacao) {
	case "N":
		return 6.5
	case "NE":
		return 5.5
	case "L":
		return 4.5
	case "SE":
		return 3.0
	case "S":
		return 1.5
	case "SO":
		return 3.5
	case "O":
		return 4.0
	case "NO":
		return 5.5
	}
	return 0
}

// AvaliacaoSol classifica a insolação de um ambiente conforme o uso:
// quartos/escritório preferem manhã (L/NE/N); oeste à tarde penaliza.
func AvaliacaoSol(a Ambiente) (nota float64, veredito string) {
	horas := SolDireto(a.Orientacao)
	nota = horas * 1.2
	switch a.Orientacao {
	case "L", "NE", "N":
		nota += 2
	case "O", "SO":
		nota -= 2.5 // sol da tarde esquenta
	case "S":
		nota -= 1 // pouca luz direta
	}
	if nota > 10 {
		nota = 10
	}
	if nota < 0 {
		nota = 0
	}
	switch {
	case nota >= 7.5:
		veredito = "ótima"
	case nota >= 5:
		veredito = "boa"
	case nota >= 3:
		veredito = "regular"
	default:
		veredito = "fraca — rever abertura/orientação"
	}
	return
}

// NotaInsolacao: média ponderada pelas horas de permanência.
func NotaInsolacao(ambientes []Ambiente) float64 {
	var soma, pesos float64
	for _, a := range ambientes {
		nota, _ := AvaliacaoSol(a)
		soma += nota * a.Permanencia
		pesos += a.Permanencia
	}
	if pesos == 0 {
		return 0
	}
	return soma / pesos
}

var corTipo = map[string]string{
	"social":     "#e8d9b8",
	"intimo":     "#cfdcc3",
	"servico":    "#c3d4dc",
	"circulacao": "#e6e0d4",
}

func escaparXML(t string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(t)
}

// PlantaSVG desenha a planta baixa esquemática: retângulos proporcionais,
// portas (arco), janelas (traço duplo na parede da orientação), norte e
// escala. Determinística para a mesma entrada.
func PlantaSVG(ambientes []Ambiente, larguraLote float64, titulo string) string {
	ret := Planta(ambientes, larguraLote)
	larg, prof := Dimensoes(ret)
	const margem, escala = 46.0, 34.0 // px por metro
	w := int(margem*2 + larg*escala)
	h := int(margem*2 + prof*escala + 34)
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"0 0 %d %d\">\n", w, h, w, h)
	b.WriteString("<rect width=\"100%\" height=\"100%\" fill=\"#f6f1e5\"/>\n")
	// malha de papel quadriculado (1 m)
	for gx := 0.0; gx <= larg; gx++ {
		x := margem + gx*escala
		fmt.Fprintf(&b, "<line x1=\"%.0f\" y1=\"%.0f\" x2=\"%.0f\" y2=\"%.0f\" stroke=\"#e3d9c2\"/>\n", x, margem, x, margem+prof*escala)
	}
	for gy := 0.0; gy <= prof; gy++ {
		y := margem + gy*escala
		fmt.Fprintf(&b, "<line x1=\"%.0f\" y1=\"%.0f\" x2=\"%.0f\" y2=\"%.0f\" stroke=\"#e3d9c2\"/>\n", margem, y, margem+larg*escala, y)
	}
	fmt.Fprintf(&b, "<text x=\"%.0f\" y=\"30\" font-family=\"Georgia,serif\" font-size=\"19\" fill=\"#3b332a\">%s</text>\n", margem, escaparXML(titulo))
	for _, r := range ret {
		x, y := margem+r.X*escala, margem+r.Y*escala
		rw, rh := r.Largura*escala, r.Altura*escala
		fmt.Fprintf(&b, "<rect x=\"%.1f\" y=\"%.1f\" width=\"%.1f\" height=\"%.1f\" fill=\"%s\" stroke=\"#3b332a\" stroke-width=\"2.5\"/>\n",
			x, y, rw, rh, corTipo[r.Ambiente.Tipo])
		// janela: traço duplo azul na parede conforme a orientação
		jw := math.Min(rw*0.5, r.Ambiente.Janela*22)
		switch r.Ambiente.Orientacao {
		case "N", "NE", "NO":
			fmt.Fprintf(&b, "<line x1=\"%.1f\" y1=\"%.1f\" x2=\"%.1f\" y2=\"%.1f\" stroke=\"#4a7fa5\" stroke-width=\"5\"/>\n", x+rw/2-jw/2, y, x+rw/2+jw/2, y)
		case "S", "SE", "SO":
			fmt.Fprintf(&b, "<line x1=\"%.1f\" y1=\"%.1f\" x2=\"%.1f\" y2=\"%.1f\" stroke=\"#4a7fa5\" stroke-width=\"5\"/>\n", x+rw/2-jw/2, y+rh, x+rw/2+jw/2, y+rh)
		case "L":
			fmt.Fprintf(&b, "<line x1=\"%.1f\" y1=\"%.1f\" x2=\"%.1f\" y2=\"%.1f\" stroke=\"#4a7fa5\" stroke-width=\"5\"/>\n", x+rw, y+rh/2-jw/2, x+rw, y+rh/2+jw/2)
		case "O":
			fmt.Fprintf(&b, "<line x1=\"%.1f\" y1=\"%.1f\" x2=\"%.1f\" y2=\"%.1f\" stroke=\"#4a7fa5\" stroke-width=\"5\"/>\n", x, y+rh/2-jw/2, x, y+rh/2+jw/2)
		}
		// porta: arco de abertura no canto inferior esquerdo
		fmt.Fprintf(&b, "<path d=\"M %.1f %.1f A 24 24 0 0 1 %.1f %.1f\" fill=\"none\" stroke=\"#8a6d3b\" stroke-width=\"1.4\"/>\n",
			x+4, y+rh-24, x+28, y+rh)
		fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%.1f\" text-anchor=\"middle\" font-family=\"Georgia,serif\" font-size=\"12.5\" fill=\"#3b332a\">%s</text>\n",
			x+rw/2, y+rh/2-2, escaparXML(r.Ambiente.Nome))
		fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%.1f\" text-anchor=\"middle\" font-family=\"monospace\" font-size=\"11\" fill=\"#7a6a52\">%s m² · jan. %s</text>\n",
			x+rw/2, y+rh/2+15, fmt1(r.Ambiente.Area), r.Ambiente.Orientacao)
	}
	// norte + escala gráfica
	nx, ny := float64(w)-40, 52.0
	fmt.Fprintf(&b, "<circle cx=\"%.0f\" cy=\"%.0f\" r=\"17\" fill=\"none\" stroke=\"#3b332a\"/><path d=\"M %.0f %.0f L %.0f %.0f L %.0f %.0f Z\" fill=\"#b3542e\"/><text x=\"%.0f\" y=\"%.0f\" text-anchor=\"middle\" font-family=\"Georgia,serif\" font-size=\"13\" fill=\"#3b332a\">N</text>\n",
		nx, ny, nx, ny-14, nx-5, ny+8, nx+5, ny+8, nx, ny+32)
	sy := margem + prof*escala + 20
	for i := 0; i < 5; i++ {
		cor := "#3b332a"
		if i%2 == 1 {
			cor = "#f6f1e5"
		}
		fmt.Fprintf(&b, "<rect x=\"%.0f\" y=\"%.0f\" width=\"%.0f\" height=\"7\" fill=\"%s\" stroke=\"#3b332a\"/>\n", margem+float64(i)*escala, sy, escala, cor)
	}
	fmt.Fprintf(&b, "<text x=\"%.0f\" y=\"%.0f\" font-family=\"monospace\" font-size=\"11\" fill=\"#7a6a52\">0 ——— 5 m · planta esquemática, sem valor de projeto executivo</text>\n", margem+5*escala+10, sy+7)
	b.WriteString("</svg>\n")
	return b.String()
}

// Memorial gera o memorial conceitual em Markdown.
func Memorial(ambientes []Ambiente, areaTerreno, larguraLote float64) string {
	idx := CalcularIndices(ambientes, areaTerreno)
	ret := Planta(ambientes, larguraLote)
	larg, prof := Dimensoes(ret)
	var b strings.Builder
	b.WriteString("# Memorial conceitual — estudo ARA 820\n\n")
	fmt.Fprintf(&b, "Casa térrea conceitual com %d ambientes, área útil de %s m² e área construída estimada de %s m² (paredes +12%%) em terreno de %s m² — aproveitamento de %s%%. Implantação esquemática de %s × %s m.\n\n",
		idx.Ambientes, fmt1(idx.AreaUtil), fmt1(idx.AreaConstruida), fmt1(areaTerreno),
		fmt1(idx.Aproveitamento*100), fmt1(larg), fmt1(prof))
	b.WriteString("## Programa de necessidades\n\n| Ambiente | Tipo | Área (m²) | Janela | Iluminação | Sol direto | Avaliação |\n|---|---|---|---|---|---|---|\n")
	for _, a := range ambientes {
		nota, veredito := AvaliacaoSol(a)
		fmt.Fprintf(&b, "| %s | %s | %s | %s (%s m²) | %s%% | %s h | %s (%s) |\n",
			a.Nome, a.Tipo, fmt1(a.Area), a.Orientacao, fmt1(a.Janela),
			fmt1(IluminacaoAmbiente(a)*100), fmt1(SolDireto(a.Orientacao)), veredito, fmt1(nota))
	}
	fmt.Fprintf(&b, "\n## Índices\n\n- Iluminação natural média (aberturas/área útil): %s%% (referência usual ≥ 12,5%% por ambiente)\n- Nota de insolação ponderada pela permanência: %s de 10\n- Aproveitamento do terreno: %s%%\n\n",
		fmt1(idx.Iluminacao*100), fmt1(NotaInsolacao(ambientes)), fmt1(idx.Aproveitamento*100))
	b.WriteString("## Diretrizes\n\n- Setor social voltado ao leste (sol da manhã) e íntimo protegido do sol da tarde.\n- Aberturas de serviço ao sul, com ventilação cruzada pela circulação.\n- Estudo conceitual gerado localmente pelo ARA 820 — não substitui projeto de arquiteto(a) nem aprovação municipal.\n")
	return b.String()
}

func fmt1(v float64) string {
	return strings.Replace(fmt.Sprintf("%.1f", v), ".", ",", 1)
}
func fmt2(v float64) string {
	return strings.Replace(fmt.Sprintf("%.2f", v), ".", ",", 1)
}

// Demo fixa: casa de 3 quartos com suíte, terreno 12×25 m (300 m²).
func DemoAmbientes() []Ambiente { return Programa(3, true) }

func DemoTexto() string {
	amb := DemoAmbientes()
	idx := CalcularIndices(amb, 300)
	ret := Planta(amb, 12)
	larg, prof := Dimensoes(ret)
	var b strings.Builder
	b.WriteString("ARA 820 · Arquitetura Conceitual — demonstração fixa (offline)\n\n")
	b.WriteString("Estudo: casa térrea, 3 quartos (1 suíte), terreno 12×25 m (300 m²)\n")
	fmt.Fprintf(&b, "Programa de necessidades (%d ambientes):\n", len(amb))
	for _, a := range amb {
		nota, veredito := AvaliacaoSol(a)
		fmt.Fprintf(&b, "  %-22s %6s m² · %-10s · janela %s (%s m², iluminação %s%%) · sol %s h · %s (%s)\n",
			a.Nome, fmt1(a.Area), a.Tipo, a.Orientacao, fmt1(a.Janela),
			fmt1(IluminacaoAmbiente(a)*100), fmt1(SolDireto(a.Orientacao)), veredito, fmt1(nota))
	}
	fmt.Fprintf(&b, "\nÁrea útil %s m² · construída estimada %s m² (+12%% paredes) · aproveitamento %s%% do terreno\n",
		fmt1(idx.AreaUtil), fmt1(idx.AreaConstruida), fmt1(idx.Aproveitamento*100))
	fmt.Fprintf(&b, "Iluminação média %s%% · nota de insolação %s de 10 · implantação esquemática %s × %s m\n",
		fmt1(idx.Iluminacao*100), fmt1(NotaInsolacao(amb)), fmt1(larg), fmt1(prof))
	return b.String()
}
