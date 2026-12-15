![ARA 628 Sentinela Web em ação](assets/demo.gif)

<p align="center"><img src="assets/logo.svg" width="96" alt="Logo do ARA 628 — guarita com holofote e radar"></p>

# ARA 628 — Sentinela Web

**A guarita acende o holofote: disponibilidade e mudanças de sites, sem sair da sua máquina.**

O Sentinela Web é o vigia noturno dos seus sites. Ele lê o histórico de
verificações que você já tem (um CSV simples), calcula **uptime, latência
média e p95, incidentes** (falhas consecutivas) e **mudanças de conteúdo**
(hash que trocou), compara duas cópias de uma página linha a linha e — só
quando você mandar, para a URL que você indicar — faz uma verificação real
num site. Tudo em Go, só biblioteca padrão, rodando local: nada é enviado
para nuvem nenhuma, e a demonstração é uma **simulação rotulada** com dados
fictícios, sem nenhuma conexão externa.

## O que ele faz

- **Analisa histórico em CSV** (`site,momento,status,ms,hash,bytes`):
  por site, uptime %, latência média/p95/mínima/máxima (só das respostas
  OK, status 200–399), bytes médios, incidentes como sequências de falhas
  consecutivas (status ≥ 400 ou `0` = sem resposta), mudanças de hash
  contra o último hash conhecido e um estado final
  (**estável** ≥ 99%, **atenção** ≥ 95%, **crítico** abaixo disso,
  **fora do ar** se o último registro falhou).
- **Compara dois arquivos locais** (`compara`): sha256 dos dois, tamanhos,
  contagem de linhas e diff de linhas (LCS) — perfeito para ver o que
  mudou numa página entre ontem e hoje. Linhas com cara de segredo
  (`token=...`, `senha: ...`) saem mascaradas (`••••`).
- **Verifica um site de verdade** (`verifica`): uma única requisição GET
  à URL que **você** passar explicitamente, com status, tempo, bytes,
  sha256 do corpo e busca opcional de uma palavra na página. Senha e
  parâmetros sensíveis da URL são mascarados na saída. É a única parte do
  programa que toca a rede — demo, testes, CI e servidor, nunca.
- **Guarita web local** com radar circular: os sites viram pontos
  luminosos no radar (quanto mais longe do centro, mais queda), o
  holofote varre a noite e o livro de ronda mostra a tabela completa.
  Dá para colar seu próprio CSV na página e analisar ali mesmo.

## Demonstração (simulação local, valores reais da demo)

```console
$ ./bin/ara628 demo
ARA 628 — Sentinela Web · ronda da guarita
DEMONSTRAÇÃO LOCAL (simulação): dados fictícios de exemplo/historico.csv;
nenhuma conexão externa foi feita. Para checar um site de verdade,
use: ara628 verifica <url> [palavra]  (só a URL que você indicar)

Histórico: 180 registros · 3 sites · uptime geral 95,56% (172/180 OK)
Incidentes: 5 (maior: 3 registros seguidos) · mudanças de hash: 3

● loja.exemplo — atenção (último: 200 em 2026-12-15 06:59)
  uptime 95,00% (57/60) · latência média 144,6 ms · p95 170 ms · mín 118 ms · máx 172 ms · 48517,3 bytes médios
  incidente: 2026-12-15 06:17 → 2026-12-15 06:18 (2 registro(s), status [503 503])
  incidente: 2026-12-15 06:41 → 2026-12-15 06:41 (1 registro(s), status [500])
  mudança de conteúdo: 2026-12-15 06:30 hash aaaa1111 → bbbb2222
  mudança de conteúdo: 2026-12-15 06:50 hash bbbb2222 → cccc3333
● blog.exemplo — estável (último: 200 em 2026-12-15 06:59)
  uptime 100,00% (60/60) · latência média 101,4 ms · p95 118 ms · mín 84 ms · máx 121 ms · 21480,5 bytes médios
● api.exemplo — crítico (último: 200 em 2026-12-15 06:59)
  uptime 91,67% (55/60) · latência média 59,7 ms · p95 73 ms · mín 46 ms · máx 74 ms · 1875,2 bytes médios
  incidente: 2026-12-15 06:09 → 2026-12-15 06:09 (1 registro(s), status [502])
  incidente: 2026-12-15 06:33 → 2026-12-15 06:35 (3 registro(s), status [503 503 503])
  incidente: 2026-12-15 06:52 → 2026-12-15 06:52 (1 registro(s), status [0])
  mudança de conteúdo: 2026-12-15 06:40 hash eeee5555 → ffff6666

Compara local (páginas de exemplo): idênticas=false · 247 → 289 bytes · +4/-3 linhas
```

Ou seja: em uma hora de ronda (60 verificações por site), o blog não caiu
nenhuma vez, a loja ficou fora em dois incidentes curtos e trocou de
conteúdo duas vezes, e a API teve o pior momento — três `503` seguidos
(06:33–06:35) mais um timeout (`status 0`) às 06:52.

![Guarita com radar e os três sites da demo](assets/print.png)

![Gráfico de uptime e latência p95 gerado pelo próprio código](assets/grafico.svg)

## Como rodar

Requer Go 1.22+. Sem dependências externas.

```console
./bin/ara628 demo                                   # ronda fictícia, offline
./bin/ara628 analisar exemplo/historico.csv         # seu histórico → JSON
cat historico.csv | ./bin/ara628 analisar -         # ou pela entrada padrão
./bin/ara628 compara exemplo/pagina-antes.html exemplo/pagina-depois.html
./bin/ara628 verifica https://exemplo.com palavra   # 1 requisição, só nesta URL
./bin/ara628 serve                                  # guarita em http://127.0.0.1:6280
./bin/ara628 grafico assets/grafico.svg             # regenera o gráfico da demo
./bin/ara628 --version
./bin/ara628 --help
```

### Formato do histórico

```csv
site,momento,status,ms,hash,bytes
loja.exemplo,2026-12-15 06:00,200,132,aaaa1111,48210
loja.exemplo,2026-12-15 06:01,503,0,,0
```

- `status`: código HTTP da verificação; `0` significa sem resposta
  (timeout, DNS, conexão recusada). OK = 200–399.
- `ms`: latência da verificação em milissegundos (0 nas falhas).
- `hash`: impressão do conteúdo (ex.: sha256 encurtado); pode ficar vazio
  nas falhas — mudança é detectada contra o último hash não vazio.
- Os registros de cada site são lidos na ordem do arquivo (cronológica),
  e é nessa ordem que incidentes consecutivos são agrupados.

Um jeito simples de gerar esse CSV é um cron com `curl` salvando status,
tempo e hash — o Sentinela cuida da análise, não fica sondando sozinho.

## Interface web

```console
./bin/ara628 serve          # http://127.0.0.1:6280 (só localhost)
./bin/ara628 serve 7000     # outra porta, se quiser
```

A página é a guarita: casinha de madeira com janela acesa e placa 628,
holofote varrendo a noite, radar circular com varredura girando e os
sites como pontos luminosos, e o livro de ronda em papel com a tabela de
uptime/latência/incidentes/mudanças. Cole um CSV no livro e clique em
**Analisar** — o radar e a tabela se atualizam com os seus dados,
analisados no servidor local. Sem CDN, sem fonte externa, sem rede.

## API JSON (local)

| Rota | Método | O que devolve |
| --- | --- | --- |
| `/api/health` | GET | `{"ok": true, "agente": "ara628", ...}` |
| `/api/demo` | GET | relatório da demo, com `"simulacao": true` |
| `/api/analisar` | POST | relatório do CSV enviado (`{"csv": "..."}` ou CSV puro) |

Erros voltam em JSON com 400 (CSV inválido, com o número da linha),
404 (rota desconhecida) e 405 (método errado).

## Testes

```console
make test     # go vet + go test
make demo
make grafico
make check    # testes + demo + gráfico idêntico byte a byte
make assets   # regenera print.png/demo.gif (PIL)
```

Os testes cobrem os cálculos (uptime, p95, incidentes, mudanças de hash),
os erros de CSV, a demo determinística com os valores acima, o gráfico,
o diff com segredos mascarados, a máscara de URL, a verificação contra um
servidor local de teste (loopback — nenhuma rede externa) e a API
(health, demo, analisar, 400/404/405).

## Privacidade

- Local e privado por desenho: servidor só em `127.0.0.1`, sem nuvem,
  sem telemetria, sem dependências.
- A **única** conexão externa possível é o comando `verifica`, e só para
  a URL que você indicar explicitamente na linha de comando.
- Segredos nunca aparecem na saída: senha/token em URL e linhas de diff
  com `token=`/`senha=` são mascarados (`••••`).
- A demo é simulação rotulada com dados fictícios embutidos
  (`exemplo/historico.csv`) — não finge monitoramento vivo.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
