# Roteiro de Demonstração ao Vivo (Apresentação)

Este guia contém testes rápidos e visuais para demonstrar os **4 pilares** funcionando em tempo real durante a apresentação do trabalho.

---

## 0. Mostrar a aplicação funcionando

```bash
go run ./cmd/app
go test -v ./...
```

---

## 1. Pilar 1 — Gerenciador de Dependências (`Go Modules`)

Tempo: cerca de 2 minutos. Material de apoio: [`dependencias.md`](dependencias.md).

**Antes de apresentar:** rodar `go mod download` (precisa de internet) e conferir com `git status` que está tudo limpo.

### A. Mostrar os arquivos (40 s)

Abrir `go.mod` (duas dependências diretas e uma `// indirect`) e `go.sum` (hashes SHA-256).

```bash
go mod verify
go mod why -m go.yaml.in/yaml/v3
```

### B. Errado: `go.mod` fora de sincronia (40 s)

Apagar do `go.mod` a linha `github.com/google/uuid v1.6.0` e rodar:

```bash
go mod tidy -diff
```

O comando mostra a linha que falta e sai com erro. É a mesma verificação que reprova no CI. Restaurar:

```bash
git checkout -- go.mod
```

### C. Errado: `go.sum` adulterado (30 s)

No `go.sum`, trocar um caractere do hash da linha `github.com/google/uuid v1.6.0 h1:` e rodar:

```bash
go build ./...
```

O Go interrompe com `checksum mismatch`. Restaurar:

```bash
git checkout -- go.sum
```

### D. Fechar (10 s)

Explicar o *Minimal Version Selection*: o Go usa a maior entre as versões mínimas exigidas, por isso o build é reproduzível.

---

## 2. Pilar 2 — Formatador (`gofumpt`) e Organizador de Imports (`gci`)

1. Abrir `cmd/app/main.go` e bagunçar intencionalmente o bloco de `import` e a formatação (ex.: colocar o pacote interno antes de `fmt`, adicionar linhas em branco extras ou remover espaços).
2. Mostrar que o `gofmt` padrão **não** separa os 3 grupos de import, enquanto a nossa configuração detecta o desvio imediatamente:
   ```bash
   golangci-lint fmt --diff
   ```
3. Corrigir automaticamente com um comando:
   ```bash
   golangci-lint fmt
   ```
4. Mostrar os 3 blocos restaurados em `cmd/app/main.go`:
   - `standard` (`fmt`, `os`, `time`)
   - `default` (`github.com/google/uuid`)
   - `prefix` (`github.com/hiurysousa/Trabalho-Engenharia-de-Software/internal/task`)

---

## 3. Pilar 3 — Linter (`golangci-lint` vs `go vet`)

1. Em `cmd/app/main.go`, introduzir um bug clássico em Go — ignorar silenciosamente o erro retornado por `tarefa.Complete(time.Now())`:
   ```go
   tarefa.Complete(time.Now())
   ```
2. Rodar primeiro o analisador nativo do Go:
   ```bash
   go vet ./...
   ```
   **Resultado esperado:** `go vet` **passa sem acusar nada**, demonstrando por que ele sozinho é insuficiente.
3. Rodar o `golangci-lint`:
   ```bash
   golangci-lint run ./...
   ```
   **Resultado esperado:** o linter `errcheck` **bloqueia imediatamente** apontando a linha exata onde o erro foi ignorado.

---

## 4. Pilar 4 — Proteção para Commits (`Lefthook` + Conventional Commits)

### Cenário A: Tentando commitar código com problema de linter/formatação
1. Manter o erro introduzido no passo anterior em stage (`git add cmd/app/main.go`).
2. Tentar commitar:
   ```bash
   git commit -m "fix(app): ignorar erro de exemplo"
   ```
3. **Resultado esperado:** o hook `pre-commit` do **Lefthook** interrompe o commit automaticamente e mostra qual verificação falhou (`format-and-imports` ou `lint`).

### Cenário B: Tentando commitar com mensagem fora do padrão
1. Reverter o código (`git checkout -- cmd/app/main.go`) e fazer uma alteração válida (ex.: comentário no código) em stage.
2. Tentar commitar com uma mensagem vaga:
   ```bash
   git commit -m "atualizei codigo"
   ```
3. **Resultado esperado:** o hook `commit-msg` bloqueia o commit exibindo o formato esperado de **Conventional Commits**.

### Cenário C: Commit válido + explicação do CI
1. Commitar com mensagem válida (ex.: `docs: atualizar exemplo`) — todos os hooks passam em paralelo.
2. Mostrar `.github/workflows/ci.yml` explicando por que a proteção local (`Lefthook`) precisa ser complementada por CI no servidor (para impedir bypass via `git commit --no-verify`).
