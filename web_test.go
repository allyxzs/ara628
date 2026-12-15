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

func TestHealthEUI(t *testing.T) {
	rec := pedir(t, "GET", "/api/health", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"ara628"`) {
		t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
	}
	rec = pedir(t, "GET", "/", "")
	corpo := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(corpo, "Sentinela Web") ||
		!strings.Contains(corpo, "guarita") || !strings.Contains(corpo, "radar") ||
		!strings.Contains(corpo, "holofote") || !strings.Contains(corpo, "/api/analisar") {
		t.Fatalf("UI incompleta: %d", rec.Code)
	}
}

func TestAPIDemo(t *testing.T) {
	rec := pedir(t, "GET", "/api/demo", "")
	if rec.Code != 200 {
		t.Fatalf("demo: %d", rec.Code)
	}
	var d struct {
		Simulacao bool      `json:"simulacao"`
		Relatorio Relatorio `json:"relatorio"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	if !d.Simulacao || d.Relatorio.TotalRegistros != 180 || d.Relatorio.UptimePct != 95.56 {
		t.Fatalf("demo JSON errada: %+v", d)
	}
}

func TestAPIAnalisarJSONECSVPuro(t *testing.T) {
	csv := "site,momento,status,ms,hash,bytes\na,agora,200,100,h1,10\na,depois,503,0,,0\n"
	rec := pedir(t, "POST", "/api/analisar", `{"csv":`+strconvQuote(csv)+`}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"uptime_pct": 50`) {
		t.Fatalf("analisar JSON: %d %s", rec.Code, rec.Body.String())
	}
	rec = pedir(t, "POST", "/api/analisar", csv)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"fora do ar"`) {
		t.Fatalf("analisar CSV puro: %d %s", rec.Code, rec.Body.String())
	}
}

func strconvQuote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func TestAPIErros(t *testing.T) {
	if rec := pedir(t, "POST", "/api/analisar", "não é csv"); rec.Code != http.StatusBadRequest {
		t.Fatalf("CSV inválido deveria dar 400, deu %d", rec.Code)
	}
	if rec := pedir(t, "GET", "/api/analisar", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET analisar deveria dar 405, deu %d", rec.Code)
	}
	if rec := pedir(t, "GET", "/nada", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("rota desconhecida deveria dar 404, deu %d", rec.Code)
	}
	if rec := pedir(t, "POST", "/api/health", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST health deveria dar 405, deu %d", rec.Code)
	}
}
