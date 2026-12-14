package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

func servir(porta int) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", paginaInicial)
	mux.HandleFunc("/api/saude", apiSaude)
	mux.HandleFunc("/api/demo", apiDemo)
	mux.HandleFunc("/api/scan", apiScan)
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 467 Protocolo — estação de telégrafo em http://%s (só nesta máquina)\n", endereco)
	return http.ListenAndServe(endereco, mux)
}

func escreveJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func metodoErrado(w http.ResponseWriter, permitido string) {
	w.Header().Set("Allow", permitido)
	escreveJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "método não permitido; use " + permitido})
}

func apiSaude(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		metodoErrado(w, "GET")
		return
	}
	escreveJSON(w, http.StatusOK, map[string]any{"ok": true, "agente": "ARA 467 Protocolo", "porta": 4670})
}

func apiDemo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		metodoErrado(w, "GET")
		return
	}
	escreveJSON(w, http.StatusOK, relatorioDemo())
}

type pedidoScan struct {
	Pasta  string `json:"pasta"`
	Antes  string `json:"antes"`
	Depois string `json:"depois"`
}

func apiScan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		metodoErrado(w, "POST")
		return
	}
	var pedido pedidoScan
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		escreveJSON(w, http.StatusBadRequest, map[string]string{"erro": "JSON inválido: " + err.Error()})
		return
	}
	var rel Relatorio
	var err error
	switch {
	case pedido.Antes != "" && pedido.Depois != "":
		rel, err = auditarComparacao(pedido.Antes, pedido.Depois)
	case pedido.Antes != "" || pedido.Depois != "":
		escreveJSON(w, http.StatusBadRequest, map[string]string{"erro": "comparação precisa de antes e depois juntos"})
		return
	case strings.TrimSpace(pedido.Pasta) != "":
		rel, err = auditarPasta(pedido.Pasta)
	default:
		escreveJSON(w, http.StatusBadRequest, map[string]string{"erro": "informe pasta, ou antes+depois"})
		return
	}
	if err != nil {
		escreveJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
		return
	}
	escreveJSON(w, http.StatusOK, rel)
}
