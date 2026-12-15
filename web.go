package main

// Servidor local do ARA 820: só 127.0.0.1, stdlib, sem rede externa.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

const PortaPadrao = 8200

type ambienteJSON struct {
	Nome       string  `json:"nome"`
	Area       float64 `json:"area"`
	Tipo       string  `json:"tipo"`
	Janela     float64 `json:"janela"`
	Orientacao string  `json:"orientacao"`
	Iluminacao float64 `json:"iluminacao_pct"`
	SolHoras   float64 `json:"sol_horas"`
	NotaSol    float64 `json:"nota_sol"`
	Veredito   string  `json:"veredito"`
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Largura    float64 `json:"largura"`
	Altura     float64 `json:"altura"`
}

func estudoJSON(quartos int, suites bool, areaTerreno, larguraLote float64) map[string]any {
	amb := Programa(quartos, suites)
	idx := CalcularIndices(amb, areaTerreno)
	ret := Planta(amb, larguraLote)
	larg, prof := Dimensoes(ret)
	porNome := map[string]Retangulo{}
	for _, r := range ret {
		porNome[r.Ambiente.Nome] = r
	}
	lista := make([]ambienteJSON, 0, len(amb))
	for _, a := range amb {
		nota, veredito := AvaliacaoSol(a)
		r := porNome[a.Nome]
		lista = append(lista, ambienteJSON{
			Nome: a.Nome, Area: a.Area, Tipo: a.Tipo, Janela: a.Janela,
			Orientacao: a.Orientacao, Iluminacao: IluminacaoAmbiente(a) * 100,
			SolHoras: SolDireto(a.Orientacao), NotaSol: nota, Veredito: veredito,
			X: r.X, Y: r.Y, Largura: r.Largura, Altura: r.Altura,
		})
	}
	return map[string]any{
		"quartos": quartos, "suites": suites,
		"area_terreno": areaTerreno, "largura_lote": larguraLote,
		"ambientes": lista,
		"indices": map[string]any{
			"area_util": idx.AreaUtil, "area_construida": idx.AreaConstruida,
			"aproveitamento_pct":  idx.Aproveitamento * 100,
			"iluminacao_pct":      idx.Iluminacao * 100,
			"nota_insolacao":      NotaInsolacao(amb),
			"implantacao_largura": larg, "implantacao_profundidade": prof,
			"total_ambientes": idx.Ambientes,
		},
		"planta_svg": PlantaSVG(amb, larguraLote, "Planta esquemática do estudo"),
		"memorial":   Memorial(amb, areaTerreno, larguraLote),
	}
}

func parametrosEstudo(r *http.Request) (quartos int, suites bool, area, largura float64) {
	q := r.URL.Query()
	quartos, _ = strconv.Atoi(q.Get("quartos"))
	if quartos == 0 {
		quartos = DemoQuartos
	}
	suites = q.Get("suites") != "0"
	num := func(nome string, padrao float64) float64 {
		v, err := strconv.ParseFloat(strings.Replace(q.Get(nome), ",", ".", 1), 64)
		if err != nil || v <= 0 {
			return padrao
		}
		return v
	}
	return quartos, suites, num("terreno", DemoAreaTerreno), num("largura", DemoLarguraLote)
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"ok":true,"agente":"ara820","nome":"Arquitetura Conceitual"}`)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"demo":   DemoTexto(),
			"estudo": estudoJSON(DemoQuartos, true, DemoAreaTerreno, DemoLarguraLote),
		})
	})
	mux.HandleFunc("/api/estudo", func(w http.ResponseWriter, r *http.Request) {
		quartos, suites, area, largura := parametrosEstudo(r)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(estudoJSON(quartos, suites, area, largura))
	})
	mux.HandleFunc("/api/planta.svg", func(w http.ResponseWriter, r *http.Request) {
		quartos, suites, _, largura := parametrosEstudo(r)
		w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
		fmt.Fprint(w, PlantaSVG(Programa(quartos, suites), largura, "Planta esquemática do estudo"))
	})
	mux.HandleFunc("/api/memorial", func(w http.ResponseWriter, r *http.Request) {
		quartos, suites, area, largura := parametrosEstudo(r)
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		fmt.Fprint(w, Memorial(Programa(quartos, suites), area, largura))
	})
	return mux
}

func servir(porta int) error {
	fmt.Printf("ARA 820 · Arquitetura Conceitual — ateliê de maquetes em http://127.0.0.1:%d/ (Ctrl+C para fechar)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), novoMux())
}
