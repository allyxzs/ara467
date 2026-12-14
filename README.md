# ARA 467 · Protocolo

![ARA 467 Protocolo em ação: a fita perfurada avançando na estação de telégrafo](assets/demo.gif)

![Logo do ARA 467](assets/logo.svg)

**Campo numerado, contrato respeitado.**

O Protocolo é o agente especialista da família ARA 4xx que audita **schemas Protobuf/gRPC e a evolução deles** — arquivos `.proto` locais, proto2 e proto3. Ele roda 100% na sua máquina: **nenhuma rede, nenhum `.proto` é compilado nem executado** — só leitura de texto com um parser próprio. É a conferência que você faz *antes* de o payload antigo em produção descobrir a quebra por você.

## O que ele inventaria e aponta

Inventário completo: packages, messages (inclusive aninhadas), fields (com `map`, `oneof`, `json_name`), enums, services e rpcs (com streaming e prazo declarado).

**Numa versão só:**

- **Número duplicado** na mesma mensagem — no wire, os dois campos são o mesmo.
- **Faixa proibida 19000–19999** (reservada pela implementação do Protobuf) e número fora de 1–536870911.
- **`reserved` colidindo** com campo/valor vivo, por número ou por nome; faixa reservada invertida.
- **Enum proto3 sem valor zero**; valor duplicado sem `allow_alias`.
- **Nomes fora do padrão**: campo em `snake_case`, mensagem/enum/service em `CamelCase`, valor de enum em `SCREAMING_SNAKE_CASE`; `json_name` colidindo entre campos.
- **`required` em proto3**, **chave de `map` inválida** (só inteiros, bool e string).
- **Import não usado** e **tipo qualificado sem import** que o traga.
- **Rpc sem prazo declarado** na convenção do projeto (`option (deadline_ms) = …;`), **nome que sugere fluxo** (`Watch`, `Stream`, `Upload`…) em rpc unário, e **streaming bidirecional** sinalizado para revisão.

**Comparando duas versões (antes → depois):**

- **Número reutilizado** (crítico): o número era um campo e virou outro — payload antigo é lido como outra coisa.
- **Campo removido sem `reserved`** de número *e* nome (reserva parcial também é apontada; remoção exemplar não gera achado).
- **Mudança de tipo que quebra o wire** (grupo varint/zigzag/32bits/64bits/len) vs. mudança dentro do grupo (bytes aguentam, semântica e JSON talvez não).
- **Cardinalidade mudada** (`repeated` ↔ singular), **campo renomeado** (wire aguenta, JSON e código gerado quebram).
- **Enum**: valor removido sem reserva, número de enum reutilizado, enum removido.
- **Mensagem/rpc removidos**, **streaming ou tipos do rpc mudados**, **package mudado**, **`reserved` que sumiu** sem campo novo.

Cada achado traz severidade (crítico/alto/médio/baixo), **compatibilidade atingida** (`wire`, `json`, `fonte`), arquivo:linha, evidência e correção sugerida. A nota vai de 0 a 100 (crítico −20, alto −10, médio −5, baixo −2) com veredito: `CONTRATO FIRME`, `REVISAR A FITA`, `LINHA RUIDOSA` ou `CONTRATO ROMPIDO`.

## Demo (evolução fictícia embutida)

```sh
./bin/ara467 demo
```

A demo compara o `loja.v1` de antes com o de depois. A loja quebrou quase tudo que podia — menos a remoção do fax, feita do jeito certo:

```text
ARA 467 Protocolo — demo embutida: loja.v1 antes -> depois
modo: comparação antes/depois (inventário da versão nova)
inventário: 1 arquivo(s), 1 pacote(s), 3 mensagem(ns), 11 campo(s), 1 enum(s), 1 serviço(s), 2 rpc(s)
nota 26/100 — CONTRATO ROMPIDO (críticos 1, altos 4, médios 2, baixos 2)

[CRITICO|wire] numero-reutilizado — loja.v1.Pedido.idade (depois/loja.proto:13)
  número 3 era "email" (string) e virou "idade" (int32): payload antigo será lido como outro campo
[ALTO|wire] campo-removido-sem-reserved — loja.v1.Pedido.telefone
  campo "telefone" (4, string) removido sem reserved: o número fica livre para reuso acidental
[ALTO|wire] tipo-quebra-wire — loja.v1.Pedido.total
  tipo de "total" mudou de double (64bits) para int64 (varint)
[ALTO|wire+json] enum-sem-zero — loja.v1.Status
[ALTO|fonte] rpc-removido — Pedidos.WatchPedidos
[MEDIO|json+fonte] campo-renomeado — apelido virou nome_curto
[MEDIO|wire+json] enum-valor-removido-sem-reserved — STATUS_UNSPECIFIED
[BAIXO|fonte] import-nao-usado — loja/cupom.proto
[BAIXO|fonte] rpc-sem-prazo — Pedidos.CancelarPedido
```

São **9 achados, nota 26/100**. Repare no que *não* aparece: o `fax = 11` saiu com `reserved 11;` e `reserved "fax";` — remoção exemplar, nenhum achado. Os mesmos textos estão em [`exemplo/antes`](exemplo/antes) e [`exemplo/depois`](exemplo/depois), e `./bin/ara467 scan exemplo` reproduz os mesmos números.

![Print da estação de telégrafo com a fita dos campos e o telegrama de achados](assets/print.png)

![Gráfico de achados da demo por severidade e compatibilidade](assets/grafico.svg)

## Como rodar

Pré-requisito: Go 1.22+ (stdlib apenas, `go.mod` sem dependências). O lançador compila o binário na primeira chamada.

```sh
./bin/ara467 demo                                  # evolução fictícia embutida
./bin/ara467 scan caminho/dos/schemas              # audita uma pasta de .proto
./bin/ara467 scan caminho/dos/schemas --json       # idem, em JSON
./bin/ara467 scan --antes v1 --depois v2           # compara duas versões
./bin/ara467 scan projeto                          # com subpastas antes/ e depois/, compara sozinho
./bin/ara467 serve                                 # estação web em 127.0.0.1:4670
./bin/ara467 grafico assets/grafico.svg            # regenera o gráfico (byte a byte)
./bin/ara467 help
```

Também há `make test`, `make demo`, `make serve`, `make grafico`, `make check` e `make assets` (este último regenera GIF/print via Pillow).

## Estação de telégrafo (web)

`./bin/ara467 serve` sobe a interface **só em `127.0.0.1:4670`**, 100% offline (sem CDN, sem fontes externas): uma estação de telégrafo antiga, com fios e isoladores de vidro, **fita de papel perfurada** correndo com os campos da versão nova como furos numerados (vermelho = campo com achado), **manipulador Morse de latão** que faz a fita avançar ao clicar (som opcional via WebAudio local, **desligado por padrão**), bobina de fita e o **formulário de telegrama** pautado com carimbo de data e os achados carimbados por severidade. Clicar num furo mostra o campo no formulário; clicar num achado abre detalhe e correção. Dá para auditar outra pasta (ou antes/depois) pelo formulário no fim da página.

API JSON:

| Rota | Método | O que faz |
| --- | --- | --- |
| `/` | GET | a estação de telégrafo |
| `/api/saude` | GET | `{"ok":true,"agente":"ARA 467 Protocolo","porta":4670}` |
| `/api/demo` | GET | relatório completo da demo |
| `/api/scan` | POST | `{"pasta":"…"}` ou `{"antes":"…","depois":"…"}` → relatório |

Erros seguem o padrão da família: 400 para pedido inválido, 404 para rota desconhecida, 405 para método errado.

## Testes

```sh
make test    # go vet + go test
make check   # testes + gráfico byte a byte + demo
```

A suíte cobre o parser (aninhamento, `map`, `oneof`, `json_name`, `reserved`, streaming, prazo), cada regra de uma versão, o contrato limpo sem falso positivo, as evoluções da comparação (tipo dentro/fora do grupo wire, cardinalidade, reserva parcial, remoção exemplar), as âncoras exatas da demo e do `exemplo/`, o gráfico determinístico e a API (200/400/404/405).

## Estrutura

```text
bin/ara467            lançador (compila na primeira chamada)
protocolo.go          parser .proto + regras + comparação + relatório
demo.go               evolução fictícia embutida (antes/depois)
main.go               CLI demo/scan/serve/grafico/help
web.go                API JSON em 127.0.0.1:4670
pagina.go             estação de telégrafo (HTML/CSS/JS offline)
grafico.go            gráfico SVG determinístico
protocolo_test.go     testes (go test)
exemplo/antes|depois  os .proto da demo em disco
assets/               logo, gráfico, demo.gif e print.png (820×460)
tools/make_assets.py  gera GIF/print via Pillow, da saída real
```

## Limitações honestas

- É um **parser textual próprio**, não o `protoc` nem o `buf`: não resolve imports de verdade, não valida tudo que o compilador valida e pode se confundir com construções exóticas (custom options complexas, `extend` de proto2, aggregate options). Ele complementa — não substitui — `buf breaking`/`protoc` no CI.
- **Import usado/não usado é heurística** por qualificador e nome de arquivo; tipo sem qualificador vindo de import não é acusado de desconhecido.
- A convenção de **prazo do rpc** (`option (deadline_ms)`) é declarada do projeto: se a sua casa usa outra, a regra vira ruído baixo — trate como lembrete, não sentença.
- Comparação casa mensagens pelo nome completo (com fallback por nome simples); renomear mensagem *e* mudar package ao mesmo tempo pode aparecer como remoção + adição.
- Grupos wire são a aproximação clássica de compatibilidade; presença, `packed`, UTF-8 de `string` e semântica de enum aberto/fechado têm nuances que só teste com payload real confirma.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
