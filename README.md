# Importador de Tabelas de Frete em Lote

Aplicacao full stack para upload, validacao concorrente e acompanhamento de importacoes de tabelas de frete em CSV.

## Visao geral

O frontend envia um ou mais arquivos CSV para o backend. Cada importacao e criada em memoria, o processamento segue em background com goroutines e worker pool, e a interface acompanha o progresso via polling na API REST.

## Stack e dependencias

### Backend

- Go 1.22
- `net/http`, `encoding/csv`, `sync`, `time` e demais pacotes da stdlib
- sem dependencias externas

### Frontend

- Vue 3
- Vite
- TypeScript
- `@vitejs/plugin-vue`

### Infra

- Docker
- Docker Compose

## Funcionalidades entregues

- Upload de um ou mais arquivos CSV
- Processamento assincrono em background
- Worker pool configuravel por variavel de ambiente
- Acompanhamento de progresso por polling
- Listagem das importacoes realizadas
- Resumo com total, validas, invalidas e processadas
- Consulta paginada das linhas invalidas
- Highlight visual das celulas com erro no frontend
- Exportacao das linhas validas como JSON

## Formato esperado do CSV

```csv
origem,destino,peso_min,peso_max,valor
SAO PAULO,RIO DE JANEIRO,0,10,45.90
CURITIBA,FLORIANOPOLIS,0,5,32.00
```

## Regras de validacao

- `origem`, `destino`, `peso_min`, `peso_max` e `valor` sao obrigatorios
- `peso_min` deve ser numerico e nao pode ser negativo
- `peso_max` deve ser numerico e maior que `peso_min`
- `valor` deve ser numerico e maior que zero
- linhas duplicadas com a mesma combinacao `origem + destino + peso_min + peso_max` sao rejeitadas
- cada linha executa `time.Sleep(10 * time.Millisecond)` para simular validacao externa

## Como rodar

### Opcao recomendada: Docker Compose

Primeira subida ou apos alteracoes no codigo:

```bash
docker compose up -d --build
```

Para parar:

```bash
docker compose down
```

Para recriar apenas o frontend ou backend apos uma mudanca local:

```bash
docker compose up -d --build frontend
docker compose up -d --build backend
```

### Opcao alternativa: execucao local

#### Backend

```bash
cd backend
GOCACHE=/tmp/gocache go run ./cmd/api
```

#### Frontend

```bash
cd frontend
npm install
npm run dev
```

## Portas

### Padrao

- Backend: `http://localhost:8080`
- Frontend: `http://localhost:5173`

### Sobrescrevendo portas no host

```bash
BACKEND_PORT=8081 FRONTEND_PORT=5174 docker compose up -d --build
```

Nesse caso:

- Backend: `http://localhost:8081`
- Frontend: `http://localhost:5174`

## Endpoints

### Health check

- `GET /health`

### Importacao

- `POST /api/importar`
  - content type: `multipart/form-data`
  - campo esperado: `files`

Resposta:

```json
{
  "importacoes": [
    {
      "id": "imp-123",
      "arquivo": "fretes.csv",
      "status": "processando",
      "total": 0,
      "validas": 0,
      "invalidas": 0,
      "processadas": 0,
      "percentual": 0
    }
  ]
}
```

### Listagem de importacoes

- `GET /api/importacoes`

### Consulta paginada de erros

- `GET /api/importacoes/{id}/erros`
- query params opcionais:
  - `page`
  - `limit`

### Exportacao de linhas validas

- `GET /api/importacoes/{id}/validas`
- retorna um download JSON com as linhas validas da importacao

## Como validar o desafio

### 1. Gerar a massa de teste

```bash
cd massa-teste
python3 gerar-massa-teste.py
```

### 2. Subir a aplicacao

```bash
cd ..
docker compose up -d --build
```

### 3. Fazer o upload

Use o frontend em `http://localhost:5173` ou envie pelo Postman para:

```text
POST http://localhost:8080/api/importar
```

com `form-data` no campo `files`.

### 4. Acompanhar o progresso

Consultar:

```text
GET http://localhost:8080/api/importacoes
```

ou acompanhar pela tela, que faz polling automatico.

### 5. Validar os detalhes

- abrir os erros da importacao no frontend
- consultar `GET /api/importacoes/{id}/erros?page=1&limit=50`
- exportar as linhas validas pelo botao do frontend ou por `GET /api/importacoes/{id}/validas`

## Testes

### Backend

```bash
cd backend
GOCACHE=/tmp/gocache go test ./...
```

### Frontend

```bash
cd frontend
npm run build
```

## Variaveis de ambiente

### Backend

- `PORT`: porta HTTP do backend
- `WORKERS`: quantidade de workers do processamento

### Docker Compose

- `BACKEND_PORT`: porta publicada do backend no host
- `FRONTEND_PORT`: porta publicada do frontend no host

### Frontend

- `VITE_API_BASE_URL`: URL base opcional para chamadas diretas da API
- `VITE_PROXY_TARGET`: alvo do proxy do Vite

## Estrutura do projeto

```text
backend/
  cmd/api/main.go
  internal/handler/
  internal/importer/
  internal/store/
frontend/
  src/components/
  src/services/
massa-teste/
  gerar-massa-teste.py
docker-compose.yml
```

## Decisoes tecnicas

- Backend em Go usando apenas stdlib, mantendo a solucao leve e alinhada ao enunciado.
- Store em memoria protegida por mutex, sem banco de dados externo.
- Processamento assincrono por importacao: o upload responde rapido e o processamento continua em background.
- Worker pool com goroutines e canais para validar linhas em paralelo.
- Quantidade padrao de workers definida em `20`, valor alinhado ao requisito de performance do desafio.
- Regra de duplicidade centralizada no processamento para manter comportamento deterministico mesmo com concorrencia.
- Polling no frontend para acompanhar progresso sem depender de WebSocket.
- Paginacao dos erros no backend para evitar respostas muito grandes.
- Exportacao de linhas validas em JSON como diferencial funcional.
- Como a persistencia e em memoria, reiniciar a aplicacao limpa as importacoes anteriores.

## Observacoes finais

- O backend sobe por padrao com `WORKERS=20`.
- Cada linha validada executa obrigatoriamente `time.Sleep(10 * time.Millisecond)`.
- Se o backend for reiniciado, as importacoes somem porque o armazenamento e somente em memoria.
