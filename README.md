# Transaction Risk Engine

API backend desenvolvida em Go para análise de risco transacional, simulando regras comuns em ambientes de banco e fintech.

O projeto foi construído com foco em organização em camadas, validação de entrada, regras de negócio separadas, respostas HTTP consistentes, logs e testes unitários.

## Objetivo

Simular a análise de risco de transações financeiras com base em critérios de negócio, retornando decisões como:

- approved
- manual_review
- rejected

## Tecnologias utilizadas

- Go
- net/http
- JSON
- Testes unitários com pacote testing
- Arquitetura modular por camadas

## Estrutura do projeto

```bash
transaction-risk-engine/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── handlers/
│   │   ├── analyze.go
│   │   ├── demo.go
│   │   └── health.go
│   ├── models/
│   │   └── transaction.go
│   ├── server/
│   │   └── router.go
│   └── services/
│       ├── risk.go
│       └── risk_test.go
├── go.mod
└── README.md

Resumo técnico do projeto

Este projeto foi desenvolvido para simular um cenário próximo ao de sistemas utilizados em bancos e fintechs, com foco em análise de risco transacional no backend. A aplicação recebe dados de uma transação, valida o payload, aplica regras de negócio e retorna uma decisão consistente com base em critérios de risco.

A estrutura foi organizada em camadas para separar responsabilidades entre entrada HTTP, modelos de dados, roteamento e lógica de negócio. Essa abordagem melhora a legibilidade do código, facilita manutenção e deixa a base preparada para futuras evoluções técnicas.

Além da análise principal, a API também conta com endpoints auxiliares para demonstração, visualização de regras e simulação de cenários, o que torna o projeto mais apresentável para portfólio, entrevistas técnicas e publicação no GitHub.

Entre os pontos implementados, o projeto inclui:

* validação de entrada
* separação da regra de negócio em service
* respostas JSON padronizadas
* uso de status HTTP coerentes com cada cenário
* logs no terminal para rastreabilidade
* timestamp de processamento
* testes unitários cobrindo os principais fluxos

Evoluções futuras planejadas

A base atual foi construída para permitir expansão gradual com recursos mais próximos de ambientes de produção. Entre as próximas evoluções possíveis estão:

* integração com PostgreSQL para persistência das análises e histórico de transações
* uso de Redis para idempotência, cache e controle de transações duplicadas
* documentação automática com Swagger/OpenAPI
* containerização com Docker para padronizar execução e facilitar deploy
* observabilidade com logs estruturados, métricas e monitoramento
* autenticação e autorização para proteger os endpoints
* configuração por variáveis de ambiente
* middlewares para logging, recovery e controle de requisições
* arquitetura preparada para expansão em microsserviços
* integração com mensageria para processamento assíncrono de eventos.
