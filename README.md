# Trabalho Final — Engenharia de Software (IFCE - S5)

Repositório modelo em **Go** estruturado para demonstrar, na prática e com fundamentação técnica, os **4 pilares de qualidade e automação de ambiente** exigidos na disciplina de Engenharia de Software:

1. **Gerenciador de dependências** (`Go Modules`: `go.mod` e `go.sum`)
2. **Formatador e organizador de imports** (`gofumpt` + `gci`, unificados no `golangci-lint v2`)
3. **Linter / checagem estática de código** (`golangci-lint v2` com 13 analisadores selecionados)
4. **Proteção para commits** (`Lefthook` + validador multiplataforma de *Conventional Commits* + GitHub Actions CI)

---

## Por que Go?

Escolhemos **Go** como linguagem diferente de Python por dois motivos principais:

* **Ecossistema rico para decisões técnicas reais:** diferente de linguagens em que há apenas uma ferramenta monolítica sem alternativas, Go oferece uma base oficial enxuta (`go mod`, `gofmt`, `go vet`) que pode — e em projetos profissionais deve — ser estendida com ferramentas especializadas (`gofumpt`, `gci`, `golangci-lint`, `lefthook`).
* **Feedback instantâneo em desenvolvimento e apresentação:** compilação, testes, formatação e análise estática executam em frações de segundo, permitindo que hooks de `pre-commit` rodem com atrito mínimo para o time.

---

## Estrutura do Repositório

```text
trabalho_final/
├── .github/
│   ├── dependabot.yml             # Atualização semanal das dependências
│   └── workflows/
│       └── ci.yml                 # Camada remota de proteção (CI no GitHub Actions)
├── cmd/
│   └── app/
│       ├── main.go                # CLI de demonstração (usa stdlib + externo + interno)
│       └── main_test.go           # Teste da execução do CLI
├── docs/
│   ├── dependencias.md            # Material do Pilar 1 (dependências)
│   └── demo-guide.md              # Roteiro passo a passo para demonstração ao vivo
├── internal/
│   └── task/
│       ├── repository.go          # Interface Repository, implementação em memória e Service
│       ├── task.go                # Entidade Task, validações e erros de domínio
│       └── task_test.go           # Testes unitários (usando testify)
├── scripts/
│   └── commitmsg/
│       ├── main.go                # Validador multiplataforma de Conventional Commits
│       └── main_test.go           # Testes do validador de mensagens de commit
├── .editorconfig                  # Padronização de indentação, encoding e EOL entre IDEs
├── .gitignore                     # Arquivos ignorados pelo Git
├── .golangci.yml                  # Configuração centralizada de linters e formatadores
├── go.mod                         # Manifesto do módulo e versões das dependências
├── go.sum                         # Checksums criptográficos das dependências
├── lefthook.yml                   # Hooks Git (pre-commit, commit-msg, pre-push)
├── Makefile                       # Atalhos de automação do ambiente
└── README.md                      # Documentação técnica e justificativas das escolhas
```

---

## Os 4 Pilares: Escolhas, Alternativas e Motivos Técnicos

### 1. Gerenciador de Dependências — `Go Modules` (`go.mod` / `go.sum`)

* **Arquivos:** `go.mod`, `go.sum`
* **Material detalhado:** [`docs/dependencias.md`](docs/dependencias.md)
* **Dependências reais no projeto:**
  * `github.com/google/uuid` (produção — geração de identificadores UUIDv4 para tarefas)
  * `github.com/stretchr/testify` (testes — asserções expressivas com `assert` e `require`)

#### Alternativas consideradas
* **`GOPATH` (legado):** não suportava versionamento por projeto; todos os repositórios compartilhavam a mesma árvore global.
* **`dep` e `Glide` (ferramentas históricas da comunidade):** surgiram antes do Go 1.11 para suprir a falta de gerenciamento de versões, mas foram oficialmente descontinuadas após a introdução dos Go Modules.
* **Modo `vendor` (`go mod vendor`):** copia o código das dependências para dentro do repositório Git. Útil em ambientes *air-gapped* (sem internet), mas infla o tamanho do repositório e os diffs de pull requests.

#### Motivos técnicos da escolha
* **Minimal Version Selection (MVS):** ao contrário de gerenciadores baseados em *SAT solvers* que frequentemente atualizam pacotes silenciosamente para a versão mais nova compatível, o Go Modules seleciona a **menor versão compatível** que satisfaz todos os requisitos, garantindo builds altamente determinísticos e reprodutíveis.
* **Segurança de cadeia de suprimentos (`go.sum`):** armazena hashes SHA-256 de cada módulo e valida contra o banco público auditável `sum.golang.org`, impedindo adulteração silenciosa de pacotes (`go mod verify`).
* **Higiene automatizada:** `go mod tidy` remove dependências não utilizadas e adiciona faltantes de forma reproduzível (e `go mod tidy -diff` permite validar isso em CI).

---

### 2. Formatador e Organizador de Imports — `gofumpt` + `gci`

* **Configuração:** seção `formatters` em `.golangci.yml` (e executáveis diretos no `Makefile`)

#### Alternativas consideradas
* **`gofmt` (nativo oficial):** garante a formatação sintática básica da linguagem e ordena imports alfabeticamente, mas é propositalmente permissivo em detalhes de estilo (ex.: linhas em branco extras, números octais antigos) e **não agrupa** imports por origem.
* **`goimports` (`golang.org/x/tools`):** adiciona/remove imports automaticamente e separa biblioteca padrão de terceiros, porém não separa pacotes **internos do próprio projeto** com a mesma previsibilidade determinística em times maiores.
* **`golines`:** focado especificamente em quebrar linhas longas, não atua como formatador completo nem organizador de imports.

#### Motivos técnicos da escolha
* **`gofumpt`:** é um *superset* estrito e 100% compatível com `gofmt` — todo código formatado pelo `gofumpt` já é válido para o `gofmt`, mas com menos margem para variações estilísticas entre desenvolvedores (reduzindo ruído em *code reviews*).
* **`gci`:** impõe ordenação determinística dos `import` em **3 grupos bem definidos**, reduzindo conflitos de merge e facilitando a leitura imediata do acoplamento de cada arquivo:
  1. Biblioteca padrão (`standard`) — ex.: `fmt`, `os`
  2. Dependências externas (`default`) — ex.: `github.com/google/uuid`
  3. Pacotes internos do projeto (`prefix(github.com/hiurysousa/Trabalho-Engenharia-de-Software)`) — ex.: `internal/task`
* **Unificação via `golangci-lint fmt`:** na v2 do `golangci-lint`, ambos os formatadores compartilham a mesma configuração em `.golangci.yml`, garantindo consistência entre execução local, hook de commit e CI.

---

### 3. Linter (Checagem Estática de Código) — `golangci-lint` (v2)

* **Configuração:** `.golangci.yml`

#### Alternativas consideradas
* **`go vet` (nativo oficial):** ótimo ponto de partida, porém intencionalmente conservador (foco em quase zero falsos positivos). Ele **não detecta** erros ignorados silenciosamente, complexidade ciclomática excessiva, código morto ou problemas de segurança comuns.
* **Linters isolados (`staticcheck`, `revive`, `errcheck`, `gosec`):** executá-los separadamente obriga cada ferramenta a carregar pacotes, construir a AST e fazer *type-checking* do zero, deixando o feedback lento e espalhando configurações em múltiplos arquivos.
* **SonarQube:** excelente para governança corporativa com histórico em servidor, mas exige infraestrutura dedicada e não é prático para feedback instantâneo em hooks de `pre-commit`.

#### Motivos técnicos da escolha
* **Arquitetura de meta-linter:** o `golangci-lint` faz o parsing e a análise de tipos **uma única vez** e executa os analisadores em paralelo com cache local, entregando velocidade de sub-segundo.
* **Configuração explícita (*opt-in*):** configuramos `default: none` em `.golangci.yml` e habilitamos manualmente **13 linters** com propósito claro, evitando alertas barulhentos e documentando o porquê de cada checagem:
  * **Corretude e tratamento de erros:** `errcheck`, `govet` (com `enable-all` + detecção de *shadowing*), `errorlint`, `nilerr`, `bodyclose`
  * **Bugs sutis e código morto:** `staticcheck`, `gocritic`, `ineffassign`, `unused`
  * **Segurança (SAST):** `gosec`
  * **Manutenibilidade e estilo:** `cyclop` (complexidade ciclomática máxima = 10), `revive`, `misspell`
* **Exclusões conscientes em testes:** relaxamos `cyclop`, `errcheck` e `gosec` em arquivos `*_test.go` para não penalizar tabelas de teste extensas mantendo rigor máximo no código de produção.

---

### 4. Proteção para Commits — `Lefthook` + Validador Go + GitHub Actions CI

* **Configuração:** `lefthook.yml`, `scripts/commitmsg/main.go` e `.github/workflows/ci.yml`

#### Alternativas consideradas
* **Hooks manuais em `.git/hooks/`:** o diretório `.git/` **não é versionado**, exigindo cópia manual por cada integrante do trio (fácil de esquecer e quebrar a padronização).
* **`pre-commit` (Python):** muito popular e maduro, porém introduz uma dependência obrigatória de runtime Python em um projeto Go.
* **`Husky` + `lint-staged` (Node.js):** padrão no ecossistema JavaScript, mas exigiria `package.json` e Node.js apenas para gerenciar hooks Git.

#### Motivos técnicos da escolha
* **Coerência de ecossistema e zero runtime extra:** o **Lefthook** é compilado como binário único em **Go**, instalado com o próprio `go install`, sem exigir Python, Node.js ou Ruby na máquina do time.
* **Desempenho e paralelismo:** executa comandos em paralelo (`parallel: true`) e filtra arquivos em *stage* (`{staged_files}`), impedindo que o hook se torne um gargalo no fluxo de trabalho.
* **Três pontos de proteção local configurados em `lefthook.yml`:**
  * `pre-commit`: verifica formatação + imports (`golangci-lint fmt --diff`), análise estática (`golangci-lint run ./...`) e integridade de dependências (`go mod verify`).
  * `commit-msg`: executa `scripts/commitmsg`, um validador escrito em Go puro que exige o padrão **Conventional Commits** (`feat:`, `fix:`, `docs:`, `refactor:`, etc.) e funciona de maneira idêntica no Windows, Linux e macOS.
  * `pre-push`: executa `go test ./...` e `go vet ./...` antes de enviar commits ao repositório remoto.
* **Defesa em profundidade (CI no GitHub Actions):** hooks locais podem ser pulados por qualquer usuário com `git commit --no-verify`. Por isso, espelhamos todas as verificações em `.github/workflows/ci.yml` (adicionando `go test -race -cover ./...`), garantindo que código fora do padrão não passe sem alerta no repositório remoto.

---

## Como Preparar o Ambiente

### Pré-requisitos
* **Go 1.24+** instalado (este projeto foi validado em Go 1.27)
* **Git** configurado
* `$GOPATH/bin` (geralmente `~/go/bin` no Linux/macOS ou `%USERPROFILE%\go\bin` no Windows) presente no `PATH`

### Instalação rápida (Linux / macOS / Git Bash com `make`)

```bash
make setup
```

### Instalação direta (Windows PowerShell ou qualquer SO sem `make`)

```powershell
go install mvdan.cc/gofumpt@latest
go install github.com/daixiang0/gci@latest
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest
go install github.com/evilmartians/lefthook/v2@latest
lefthook install
```

---

## Comandos Úteis

| Ação | Com `Makefile` | Comando direto |
| :--- | :--- | :--- |
| Executar aplicação | `make run` | `go run ./cmd/app` |
| Formatar + organizar imports | `make fmt` | `golangci-lint fmt` |
| Checar formatação (sem editar) | `make fmt-check` | `golangci-lint fmt --diff` |
| Rodar linter completo | `make lint` | `golangci-lint run ./...` |
| Rodar `go vet` (comparativo) | `make vet` | `go vet ./...` |
| Rodar testes | `make test` | `go test -v ./...` |
| Verificar dependências | `make deps-check` | `go mod verify && go mod tidy -diff` |
| Validação completa | `make check` | Todos os comandos acima |

---

## Roteiro da Apresentação ao Vivo

Para reproduzir os cenários de erro e bloqueio de commit durante a apresentação para a turma, consulte o guia passo a passo em [`docs/demo-guide.md`](docs/demo-guide.md).
