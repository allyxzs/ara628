package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

func escreverJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func metodoErrado(w http.ResponseWriter, permitido string) {
	w.Header().Set("Allow", permitido)
	escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "método não permitido, use " + permitido})
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			escreverJSON(w, http.StatusNotFound, map[string]string{"erro": "rota não encontrada"})
			return
		}
		if r.Method != http.MethodGet {
			metodoErrado(w, "GET")
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		io.WriteString(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			metodoErrado(w, "GET")
			return
		}
		escreverJSON(w, http.StatusOK, map[string]any{
			"ok": true, "agente": "ara628", "nome": "Sentinela Web", "versao": versao,
		})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			metodoErrado(w, "GET")
			return
		}
		escreverJSON(w, http.StatusOK, map[string]any{
			"simulacao": true,
			"aviso":     "dados fictícios locais de exemplo/historico.csv; nenhuma conexão externa foi feita",
			"relatorio": relatorioDemo(),
		})
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			metodoErrado(w, "POST")
			return
		}
		corpo, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "não consegui ler o corpo"})
			return
		}
		texto := strings.TrimSpace(string(corpo))
		if strings.HasPrefix(texto, "{") {
			var entrada struct {
				CSV string `json:"csv"`
			}
			if err := json.Unmarshal(corpo, &entrada); err != nil || strings.TrimSpace(entrada.CSV) == "" {
				escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": `envie {"csv":"site,momento,status,ms,hash,bytes\n..."} ou o CSV puro`})
				return
			}
			texto = entrada.CSV
		}
		regs, err := LerHistorico(strings.NewReader(texto))
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, map[string]any{"simulacao": false, "relatorio": Analisar(regs)})
	})
	return mux
}

func servir(porta int) error {
	srv := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", porta),
		Handler:           novoMux(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	fmt.Printf("ARA 628 Sentinela Web em http://127.0.0.1:%d (só local, Ctrl+C para parar)\n", porta)
	return srv.ListenAndServe()
}
