package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func regrasDe(rel Relatorio) map[string]int {
	m := map[string]int{}
	for _, a := range rel.Achados {
		m[a.Regra]++
	}
	return m
}

func auditarTexto(t *testing.T, conteudo string) Relatorio {
	t.Helper()
	arq := analisarProto("teste.proto", conteudo)
	return montarRelatorio("teste", []*Arquivo{arq}, auditarVersao([]*Arquivo{arq}), false)
}

func TestDemoAncoras(t *testing.T) {
	rel := relatorioDemo()
	if rel.Nota != 26 || rel.Veredito != "CONTRATO ROMPIDO" {
		t.Fatalf("nota/veredito = %d/%s, esperado 26/CONTRATO ROMPIDO", rel.Nota, rel.Veredito)
	}
	if len(rel.Achados) != 9 || rel.Criticos != 1 || rel.Altos != 4 || rel.Medios != 2 || rel.Baixos != 2 {
		t.Fatalf("achados = %d (c%d a%d m%d b%d), esperado 9 (1/4/2/2)",
			len(rel.Achados), rel.Criticos, rel.Altos, rel.Medios, rel.Baixos)
	}
	esperadas := map[string]int{
		"numero-reutilizado": 1, "campo-removido-sem-reserved": 1, "tipo-quebra-wire": 1,
		"enum-sem-zero": 1, "rpc-removido": 1, "campo-renomeado": 1,
		"enum-valor-removido-sem-reserved": 1, "import-nao-usado": 1, "rpc-sem-prazo": 1,
	}
	regras := regrasDe(rel)
	for regra, total := range esperadas {
		if regras[regra] != total {
			t.Errorf("regra %s = %d, esperado %d (todas: %v)", regra, regras[regra], total, regras)
		}
	}
	inv := rel.Inventario
	if inv.Arquivos != 1 || inv.Pacotes != 1 || inv.Mensagens != 3 || inv.Campos != 11 ||
		inv.Enums != 1 || inv.Servicos != 1 || inv.RPCs != 2 {
		t.Errorf("inventário = %+v, esperado 1/1/3/11/1/1/2", inv)
	}
	// fax removido com reserved completo não gera achado
	for _, a := range rel.Achados {
		if strings.Contains(a.Alvo, "fax") {
			t.Errorf("remoção exemplar do fax gerou achado: %+v", a)
		}
	}
}

func TestExemploEmDiscoIgualDemo(t *testing.T) {
	rel, err := auditarPasta("exemplo")
	if err != nil {
		t.Fatal(err)
	}
	demo := relatorioDemo()
	if rel.Nota != demo.Nota || len(rel.Achados) != len(demo.Achados) {
		t.Fatalf("exemplo nota/achados = %d/%d, demo = %d/%d", rel.Nota, len(rel.Achados), demo.Nota, len(demo.Achados))
	}
	if !rel.Comparacao {
		t.Error("exemplo/ com antes+depois deveria disparar comparação")
	}
}

func TestParserInventario(t *testing.T) {
	arq := analisarProto("x.proto", `syntax = "proto3";
package loja.v2;
import public "google/protobuf/timestamp.proto";
message Pedido {
  message Item { string sku = 1; }
  enum Origem { ORIGEM_UNSPECIFIED = 0; }
  map<string, int32> contagens = 1;
  oneof pagamento { string cartao = 2; string pix = 3; }
  repeated .loja.v2.Pedido.Item itens = 4;
  optional string apelido = 5 [json_name = "apelidoCurto"];
  reserved 9 to 11, 15;
  reserved "legado";
}
service Loja { rpc Obter(Pedido) returns (stream Pedido) { option (deadline_ms) = 100; } }
`)
	if arq.Sintaxe != "proto3" || arq.Pacote != "loja.v2" || len(arq.Imports) != 1 {
		t.Fatalf("cabeçalho = %+v", arq)
	}
	if len(arq.Mensagens) != 2 || len(arq.Enums) != 1 || len(arq.Servicos) != 1 {
		t.Fatalf("mensagens/enums/serviços = %d/%d/%d", len(arq.Mensagens), len(arq.Enums), len(arq.Servicos))
	}
	pedido := arq.Mensagens[0]
	if len(pedido.Campos) != 5 || len(pedido.Reservados) != 2 || len(pedido.NomesReservados) != 1 {
		t.Fatalf("pedido campos/reservados = %d/%v/%v", len(pedido.Campos), pedido.Reservados, pedido.NomesReservados)
	}
	if pedido.Campos[0].Tipo != "map<string,int32>" || pedido.Campos[0].Rotulo != "map" {
		t.Errorf("map = %+v", pedido.Campos[0])
	}
	if pedido.Campos[4].JSONName != "apelidoCurto" {
		t.Errorf("json_name = %q", pedido.Campos[4].JSONName)
	}
	rpc := arq.Servicos[0].RPCs[0]
	if !rpc.StreamSaida || rpc.StreamEntrada || !rpc.Prazo {
		t.Errorf("rpc = %+v", rpc)
	}
}

func TestRegrasUmaVersao(t *testing.T) {
	rel := auditarTexto(t, `syntax = "proto3";
package loja.v1;
message Pedido {
  reserved 7;
  reserved "nome";
  int64 id = 1;
  string email = 1;
  string nome = 2;
  int32 legado = 19000;
  required string obrigatorio = 3;
  string NomeCliente = 4;
  map<float, string> precos = 5;
  string codigo = 7;
  string meu_campo = 8;
  string meuCampo = 9 [json_name = "meuCampo"];
}
enum Status { STATUS_PAGO = 1; STATUS_PAGO_DE_NOVO = 1; pago = 2; }
service pedidos {
  rpc WatchTudo(Pedido) returns (Pedido);
  rpc Conversa(stream Pedido) returns (stream Pedido) { option (deadline_ms) = 10; }
}
`)
	regras := regrasDe(rel)
	esperadas := []string{"numero-duplicado", "reserved-colide", "faixa-proibida", "required-proto3",
		"nome-campo", "mapa-chave-invalida", "enum-sem-zero", "enum-valor-duplicado", "nome-enum-valor",
		"nome-servico", "rpc-sem-prazo", "rpc-fluxo-suspeito", "rpc-streaming-bidirecional"}
	for _, regra := range esperadas {
		if regras[regra] == 0 {
			t.Errorf("regra %s não disparou (todas: %v)", regra, regras)
		}
	}
	if regras["reserved-colide"] != 2 { // número 7 e nome "nome"
		t.Errorf("reserved-colide = %d, esperado 2", regras["reserved-colide"])
	}
}

func TestSemFalsoPositivo(t *testing.T) {
	rel := auditarTexto(t, `syntax = "proto3";
package loja.v1;
import "google/protobuf/timestamp.proto";
message Pedido {
  reserved 9;
  reserved "fax";
  int64 id = 1;
  string email_cliente = 2;
  google.protobuf.Timestamp criado_em = 3;
  Status status = 4;
}
enum Status {
  STATUS_UNSPECIFIED = 0;
  STATUS_PAGO = 1;
}
service Pedidos {
  rpc ObterPedido(Pedido) returns (Pedido) { option (deadline_ms) = 500; }
}
`)
	if len(rel.Achados) != 0 {
		t.Fatalf("contrato limpo gerou achados: %+v", rel.Achados)
	}
	if rel.Nota != 100 || rel.Veredito != "CONTRATO FIRME" {
		t.Errorf("nota/veredito = %d/%s", rel.Nota, rel.Veredito)
	}
}

func TestComparacaoEvolucoes(t *testing.T) {
	antes := []*Arquivo{analisarProto("a.proto", `syntax = "proto3";
package loja.v1;
message Pedido {
  reserved 20;
  int64 id = 1;
  int32 quantidade = 2;
  string nota = 3;
  repeated string tags = 4;
  string cupom = 5;
}
`)}
	depois := []*Arquivo{analisarProto("d.proto", `syntax = "proto3";
package loja.v1;
message Pedido {
  int64 id = 1;
  int64 quantidade = 2;
  bytes nota = 3;
  string tags = 4;
  reserved 5;
}
`)}
	rel := montarRelatorio("cmp", depois, compararVersoes(antes, depois), true)
	regras := regrasDe(rel)
	// int32->int64 mesmo grupo varint; string->bytes mesmo grupo len
	if regras["tipo-mudado"] != 2 || regras["tipo-quebra-wire"] != 0 {
		t.Errorf("tipo-mudado/quebra = %d/%d (%v)", regras["tipo-mudado"], regras["tipo-quebra-wire"], regras)
	}
	if regras["cardinalidade-mudada"] != 1 {
		t.Errorf("cardinalidade-mudada = %d", regras["cardinalidade-mudada"])
	}
	// cupom removido reservando só o número; reserved 20 sumiu
	if regras["remocao-reserva-parcial"] != 1 || regras["reserved-removido"] != 1 {
		t.Errorf("reserva parcial/removido = %d/%d (%v)", regras["remocao-reserva-parcial"], regras["reserved-removido"], regras)
	}
}

func TestComparacaoRemocoes(t *testing.T) {
	antes := []*Arquivo{analisarProto("a.proto", `syntax = "proto3";
package loja.v1;
message Pedido { int64 id = 1; }
message Legado { int64 id = 1; }
enum Cor { COR_UNSPECIFIED = 0; }
service Loja { rpc Obter(Pedido) returns (Pedido) { option (deadline_ms) = 1; } }
`)}
	depois := []*Arquivo{analisarProto("d.proto", `syntax = "proto3";
package loja.v2;
message Pedido { int64 id = 1; }
service Loja { rpc Obter(stream Pedido) returns (Pedido) { option (deadline_ms) = 1; } }
`)}
	rel := montarRelatorio("cmp", depois, compararVersoes(antes, depois), true)
	regras := regrasDe(rel)
	for _, regra := range []string{"pacote-mudado", "mensagem-removida", "enum-removido", "rpc-streaming-mudado"} {
		if regras[regra] != 1 {
			t.Errorf("regra %s = %d (%v)", regra, regras[regra], regras)
		}
	}
}

func TestImportAusenteETipoDesconhecido(t *testing.T) {
	rel := auditarTexto(t, `syntax = "proto3";
package loja.v1;
message Pedido {
  google.protobuf.Timestamp criado_em = 1;
  Misterio coisa = 2;
}
`)
	regras := regrasDe(rel)
	if regras["import-ausente"] != 1 {
		t.Errorf("import-ausente = %d (%v)", regras["import-ausente"], regras)
	}
}

func TestGraficoDeterministico(t *testing.T) {
	um := gerarGrafico(relatorioDemo())
	dois := gerarGrafico(relatorioDemo())
	if um != dois {
		t.Fatal("gráfico não é determinístico")
	}
	if !strings.HasSuffix(um, "</svg>\n") || !strings.Contains(um, "nota 26/100") {
		t.Error("gráfico sem newline final ou sem a nota da demo")
	}
	// byte a byte com o asset publicado, quando presente
	if dados, err := os.ReadFile(filepath.Join("assets", "grafico.svg")); err == nil {
		if string(dados) != um {
			t.Error("assets/grafico.svg difere do gerado")
		}
	}
}

func TestAPI(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			paginaInicial(w, r)
		case "/api/saude":
			apiSaude(w, r)
		case "/api/demo":
			apiDemo(w, r)
		case "/api/scan":
			apiScan(w, r)
		default:
			paginaInicial(w, r)
		}
	}))
	defer servidor.Close()

	resp, err := http.Get(servidor.URL + "/api/saude")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("saude = %v %v", resp, err)
	}
	resp.Body.Close()

	resp, err = http.Get(servidor.URL + "/api/demo")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("demo = %v %v", resp, err)
	}
	var rel Relatorio
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if rel.Nota != 26 || len(rel.Campos) != 11 {
		t.Errorf("api demo nota/campos = %d/%d", rel.Nota, len(rel.Campos))
	}

	resp, _ = http.Get(servidor.URL + "/nada")
	if resp.StatusCode != 404 {
		t.Errorf("404 esperado, veio %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp, _ = http.Post(servidor.URL+"/api/demo", "application/json", strings.NewReader("{}"))
	if resp.StatusCode != 405 {
		t.Errorf("405 esperado, veio %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp, _ = http.Post(servidor.URL+"/api/scan", "application/json", strings.NewReader("{}"))
	if resp.StatusCode != 400 {
		t.Errorf("400 esperado sem pasta, veio %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp, _ = http.Post(servidor.URL+"/api/scan", "application/json", strings.NewReader(`{"pasta":"exemplo"}`))
	if resp.StatusCode != 200 {
		t.Errorf("scan exemplo = %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp, err = http.Get(servidor.URL + "/")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("página = %v %v", resp, err)
	}
	corpo := make([]byte, 200000)
	n, _ := resp.Body.Read(corpo)
	resp.Body.Close()
	pagina := string(corpo[:n])
	for _, trecho := range []string{"manipulador", "fita", "TELEGRAMA", "isoladores", "bobina"} {
		if !strings.Contains(strings.ToLower(pagina), strings.ToLower(trecho)) {
			t.Errorf("página sem %q", trecho)
		}
	}
	for _, proibido := range []string{"http://cdn", "https://cdn", "fonts.googleapis", "<link"} {
		if strings.Contains(pagina, proibido) {
			t.Errorf("página referencia recurso externo: %s", proibido)
		}
	}
}

func TestCLIHelpEScan(t *testing.T) {
	if err := executar([]string{"--help"}); err != nil {
		t.Fatal(err)
	}
	if err := executar([]string{"scan", "exemplo", "--json"}); err != nil {
		t.Fatal(err)
	}
	if err := executar([]string{"scan", "--antes", "exemplo/antes"}); err == nil {
		t.Error("scan só com --antes deveria falhar")
	}
	if err := executar([]string{"inexistente"}); err == nil {
		t.Error("comando desconhecido deveria falhar")
	}
}
