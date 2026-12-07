# ms-debt-manager

Serviço que registra os débitos técnicos dos serviços da Pitaiya e sustenta o CRUD de débitos da interface web. Recebe os achados do `parrot` a cada scan, decide o que é novo ou resolvido e guarda o estado dos débitos. Veja o [handoff](handoff/README.md) para escopo, decisões e pendências.

## Estado

Scaffold em Go: um servidor Chi sem rotas, configurado por variáveis de ambiente. O ambiente local sobe o PostgreSQL e o S3 local em containers. A stack já está decidida, e o comportamento será especificado com o OpenSpec em [`openspec/`](openspec/).

## Pré-requisitos

- Go, na versão indicada em `go.mod`.
- Docker com Compose v2 e `make`. No Windows, use o Docker Desktop com a integração do WSL ativa (**Settings → Resources → WSL Integration**).
- [golangci-lint](https://golangci-lint.run/) v2, compilado com uma versão do Go igual ou maior que a do `go.mod`, para rodar a análise estática localmente.

## Executar

A partir de um clone limpo:

```sh
cp .env.example .env   # valores locais, sem segredo real
make up                # sobe o PostgreSQL e o S3 local e espera os dois ficarem prontos, com o bucket criado
make run               # inicia o serviço em http://localhost:8080
make down              # derruba os containers e mantém os dados
```

`docker compose down -v` também apaga os dados. As portas ficam só em `127.0.0.1` e podem ser trocadas no `.env` (`POSTGRES_PORT`, `S3_PORT`).

O S3 local é o SeaweedFS, que cria sozinho o bucket de `S3_BUCKET`. Em produção, o bucket fica no Cloudflare R2.

### Acessar o banco e o bucket

```sh
docker compose exec postgres psql -U debt -d debt_manager            # console do PostgreSQL
docker compose exec s3 sh -c 'echo s3.bucket.list | weed shell'      # lista os buckets do S3 local
```

Clientes de fora dos containers usam `DATABASE_URL` e as variáveis `S3_*` do `.env`. Com a AWS CLI, por exemplo: `AWS_ACCESS_KEY_ID=local-access-key AWS_SECRET_ACCESS_KEY=local-secret-key aws --endpoint-url http://localhost:8333 s3 ls s3://debt-reports`.

### Configuração

O serviço lê só variáveis de ambiente (`internal/config`). Se faltar uma variável obrigatória ou algum valor for inválido, ele não sobe e lista todos os problemas.

| Variável | Obrigatória | Uso |
| --- | --- | --- |
| `HTTP_ADDR` | Não (padrão `:8080`) | Endereço do servidor HTTP |
| `DATABASE_URL` | Sim | URL do PostgreSQL (`postgres://`) |
| `S3_ENDPOINT` | Sim | Endpoint da API S3 (`http://` ou `https://`) |
| `S3_REGION` | Sim | Região. No R2, `auto` |
| `S3_BUCKET` | Sim | Bucket dos relatórios brutos |
| `S3_ACCESS_KEY_ID` | Sim | Chave de acesso |
| `S3_SECRET_ACCESS_KEY` | Sim | Segredo da chave |
| `S3_FORCE_PATH_STYLE` | Não (padrão `false`) | `true` para endereçar o bucket pelo caminho, como no S3 local |

Os valores do `.env.example` valem só para os containers locais. Credenciais reais, como as do R2, vêm do Infisical e nunca entram no repo.

## Verificação

```sh
gofmt -l .
go vet ./...
go build -o /dev/null ./...   # compila sem gravar o binário no repo
go test ./...
golangci-lint run ./...       # inclui o depguard, que barra imports proibidos no domínio
```

A CI (`.github/workflows/ci.yml`) roda os mesmos comandos em todo Pull Request, em dois jobs: `verify` (formatação, `go vet`, build e testes) e `lint` (`golangci-lint`, configurado em `.golangci.yml`). Mantenha os nomes dos jobs: eles podem virar checks obrigatórios.
