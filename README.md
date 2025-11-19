# API de Histórico de Conversas (Go + PostgreSQL)

API simples para registrar conversas e mensagens associadas num banco PostgreSQL (focada em histórico de assistente jurídico). Fornece endpoints REST para criar conversações, adicionar mensagens e consultar histórico.

## Sumário

1. Visão Geral
2. Arquitetura & Estrutura
3. Endpoints da API
4. Modelos de Dados
5. Execução Local (Windows / Linux / macOS)
6. Configuração do Banco de Dados
7. Variáveis de Ambiente (Sugestão)
8. Exemplos de Uso (curl / PowerShell)

## 1. Visão Geral

O serviço persiste conversas (conversation) e suas mensagens (message). Cada conversa tem um `cid` externo (string) e um `user_id`. Mensagens pertencem a uma conversa via o `cid` e são armazenadas com `role` (ex: `user`, `assistant`).

## 2. Arquitetura & Estrutura

```text
legal-assistant-history
├── cmd
│   └── main.go              # Inicializa servidor HTTP e registra rotas
├── internal
│   ├── api
│   │   └── handler.go       # Handlers HTTP (CRUD de conversas/mensagens)
│   ├── db
│   │   └── postgres.go      # Conexão e operações no PostgreSQL
│   └── models
│       └── conversation.go  # Estruturas (payloads e entidades)
├── run_local.ps1            # Build + execução no Windows
├── go.mod / go.sum          # Módulo e dependências
└── README.md                # Documento atual
```

Dependências principais:

- `github.com/gorilla/mux` (roteamento HTTP)
- `github.com/lib/pq` (driver PostgreSQL)

## 3. Endpoints da API

| Método | Caminho | Descrição | Payload (Body) | Resposta |
|--------|---------|-----------|----------------|----------|
| POST   | /api/conversations/create | Cria uma conversa | `{"cid": string, "user_id": number}` | `201 {"cid": string}` |
| POST   | /api/conversations/{cid}/messages | Adiciona mensagem à conversa (usa body, ignora atualmente o path param) | `{"cid": string, "user_id": number, "content": string, "role": string}` | `201` |
| GET    | /api/conversations/{id} |  | N/A | `200 Conversation` |
| GET    | /api/conversations/{cid}/messages | Lista mensagens por `cid` | N/A | `200 [MessageResponse]` |
| GET    | /api/conversations | Lista todas as conversas (com mensagens mínimas) | N/A | `200 [Conversation]` |

## 4. Modelos de Dados (JSON)

ConversationPayload:

```json
{
   "cid": "abc123",
   "user_id": 42
}
```

MessagePayload:

```json
{
   "cid": "abc123",
   "user_id": 42,
   "content": "Texto da mensagem",
   "role": "user"
}
```

Conversation (resposta agregada):

```json
{
   "id": 1,
   "user_id": 42,
   "cid": "abc123",
   "messages": [
      { "id": 10, "conversation_id": 1, "user_id": 42, "content": "Oi", "timestamp": "2025-11-09T00:00:00Z", "role": "user" }
   ],
   "created_at": "2025-11-09T00:00:00Z",
   "updated_at": "2025-11-09T00:00:00Z"
}
```

## 5. Execução Local

Pré-Requisitos:

- Go >= 1.18
- PostgreSQL em execução

### Windows (PowerShell)

```powershell
git clone <REPO_URL>
cd legal-assistant-history
go mod tidy
go build -o legal-assistant-history.exe ./cmd/main.go
./legal-assistant-history.exe
```

Ou usar script:

```powershell
./run_local.ps1
```

### Linux / macOS

```bash
git clone <REPO_URL>
cd legal-assistant-history
go mod tidy
go run ./cmd/main.go
```

Servidor padrão: `http://localhost:8080`

## 6. Configuração do Banco de Dados

Conexão atual (hardcoded em `internal/db/postgres.go`):

```text
host=localhost port=5432 user=legaluser password=legalpassword dbname=legaldb sslmode=disable
```

Crie usuário e banco (exemplo):

```sql
CREATE USER legaluser WITH PASSWORD 'legalpassword';
CREATE DATABASE legaldb OWNER legaluser;
GRANT ALL PRIVILEGES ON DATABASE legaldb TO legaluser;
```

Tabelas são criadas automaticamente se não existirem.

### Exemplo com Docker (opcional)

```bash
docker run --name legal-postgres -e POSTGRES_USER=legaluser -e POSTGRES_PASSWORD=legalpassword -e POSTGRES_DB=legaldb -p 5432:5432 -d postgres:15
```

## 7. Variáveis de Ambiente

Substituir string fixa por variáveis:

| Nome | Exemplo |
|------|---------|
| DB_HOST | localhost |
| DB_PORT | 5432 |
| DB_USER | legaluser |
| DB_PASSWORD | legalpassword |
| DB_NAME | legaldb |
| DB_SSLMODE | disable |

Depois montar a connection string dinamicamente

## 8. Exemplos de Uso

### Criar Conversa

```bash
curl -X POST http://localhost:8080/api/conversations/create \
   -H "Content-Type: application/json" \
   -d '{"cid":"abc123","user_id":42}'
```

### Adicionar Mensagem

```bash
curl -X POST http://localhost:8080/api/conversations/abc123/messages \
   -H "Content-Type: application/json" \
   -d '{"cid":"abc123","user_id":42,"content":"Olá, preciso de ajuda","role":"user"}'
```

### Listar Mensagens por CID

```bash
curl http://localhost:8080/api/conversations/abc123/messages
```

### Recuperar Conversa (após corrigir rota)

```bash
curl http://localhost:8080/api/conversations/abc123
```

### PowerShell (Windows) exemplo

```powershell
Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/conversations/create -ContentType 'application/json' -Body '{"cid":"abc123","user_id":42}'
```

## Licença

Licença MIT. Consulte o arquivo `LICENSE` (criar se ainda não existir).

---
_Documento atualizado em 2025-11-19._
