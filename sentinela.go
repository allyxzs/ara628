package main

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Registro é uma verificação de um site num momento.
// Status 0 significa "sem resposta" (timeout/DNS/conexão recusada).
type Registro struct {
	Site    string `json:"site"`
	Momento string `json:"momento"`
	Status  int    `json:"status"`
	Ms      int    `json:"ms"`
	Hash    string `json:"hash"`
	Bytes   int    `json:"bytes"`
}

func (r Registro) OK() bool { return r.Status >= 200 && r.Status < 400 }

type Incidente struct {
	Inicio    string `json:"inicio"`
	Fim       string `json:"fim"`
	Registros int    `json:"registros"`
	Status    []int  `json:"status"`
}

type MudancaHash struct {
	Momento string `json:"momento"`
	De      string `json:"de"`
	Para    string `json:"para"`
}

type ResumoSite struct {
	Site            string        `json:"site"`
	Total           int           `json:"total"`
	OK              int           `json:"ok"`
	Falhas          int           `json:"falhas"`
	UptimePct       float64       `json:"uptime_pct"`
	LatenciaMediaMs float64       `json:"latencia_media_ms"`
	LatenciaP95Ms   int           `json:"latencia_p95_ms"`
	LatenciaMinMs   int           `json:"latencia_min_ms"`
	LatenciaMaxMs   int           `json:"latencia_max_ms"`
	BytesMedios     float64       `json:"bytes_medios"`
	Incidentes      []Incidente   `json:"incidentes"`
	MaiorIncidente  int           `json:"maior_incidente_registros"`
	MudancasHash    []MudancaHash `json:"mudancas_hash"`
	UltimoMomento   string        `json:"ultimo_momento"`
	UltimoStatus    int           `json:"ultimo_status"`
	Estado          string        `json:"estado"`
}

type Relatorio struct {
	Sites           []ResumoSite `json:"sites"`
	TotalRegistros  int          `json:"total_registros"`
	TotalOK         int          `json:"total_ok"`
	UptimePct       float64      `json:"uptime_pct"`
	TotalIncidentes int          `json:"total_incidentes"`
	MaiorIncidente  int          `json:"maior_incidente_registros"`
	TotalMudancas   int          `json:"total_mudancas_hash"`
}

func arred(v float64, casas int) float64 {
	p := math.Pow(10, float64(casas))
	return math.Round(v*p) / p
}

func hashCurto(h string) string {
	if len(h) > 12 {
		return h[:12]
	}
	return h
}

// LerHistorico lê o CSV site,momento,status,ms,hash,bytes.
// Linhas em branco são ignoradas; erros citam o número da linha.
func LerHistorico(r io.Reader) ([]Registro, error) {
	leitor := csv.NewReader(r)
	leitor.TrimLeadingSpace = true
	leitor.FieldsPerRecord = -1
	var regs []Registro
	linha := 0
	cabecalho := false
	for {
		campos, err := leitor.Read()
		if err == io.EOF {
			break
		}
		linha++
		if err != nil {
			return nil, fmt.Errorf("linha %d: CSV inválido: %w", linha, err)
		}
		if len(campos) == 1 && strings.TrimSpace(campos[0]) == "" {
			continue
		}
		if !cabecalho {
			esperado := []string{"site", "momento", "status", "ms", "hash", "bytes"}
			if len(campos) != len(esperado) {
				return nil, fmt.Errorf("linha %d: cabeçalho deve ser site,momento,status,ms,hash,bytes", linha)
			}
			for i, e := range esperado {
				got := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(campos[i], "\ufeff")))
				if got != e {
					return nil, fmt.Errorf("linha %d: cabeçalho deve ser site,momento,status,ms,hash,bytes (achei %q na coluna %d)", linha, campos[i], i+1)
				}
			}
			cabecalho = true
			continue
		}
		if len(campos) != 6 {
			return nil, fmt.Errorf("linha %d: esperava 6 colunas, achei %d", linha, len(campos))
		}
		site := strings.TrimSpace(campos[0])
		momento := strings.TrimSpace(campos[1])
		if site == "" || momento == "" {
			return nil, fmt.Errorf("linha %d: site e momento são obrigatórios", linha)
		}
		inteiro := func(nome, s string, min, max int) (int, error) {
			v, err := strconv.Atoi(strings.TrimSpace(s))
			if err != nil || v < min || v > max {
				return 0, fmt.Errorf("linha %d: %s inválido %q (esperava inteiro entre %d e %d)", linha, nome, s, min, max)
			}
			return v, nil
		}
		status, err := inteiro("status", campos[2], 0, 599)
		if err != nil {
			return nil, err
		}
		ms, err := inteiro("ms", campos[3], 0, 3600000)
		if err != nil {
			return nil, err
		}
		bytesN, err := inteiro("bytes", campos[4+1], 0, 1<<31-1)
		if err != nil {
			return nil, err
		}
		hash := strings.TrimSpace(campos[4])
		if hash == "-" {
			hash = ""
		}
		regs = append(regs, Registro{Site: site, Momento: momento, Status: status, Ms: ms, Hash: hash, Bytes: bytesN})
	}
	if !cabecalho {
		return nil, fmt.Errorf("CSV vazio: falta o cabeçalho site,momento,status,ms,hash,bytes")
	}
	if len(regs) == 0 {
		return nil, fmt.Errorf("CSV sem registros depois do cabeçalho")
	}
	return regs, nil
}

// Analisar agrupa por site (ordem da primeira aparição) e calcula uptime,
// latência (só respostas OK), incidentes (falhas consecutivas, na ordem do
// arquivo) e mudanças de hash (contra o último hash não vazio do site).
func Analisar(regs []Registro) Relatorio {
	ordem := []string{}
	porSite := map[string][]Registro{}
	for _, r := range regs {
		if _, visto := porSite[r.Site]; !visto {
			ordem = append(ordem, r.Site)
		}
		porSite[r.Site] = append(porSite[r.Site], r)
	}
	rel := Relatorio{Sites: []ResumoSite{}}
	for _, site := range ordem {
		lista := porSite[site]
		res := ResumoSite{Site: site, Total: len(lista),
			Incidentes: []Incidente{}, MudancasHash: []MudancaHash{}}
		var latencias []int
		somaMs, somaBytes := 0, 0
		ultimoHash := ""
		var incidente *Incidente
		fechar := func() {
			if incidente != nil {
				res.Incidentes = append(res.Incidentes, *incidente)
				if incidente.Registros > res.MaiorIncidente {
					res.MaiorIncidente = incidente.Registros
				}
				incidente = nil
			}
		}
		for _, r := range lista {
			if r.OK() {
				res.OK++
				latencias = append(latencias, r.Ms)
				somaMs += r.Ms
				somaBytes += r.Bytes
				fechar()
			} else {
				res.Falhas++
				if incidente == nil {
					incidente = &Incidente{Inicio: r.Momento, Status: []int{}}
				}
				incidente.Fim = r.Momento
				incidente.Registros++
				incidente.Status = append(incidente.Status, r.Status)
			}
			if r.Hash != "" {
				if ultimoHash != "" && r.Hash != ultimoHash {
					res.MudancasHash = append(res.MudancasHash, MudancaHash{
						Momento: r.Momento, De: hashCurto(ultimoHash), Para: hashCurto(r.Hash)})
				}
				ultimoHash = r.Hash
			}
		}
		fechar()
		res.UptimePct = arred(100*float64(res.OK)/float64(res.Total), 2)
		if len(latencias) > 0 {
			sort.Ints(latencias)
			res.LatenciaMediaMs = arred(float64(somaMs)/float64(len(latencias)), 1)
			idx := int(math.Ceil(0.95*float64(len(latencias)))) - 1
			res.LatenciaP95Ms = latencias[idx]
			res.LatenciaMinMs = latencias[0]
			res.LatenciaMaxMs = latencias[len(latencias)-1]
			res.BytesMedios = arred(float64(somaBytes)/float64(len(latencias)), 1)
		}
		ultimo := lista[len(lista)-1]
		res.UltimoMomento = ultimo.Momento
		res.UltimoStatus = ultimo.Status
		switch {
		case !ultimo.OK():
			res.Estado = "fora do ar"
		case res.UptimePct >= 99:
			res.Estado = "estável"
		case res.UptimePct >= 95:
			res.Estado = "atenção"
		default:
			res.Estado = "crítico"
		}
		rel.Sites = append(rel.Sites, res)
		rel.TotalRegistros += res.Total
		rel.TotalOK += res.OK
		rel.TotalIncidentes += len(res.Incidentes)
		rel.TotalMudancas += len(res.MudancasHash)
		if res.MaiorIncidente > rel.MaiorIncidente {
			rel.MaiorIncidente = res.MaiorIncidente
		}
	}
	if rel.TotalRegistros > 0 {
		rel.UptimePct = arred(100*float64(rel.TotalOK)/float64(rel.TotalRegistros), 2)
	}
	return rel
}

// --- compara: diff/hash de dois arquivos locais ---

type Comparacao struct {
	ArquivoA          string   `json:"arquivo_a"`
	ArquivoB          string   `json:"arquivo_b"`
	BytesA            int      `json:"bytes_a"`
	BytesB            int      `json:"bytes_b"`
	SHA256A           string   `json:"sha256_a"`
	SHA256B           string   `json:"sha256_b"`
	Identicos         bool     `json:"identicos"`
	LinhasA           int      `json:"linhas_a"`
	LinhasB           int      `json:"linhas_b"`
	LinhasAdicionadas int      `json:"linhas_adicionadas"`
	LinhasRemovidas   int      `json:"linhas_removidas"`
	Adicionadas       []string `json:"adicionadas,omitempty"`
	Removidas         []string `json:"removidas,omitempty"`
}

var reSegredo = regexp.MustCompile(`(?i)\b(senha|password|passwd|token|api[_-]?key|secret|authorization)\b(\s*[:=]\s*)(\S+)`)

// MascararTexto esconde valores que parecem segredo (token=..., senha: ...).
func MascararTexto(s string) string {
	return reSegredo.ReplaceAllString(s, "$1$2••••")
}

func linhasDe(b []byte) []string {
	s := strings.ReplaceAll(string(b), "\r\n", "\n")
	s = strings.TrimSuffix(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// diffLinhas devolve linhas removidas/adicionadas via LCS (arquivos de até
// 2000 linhas; acima disso cai para comparação de conjuntos com contagem).
func diffLinhas(a, b []string) (removidas, adicionadas []string) {
	if len(a) > 2000 || len(b) > 2000 {
		conta := map[string]int{}
		for _, l := range a {
			conta[l]++
		}
		for _, l := range b {
			if conta[l] > 0 {
				conta[l]--
			} else {
				adicionadas = append(adicionadas, l)
			}
		}
		for _, l := range a {
			if conta[l] > 0 {
				conta[l]--
				removidas = append(removidas, l)
			}
		}
		return removidas, adicionadas
	}
	// tabela LCS
	dp := make([][]int, len(a)+1)
	for i := range dp {
		dp[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		switch {
		case a[i] == b[j]:
			i++
			j++
		case dp[i+1][j] >= dp[i][j+1]:
			removidas = append(removidas, a[i])
			i++
		default:
			adicionadas = append(adicionadas, b[j])
			j++
		}
	}
	removidas = append(removidas, a[i:]...)
	adicionadas = append(adicionadas, b[j:]...)
	return removidas, adicionadas
}

func CompararBytes(nomeA string, a []byte, nomeB string, b []byte) Comparacao {
	ha := sha256.Sum256(a)
	hb := sha256.Sum256(b)
	la, lb := linhasDe(a), linhasDe(b)
	rem, adi := diffLinhas(la, lb)
	mascarar := func(in []string) []string {
		if len(in) == 0 {
			return nil
		}
		out := make([]string, 0, len(in))
		for _, l := range in {
			if len(out) >= 20 {
				break
			}
			out = append(out, MascararTexto(l))
		}
		return out
	}
	return Comparacao{
		ArquivoA: nomeA, ArquivoB: nomeB,
		BytesA: len(a), BytesB: len(b),
		SHA256A: hex.EncodeToString(ha[:]), SHA256B: hex.EncodeToString(hb[:]),
		Identicos: ha == hb,
		LinhasA:   len(la), LinhasB: len(lb),
		LinhasAdicionadas: len(adi), LinhasRemovidas: len(rem),
		Adicionadas: mascarar(adi), Removidas: mascarar(rem),
	}
}

func CompararArquivos(a, b string) (Comparacao, error) {
	ba, err := os.ReadFile(a)
	if err != nil {
		return Comparacao{}, err
	}
	bb, err := os.ReadFile(b)
	if err != nil {
		return Comparacao{}, err
	}
	return CompararBytes(a, ba, b, bb), nil
}

// --- verifica: UMA requisição real, só à URL indicada pelo usuário ---

type Verificacao struct {
	URL           string `json:"url"`
	URLFinal      string `json:"url_final,omitempty"`
	Status        int    `json:"status"`
	Ms            int64  `json:"ms"`
	Bytes         int    `json:"bytes"`
	SHA256        string `json:"sha256"`
	Palavra       string `json:"palavra,omitempty"`
	PalavraAchada *bool  `json:"palavra_achada,omitempty"`
}

// MascararURL esconde senha de userinfo e parâmetros sensíveis da query.
func MascararURL(bruta string) string {
	u, err := url.Parse(bruta)
	if err != nil {
		return MascararTexto(bruta)
	}
	if u.User != nil {
		if _, temSenha := u.User.Password(); temSenha {
			u.User = url.UserPassword(u.User.Username(), "••••")
		}
	}
	q := u.Query()
	for chave := range q {
		c := strings.ToLower(chave)
		if strings.Contains(c, "token") || strings.Contains(c, "senha") ||
			strings.Contains(c, "password") || strings.Contains(c, "key") ||
			strings.Contains(c, "secret") {
			q.Set(chave, "••••")
		}
	}
	u.RawQuery = q.Encode()
	// url.URL codifica "•" como %E2%80%A2; devolve a máscara legível.
	return strings.ReplaceAll(u.String(), "%E2%80%A2", "•")
}

// Verificar faz um GET à URL indicada explicitamente pelo usuário.
// Nunca é chamado pela demo, pelos testes de rede externa ou pelo servidor.
func Verificar(cliente *http.Client, endereco, palavra string) (Verificacao, error) {
	u, err := url.Parse(strings.TrimSpace(endereco))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return Verificacao{}, fmt.Errorf("URL inválida %q: use http:// ou https:// com host", MascararURL(endereco))
	}
	if cliente == nil {
		cliente = &http.Client{Timeout: 10 * time.Second}
	}
	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return Verificacao{}, err
	}
	req.Header.Set("User-Agent", "ARA628-SentinelaWeb/1.0.0 (verificação manual)")
	inicio := time.Now()
	resp, err := cliente.Do(req)
	if err != nil {
		return Verificacao{}, fmt.Errorf("sem resposta de %s: %w", MascararURL(endereco), err)
	}
	defer resp.Body.Close()
	corpo, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return Verificacao{}, err
	}
	h := sha256.Sum256(corpo)
	v := Verificacao{
		URL: MascararURL(endereco), Status: resp.StatusCode,
		Ms: time.Since(inicio).Milliseconds(), Bytes: len(corpo),
		SHA256: hex.EncodeToString(h[:]),
	}
	if resp.Request != nil && resp.Request.URL != nil {
		if final := MascararURL(resp.Request.URL.String()); final != v.URL {
			v.URLFinal = final
		}
	}
	if palavra != "" {
		achou := strings.Contains(strings.ToLower(string(corpo)), strings.ToLower(palavra))
		v.Palavra = palavra
		v.PalavraAchada = &achou
	}
	return v, nil
}
