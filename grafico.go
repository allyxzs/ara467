package main

import (
	"fmt"
	"sort"
	"strings"
)

// Gráfico determinístico: fita de telégrafo com os achados da demo por
// severidade e por compatibilidade quebrada. Regenerado byte a byte.

func gerarGrafico(rel Relatorio) string {
	severidades := []struct {
		nome  string
		total int
		cor   string
	}{
		{"crítico", rel.Criticos, "#8e2f22"},
		{"alto", rel.Altos, "#b4551f"},
		{"médio", rel.Medios, "#c08a1e"},
		{"baixo", rel.Baixos, "#5d6b4f"},
	}
	compat := map[string]int{}
	for _, a := range rel.Achados {
		for _, parte := range strings.Split(a.Compat, "+") {
			compat[parte]++
		}
	}
	type linha struct {
		nome  string
		total int
	}
	var compats []linha
	for nome, total := range compat {
		compats = append(compats, linha{nome, total})
	}
	sort.Slice(compats, func(i, j int) bool {
		if compats[i].total != compats[j].total {
			return compats[i].total > compats[j].total
		}
		return compats[i].nome < compats[j].nome
	})

	var sb strings.Builder
	sb.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460" role="img" aria-label="Achados do ARA 467 Protocolo na demo">` + "\n")
	sb.WriteString(`<rect width="820" height="460" fill="#efe3c8"/>` + "\n")
	// fita perfurada no topo
	sb.WriteString(`<rect x="0" y="26" width="820" height="34" fill="#f7efdb" stroke="#c9b48a"/>` + "\n")
	for x := 18; x < 820; x += 34 {
		fmt.Fprintf(&sb, `<circle cx="%d" cy="43" r="6" fill="#efe3c8" stroke="#a98f5f"/>`+"\n", x)
	}
	sb.WriteString(`<text x="48" y="112" font-family="Georgia, serif" font-size="30" fill="#3a2c1c">ARA 467 · Protocolo</text>` + "\n")
	fmt.Fprintf(&sb, `<text x="48" y="140" font-family="Georgia, serif" font-size="16" fill="#6b573c">demo antes → depois · nota %d/100 · %s · %d achados</text>`+"\n",
		rel.Nota, rel.Veredito, len(rel.Achados))

	maximo := 1
	for _, s := range severidades {
		if s.total > maximo {
			maximo = s.total
		}
	}
	y := 176
	for _, s := range severidades {
		largura := 420 * s.total / maximo
		fmt.Fprintf(&sb, `<text x="48" y="%d" font-family="Georgia, serif" font-size="15" fill="#3a2c1c">%s</text>`+"\n", y+16, s.nome)
		fmt.Fprintf(&sb, `<rect x="150" y="%d" width="%d" height="20" fill="%s"/>`+"\n", y, largura, s.cor)
		fmt.Fprintf(&sb, `<text x="%d" y="%d" font-family="Georgia, serif" font-size="15" fill="#3a2c1c">%d</text>`+"\n", 158+largura, y+16, s.total)
		y += 38
	}
	y += 14
	sb.WriteString(fmt.Sprintf(`<text x="48" y="%d" font-family="Georgia, serif" font-size="16" fill="#3a2c1c">compatibilidade atingida:</text>`, y) + "\n")
	y += 28
	for _, c := range compats {
		fmt.Fprintf(&sb, `<text x="48" y="%d" font-family="Georgia, serif" font-size="15" fill="#3a2c1c">%s</text>`+"\n", y+16, c.nome)
		fmt.Fprintf(&sb, `<rect x="150" y="%d" width="%d" height="20" fill="#7a5c33"/>`+"\n", y, 60*c.total)
		fmt.Fprintf(&sb, `<text x="%d" y="%d" font-family="Georgia, serif" font-size="15" fill="#3a2c1c">%d</text>`+"\n", 158+60*c.total, y+16, c.total)
		y += 38
	}
	sb.WriteString(`<text x="48" y="438" font-family="Georgia, serif" font-size="13" fill="#6b573c">Campo numerado, contrato respeitado. Gerado pelo próprio ara467 grafico.</text>` + "\n")
	sb.WriteString("</svg>\n")
	return sb.String()
}
