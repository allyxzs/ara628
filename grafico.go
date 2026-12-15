package main

import (
	"fmt"
	"html"
	"strings"
)

// graficoSVG desenha, de forma determinística, o uptime (barras) e a
// latência p95 (marcadores) de cada site da demo sobre um fundo de radar.
func graficoSVG() string {
	rel := relatorioDemo()
	const W, H = 820, 460
	maxP95 := 1
	for _, s := range rel.Sites {
		if s.LatenciaP95Ms > maxP95 {
			maxP95 = s.LatenciaP95Ms
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", W, H, W, H)
	b.WriteString(`<rect width="820" height="460" fill="#0b1622"/>` + "\n")
	// anéis de radar ao fundo
	for _, r := range []int{60, 120, 180, 240} {
		fmt.Fprintf(&b, `<circle cx="640" cy="150" r="%d" fill="none" stroke="#1d3a2a" stroke-width="1.5"/>`+"\n", r)
	}
	b.WriteString(`<line x1="400" y1="150" x2="880" y2="150" stroke="#1d3a2a"/><line x1="640" y1="-90" x2="640" y2="390" stroke="#1d3a2a"/>` + "\n")
	b.WriteString(`<path d="M640 150 L640 -90 A240 240 0 0 1 810 20 Z" fill="#2e7d4f" opacity="0.18"/>` + "\n")
	b.WriteString(`<text x="36" y="52" font-family="monospace" font-size="24" fill="#e8f3e2">ARA 628 · Sentinela Web</text>` + "\n")
	fmt.Fprintf(&b, `<text x="36" y="80" font-family="monospace" font-size="14" fill="#9db8a4">uptime por site (barra) e latência p95 (◆) — demo local, %d registros, uptime geral %s</text>`+"\n",
		rel.TotalRegistros, pct(rel.UptimePct))
	cores := []string{"#ffd166", "#7bd88f", "#6ec6ff", "#ff9e7d", "#d3a6ff"}
	baseY, topoY := 380.0, 130.0
	altura := baseY - topoY
	larguraBarra := 110.0
	espaco := 620.0 / float64(max(1, len(rel.Sites)))
	for i, s := range rel.Sites {
		x := 70 + float64(i)*espaco
		h := altura * s.UptimePct / 100
		cor := cores[i%len(cores)]
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="6" fill="%s" opacity="0.88"/>`+"\n",
			x, baseY-h, larguraBarra, h, cor)
		// marcador p95 escalado no mesmo eixo (0..maxP95 -> base..topo)
		py := baseY - altura*float64(s.LatenciaP95Ms)/float64(maxP95)
		cx := x + larguraBarra/2
		fmt.Fprintf(&b, `<path d="M%.1f %.1f l11 11 l-11 11 l-11 -11 Z" fill="#ffffff" stroke="#0b1622" stroke-width="2"/>`+"\n", cx, py-11)
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" text-anchor="middle" font-family="monospace" font-size="15" fill="#e8f3e2">%s</text>`+"\n",
			cx, baseY-h-14, pct(s.UptimePct))
		fmt.Fprintf(&b, `<text x="%.1f" y="406" text-anchor="middle" font-family="monospace" font-size="15" fill="#e8f3e2">%s</text>`+"\n",
			cx, html.EscapeString(s.Site))
		fmt.Fprintf(&b, `<text x="%.1f" y="428" text-anchor="middle" font-family="monospace" font-size="13" fill="#9db8a4">p95 %d ms · média %s ms</text>`+"\n",
			cx, s.LatenciaP95Ms, decimal(s.LatenciaMediaMs))
	}
	fmt.Fprintf(&b, `<line x1="50" y1="%.0f" x2="770" y2="%.0f" stroke="#33513f" stroke-width="2"/>`+"\n", baseY, baseY)
	fmt.Fprintf(&b, `<text x="36" y="448" font-family="monospace" font-size="12" fill="#6f8a78">incidentes: %d · maior: %d registros · mudanças de hash: %d · simulação local, sem conexão externa</text>`+"\n",
		rel.TotalIncidentes, rel.MaiorIncidente, rel.TotalMudancas)
	b.WriteString("</svg>\n")
	return b.String()
}
