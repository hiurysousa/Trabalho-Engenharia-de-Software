MODULE := github.com/hiurysousa/Trabalho-Engenharia-de-Software

.PHONY: setup hooks-install run fmt fmt-check lint vet test test-race deps-check check

## Instala todas as ferramentas do ambiente de desenvolvimento e ativa os hooks Git
setup:
	go install mvdan.cc/gofumpt@latest
	go install github.com/daixiang0/gci@latest
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest
	go install github.com/evilmartians/lefthook/v2@latest
	lefthook install

## Ativa os hooks de proteção de commit no repositório local
hooks-install:
	lefthook install

## Executa a aplicação CLI de demonstração
run:
	go run ./cmd/app

## Aplica formatação estrita (gofumpt) e organiza imports em 3 grupos (gci)
fmt:
	gofumpt -extra -w .
	gci write -s standard -s default -s "prefix($(MODULE))" .

## Verifica formatação e organização de imports sem alterar arquivos
fmt-check:
	golangci-lint fmt --diff

## Executa análise estática completa via golangci-lint
lint:
	golangci-lint run ./...

## Executa o analisador estático nativo do Go (útil para comparar com golangci-lint)
vet:
	go vet ./...

## Executa a suíte de testes unitários
test:
	go test -v ./...

## Executa os testes com detector de race conditions e cobertura
test-race:
	go test -race -cover ./...

## Verifica integridade criptográfica e limpeza do go.mod / go.sum
deps-check:
	go mod verify
	go mod tidy -diff

## Executa todas as verificações de qualidade de uma vez
check: fmt-check lint test deps-check
