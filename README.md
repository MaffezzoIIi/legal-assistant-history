# API Go para Histórico de Conversa

Este projeto é uma API simples para receber o histórico de conversas de chat e armazená-lo em um banco de dados PostgreSQL.

## Estrutura do Projeto

```text
legal-assistant-history
├── cmd
│   └── main.go          # Ponto de entrada da aplicação
├── internal
│   ├── api
│   │   └── handler.go   # Manipuladores de requisições da API
│   ├── db
│   │   └── postgres.go  # Lógica de conexão com o banco de dados
│   └── models
│       └── conversation.go # Estrutura de dados para conversas
├── go.mod                # Definição do módulo
├── go.sum                # Checksums do módulo
└── README.md             # Documentação do projeto
```

## Instruções de Configuração

1. **Clone o repositório:**

   ```bash
   git clone <repository-url>
   cd legal-assistant-history
   ```

2. **Instale as dependências:**

   ```bash
   go mod tidy
   ```

3. **Configure o PostgreSQL:**
   - Certifique-se de que o PostgreSQL está instalado e em execução.
   - Crie um banco de dados para a aplicação.

4. **Configure a conexão com o banco de dados:**
   - Atualize as configurações de conexão no arquivo `internal/db/postgres.go`.

5. **Execute a aplicação:**

   ```bash
   go run cmd/main.go
   ```

## Uso

- A API expõe endpoints para receber o histórico de conversas de chat. Você pode usar ferramentas como `curl` ou Postman para interagir com a API.

### Exemplo de Requisição

```http
POST /api/conversations
Content-Type: application/json

{
    "user_id": "12345",
    "messages": [
        {
            "timestamp": "2023-10-01T12:00:00Z",
            "text": "Olá, como posso ajudar você?"
        },
        {
            "timestamp": "2023-10-01T12:01:00Z",
            "text": "Preciso de ajuda com meu pedido."
        }
    ]
}
```

## Licença

Este projeto está licenciado sob a Licença MIT.
