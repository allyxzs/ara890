package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func pedir(t *testing.T, metodo, caminho, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	var leitor *strings.Reader
	if corpo != "" {
		leitor = strings.NewReader(corpo)
	} else {
		leitor = strings.NewReader("")
	}
	req := httptest.NewRequest(metodo, caminho, leitor)
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	return rec
}

func TestHealthEDemo(t *testing.T) {
	rec := pedir(t, "GET", "/api/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("health: status %d", rec.Code)
	}
	var health map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil {
		t.Fatal(err)
	}
	if health["agente"] != "ara890" || health["porta"] != float64(8900) || health["ok"] != true {
		t.Fatalf("health inesperado: %v", health)
	}

	rec = pedir(t, "GET", "/api/demo", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("demo: status %d", rec.Code)
	}
	var demo struct {
		Plano   Plano          `json:"plano"`
		Modelos []modeloResumo `json:"modelos"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &demo); err != nil {
		t.Fatal(err)
	}
	if demo.Plano.Modelo != "tsuru" || len(demo.Modelos) != len(Modelos()) {
		t.Fatalf("demo inesperada: %+v", demo.Plano)
	}
}

func TestPlanejarViaAPI(t *testing.T) {
	rec := pedir(t, "POST", "/api/planejar",
		`{"modelo":"sapo","papelCm":15,"experiencia":"iniciante","quantidade":3}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("planejar: status %d, corpo %s", rec.Code, rec.Body)
	}
	var plano Plano
	if err := json.Unmarshal(rec.Body.Bytes(), &plano); err != nil {
		t.Fatal(err)
	}
	if plano.Nome != "Sapo saltador" || len(plano.Passos) != 6 {
		t.Fatalf("plano inesperado: %+v", plano)
	}

	rec = pedir(t, "POST", "/api/planejar", `{"modelo":"dragao","papelCm":15,"quantidade":1}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("modelo desconhecido deveria ser 400, veio %d", rec.Code)
	}
	rec = pedir(t, "GET", "/api/planejar", "")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET no planejar deveria ser 405, veio %d", rec.Code)
	}
}

func TestCaixaViaAPI(t *testing.T) {
	rec := pedir(t, "POST", "/api/caixa", `{"comprimento":8,"largura":6,"altura":4,"aba":1}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("caixa: status %d, corpo %s", rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), `"cabeA4":true`) {
		t.Fatalf("resposta da caixa inesperada: %s", rec.Body)
	}
}

func TestPaginaEMesaComTsuru(t *testing.T) {
	rec := pedir(t, "GET", "/", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("página: status %d", rec.Code)
	}
	corpo := rec.Body.String()
	for _, trecho := range []string{"Mesa de Dobrar", "tsuru", "folha", "diagrama"} {
		if !strings.Contains(corpo, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
	rec = pedir(t, "GET", "/nada", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("rota desconhecida deveria ser 404, veio %d", rec.Code)
	}
}
