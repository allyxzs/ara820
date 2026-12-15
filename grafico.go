package main

// grafico.svg do ARA 820: a planta baixa esquemática da demonstração,
// gerada pelo próprio código Go, determinística byte a byte.

import "fmt"

func GraficoSVG() string {
	amb := DemoAmbientes()
	planta := PlantaSVG(amb, 12, "Planta esquemática — casa 3 quartos com suíte (terreno 12×25 m)")
	ret := Planta(amb, 12)
	larg, prof := Dimensoes(ret)
	// mesmas constantes de PlantaSVG
	w := 92 + larg*34
	h := 92 + prof*34 + 34
	escala := 780 / w
	if s := 420 / h; s < escala {
		escala = s
	}
	dx := (820 - w*escala) / 2
	dy := (460 - h*escala) / 2
	return fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"820\" height=\"460\" viewBox=\"0 0 820 460\">\n"+
		"<rect width=\"820\" height=\"460\" fill=\"#efe7d3\"/>\n"+
		"<g transform=\"translate(%.1f %.1f) scale(%.4f)\">\n%s</g>\n</svg>\n",
		dx, dy, escala, planta)
}
