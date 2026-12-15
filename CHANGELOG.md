# Changelog

## 1.0.0 — 2026-12-15

- Lançamento do ARA 628 — Sentinela Web (Go, só biblioteca padrão),
  da família 6xx Automação & Integrações.
- Análise local de histórico de verificações em CSV
  (`site,momento,status,ms,hash,bytes`): uptime %, latência média/p95/
  mínima/máxima (só respostas OK), incidentes como falhas consecutivas,
  mudanças de hash de conteúdo e estado de cada site
  (estável/atenção/crítico/fora do ar).
- `compara <a> <b>`: sha256 e diff de linhas (LCS) entre dois arquivos
  locais, com segredos mascarados (••••) nas linhas exibidas.
- `verifica <url> [palavra]`: única integração externa, e só para a URL
  indicada explicitamente pelo usuário — uma requisição, com status,
  tempo, bytes, sha256 e busca de palavra; senha/token da URL mascarados
  na saída. Demo, testes, CI e servidor nunca fazem conexão externa:
  a demo é simulação local rotulada com dados fictícios embutidos.
- Guarita web em `127.0.0.1:6280`: casinha com holofote varrendo a noite,
  radar circular com os sites como pontos luminosos e livro de ronda;
  API JSON `GET /api/health`, `GET /api/demo` e `POST /api/analisar`
  (CSV colado na página, analisado localmente).
- CLI `demo` (determinística, offline), `analisar`, `compara`, `verifica`,
  `serve`, `grafico`, `--version` e `--help`; gráfico SVG gerado pelo
  próprio código.
