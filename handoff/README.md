# Handoff do ms-debt-manager

## Escopo

Registra os débitos técnicos e sustenta o CRUD de débitos do app web do `twig`. Recebe do `parrot` o estado completo de cada scan, decide o que é novo ou resolvido e guarda o estado dos débitos. Trata só de débitos técnicos: o cruzamento de scan e métricas acontece fora daqui.

## Decisões

- **Stack:** Go, Chi, PostgreSQL com `pgx` e `sqlc` (sem ORM) e migrações com goose em `db/migrations/`. Decidida nas ADR-0001 e ADR-0002. O resumo está na Station, em `context/stack-managers.md`.
- **Dois armazenamentos:** o estado dos débitos fica no PostgreSQL, sem expiração. O relatório bruto de cada scan vai para um bucket privado (R2 pela API S3), com expiração por prefixo. Só este serviço grava no bucket. Veja `context/technical-debt.md` na Station.
- **Arquitetura:** princípios da Clean Architecture, com pacotes por domínio em `internal/` e sem pastas por camada (ADR-0005, no Confluence).
  - Pacotes previstos: `debt`, `scan` e `prreport` (domínio), `httpapi` (entrada), `postgres`, `reportstore` e `integrations` (adaptadores).
  - O domínio não importa Chi, `pgx`, código do `sqlc`, cliente S3 nem adaptadores.
  - A interface é declarada por quem a usa, e interfaces ficam nas fronteiras externas.
  - Handlers não têm regra de negócio.
  - O caso de uso define o limite da transação por uma interface, sem expor o `pgx`.
  - Tipos do `sqlc` ficam em `postgres`, e DTOs HTTP em `httpapi`.
  - A montagem das implementações fica no `main.go`.
- **Ambiente local:** `compose.yaml` com PostgreSQL 18 e SeaweedFS (`weed mini`) como S3 local. A ADR-0006 trocou o MinIO da ADR-0002, que foi descontinuado. O `make up` espera o bucket existir, porque o SeaweedFS o cria depois de subir. O container roda só o necessário ao S3: WebDAV e os catálogos Iceberg e Lance ficam desligados. O servidor de administração, que não tem autenticação, sempre sobe, mas fica no loopback do container com a interface desligada. Só a porta do S3 é publicada.
- **Configuração:** só por variáveis de ambiente, lidas e validadas em `internal/config` e montadas no `main.go`. O `.env.example` traz apenas valores locais. Segredos reais vêm do Infisical e nunca entram no repo nem nas mensagens de erro.
- **Banco próprio:** nenhum outro serviço o acessa.
- **Sem credenciais de GitHub ou Jira:** elas ficam no `ms-integrations`. Este serviço entrega pronto o corpo do comentário e o resultado do check.
- **Formato do achado:** o schema `scan-report` do repo `contracts`.
- **Especificação com OpenSpec:** o comportamento vive em `openspec/specs/` e muda por proposta em `openspec/changes/`, inclusive correção de bug. O fluxo é `/openspec-explore`, `/openspec-propose`, `/openspec-apply-change` e `/openspec-archive-change`. O contexto que o agente recebe está em `openspec/config.yaml`. Requisito mora só em `specs/`.
- **CI:** os jobs `verify` e `lint` do `.github/workflows/ci.yml` rodam em todo Pull Request e em push na `main`. O `depguard`, no `.golangci.yml`, barra nos pacotes `debt`, `scan` e `prreport` os imports de Chi, `pgx`, clientes S3 e dos pacotes `postgres`, `httpapi`, `reportstore` e `integrations`. Ao criar um pacote de domínio ou adotar outra biblioteca de infraestrutura, atualize a regra.
- **Repo público:** antes de copiar conteúdo de fontes privadas (Confluence, `contracts`), confirme que ele pode ser publicado.

## Pendências

- Converter os requisitos do Confluence em specs do OpenSpec, uma mudança por comportamento.
- Confirmar, com o dono deste serviço, os campos obrigatórios do `scan-report` e os valores de `severity`. Hoje são propostas no `contracts`.
- Verificar se o R2 suporta expiração por prefixo.
- Em aberto na Station: prazos de retenção, layout das chaves do bucket, formato dos eventos e infraestrutura de deploy.
- Criar `docs/` quando houver contexto durável do serviço.

## Estado

Scaffold: servidor Chi sem rotas, que lê e valida a configuração. O ambiente local sobe o PostgreSQL e o S3, mas o serviço ainda não conecta a eles. Ainda não há migrações nem interfaces.

## Onde começar

`openspec/config.yaml` (contexto do agente) e as notas da Station `context/technical-debt.md`, `context/stack-managers.md` e `context/integrations.md`. O código começa em `main.go`.
