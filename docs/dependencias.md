# Pilar 1 — Gerenciador de Dependências (`Go Modules`)

Material do Pilar 1: o que cada arquivo guarda, como o Go escolhe versões, como conferir e o que costuma ser perguntado.

---

## O que é

O gerenciador de dependências vem dentro do próprio comando `go`. Não há ferramenta para instalar nem ambiente virtual para criar.

| Arquivo | O que guarda | Python | Java |
| :--- | :--- | :--- | :--- |
| `go.mod` | Nome do módulo, versão do Go e versões exigidas | `pyproject.toml` | `pom.xml` / `build.gradle` |
| `go.sum` | Hashes para conferir a integridade do que foi baixado | hashes do `uv.lock` / `poetry.lock` | `verification-metadata.xml` |

Os dois são versionados no Git.

---

## `go.mod`, linha por linha

```go
module github.com/hiurysousa/Trabalho-Engenharia-de-Software

go 1.27.5

require (
	github.com/google/uuid v1.6.0
	github.com/stretchr/testify v1.12.1
)

require go.yaml.in/yaml/v3 v3.0.5 // indirect
```

| Trecho | Significado |
| :--- | :--- |
| `module` | Nome do projeto e prefixo dos pacotes internos |
| `go 1.27.5` | Versão mínima do Go; o CI usa este campo (`go-version-file: go.mod`) |
| `google/uuid` | Dependência direta: gera o identificador de cada tarefa |
| `stretchr/testify` | Dependência direta, usada nos testes |
| `// indirect` | Nenhum código nosso importa; está ali porque uma dependência precisa |

---

## `go.sum`

Cada módulo tem duas linhas: o hash do conteúdo do módulo e o hash só do `go.mod` dele.

```text
github.com/google/uuid v1.6.0 h1:NIvaJDMOsjHA8n1jAhLSgzrAzy1Hgr+hNrb57e+94F0=
github.com/google/uuid v1.6.0/go.mod h1:TIyPZe4MgqvfeYDBFedMoGGpEw/LqOeaOT+nhxU+yHo=
```

- `h1:` é um SHA-256 em Base64.
- Na primeira vez que um módulo entra no projeto, o hash é conferido no banco público `sum.golang.org`.
- Depois disso, se o conteúdo baixado não bater com o `go.sum`, o Go interrompe com `checksum mismatch`.
- `go.sum` **não é um lockfile**: quem define as versões é o `go.mod`.

---

## Como o Go escolhe versões: MVS

*Minimal Version Selection*: para cada módulo, o Go usa a **maior entre as versões mínimas exigidas** por quem depende dele, e nada mais novo que isso.

Exemplo: se o projeto exige `lib v1.2.0` e uma dependência exige `lib v1.4.0`, o Go usa a `v1.4.0`, mesmo que já exista a `v1.9.0`.

Resultado: a mesma entrada gera sempre o mesmo build. Atualizar é uma decisão explícita (`go get`).

---

## Comandos

| Comando | Para que serve |
| :--- | :--- |
| `go get github.com/google/uuid@v1.6.0` | Adiciona ou muda a versão de uma dependência |
| `go mod tidy` | Acrescenta o que falta e remove o que sobra |
| `go mod tidy -diff` | Só mostra a diferença; sai com erro se houver |
| `go mod verify` | Confere se os módulos baixados não foram alterados |
| `go mod graph` | Mostra quem depende de quem |
| `go mod why -m go.yaml.in/yaml/v3` | Explica por que um módulo está no projeto |
| `go list -m -u all` | Lista o que tem versão mais nova |

---

## Onde o projeto protege as dependências

| Momento | Verificação | Arquivo |
| :--- | :--- | :--- |
| `git commit` que altera `go.mod` ou `go.sum` | `go mod verify` | `lefthook.yml` |
| Push na `main` ou pull request | `go mod verify` e `go mod tidy -diff` | `.github/workflows/ci.yml` |
| Toda semana | Dependabot abre pull request com as atualizações | `.github/dependabot.yml` |

---

## Alternativas que ficaram de fora

| Alternativa | Por que não |
| :--- | :--- |
| `GOPATH` | Sem versão por projeto |
| `dep` / `Glide` | Descontinuados depois dos Go Modules |
| `go mod vendor` | Copia as bibliotecas para o repositório e aumenta os diffs |

---

## Perguntas prováveis

**Precisa de ambiente virtual, como no Python?**
Não. O cache de módulos é compartilhado, mas cada projeto aponta a sua versão no `go.mod`, então um não interfere no outro.

**E se o autor de uma biblioteca trocar o código de uma versão já publicada?**
O hash deixa de bater com o `go.sum` e o build falha.

**E se duas dependências pedirem versões diferentes da mesma biblioteca?**
O MVS escolhe a maior das duas. Versões principais diferentes (`v2`, `v3`) têm caminhos de import diferentes e podem coexistir.

**Por que `yaml` aparece se o projeto não usa YAML?**
É indireta: vem por causa do `testify`. `go mod why -m go.yaml.in/yaml/v3` mostra o caminho.

---

## Referência

<https://go.dev/ref/mod>
