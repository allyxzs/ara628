package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const csvTeste = `site,momento,status,ms,hash,bytes
a.exemplo,2026-12-15 06:00,200,100,h1,1000
b.exemplo,2026-12-15 06:00,200,50,x1,500
a.exemplo,2026-12-15 06:01,503,0,,0
a.exemplo,2026-12-15 06:02,503,0,,0
b.exemplo,2026-12-15 06:01,301,60,x1,500
a.exemplo,2026-12-15 06:03,200,300,h2,1100
a.exemplo,2026-12-15 06:04,200,200,h2,1100
`

func TestAnalisarCalculos(t *testing.T) {
	regs, err := LerHistorico(strings.NewReader(csvTeste))
	if err != nil {
		t.Fatal(err)
	}
	rel := Analisar(regs)
	if rel.TotalRegistros != 7 || rel.TotalOK != 5 || rel.UptimePct != 71.43 {
		t.Fatalf("totais errados: %+v", rel)
	}
	a := rel.Sites[0]
	if a.Site != "a.exemplo" || a.UptimePct != 60 || a.LatenciaMediaMs != 200 ||
		a.LatenciaP95Ms != 300 || a.LatenciaMinMs != 100 || a.LatenciaMaxMs != 300 {
		t.Fatalf("site a errado: %+v", a)
	}
	if len(a.Incidentes) != 1 || a.Incidentes[0].Registros != 2 ||
		a.Incidentes[0].Inicio != "2026-12-15 06:01" || a.Incidentes[0].Fim != "2026-12-15 06:02" {
		t.Fatalf("incidente errado: %+v", a.Incidentes)
	}
	if len(a.MudancasHash) != 1 || a.MudancasHash[0].De != "h1" || a.MudancasHash[0].Para != "h2" {
		t.Fatalf("mudança de hash errada: %+v", a.MudancasHash)
	}
	if a.Estado != "crítico" || rel.Sites[1].Estado != "estável" {
		t.Fatalf("estados errados: %s / %s", a.Estado, rel.Sites[1].Estado)
	}
	if rel.TotalIncidentes != 1 || rel.MaiorIncidente != 2 || rel.TotalMudancas != 1 {
		t.Fatalf("agregados errados: %+v", rel)
	}
}

func TestAnalisarForaDoArNoFim(t *testing.T) {
	regs, err := LerHistorico(strings.NewReader(
		"site,momento,status,ms,hash,bytes\nx,agora,0,0,,0\n"))
	if err != nil {
		t.Fatal(err)
	}
	rel := Analisar(regs)
	s := rel.Sites[0]
	if s.Estado != "fora do ar" || s.UptimePct != 0 || s.LatenciaP95Ms != 0 ||
		len(s.Incidentes) != 1 || s.Incidentes[0].Status[0] != 0 {
		t.Fatalf("fora do ar errado: %+v", s)
	}
}

func TestLerHistoricoErros(t *testing.T) {
	casos := []string{
		"",
		"site,status\na,200\n",
		"site,momento,status,ms,hash,bytes\na,agora,999,10,h,10\n",
		"site,momento,status,ms,hash,bytes\na,agora,200,-1,h,10\n",
		"site,momento,status,ms,hash,bytes\na,agora,200,10,h\n",
		"site,momento,status,ms,hash,bytes\n,agora,200,10,h,10\n",
		"site,momento,status,ms,hash,bytes\n",
	}
	for i, c := range casos {
		if _, err := LerHistorico(strings.NewReader(c)); err == nil {
			t.Fatalf("caso %d deveria falhar", i)
		}
	}
}

func TestDemoDeterministicaEValores(t *testing.T) {
	d1, d2 := rodarDemo(), rodarDemo()
	if d1 != d2 {
		t.Fatal("demo não é determinística")
	}
	for _, trecho := range []string{
		"DEMONSTRAÇÃO LOCAL (simulação)", "nenhuma conexão externa",
		"180 registros", "3 sites", "95,56%", "172/180",
		"Incidentes: 5", "maior: 3", "mudanças de hash: 3",
		"loja.exemplo", "blog.exemplo", "api.exemplo",
		"100,00%", "idênticas=false",
	} {
		if !strings.Contains(d1, trecho) {
			t.Fatalf("demo sem %q:\n%s", trecho, d1)
		}
	}
	rel := relatorioDemo()
	esperado := map[string]float64{"loja.exemplo": 95, "blog.exemplo": 100, "api.exemplo": 91.67}
	for _, s := range rel.Sites {
		if esperado[s.Site] != s.UptimePct {
			t.Fatalf("uptime de %s = %v, esperava %v", s.Site, s.UptimePct, esperado[s.Site])
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g1, g2 := graficoSVG(), graficoSVG()
	if g1 != g2 || !strings.HasPrefix(g1, "<svg") || !strings.Contains(g1, "loja.exemplo") ||
		!strings.Contains(g1, "95,56%") {
		t.Fatal("gráfico inválido ou não determinístico")
	}
}

func TestCompararBytes(t *testing.T) {
	a := []byte("linha1\ntoken=segredo123\nlinha3\n")
	b := []byte("linha1\ntoken=outro456\nlinha3\nlinha4\n")
	c := CompararBytes("a", a, "b", b)
	if c.Identicos || c.LinhasAdicionadas != 2 || c.LinhasRemovidas != 1 {
		t.Fatalf("comparação errada: %+v", c)
	}
	junto := strings.Join(append(c.Adicionadas, c.Removidas...), " ")
	if strings.Contains(junto, "segredo123") || strings.Contains(junto, "outro456") ||
		!strings.Contains(junto, "••••") {
		t.Fatalf("segredo não mascarado no diff: %s", junto)
	}
	if !CompararBytes("a", a, "a2", a).Identicos {
		t.Fatal("arquivos iguais deveriam ser idênticos")
	}
}

func TestMascararURL(t *testing.T) {
	got := MascararURL("https://usuario:senha123@exemplo.com/pagina?token=abc123&ok=1")
	if strings.Contains(got, "senha123") || strings.Contains(got, "abc123") ||
		!strings.Contains(got, "••••") || !strings.Contains(got, "ok=1") {
		t.Fatalf("URL não mascarada: %s", got)
	}
}

func TestVerificarLocalEPalavra(t *testing.T) {
	// Servidor local de teste (loopback): nenhuma rede externa.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte("<h1>Loja aberta</h1>"))
	}))
	defer srv.Close()
	v, err := Verificar(srv.Client(), srv.URL, "aberta")
	if err != nil {
		t.Fatal(err)
	}
	if v.Status != 200 || v.Bytes != len("<h1>Loja aberta</h1>") ||
		v.PalavraAchada == nil || !*v.PalavraAchada || len(v.SHA256) != 64 {
		t.Fatalf("verificação errada: %+v", v)
	}
	v2, err := Verificar(srv.Client(), srv.URL, "fechada")
	if err != nil || v2.PalavraAchada == nil || *v2.PalavraAchada {
		t.Fatalf("palavra ausente deveria dar false: %+v %v", v2, err)
	}
}

func TestVerificarRejeitaURLInvalida(t *testing.T) {
	for _, u := range []string{"", "ftp://exemplo.com", "exemplo.com", "https://"} {
		if _, err := Verificar(nil, u, ""); err == nil {
			t.Fatalf("URL %q deveria ser rejeitada sem rede", u)
		}
	}
}
