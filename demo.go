package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed exemplo/historico.csv
var historicoExemplo string

//go:embed exemplo/pagina-antes.html
var paginaAntes string

//go:embed exemplo/pagina-depois.html
var paginaDepois string

func relatorioDemo() Relatorio {
	regs, err := LerHistorico(strings.NewReader(historicoExemplo))
	if err != nil {
		panic(err) // exemplo embutido é testado; nunca deve falhar
	}
	return Analisar(regs)
}

func pct(v float64) string {
	return strings.Replace(fmt.Sprintf("%.2f", v), ".", ",", 1) + "%"
}

func decimal(v float64) string {
	return strings.Replace(fmt.Sprintf("%.1f", v), ".", ",", 1)
}

// rodarDemo é determinística e 100% offline: analisa o histórico fictício
// embutido (exemplo/historico.csv) e compara as duas páginas de exemplo.
// Nenhuma conexão externa é feita — é simulação rotulada, não monitoramento vivo.
func rodarDemo() string {
	rel := relatorioDemo()
	var b strings.Builder
	b.WriteString("ARA 628 — Sentinela Web · ronda da guarita\n")
	b.WriteString("DEMONSTRAÇÃO LOCAL (simulação): dados fictícios de exemplo/historico.csv;\n")
	b.WriteString("nenhuma conexão externa foi feita. Para checar um site de verdade,\n")
	b.WriteString("use: ara628 verifica <url> [palavra]  (só a URL que você indicar)\n\n")
	fmt.Fprintf(&b, "Histórico: %d registros · %d sites · uptime geral %s (%d/%d OK)\n",
		rel.TotalRegistros, len(rel.Sites), pct(rel.UptimePct), rel.TotalOK, rel.TotalRegistros)
	fmt.Fprintf(&b, "Incidentes: %d (maior: %d registros seguidos) · mudanças de hash: %d\n\n",
		rel.TotalIncidentes, rel.MaiorIncidente, rel.TotalMudancas)
	for _, s := range rel.Sites {
		fmt.Fprintf(&b, "● %s — %s (último: %d em %s)\n", s.Site, s.Estado, s.UltimoStatus, s.UltimoMomento)
		fmt.Fprintf(&b, "  uptime %s (%d/%d) · latência média %s ms · p95 %d ms · mín %d ms · máx %d ms · %s bytes médios\n",
			pct(s.UptimePct), s.OK, s.Total, decimal(s.LatenciaMediaMs), s.LatenciaP95Ms,
			s.LatenciaMinMs, s.LatenciaMaxMs, decimal(s.BytesMedios))
		for _, inc := range s.Incidentes {
			fmt.Fprintf(&b, "  incidente: %s → %s (%d registro(s), status %v)\n",
				inc.Inicio, inc.Fim, inc.Registros, inc.Status)
		}
		for _, m := range s.MudancasHash {
			fmt.Fprintf(&b, "  mudança de conteúdo: %s hash %s → %s\n", m.Momento, m.De, m.Para)
		}
	}
	comp := CompararBytes("exemplo/pagina-antes.html", []byte(paginaAntes),
		"exemplo/pagina-depois.html", []byte(paginaDepois))
	fmt.Fprintf(&b, "\nCompara local (páginas de exemplo): idênticas=%v · %d → %d bytes · +%d/-%d linhas\n",
		comp.Identicos, comp.BytesA, comp.BytesB, comp.LinhasAdicionadas, comp.LinhasRemovidas)
	fmt.Fprintf(&b, "  sha256 antes  %s\n  sha256 depois %s\n", comp.SHA256A[:16]+"…", comp.SHA256B[:16]+"…")
	for _, l := range comp.Adicionadas {
		fmt.Fprintf(&b, "  + %s\n", strings.TrimSpace(l))
	}
	for _, l := range comp.Removidas {
		fmt.Fprintf(&b, "  - %s\n", strings.TrimSpace(l))
	}
	return b.String()
}
