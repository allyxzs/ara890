package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Servidor da mesa de dobrar: escuta SÓ em 127.0.0.1, sem log de acesso,
// Cache-Control: no-store.

const portaPadrao = 8900
const versao = "1.0.0"

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", paginaInicial)
	mux.HandleFunc("/api/health", apiHealth)
	mux.HandleFunc("/api/demo", apiDemo)
	mux.HandleFunc("/api/planejar", apiPlanejar)
	mux.HandleFunc("/api/caixa", apiCaixa)
	return cabecalhosSeguros(mux)
}

func cabecalhosSeguros(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy",
			"default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'self'")
		proximo.ServeHTTP(w, r)
	})
}

func servir(porta int) error {
	srv := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", porta),
		Handler:           novoMux(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	fmt.Printf("ARA 890 — mesa de dobrar posta em http://127.0.0.1:%d (só nesta máquina; Ctrl+C recolhe as folhas)\n", porta)
	return srv.ListenAndServe()
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	escreverJSON(w, status, map[string]string{"erro": msg})
}

func paginaInicial(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		erroJSON(w, http.StatusNotFound, "rota não encontrada nesta mesa de dobrar")
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		erroJSON(w, http.StatusMethodNotAllowed, "use GET nesta rota")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(paginaHTML))
}

func apiHealth(w http.ResponseWriter, r *http.Request) {
	escreverJSON(w, http.StatusOK, map[string]any{
		"ok": true, "agente": "ara890", "nome": "Origami & Papercraft",
		"porta": portaPadrao, "versao": versao,
	})
}

type modeloResumo struct {
	ID          string `json:"id"`
	Nome        string `json:"nome"`
	Dificuldade int    `json:"dificuldade"`
	Dobras      int    `json:"dobras"`
}

func apiDemo(w http.ResponseWriter, r *http.Request) {
	plano, err := Planejar(ProjetoDemo())
	if err != nil {
		erroJSON(w, http.StatusInternalServerError, err.Error())
		return
	}
	resumos := make([]modeloResumo, len(Modelos()))
	for i, m := range Modelos() {
		resumos[i] = modeloResumo{m.ID, m.Nome, m.Dificuldade, len(m.Passos)}
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"plano": plano, "modelos": resumos,
	})
}

func lerJSON(w http.ResponseWriter, r *http.Request, destino any) bool {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		erroJSON(w, http.StatusMethodNotAllowed, "use POST nesta rota")
		return false
	}
	corpo, err := io.ReadAll(io.LimitReader(r.Body, 512*1024))
	if err != nil {
		erroJSON(w, http.StatusBadRequest, "não consegui ler o corpo do pedido")
		return false
	}
	if err := json.Unmarshal(corpo, destino); err != nil {
		erroJSON(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
		return false
	}
	return true
}

func apiPlanejar(w http.ResponseWriter, r *http.Request) {
	var projeto Projeto
	if !lerJSON(w, r, &projeto) {
		return
	}
	plano, err := Planejar(projeto)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	escreverJSON(w, http.StatusOK, plano)
}

type pedidoCaixa struct {
	Comprimento float64 `json:"comprimento"`
	Largura     float64 `json:"largura"`
	Altura      float64 `json:"altura"`
	Aba         float64 `json:"aba"`
}

func apiCaixa(w http.ResponseWriter, r *http.Request) {
	var pedido pedidoCaixa
	if !lerJSON(w, r, &pedido) {
		return
	}
	if pedido.Aba == 0 {
		pedido.Aba = 1
	}
	planificacao, err := PlanificarCaixa(pedido.Comprimento, pedido.Largura, pedido.Altura, pedido.Aba)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"planificacao": planificacao, "svg": planificacao.SVG(),
	})
}
