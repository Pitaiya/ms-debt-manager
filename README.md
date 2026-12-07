# ms-debt-manager

Serviço que registra os débitos técnicos dos serviços da Pitaiya e sustenta o CRUD de débitos da interface web. Recebe os achados do `parrot` a cada scan, decide o que é novo ou resolvido e guarda o estado dos débitos. Veja o [handoff](handoff/README.md) para escopo, decisões e pendências.

## Estado

Scaffold em Go: um servidor Chi sem rotas. A stack já está decidida, e o comportamento será especificado com o OpenSpec em [`openspec/`](openspec/).

## Pré-requisitos

- Go, na versão indicada em `go.mod`.
- [golangci-lint](https://golangci-lint.run/) v2, compilado com uma versão do Go igual ou maior que a do `go.mod`, para rodar a análise estática localmente.

## Executar

```sh
go run .   # sobe o servidor HTTP na porta 8080
```

## Verificação

```sh
gofmt -l .
go vet ./...
go build -o /dev/null ./...   # compila sem gravar o binário no repo
go test ./...
golangci-lint run ./...       # inclui o depguard, que barra imports proibidos no domínio
```

A CI (`.github/workflows/ci.yml`) roda os mesmos comandos em todo Pull Request, em dois jobs: `verify` (formatação, `go vet`, build e testes) e `lint` (`golangci-lint`, configurado em `.golangci.yml`). Mantenha os nomes dos jobs: eles podem virar checks obrigatórios.
