# PaperRAG Backend

[简体中文](README.md) · English

The Go and Gin service for PDF ingestion and evidence retrieval. It parses text and supported table and formula layouts, queues ingestion jobs, and stores chunks in PostgreSQL. Hybrid retrieval combines pgvector similarity, full-text search, and trigram matching. Configurable reranking refines the fused results.

## Related repositories

| Repository | Responsibility |
| --- | --- |
| [paper-rag-agent](https://github.com/Lchy2333/paper-rag-agent) | Agent gateway, chat orchestration, and authentication |
| [paper-rag-fronted](https://github.com/Lchy2333/paper-rag-fronted) | Vue web application |
| [paper-rag-deploy](https://github.com/Lchy2333/paper-rag-deploy) | Docker Compose orchestration and release scripts |
| [paper-rag-mcp](https://github.com/Lchy2333/paper-rag-mcp) | Model Context Protocol tools for the paper library |

## Local development

Use Go 1.26.5 or later, a C/C++ toolchain with CGO enabled for gojieba, PostgreSQL 18 with pgvector, and credentials for the configured embedding provider. Formula screenshot rendering also uses Python and PyMuPDF.

Run these commands from the repository root with a fresh local database. The configuration template uses SiliconFlow and 1,024-dimensional embeddings.

```bash
cp config/config.example.yaml config/config.yaml
createdb -U postgres paper_rag
psql -U postgres -d paper_rag -v ON_ERROR_STOP=1 -f db/init.sql

export POSTGRES_PASSWORD='<local database password>'
export SILICONFLOW_API_KEY='<provider key>'
export RAG_API_KEY='<service key shared with the Agent>'
CGO_ENABLED=1 go run ./cmd/server -config config/config.yaml
```

On Windows PowerShell, use `Copy-Item` to copy the template and set environment variables with `$env:VARIABLE = 'value'`. Set `$env:CGO_ENABLED = '1'` before running Go.

| Setting | Purpose |
| --- | --- |
| `database.*` | PostgreSQL host, user, password, and database |
| `ai.embedding.*` | Embedding endpoint, model, and dimension |
| `ai.rerank.*`, `ai.formula.*` | Reranker and formula OCR settings |
| `render.python_cmd` | Python executable with PyMuPDF for rendering |
| `server.api_key`, `server.admin_users` | Service key and administrative user IDs |

Match `ai.embedding.dimension` to `chunks.embedding` in PostgreSQL. Re-ingest the corpus when switching embedding models so indexed and query vectors share the same embedding space.

## API

```bash
curl -fsS http://localhost:8080/api/v1/health
```

Use a trusted user ID in `X-User-ID` for business requests. Add `X-API-Key` when a service key is configured. The Agent derives the user ID from the authenticated session before forwarding requests.

| Endpoint | Purpose |
| --- | --- |
| `GET /api/v1/health` | Service liveness |
| `POST /api/v1/documents` | Upload PDFs as multipart `file` fields and queue ingestion |
| `GET /api/v1/documents`, `GET /api/v1/documents/{id}` | List documents or poll an ingestion job until it is ready or failed |
| `POST /api/v1/documents/{id}/rechunk`, `DELETE /api/v1/documents/{id}` | Rebuild chunks or delete a document |
| `POST /api/v1/search` | Retrieve evidence via SSE. Events include `progress`, `result`, and `error` |
| `POST /api/v1/ask` | Administrator-only question answering |

## Project layout

| Path | Responsibility |
| --- | --- |
| `cmd/server/`, `internal/httpapi/` | Server startup and HTTP interface |
| `internal/parser/`, `internal/chunker/`, `internal/worker/` | PDF parsing, chunking, and job execution |
| `internal/service/`, `internal/store/` | Ingestion, retrieval, and PostgreSQL persistence |
| `db/`, `config/`, `goldentest/` | Database setup, configuration templates, and evaluation corpus |

## Testing and deployment

```bash
go test ./tests/unit
go vet ./...
```

Database integration tests use a separate test database. Set `TEST_DATABASE_PASSWORD` to run `go test ./tests/integration -run TestPostgresStore -v`. See [the evaluation guide](goldentest/README.md) for retrieval benchmarks. In Compose deployments, the backend is reached through the Agent or MCP service over the internal network.
