package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const versao = "1.0.0"

const ajuda = `ARA 628 — Sentinela Web
A guarita acende o holofote: disponibilidade e mudanças de sites, local e privado.

Uso:
  ara628 demo                ronda com o histórico fictício embutido
                             (determinística, offline, simulação rotulada)
  ara628 analisar <csv>      analisa histórico site,momento,status,ms,hash,bytes
                             (use "-" para ler da entrada padrão)
  ara628 compara <a> <b>     compara dois arquivos locais (sha256 + diff de linhas)
  ara628 verifica <url> [palavra]
                             faz UMA requisição real à URL que VOCÊ indicar
                             e, se der uma palavra, diz se ela aparece na página
  ara628 serve [porta]       guarita web em http://127.0.0.1:6280 (só local)
  ara628 grafico [arquivo]   gera o SVG da demo (padrão: assets/grafico.svg)
  ara628 --version           mostra a versão
  ara628 --help              esta ajuda

Privacidade: demo, analisar, compara, grafico e serve não fazem nenhuma
conexão externa. A única rede possível é o "verifica", e só para a URL que
você passar explicitamente. Segredos em URL/linhas de diff são mascarados
(••••) na saída.
`

func erroUso(msg string) {
	fmt.Fprintln(os.Stderr, "erro:", msg)
	fmt.Fprint(os.Stderr, "\n"+ajuda)
	os.Exit(2)
}

func imprimirJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v", "version":
		fmt.Printf("ARA 628 Sentinela Web %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "analisar", "analise":
		if len(args) != 2 {
			erroUso("uso: ara628 analisar <historico.csv>  (ou - para stdin)")
		}
		var fonte io.Reader
		if args[1] == "-" {
			fonte = io.LimitReader(os.Stdin, 16<<20)
		} else {
			f, err := os.Open(args[1])
			if err != nil {
				fmt.Fprintln(os.Stderr, "erro:", err)
				os.Exit(1)
			}
			defer f.Close()
			fonte = f
		}
		regs, err := LerHistorico(fonte)
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		if err := imprimirJSON(Analisar(regs)); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	case "compara", "comparar":
		if len(args) != 3 {
			erroUso("uso: ara628 compara <arquivo-a> <arquivo-b>")
		}
		comp, err := CompararArquivos(args[1], args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Printf("%s (%d bytes, %d linhas) sha256 %s\n", comp.ArquivoA, comp.BytesA, comp.LinhasA, comp.SHA256A)
		fmt.Printf("%s (%d bytes, %d linhas) sha256 %s\n", comp.ArquivoB, comp.BytesB, comp.LinhasB, comp.SHA256B)
		if comp.Identicos {
			fmt.Println("idênticos: nenhum byte mudou.")
			return
		}
		fmt.Printf("diferentes: +%d linha(s) adicionada(s), -%d removida(s)\n",
			comp.LinhasAdicionadas, comp.LinhasRemovidas)
		for _, l := range comp.Removidas {
			fmt.Printf("- %s\n", strings.TrimSpace(l))
		}
		for _, l := range comp.Adicionadas {
			fmt.Printf("+ %s\n", strings.TrimSpace(l))
		}
	case "verifica", "verificar":
		if len(args) < 2 || len(args) > 3 {
			erroUso("uso: ara628 verifica <url> [palavra]")
		}
		palavra := ""
		if len(args) == 3 {
			palavra = args[2]
		}
		v, err := Verificar(nil, args[1], palavra)
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Printf("%s → status %d em %d ms · %d bytes · sha256 %s\n",
			v.URL, v.Status, v.Ms, v.Bytes, v.SHA256)
		if v.URLFinal != "" {
			fmt.Printf("redirecionou para %s\n", v.URLFinal)
		}
		if v.PalavraAchada != nil {
			if *v.PalavraAchada {
				fmt.Printf("palavra %q: encontrada na página.\n", v.Palavra)
			} else {
				fmt.Printf("palavra %q: NÃO encontrada na página.\n", v.Palavra)
			}
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := 6280
		if len(args) > 1 {
			p, err := strconv.Atoi(args[1])
			if err != nil || p < 1 || p > 65535 {
				erroUso("porta inválida: " + args[1])
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	default:
		erroUso("comando desconhecido: " + args[0])
	}
}
