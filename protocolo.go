package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// ARA 467 Protocolo — auditor local de schemas Protobuf/gRPC.
// Parser textual próprio: só lê .proto, nunca compila nem executa o auditado.

type Faixa struct {
	Inicio int `json:"inicio"`
	Fim    int `json:"fim"`
}

type Campo struct {
	Mensagem string `json:"mensagem"`
	Nome     string `json:"nome"`
	Tipo     string `json:"tipo"`
	Rotulo   string `json:"rotulo"` // singular, optional, required, repeated, map
	Numero   int    `json:"numero"`
	JSONName string `json:"json_name"`
	Arquivo  string `json:"arquivo"`
	Linha    int    `json:"linha"`
}

type Mensagem struct {
	Nome            string   `json:"nome"`
	Completo        string   `json:"completo"`
	Arquivo         string   `json:"arquivo"`
	Linha           int      `json:"linha"`
	Campos          []Campo  `json:"campos"`
	Reservados      []Faixa  `json:"reservados"`
	NomesReservados []string `json:"nomes_reservados"`
}

type ValorEnum struct {
	Nome   string `json:"nome"`
	Numero int    `json:"numero"`
	Linha  int    `json:"linha"`
}

type Enum struct {
	Nome            string      `json:"nome"`
	Completo        string      `json:"completo"`
	Arquivo         string      `json:"arquivo"`
	Linha           int         `json:"linha"`
	Valores         []ValorEnum `json:"valores"`
	Reservados      []Faixa     `json:"reservados"`
	NomesReservados []string    `json:"nomes_reservados"`
	AllowAlias      bool        `json:"allow_alias"`
}

type RPC struct {
	Servico       string `json:"servico"`
	Nome          string `json:"nome"`
	Entrada       string `json:"entrada"`
	Saida         string `json:"saida"`
	StreamEntrada bool   `json:"stream_entrada"`
	StreamSaida   bool   `json:"stream_saida"`
	Prazo         bool   `json:"prazo_declarado"`
	Arquivo       string `json:"arquivo"`
	Linha         int    `json:"linha"`
}

type Servico struct {
	Nome    string `json:"nome"`
	Arquivo string `json:"arquivo"`
	Linha   int    `json:"linha"`
	RPCs    []RPC  `json:"rpcs"`
}

type Arquivo struct {
	Caminho   string     `json:"caminho"`
	Sintaxe   string     `json:"sintaxe"`
	Pacote    string     `json:"pacote"`
	Imports   []string   `json:"imports"`
	Mensagens []Mensagem `json:"mensagens"`
	Enums     []Enum     `json:"enums"`
	Servicos  []Servico  `json:"servicos"`
	refs      []string
}

type Achado struct {
	Regra      string `json:"regra"`
	Severidade string `json:"severidade"` // critico, alto, medio, baixo
	Compat     string `json:"compat"`     // wire, json, fonte (combinável com +)
	Arquivo    string `json:"arquivo"`
	Linha      int    `json:"linha"`
	Alvo       string `json:"alvo"`
	Detalhe    string `json:"detalhe"`
	Correcao   string `json:"correcao"`
}

type Inventario struct {
	Arquivos  int `json:"arquivos"`
	Pacotes   int `json:"pacotes"`
	Mensagens int `json:"mensagens"`
	Campos    int `json:"campos"`
	Enums     int `json:"enums"`
	Servicos  int `json:"servicos"`
	RPCs      int `json:"rpcs"`
}

type Relatorio struct {
	Origem     string     `json:"origem"`
	Comparacao bool       `json:"comparacao"`
	Inventario Inventario `json:"inventario"`
	Nota       int        `json:"nota"`
	Veredito   string     `json:"veredito"`
	Criticos   int        `json:"criticos"`
	Altos      int        `json:"altos"`
	Medios     int        `json:"medios"`
	Baixos     int        `json:"baixos"`
	PorRegra   []Contagem `json:"por_regra"`
	Achados    []Achado   `json:"achados"`
	Campos     []Campo    `json:"campos"`
}

type Contagem struct {
	Regra string `json:"regra"`
	Total int    `json:"total"`
}

// ---------- tokenizador ----------

type token struct {
	txt   string
	linha int
	str   bool
}

func tokenizar(src string) []token {
	var toks []token
	linha := 1
	i := 0
	for i < len(src) {
		c := src[i]
		switch {
		case c == '\n':
			linha++
			i++
		case c == ' ' || c == '\t' || c == '\r':
			i++
		case c == '/' && i+1 < len(src) && src[i+1] == '/':
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < len(src) && src[i+1] == '*':
			i += 2
			for i+1 < len(src) && !(src[i] == '*' && src[i+1] == '/') {
				if src[i] == '\n' {
					linha++
				}
				i++
			}
			i += 2
			if i > len(src) {
				i = len(src)
			}
		case c == '"' || c == '\'':
			aspas := c
			j := i + 1
			var sb strings.Builder
			for j < len(src) && src[j] != aspas {
				if src[j] == '\\' && j+1 < len(src) {
					j++
				}
				if src[j] == '\n' {
					linha++
				}
				sb.WriteByte(src[j])
				j++
			}
			toks = append(toks, token{sb.String(), linha, true})
			i = j + 1
		case isIdentStart(c):
			j := i
			for j < len(src) && isIdentChar(src[j]) {
				j++
			}
			toks = append(toks, token{src[i:j], linha, false})
			i = j
		case c >= '0' && c <= '9':
			j := i
			for j < len(src) && (isIdentChar(src[j]) || src[j] == '.') {
				j++
			}
			toks = append(toks, token{src[i:j], linha, false})
			i = j
		default:
			toks = append(toks, token{string(c), linha, false})
			i++
		}
	}
	return toks
}

func isIdentStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}
func isIdentChar(c byte) bool {
	return isIdentStart(c) || (c >= '0' && c <= '9')
}

// ---------- parser ----------

type parser struct {
	toks []token
	pos  int
	arq  *Arquivo
}

func (p *parser) peek() string {
	if p.pos < len(p.toks) {
		return p.toks[p.pos].txt
	}
	return ""
}
func (p *parser) peekLinha() int {
	if p.pos < len(p.toks) {
		return p.toks[p.pos].linha
	}
	if len(p.toks) > 0 {
		return p.toks[len(p.toks)-1].linha
	}
	return 1
}
func (p *parser) next() token {
	if p.pos < len(p.toks) {
		t := p.toks[p.pos]
		p.pos++
		return t
	}
	return token{"", p.peekLinha(), false}
}
func (p *parser) espera(s string) bool {
	if p.peek() == s {
		p.pos++
		return true
	}
	return false
}

// pula até ';' ou bloco equilibrado '{...}' (o que vier primeiro no nível atual)
func (p *parser) pulaSentenca() {
	for p.pos < len(p.toks) {
		t := p.next().txt
		if t == ";" {
			return
		}
		if t == "{" {
			p.pulaBloco()
			p.espera(";")
			return
		}
		if t == "}" {
			p.pos--
			return
		}
	}
}

func (p *parser) pulaBloco() { // '{' já consumido
	prof := 1
	for p.pos < len(p.toks) && prof > 0 {
		t := p.next().txt
		if t == "{" {
			prof++
		} else if t == "}" {
			prof--
		}
	}
}

// nome qualificado: [. ] ident (. ident)*
func (p *parser) nomeQualificado() string {
	var partes []string
	if p.peek() == "." {
		p.next()
	}
	for {
		t := p.next()
		if t.txt == "" {
			break
		}
		partes = append(partes, t.txt)
		if p.peek() == "." {
			p.next()
			continue
		}
		break
	}
	return strings.Join(partes, ".")
}

func analisarProto(caminho, conteudo string) *Arquivo {
	arq := &Arquivo{Caminho: caminho}
	p := &parser{toks: tokenizar(conteudo), arq: arq}
	for p.pos < len(p.toks) {
		switch p.peek() {
		case ";":
			p.next()
		case "syntax":
			p.next()
			p.espera("=")
			arq.Sintaxe = p.next().txt
			p.espera(";")
		case "package":
			p.next()
			arq.Pacote = p.nomeQualificado()
			p.espera(";")
		case "import":
			p.next()
			if p.peek() == "public" || p.peek() == "weak" {
				p.next()
			}
			arq.Imports = append(arq.Imports, p.next().txt)
			p.espera(";")
		case "message":
			p.parseMensagem("")
		case "enum":
			p.parseEnum("")
		case "service":
			p.parseServico()
		default:
			p.pulaSentenca()
		}
	}
	return arq
}

func (p *parser) completo(prefixo, nome string) string {
	partes := []string{}
	if p.arq.Pacote != "" {
		partes = append(partes, p.arq.Pacote)
	}
	if prefixo != "" {
		partes = append(partes, prefixo)
	}
	partes = append(partes, nome)
	return strings.Join(partes, ".")
}

func (p *parser) parseMensagem(prefixo string) {
	linha := p.peekLinha()
	p.next() // message
	nome := p.next().txt
	msg := Mensagem{Nome: nome, Arquivo: p.arq.Caminho, Linha: linha}
	aninhado := nome
	if prefixo != "" {
		aninhado = prefixo + "." + nome
	}
	msg.Completo = p.completo(prefixo, nome)
	if !p.espera("{") {
		p.arq.Mensagens = append(p.arq.Mensagens, msg)
		return
	}
	indice := len(p.arq.Mensagens)
	p.arq.Mensagens = append(p.arq.Mensagens, msg)
	for p.pos < len(p.toks) && p.peek() != "}" {
		switch p.peek() {
		case ";":
			p.next()
		case "message":
			p.parseMensagem(aninhado)
		case "enum":
			p.parseEnum(aninhado)
		case "oneof":
			p.next()
			p.next() // nome do oneof
			if p.espera("{") {
				for p.pos < len(p.toks) && p.peek() != "}" {
					if p.peek() == ";" {
						p.next()
						continue
					}
					if p.peek() == "option" {
						p.pulaSentenca()
						continue
					}
					p.parseCampo(indice, aninhado, "")
				}
				p.espera("}")
			}
		case "reserved":
			faixas, nomes := p.parseReserved()
			p.arq.Mensagens[indice].Reservados = append(p.arq.Mensagens[indice].Reservados, faixas...)
			p.arq.Mensagens[indice].NomesReservados = append(p.arq.Mensagens[indice].NomesReservados, nomes...)
		case "map":
			p.parseCampo(indice, aninhado, "map")
		case "option", "extend", "extensions":
			p.pulaSentenca()
		default:
			p.parseCampo(indice, aninhado, "")
		}
	}
	p.espera("}")
	p.espera(";")
}

func (p *parser) parseCampo(indice int, msgNome, forcado string) {
	linha := p.peekLinha()
	rotulo := "singular"
	tipo := ""
	if forcado == "map" {
		p.next() // map
		p.espera("<")
		chave := p.nomeQualificado()
		p.espera(",")
		valor := p.nomeQualificado()
		p.espera(">")
		tipo = "map<" + chave + "," + valor + ">"
		rotulo = "map"
		p.arq.refs = append(p.arq.refs, valor)
	} else {
		if t := p.peek(); t == "optional" || t == "required" || t == "repeated" {
			rotulo = t
			p.next()
		}
		tipo = p.nomeQualificado()
		p.arq.refs = append(p.arq.refs, tipo)
	}
	nome := p.next().txt
	if nome == "" || nome == "}" || nome == ";" {
		return
	}
	if !p.espera("=") {
		// não era campo; pula o resto da sentença
		p.pulaSentenca()
		return
	}
	neg := false
	if p.peek() == "-" {
		p.next()
		neg = true
	}
	numTok := p.next().txt
	num, _ := strconv.Atoi(numTok)
	if neg {
		num = -num
	}
	jsonName := ""
	if p.peek() == "[" {
		prof := 0
		anterior := ""
		for p.pos < len(p.toks) {
			t := p.next()
			if t.txt == "[" {
				prof++
			} else if t.txt == "]" {
				prof--
				if prof == 0 {
					break
				}
			}
			if anterior == "json_name" && t.str {
				jsonName = t.txt
			}
			if t.txt != "=" {
				anterior = t.txt
			}
		}
	}
	p.espera(";")
	if jsonName == "" {
		jsonName = jsonPadrao(nome)
	}
	campo := Campo{Mensagem: msgNome, Nome: nome, Tipo: tipo, Rotulo: rotulo,
		Numero: num, JSONName: jsonName, Arquivo: p.arq.Caminho, Linha: linha}
	p.arq.Mensagens[indice].Campos = append(p.arq.Mensagens[indice].Campos, campo)
}

func jsonPadrao(nome string) string {
	partes := strings.Split(nome, "_")
	var sb strings.Builder
	for i, parte := range partes {
		if parte == "" {
			continue
		}
		if i == 0 {
			sb.WriteString(parte)
		} else {
			sb.WriteString(strings.ToUpper(parte[:1]) + parte[1:])
		}
	}
	return sb.String()
}

func (p *parser) parseReserved() ([]Faixa, []string) {
	p.next() // reserved
	var faixas []Faixa
	var nomes []string
	for p.pos < len(p.toks) {
		t := p.next()
		if t.txt == ";" || t.txt == "}" {
			if t.txt == "}" {
				p.pos--
			}
			break
		}
		if t.txt == "," {
			continue
		}
		if t.str {
			nomes = append(nomes, t.txt)
			continue
		}
		inicio, err := strconv.Atoi(t.txt)
		if err != nil {
			continue
		}
		fim := inicio
		if p.peek() == "to" {
			p.next()
			fimTok := p.next().txt
			if fimTok == "max" {
				fim = 536870911
			} else {
				fim, _ = strconv.Atoi(fimTok)
			}
		}
		faixas = append(faixas, Faixa{inicio, fim})
	}
	return faixas, nomes
}

func (p *parser) parseEnum(prefixo string) {
	linha := p.peekLinha()
	p.next() // enum
	nome := p.next().txt
	en := Enum{Nome: nome, Arquivo: p.arq.Caminho, Linha: linha, Completo: p.completo(prefixo, nome)}
	if !p.espera("{") {
		p.arq.Enums = append(p.arq.Enums, en)
		return
	}
	for p.pos < len(p.toks) && p.peek() != "}" {
		switch p.peek() {
		case ";":
			p.next()
		case "reserved":
			faixas, nomes := p.parseReserved()
			en.Reservados = append(en.Reservados, faixas...)
			en.NomesReservados = append(en.NomesReservados, nomes...)
		case "option":
			// option allow_alias = true;
			inicio := p.pos
			p.pulaSentenca()
			for _, t := range p.toks[inicio:p.pos] {
				if t.txt == "allow_alias" {
					en.AllowAlias = true
				}
			}
		default:
			linhaV := p.peekLinha()
			nomeV := p.next().txt
			if !p.espera("=") {
				p.pulaSentenca()
				continue
			}
			neg := false
			if p.peek() == "-" {
				p.next()
				neg = true
			}
			num, _ := strconv.Atoi(p.next().txt)
			if neg {
				num = -num
			}
			if p.peek() == "[" {
				prof := 0
				for p.pos < len(p.toks) {
					t := p.next().txt
					if t == "[" {
						prof++
					} else if t == "]" {
						prof--
						if prof == 0 {
							break
						}
					}
				}
			}
			p.espera(";")
			en.Valores = append(en.Valores, ValorEnum{nomeV, num, linhaV})
		}
	}
	p.espera("}")
	p.espera(";")
	p.arq.Enums = append(p.arq.Enums, en)
}

func (p *parser) parseServico() {
	linha := p.peekLinha()
	p.next() // service
	nome := p.next().txt
	sv := Servico{Nome: nome, Arquivo: p.arq.Caminho, Linha: linha}
	if !p.espera("{") {
		p.arq.Servicos = append(p.arq.Servicos, sv)
		return
	}
	for p.pos < len(p.toks) && p.peek() != "}" {
		if p.peek() == "rpc" {
			sv.RPCs = append(sv.RPCs, p.parseRPC(nome))
		} else if p.peek() == ";" {
			p.next()
		} else {
			p.pulaSentenca()
		}
	}
	p.espera("}")
	p.espera(";")
	p.arq.Servicos = append(p.arq.Servicos, sv)
}

func (p *parser) parseRPC(servico string) RPC {
	linha := p.peekLinha()
	p.next() // rpc
	rpc := RPC{Servico: servico, Nome: p.next().txt, Arquivo: p.arq.Caminho, Linha: linha}
	p.espera("(")
	if p.peek() == "stream" {
		rpc.StreamEntrada = true
		p.next()
	}
	rpc.Entrada = p.nomeQualificado()
	p.arq.refs = append(p.arq.refs, rpc.Entrada)
	p.espera(")")
	if p.peek() == "returns" {
		p.next()
	}
	p.espera("(")
	if p.peek() == "stream" {
		rpc.StreamSaida = true
		p.next()
	}
	rpc.Saida = p.nomeQualificado()
	p.arq.refs = append(p.arq.refs, rpc.Saida)
	p.espera(")")
	if p.peek() == "{" {
		inicio := p.pos
		p.next()
		p.pulaBloco()
		for _, t := range p.toks[inicio:p.pos] {
			if t.txt == "deadline_ms" || t.txt == "prazo_ms" || t.txt == "deadline" {
				rpc.Prazo = true
			}
		}
		p.espera(";")
	} else {
		p.espera(";")
	}
	return rpc
}

// ---------- leitura de pasta ----------

func lerProtos(raiz string) ([]*Arquivo, error) {
	info, err := os.Stat(raiz)
	if err != nil {
		return nil, err
	}
	var caminhos []string
	if !info.IsDir() {
		caminhos = []string{raiz}
	} else {
		err = filepath.WalkDir(raiz, func(caminho string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if strings.HasPrefix(d.Name(), ".") && caminho != raiz {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(d.Name(), ".proto") {
				caminhos = append(caminhos, caminho)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Strings(caminhos)
	var arquivos []*Arquivo
	for _, c := range caminhos {
		dados, err := os.ReadFile(c)
		if err != nil {
			return nil, err
		}
		rel := c
		if info.IsDir() {
			if r, err := filepath.Rel(raiz, c); err == nil {
				rel = r
			}
		} else {
			rel = filepath.Base(c)
		}
		arquivos = append(arquivos, analisarProto(filepath.ToSlash(rel), string(dados)))
	}
	return arquivos, nil
}

// ---------- regras de uma versão ----------

var (
	reSnake     = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	reCamel     = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*$`)
	reScreaming = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)
)

var escalares = map[string]bool{
	"double": true, "float": true, "int32": true, "int64": true,
	"uint32": true, "uint64": true, "sint32": true, "sint64": true,
	"fixed32": true, "fixed64": true, "sfixed32": true, "sfixed64": true,
	"bool": true, "string": true, "bytes": true,
}

var chavesMapaValidas = map[string]bool{
	"int32": true, "int64": true, "uint32": true, "uint64": true,
	"sint32": true, "sint64": true, "fixed32": true, "fixed64": true,
	"sfixed32": true, "sfixed64": true, "bool": true, "string": true,
}

func grupoWire(tipo string) string {
	switch tipo {
	case "int32", "int64", "uint32", "uint64", "bool":
		return "varint"
	case "sint32", "sint64":
		return "zigzag"
	case "fixed32", "sfixed32", "float":
		return "32bits"
	case "fixed64", "sfixed64", "double":
		return "64bits"
	case "string", "bytes":
		return "len"
	default:
		if strings.HasPrefix(tipo, "map<") {
			return "len"
		}
		return "len" // mensagem embutida
	}
}

func auditarVersao(arquivos []*Arquivo) []Achado {
	var achados []Achado
	add := func(a Achado) { achados = append(achados, a) }

	definidos := map[string]bool{}
	for _, arq := range arquivos {
		for _, m := range arq.Mensagens {
			definidos[m.Nome] = true
			definidos[m.Completo] = true
		}
		for _, e := range arq.Enums {
			definidos[e.Nome] = true
			definidos[e.Completo] = true
		}
	}

	for _, arq := range arquivos {
		if arq.Sintaxe == "" {
			add(Achado{"sintaxe-ausente", "baixo", "fonte", arq.Caminho, 1, arq.Caminho,
				"sem declaração syntax; o padrão histórico é proto2, que muda semântica de presença",
				"declare syntax = \"proto3\"; (ou proto2, se for intencional)"})
		}
		if arq.Pacote == "" {
			add(Achado{"pacote-ausente", "medio", "fonte", arq.Caminho, 1, arq.Caminho,
				"sem package: nomes completos colidem fácil entre arquivos e linguagens",
				"declare um package versionado, ex.: package loja.v1;"})
		}
		for _, m := range arq.Mensagens {
			if !reCamel.MatchString(m.Nome) {
				add(Achado{"nome-mensagem", "baixo", "fonte", m.Arquivo, m.Linha, m.Completo,
					fmt.Sprintf("mensagem %q fora do padrão CamelCase", m.Nome),
					"renomeie para CamelCase (quebra fonte, não wire)"})
			}
			porNumero := map[int]Campo{}
			porJSON := map[string]Campo{}
			for _, c := range m.Campos {
				alvo := m.Completo + "." + c.Nome
				if anterior, ok := porNumero[c.Numero]; ok {
					add(Achado{"numero-duplicado", "alto", "wire", c.Arquivo, c.Linha, alvo,
						fmt.Sprintf("número %d já usado por %q na mesma mensagem: no wire os dois são o mesmo campo", c.Numero, anterior.Nome),
						"dê um número novo e livre ao campo mais recente"})
				} else {
					porNumero[c.Numero] = c
				}
				if anterior, ok := porJSON[c.JSONName]; ok && anterior.Nome != c.Nome {
					add(Achado{"json-name-colide", "medio", "json", c.Arquivo, c.Linha, alvo,
						fmt.Sprintf("json_name %q colide com o campo %q", c.JSONName, anterior.Nome),
						"defina json_name explícito e distinto em um dos campos"})
				} else {
					porJSON[c.JSONName] = c
				}
				if c.Numero >= 19000 && c.Numero <= 19999 {
					add(Achado{"faixa-proibida", "alto", "wire", c.Arquivo, c.Linha, alvo,
						fmt.Sprintf("número %d está na faixa 19000–19999, reservada pela implementação do Protobuf", c.Numero),
						"mova o campo para um número fora da faixa proibida"})
				}
				if c.Numero <= 0 || c.Numero > 536870911 {
					add(Achado{"numero-invalido", "alto", "wire", c.Arquivo, c.Linha, alvo,
						fmt.Sprintf("número %d fora do intervalo válido 1–536870911", c.Numero),
						"corrija o número do campo"})
				}
				for _, f := range m.Reservados {
					if c.Numero >= f.Inicio && c.Numero <= f.Fim {
						add(Achado{"reserved-colide", "alto", "wire", c.Arquivo, c.Linha, alvo,
							fmt.Sprintf("campo vivo %q usa o número %d, que está em reserved %d to %d", c.Nome, c.Numero, f.Inicio, f.Fim),
							"remova o número do reserved ou renumere o campo (renumerar quebra wire)"})
					}
				}
				for _, nome := range m.NomesReservados {
					if nome == c.Nome {
						add(Achado{"reserved-colide", "alto", "fonte", c.Arquivo, c.Linha, alvo,
							fmt.Sprintf("nome %q está em reserved e ao mesmo tempo é campo vivo", c.Nome),
							"retire o nome do reserved ou renomeie o campo"})
					}
				}
				if !reSnake.MatchString(c.Nome) {
					add(Achado{"nome-campo", "baixo", "fonte+json", c.Arquivo, c.Linha, alvo,
						fmt.Sprintf("campo %q fora do padrão snake_case", c.Nome),
						"use snake_case; o json_name padrão deriva dele"})
				}
				if arq.Sintaxe == "proto3" && c.Rotulo == "required" {
					add(Achado{"required-proto3", "alto", "fonte", c.Arquivo, c.Linha, alvo,
						"required não existe em proto3; o compilador recusa",
						"use optional (presença explícita) ou remova o rótulo"})
				}
				if strings.HasPrefix(c.Tipo, "map<") {
					chave := strings.TrimSuffix(strings.SplitN(strings.TrimPrefix(c.Tipo, "map<"), ",", 2)[0], ">")
					if !chavesMapaValidas[chave] {
						add(Achado{"mapa-chave-invalida", "alto", "fonte", c.Arquivo, c.Linha, alvo,
							fmt.Sprintf("chave de map %q não é permitida (só inteiros, bool e string)", chave),
							"troque a chave por um tipo inteiro, bool ou string"})
					}
				}
			}
			for _, f := range m.Reservados {
				if f.Inicio > f.Fim {
					add(Achado{"reserved-invalido", "medio", "fonte", m.Arquivo, m.Linha, m.Completo,
						fmt.Sprintf("reserved %d to %d começa depois de terminar", f.Inicio, f.Fim),
						"corrija a faixa reservada"})
				}
			}
		}
		for _, e := range arq.Enums {
			if !reCamel.MatchString(e.Nome) {
				add(Achado{"nome-enum", "baixo", "fonte", e.Arquivo, e.Linha, e.Completo,
					fmt.Sprintf("enum %q fora do padrão CamelCase", e.Nome), "renomeie para CamelCase"})
			}
			temZero := false
			porNumero := map[int]ValorEnum{}
			for _, v := range e.Valores {
				if v.Numero == 0 {
					temZero = true
				}
				if anterior, ok := porNumero[v.Numero]; ok && !e.AllowAlias {
					add(Achado{"enum-valor-duplicado", "medio", "fonte", e.Arquivo, v.Linha, e.Completo + "." + v.Nome,
						fmt.Sprintf("valor %d repetido (já é %q) sem option allow_alias", v.Numero, anterior.Nome),
						"declare option allow_alias = true; ou renumere"})
				}
				porNumero[v.Numero] = v
				if !reScreaming.MatchString(v.Nome) {
					add(Achado{"nome-enum-valor", "baixo", "fonte", e.Arquivo, v.Linha, e.Completo + "." + v.Nome,
						fmt.Sprintf("valor %q fora do padrão SCREAMING_SNAKE_CASE", v.Nome),
						"use SCREAMING_SNAKE_CASE, de preferência prefixado pelo enum"})
				}
				for _, f := range e.Reservados {
					if v.Numero >= f.Inicio && v.Numero <= f.Fim {
						add(Achado{"reserved-colide", "alto", "wire", e.Arquivo, v.Linha, e.Completo + "." + v.Nome,
							fmt.Sprintf("valor vivo %q usa %d, dentro de reserved %d to %d", v.Nome, v.Numero, f.Inicio, f.Fim),
							"retire o número do reserved ou renumere o valor"})
					}
				}
			}
			if arq.Sintaxe == "proto3" && !temZero {
				add(Achado{"enum-sem-zero", "alto", "wire+json", e.Arquivo, e.Linha, e.Completo,
					"enum proto3 sem valor 0: o padrão do campo fica sem nome e o JSON emite número cru",
					"adicione um valor *_UNSPECIFIED = 0 como primeiro valor"})
			}
		}
		for _, sv := range arq.Servicos {
			if !reCamel.MatchString(sv.Nome) {
				add(Achado{"nome-servico", "baixo", "fonte", sv.Arquivo, sv.Linha, sv.Nome,
					fmt.Sprintf("service %q fora do padrão CamelCase", sv.Nome), "renomeie para CamelCase"})
			}
			for _, rpc := range sv.RPCs {
				alvo := sv.Nome + "." + rpc.Nome
				if !rpc.Prazo {
					add(Achado{"rpc-sem-prazo", "baixo", "fonte", rpc.Arquivo, rpc.Linha, alvo,
						"rpc sem prazo declarado na convenção do projeto (option (deadline_ms))",
						"declare o prazo esperado; cliente sem deadline pendura a chamada"})
				}
				nomeBaixo := strings.ToLower(rpc.Nome)
				sugereFluxo := strings.Contains(nomeBaixo, "stream") || strings.Contains(nomeBaixo, "watch") ||
					strings.Contains(nomeBaixo, "subscribe") || strings.Contains(nomeBaixo, "upload") ||
					strings.Contains(nomeBaixo, "download")
				if sugereFluxo && !rpc.StreamEntrada && !rpc.StreamSaida {
					add(Achado{"rpc-fluxo-suspeito", "baixo", "fonte", rpc.Arquivo, rpc.Linha, alvo,
						"nome sugere fluxo contínuo, mas o rpc é unário dos dois lados",
						"confirme: ou vira stream, ou o nome está prometendo o que não entrega"})
				}
				if rpc.StreamEntrada && rpc.StreamSaida {
					add(Achado{"rpc-streaming-bidirecional", "medio", "fonte", rpc.Arquivo, rpc.Linha, alvo,
						"streaming bidirecional: o contrato mais difícil de evoluir e de testar",
						"documente o protocolo de mensagens e o fechamento dos dois lados"})
				}
			}
		}
		// imports
		for _, imp := range arq.Imports {
			if !importUsado(imp, arq.refs) {
				add(Achado{"import-nao-usado", "baixo", "fonte", arq.Caminho, 1, imp,
					fmt.Sprintf("import %q não é referenciado por nenhum tipo do arquivo", imp),
					"remova o import (protoc/buf reclamam de import morto)"})
			}
		}
		for _, ref := range arq.refs {
			if ref == "" || escalares[ref] {
				continue
			}
			if strings.Contains(ref, ".") {
				qualificador := ref[:strings.LastIndex(ref, ".")]
				if qualificador == arq.Pacote || strings.HasPrefix(arq.Pacote, qualificador+".") {
					continue
				}
				coberto := false
				for _, imp := range arq.Imports {
					if importCobre(imp, ref) {
						coberto = true
						break
					}
				}
				if !coberto && !definidos[ref] {
					add(Achado{"import-ausente", "medio", "fonte", arq.Caminho, 1, ref,
						fmt.Sprintf("tipo qualificado %q sem import que o traga", ref),
						"adicione o import do arquivo que define o tipo"})
				}
			} else if !definidos[ref] {
				// pode vir de import sem qualificador; só acusa sem nenhum import
				if len(arq.Imports) == 0 {
					add(Achado{"tipo-desconhecido", "medio", "fonte", arq.Caminho, 1, ref,
						fmt.Sprintf("tipo %q não é escalar nem está definido nos arquivos lidos", ref),
						"defina a mensagem/enum ou importe o arquivo dela"})
				}
			}
		}
	}
	return achados
}

func segmentosImport(imp string) []string {
	base := strings.TrimSuffix(imp, ".proto")
	return strings.FieldsFunc(base, func(r rune) bool { return r == '/' || r == '.' || r == '-' || r == '_' })
}

func importCobre(imp, ref string) bool {
	segmentos := segmentosImport(imp)
	partes := strings.Split(ref, ".")
	if len(partes) < 2 {
		return false
	}
	qualificador := partes[:len(partes)-1]
	if len(qualificador) > len(segmentos) {
		return false
	}
	for i, q := range qualificador {
		if segmentos[i] != q {
			return false
		}
	}
	return true
}

func importUsado(imp string, refs []string) bool {
	segmentos := segmentosImport(imp)
	ultimo := ""
	if len(segmentos) > 0 {
		ultimo = segmentos[len(segmentos)-1]
	}
	for _, ref := range refs {
		if importCobre(imp, ref) {
			return true
		}
		// tipo sem qualificador cujo nome lembra o arquivo (timestamp -> Timestamp)
		if ultimo != "" && strings.EqualFold(ref, ultimo) {
			return true
		}
	}
	return false
}

// ---------- comparação antes/depois ----------

func indiceMensagens(arquivos []*Arquivo) map[string]Mensagem {
	idx := map[string]Mensagem{}
	for _, arq := range arquivos {
		for _, m := range arq.Mensagens {
			idx[m.Completo] = m
		}
	}
	return idx
}

func reservadoNumero(faixas []Faixa, numero int) bool {
	for _, f := range faixas {
		if numero >= f.Inicio && numero <= f.Fim {
			return true
		}
	}
	return false
}

func contemNome(nomes []string, nome string) bool {
	for _, n := range nomes {
		if n == nome {
			return true
		}
	}
	return false
}

func compararVersoes(antes, depois []*Arquivo) []Achado {
	var achados []Achado
	add := func(a Achado) { achados = append(achados, a) }

	pacotesAntes := map[string]bool{}
	for _, a := range antes {
		pacotesAntes[a.Pacote] = true
	}
	for _, a := range depois {
		if a.Pacote != "" && len(pacotesAntes) > 0 && !pacotesAntes[a.Pacote] {
			add(Achado{"pacote-mudado", "alto", "wire+fonte", a.Caminho, 1, a.Pacote,
				fmt.Sprintf("package %q não existia na versão anterior: nome completo de tudo mudou", a.Pacote),
				"mantenha o package ou versione em v2 com os dois lado a lado"})
		}
	}

	msgsAntes := indiceMensagens(antes)
	msgsDepois := indiceMensagens(depois)
	// fallback por nome simples quando o completo não casa
	porNomeDepois := map[string]Mensagem{}
	for _, m := range msgsDepois {
		porNomeDepois[m.Nome] = m
	}

	for completo, mAntes := range msgsAntes {
		mDepois, ok := msgsDepois[completo]
		if !ok {
			mDepois, ok = porNomeDepois[mAntes.Nome]
		}
		if !ok {
			add(Achado{"mensagem-removida", "alto", "fonte", mAntes.Arquivo, mAntes.Linha, completo,
				"mensagem existia antes e sumiu: quem a usava quebra na compilação e no JSON",
				"mantenha a mensagem (deprecated) até todos migrarem"})
			continue
		}
		depoisPorNumero := map[int]Campo{}
		for _, c := range mDepois.Campos {
			depoisPorNumero[c.Numero] = c
		}
		for _, cAntes := range mAntes.Campos {
			alvo := completo + "." + cAntes.Nome
			cDepois, existe := depoisPorNumero[cAntes.Numero]
			if !existe {
				if reservadoNumero(mDepois.Reservados, cAntes.Numero) && contemNome(mDepois.NomesReservados, cAntes.Nome) {
					continue // remoção exemplar: número e nome reservados
				}
				if reservadoNumero(mDepois.Reservados, cAntes.Numero) || contemNome(mDepois.NomesReservados, cAntes.Nome) {
					add(Achado{"remocao-reserva-parcial", "medio", "wire", mDepois.Arquivo, mDepois.Linha, alvo,
						fmt.Sprintf("campo %q (%d) removido reservando só metade (número ou nome)", cAntes.Nome, cAntes.Numero),
						"reserve número E nome: reserved N; reserved \"nome\";"})
				} else {
					add(Achado{"campo-removido-sem-reserved", "alto", "wire", mDepois.Arquivo, mDepois.Linha, alvo,
						fmt.Sprintf("campo %q (%d, %s) removido sem reserved: o número fica livre para reuso acidental", cAntes.Nome, cAntes.Numero, cAntes.Tipo),
						fmt.Sprintf("adicione reserved %d; e reserved %q; na mensagem", cAntes.Numero, cAntes.Nome)})
				}
				continue
			}
			if cDepois.Nome != cAntes.Nome && cDepois.Tipo != cAntes.Tipo {
				add(Achado{"numero-reutilizado", "critico", "wire", cDepois.Arquivo, cDepois.Linha, completo + "." + cDepois.Nome,
					fmt.Sprintf("número %d era %q (%s) e virou %q (%s): payload antigo será lido como outro campo", cAntes.Numero, cAntes.Nome, cAntes.Tipo, cDepois.Nome, cDepois.Tipo),
					"nunca reutilize número: devolva o campo antigo ou reserve o número e use um novo"})
				continue
			}
			if cDepois.Nome != cAntes.Nome {
				add(Achado{"campo-renomeado", "medio", "json+fonte", cDepois.Arquivo, cDepois.Linha, completo + "." + cDepois.Nome,
					fmt.Sprintf("número %d renomeado de %q para %q (mesmo tipo): wire aguenta, JSON e código gerado quebram", cAntes.Numero, cAntes.Nome, cDepois.Nome),
					"mantenha json_name antigo ou trate como quebra de JSON/fonte"})
			}
			if cDepois.Tipo != cAntes.Tipo {
				gAntes, gDepois := grupoWire(cAntes.Tipo), grupoWire(cDepois.Tipo)
				if gAntes != gDepois {
					add(Achado{"tipo-quebra-wire", "alto", "wire", cDepois.Arquivo, cDepois.Linha, alvo,
						fmt.Sprintf("tipo de %q mudou de %s (%s) para %s (%s): o wire type muda e payload antigo corrompe", cAntes.Nome, cAntes.Tipo, gAntes, cDepois.Tipo, gDepois),
						"crie um campo novo com número novo e deprecie o antigo"})
				} else {
					add(Achado{"tipo-mudado", "medio", "json+fonte", cDepois.Arquivo, cDepois.Linha, alvo,
						fmt.Sprintf("tipo de %q mudou de %s para %s dentro do mesmo grupo wire (%s): bytes aguentam, semântica e JSON podem não aguentar", cAntes.Nome, cAntes.Tipo, cDepois.Tipo, gAntes),
						"confirme faixa/sinal/precisão e o formato JSON dos dois lados"})
				}
			}
			repAntes := cAntes.Rotulo == "repeated" || cAntes.Rotulo == "map"
			repDepois := cDepois.Rotulo == "repeated" || cDepois.Rotulo == "map"
			if repAntes != repDepois {
				add(Achado{"cardinalidade-mudada", "medio", "wire+json", cDepois.Arquivo, cDepois.Linha, alvo,
					fmt.Sprintf("cardinalidade de %q mudou (%s -> %s): packed encoding e JSON mudam de forma", cAntes.Nome, cAntes.Rotulo, cDepois.Rotulo),
					"prefira campo novo; se mudar, teste payload antigo dos dois lados"})
			}
		}
		// reserved que sumiu
		for _, f := range mAntes.Reservados {
			for n := f.Inicio; n <= f.Fim && n-f.Inicio < 10000; n++ {
				if _, ocupado := depoisPorNumero[n]; ocupado {
					continue // já vira numero-reutilizado/colide nas outras regras
				}
				if !reservadoNumero(mDepois.Reservados, n) {
					add(Achado{"reserved-removido", "medio", "wire", mDepois.Arquivo, mDepois.Linha, completo,
						fmt.Sprintf("número %d estava reserved e a reserva sumiu sem campo novo: a proteção contra reuso caiu", n),
						"restaure o reserved até ter certeza de que nenhum payload antigo circula"})
					break
				}
			}
		}
	}

	// enums
	enumsAntes := map[string]Enum{}
	for _, a := range antes {
		for _, e := range a.Enums {
			enumsAntes[e.Completo] = e
		}
	}
	enumsDepois := map[string]Enum{}
	for _, a := range depois {
		for _, e := range a.Enums {
			enumsDepois[e.Completo] = e
		}
	}
	for completo, eAntes := range enumsAntes {
		eDepois, ok := enumsDepois[completo]
		if !ok {
			add(Achado{"enum-removido", "alto", "fonte", eAntes.Arquivo, eAntes.Linha, completo,
				"enum existia antes e sumiu", "mantenha o enum (deprecated) até todos migrarem"})
			continue
		}
		depoisPorNumero := map[int]ValorEnum{}
		for _, v := range eDepois.Valores {
			depoisPorNumero[v.Numero] = v
		}
		for _, vAntes := range eAntes.Valores {
			vDepois, existe := depoisPorNumero[vAntes.Numero]
			if !existe {
				if reservadoNumero(eDepois.Reservados, vAntes.Numero) && contemNome(eDepois.NomesReservados, vAntes.Nome) {
					continue
				}
				add(Achado{"enum-valor-removido-sem-reserved", "medio", "wire+json", eDepois.Arquivo, eDepois.Linha, completo + "." + vAntes.Nome,
					fmt.Sprintf("valor %q (%d) removido sem reserved completo", vAntes.Nome, vAntes.Numero),
					"reserve número e nome do valor removido"})
				continue
			}
			if vDepois.Nome != vAntes.Nome {
				add(Achado{"enum-numero-reutilizado", "alto", "wire+json", eDepois.Arquivo, vDepois.Linha, completo + "." + vDepois.Nome,
					fmt.Sprintf("número %d do enum era %q e virou %q: payload antigo muda de significado", vAntes.Numero, vAntes.Nome, vDepois.Nome),
					"nunca reutilize número de enum; reserve e use um novo"})
			}
		}
	}

	// rpcs removidos / streaming mudado
	rpcsAntes := map[string]RPC{}
	for _, a := range antes {
		for _, sv := range a.Servicos {
			for _, rpc := range sv.RPCs {
				rpcsAntes[sv.Nome+"."+rpc.Nome] = rpc
			}
		}
	}
	rpcsDepois := map[string]RPC{}
	for _, a := range depois {
		for _, sv := range a.Servicos {
			for _, rpc := range sv.RPCs {
				rpcsDepois[sv.Nome+"."+rpc.Nome] = rpc
			}
		}
	}
	for nome, rpcAntes := range rpcsAntes {
		rpcDepois, ok := rpcsDepois[nome]
		if !ok {
			add(Achado{"rpc-removido", "alto", "fonte", rpcAntes.Arquivo, rpcAntes.Linha, nome,
				"rpc existia antes e sumiu: cliente antigo recebe UNIMPLEMENTED",
				"mantenha o rpc (deprecated) até os clientes migrarem"})
			continue
		}
		if rpcAntes.StreamEntrada != rpcDepois.StreamEntrada || rpcAntes.StreamSaida != rpcDepois.StreamSaida {
			add(Achado{"rpc-streaming-mudado", "alto", "wire+fonte", rpcDepois.Arquivo, rpcDepois.Linha, nome,
				"forma de streaming do rpc mudou entre as versões",
				"crie um rpc novo com outro nome em vez de mudar a forma"})
		}
		if rpcAntes.Entrada != rpcDepois.Entrada || rpcAntes.Saida != rpcDepois.Saida {
			add(Achado{"rpc-tipo-mudado", "alto", "wire+fonte", rpcDepois.Arquivo, rpcDepois.Linha, nome,
				fmt.Sprintf("tipos do rpc mudaram (%s->%s virou %s->%s)", rpcAntes.Entrada, rpcAntes.Saida, rpcDepois.Entrada, rpcDepois.Saida),
				"crie um rpc novo ou evolua as mensagens por dentro, campo a campo"})
		}
	}
	return achados
}

// ---------- relatório ----------

func montarRelatorio(origem string, arquivos []*Arquivo, achados []Achado, comparacao bool) Relatorio {
	rel := Relatorio{Origem: origem, Comparacao: comparacao, Achados: achados}
	pacotes := map[string]bool{}
	for _, arq := range arquivos {
		rel.Inventario.Arquivos++
		if arq.Pacote != "" {
			pacotes[arq.Pacote] = true
		}
		rel.Inventario.Mensagens += len(arq.Mensagens)
		rel.Inventario.Enums += len(arq.Enums)
		rel.Inventario.Servicos += len(arq.Servicos)
		for _, m := range arq.Mensagens {
			rel.Inventario.Campos += len(m.Campos)
			rel.Campos = append(rel.Campos, m.Campos...)
		}
		for _, sv := range arq.Servicos {
			rel.Inventario.RPCs += len(sv.RPCs)
		}
	}
	rel.Inventario.Pacotes = len(pacotes)
	sort.Slice(rel.Campos, func(i, j int) bool {
		if rel.Campos[i].Mensagem != rel.Campos[j].Mensagem {
			return rel.Campos[i].Mensagem < rel.Campos[j].Mensagem
		}
		return rel.Campos[i].Numero < rel.Campos[j].Numero
	})
	pesos := map[string]int{"critico": 20, "alto": 10, "medio": 5, "baixo": 2}
	nota := 100
	porRegra := map[string]int{}
	for _, a := range achados {
		nota -= pesos[a.Severidade]
		porRegra[a.Regra]++
		switch a.Severidade {
		case "critico":
			rel.Criticos++
		case "alto":
			rel.Altos++
		case "medio":
			rel.Medios++
		case "baixo":
			rel.Baixos++
		}
	}
	if nota < 0 {
		nota = 0
	}
	rel.Nota = nota
	switch {
	case nota >= 90:
		rel.Veredito = "CONTRATO FIRME"
	case nota >= 70:
		rel.Veredito = "REVISAR A FITA"
	case nota >= 40:
		rel.Veredito = "LINHA RUIDOSA"
	default:
		rel.Veredito = "CONTRATO ROMPIDO"
	}
	for regra, total := range porRegra {
		rel.PorRegra = append(rel.PorRegra, Contagem{regra, total})
	}
	sort.Slice(rel.PorRegra, func(i, j int) bool {
		if rel.PorRegra[i].Total != rel.PorRegra[j].Total {
			return rel.PorRegra[i].Total > rel.PorRegra[j].Total
		}
		return rel.PorRegra[i].Regra < rel.PorRegra[j].Regra
	})
	ordem := map[string]int{"critico": 0, "alto": 1, "medio": 2, "baixo": 3}
	sort.SliceStable(rel.Achados, func(i, j int) bool {
		if ordem[rel.Achados[i].Severidade] != ordem[rel.Achados[j].Severidade] {
			return ordem[rel.Achados[i].Severidade] < ordem[rel.Achados[j].Severidade]
		}
		return rel.Achados[i].Regra < rel.Achados[j].Regra
	})
	if rel.Achados == nil {
		rel.Achados = []Achado{}
	}
	if rel.PorRegra == nil {
		rel.PorRegra = []Contagem{}
	}
	if rel.Campos == nil {
		rel.Campos = []Campo{}
	}
	return rel
}

func auditarPasta(pasta string) (Relatorio, error) {
	// convenção: subpastas antes/ e depois/ disparam comparação
	antesDir := filepath.Join(pasta, "antes")
	depoisDir := filepath.Join(pasta, "depois")
	if ehDir(antesDir) && ehDir(depoisDir) {
		return auditarComparacao(antesDir, depoisDir)
	}
	arquivos, err := lerProtos(pasta)
	if err != nil {
		return Relatorio{}, err
	}
	if len(arquivos) == 0 {
		return Relatorio{}, fmt.Errorf("nenhum .proto encontrado em %s", pasta)
	}
	return montarRelatorio(pasta, arquivos, auditarVersao(arquivos), false), nil
}

func auditarComparacao(antesDir, depoisDir string) (Relatorio, error) {
	antes, err := lerProtos(antesDir)
	if err != nil {
		return Relatorio{}, err
	}
	depois, err := lerProtos(depoisDir)
	if err != nil {
		return Relatorio{}, err
	}
	if len(antes) == 0 || len(depois) == 0 {
		return Relatorio{}, fmt.Errorf("comparação precisa de .proto dos dois lados (%s x %s)", antesDir, depoisDir)
	}
	achados := append(auditarVersao(depois), compararVersoes(antes, depois)...)
	return montarRelatorio(antesDir+" -> "+depoisDir, depois, achados, true), nil
}

func ehDir(caminho string) bool {
	info, err := os.Stat(caminho)
	return err == nil && info.IsDir()
}

func imprimirRelatorio(rel Relatorio) {
	fmt.Printf("ARA 467 Protocolo — %s\n", rel.Origem)
	if rel.Comparacao {
		fmt.Println("modo: comparação antes/depois (inventário da versão nova)")
	}
	inv := rel.Inventario
	fmt.Printf("inventário: %d arquivo(s), %d pacote(s), %d mensagem(ns), %d campo(s), %d enum(s), %d serviço(s), %d rpc(s)\n",
		inv.Arquivos, inv.Pacotes, inv.Mensagens, inv.Campos, inv.Enums, inv.Servicos, inv.RPCs)
	fmt.Printf("nota %d/100 — %s (críticos %d, altos %d, médios %d, baixos %d)\n",
		rel.Nota, rel.Veredito, rel.Criticos, rel.Altos, rel.Medios, rel.Baixos)
	if len(rel.Achados) == 0 {
		fmt.Println("nenhum achado: a fita passou limpa.")
		return
	}
	fmt.Println()
	for _, a := range rel.Achados {
		fmt.Printf("[%s|%s] %s — %s (%s:%d)\n  %s\n  correção: %s\n",
			strings.ToUpper(a.Severidade), a.Compat, a.Regra, a.Alvo, a.Arquivo, a.Linha, a.Detalhe, a.Correcao)
	}
}
