# Changelog

## 1.0.0 — 2026-12-14

- Lançamento do ARA 467 Protocolo: auditor local de schemas Protobuf/gRPC em Go (stdlib apenas), porta 4670 só em 127.0.0.1.
- Parser textual próprio de `.proto` (proto2/proto3): packages, mensagens aninhadas, campos com `map`/`oneof`/`json_name`, enums, services/rpcs com streaming e prazo declarado, `reserved` de número e nome.
- Regras de uma versão: número duplicado, faixa proibida 19000–19999, `reserved` colidindo, enum proto3 sem zero, nomes fora do padrão, `json_name` colidindo, `required` em proto3, chave de `map` inválida, import não usado/ausente, rpc sem prazo, fluxo suspeito e streaming bidirecional.
- Comparação antes/depois: número reutilizado (crítico), remoção sem `reserved`, quebra de wire por tipo, cardinalidade, renomeação, enum/rpc/mensagem removidos, package mudado e `reserved` removido — cada achado com severidade e compatibilidade atingida (wire/json/fonte).
- Demo determinística `loja.v1` antes → depois: 9 achados, nota 26/100, CONTRATO ROMPIDO; `exemplo/antes` e `exemplo/depois` reproduzem os mesmos valores.
- Estação de telégrafo web offline: fita perfurada com os campos, manipulador Morse que avança a fita (som opcional desligado por padrão), formulário de telegrama com os achados e API JSON 200/400/404/405.
- README com GIF no topo, logo, gráfico gerado pelo próprio código (byte a byte), demo.gif/print.png 820×460 via Pillow, testes `go test`, Makefile e CI ubuntu-24.04.
