package main

import "fmt"

// Exemplo embutido: a loja evoluiu o contrato e quebrou quase tudo que
// podia — menos a remoção do fax, feita do jeito certo (reserved número+nome).
// Os mesmos textos vivem em exemplo/antes e exemplo/depois.

const demoAntes = `syntax = "proto3";

package loja.v1;

import "google/protobuf/timestamp.proto";

message Pedido {
  int64 id = 1;
  string email = 3;
  string telefone = 4;
  double total = 5;
  Status status = 6;
  google.protobuf.Timestamp criado_em = 7;
  repeated Item itens = 8;
  string apelido = 9;
  string fax = 11;
}

message Item {
  string sku = 1;
  int32 quantidade = 2;
}

message ObterPedidoRequest {
  int64 id = 1;
}

enum Status {
  STATUS_UNSPECIFIED = 0;
  STATUS_PAGO = 1;
  STATUS_ENVIADO = 2;
}

service Pedidos {
  rpc ObterPedido(ObterPedidoRequest) returns (Pedido) {
    option (deadline_ms) = 500;
  }
  rpc WatchPedidos(ObterPedidoRequest) returns (stream Pedido) {
    option (deadline_ms) = 30000;
  }
}
`

const demoDepois = `syntax = "proto3";

package loja.v1;

import "google/protobuf/timestamp.proto";
import "loja/cupom.proto";

message Pedido {
  reserved 11;
  reserved "fax";

  int64 id = 1;
  int32 idade = 3;
  int64 total = 5;
  Status status = 6;
  google.protobuf.Timestamp criado_em = 7;
  repeated Item itens = 8;
  string nome_curto = 9;
  string observacao = 12;
}

message Item {
  string sku = 1;
  int32 quantidade = 2;
}

message ObterPedidoRequest {
  int64 id = 1;
}

enum Status {
  STATUS_PAGO = 1;
  STATUS_ENVIADO = 2;
  STATUS_ENTREGUE = 3;
}

service Pedidos {
  rpc ObterPedido(ObterPedidoRequest) returns (Pedido) {
    option (deadline_ms) = 500;
  }
  rpc CancelarPedido(ObterPedidoRequest) returns (Pedido);
}
`

func relatorioDemo() Relatorio {
	antes := []*Arquivo{analisarProto("antes/loja.proto", demoAntes)}
	depois := []*Arquivo{analisarProto("depois/loja.proto", demoDepois)}
	achados := append(auditarVersao(depois), compararVersoes(antes, depois)...)
	return montarRelatorio("demo embutida: loja.v1 antes -> depois", depois, achados, true)
}

func rodarDemo() error {
	rel := relatorioDemo()
	imprimirRelatorio(rel)
	fmt.Println()
	fmt.Println("repare: o fax (11) saiu com reserved de número e nome — remoção exemplar, nenhum achado.")
	fmt.Println("já o número 3 era email (string) e virou idade (int32): payload antigo lido como outro campo.")
	return nil
}
