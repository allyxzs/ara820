package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func pedir(t *testing.T, caminho string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, caminho, nil)
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	return rec
}

func TestHealthEPagina(t *testing.T) {
	rec := pedir(t, "/api/health")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"ara820"`) {
		t.Fatalf("health = %d %s", rec.Code, rec.Body.String())
	}
	rec = pedir(t, "/")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "maquete") {
		t.Fatalf("página = %d", rec.Code)
	}
	if rec = pedir(t, "/nada"); rec.Code != 404 {
		t.Errorf("/nada = %d, esperado 404", rec.Code)
	}
}

func TestAPIEstudoDemo(t *testing.T) {
	rec := pedir(t, "/api/estudo")
	if rec.Code != 200 {
		t.Fatalf("/api/estudo = %d", rec.Code)
	}
	var corpo struct {
		Ambientes []ambienteJSON `json:"ambientes"`
		Indices   map[string]any `json:"indices"`
		PlantaSVG string         `json:"planta_svg"`
		Memorial  string         `json:"memorial"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if len(corpo.Ambientes) != 11 {
		t.Errorf("ambientes = %d, esperado 11", len(corpo.Ambientes))
	}
	if util, _ := corpo.Indices["area_util"].(float64); util < 114 || util > 115 {
		t.Errorf("area_util = %v", util)
	}
	if !strings.Contains(corpo.PlantaSVG, "<svg") {
		t.Error("planta_svg ausente")
	}
	if !strings.Contains(corpo.Memorial, "Memorial conceitual") {
		t.Error("memorial ausente")
	}
}

func TestAPIParametrosEPlanta(t *testing.T) {
	rec := pedir(t, "/api/estudo?quartos=2&suites=0&terreno=200&largura=10")
	var corpo struct {
		Ambientes []ambienteJSON `json:"ambientes"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if len(corpo.Ambientes) != 9 {
		t.Errorf("2 quartos sem suíte: %d ambientes, esperado 9", len(corpo.Ambientes))
	}
	rec = pedir(t, "/api/planta.svg")
	if rec.Code != 200 || !strings.HasPrefix(rec.Body.String(), "<svg") {
		t.Errorf("/api/planta.svg = %d", rec.Code)
	}
	rec = pedir(t, "/api/memorial")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "# Memorial") {
		t.Errorf("/api/memorial = %d", rec.Code)
	}
	rec = pedir(t, "/api/demo")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "114,3") {
		t.Errorf("/api/demo = %d", rec.Code)
	}
}
