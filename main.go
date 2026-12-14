package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const ajuda = `ARA 467 Protocolo — auditor local de schemas Protobuf/gRPC
Campo numerado, contrato respeitado.

Uso:
  ara467 demo                          audita a evolução fictícia embutida (antes -> depois)
  ara467 scan <pasta> [--json]         audita os .proto de uma pasta local
                                       (se houver subpastas antes/ e depois/, compara as versões)
  ara467 scan --antes <pasta> --depois <pasta> [--json]
                                       compara duas versões do contrato
  ara467 serve [--porta 4670]          estação de telégrafo web em 127.0.0.1:4670
  ara467 grafico [caminho.svg]         gera o gráfico de achados da demo
  ara467 help                          esta ajuda

Tudo local: nenhuma rede, nenhum .proto é compilado nem executado — só leitura de texto.
`

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func executar(args []string) error {
	if len(args) == 0 {
		fmt.Print(ajuda)
		return nil
	}
	switch args[0] {
	case "help", "--help", "-h":
		fmt.Print(ajuda)
		return nil
	case "demo":
		return rodarDemo()
	case "scan":
		return rodarScan(args[1:])
	case "serve":
		porta := 4670
		for i := 1; i < len(args); i++ {
			if args[i] == "--porta" && i+1 < len(args) {
				p, err := strconv.Atoi(args[i+1])
				if err != nil || p < 1 || p > 65535 {
					return fmt.Errorf("porta inválida: %s", args[i+1])
				}
				porta = p
				i++
			} else {
				return fmt.Errorf("argumento desconhecido: %s", args[i])
			}
		}
		return servir(porta)
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		return os.WriteFile(destino, []byte(gerarGrafico(relatorioDemo())), 0o644)
	default:
		return fmt.Errorf("comando desconhecido: %s (tente help)", args[0])
	}
}

func rodarScan(args []string) error {
	var pasta, antes, depois string
	jsonSaida := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--json":
			jsonSaida = true
		case "--antes":
			if i+1 >= len(args) {
				return fmt.Errorf("--antes precisa de uma pasta")
			}
			i++
			antes = args[i]
		case "--depois":
			if i+1 >= len(args) {
				return fmt.Errorf("--depois precisa de uma pasta")
			}
			i++
			depois = args[i]
		default:
			if pasta != "" {
				return fmt.Errorf("argumento inesperado: %s", args[i])
			}
			pasta = args[i]
		}
	}
	var rel Relatorio
	var err error
	switch {
	case antes != "" && depois != "":
		rel, err = auditarComparacao(antes, depois)
	case antes != "" || depois != "":
		return fmt.Errorf("comparação precisa de --antes e --depois juntos")
	case pasta != "":
		rel, err = auditarPasta(pasta)
	default:
		return fmt.Errorf("uso: ara467 scan <pasta> [--json]  ou  ara467 scan --antes <pasta> --depois <pasta>")
	}
	if err != nil {
		return err
	}
	if jsonSaida {
		dados, err := json.MarshalIndent(rel, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(dados))
		return nil
	}
	imprimirRelatorio(rel)
	return nil
}
