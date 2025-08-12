# Chunked Upload API – Backend (Go)

## Visão Geral
Upload de arquivos em partes (chunks) e montagem do arquivo final no servidor.

## Funcionalidades
- Upload multipartido
- Montagem por ordem de índice
- Persistência em disco

## Tecnologias Utilizadas
- net/http (stdlib)

## Pré-requisitos
- Go 1.22+

## Como Executar
Clone o repositório:
```bash
git clone https://github.com/seu-usuario/chunked-upload-api.git
cd chunked-upload-api
```

Instale dependências e rode em dev:
```bash
go mod tidy
go run ./...
```

Acesse no navegador/cliente:
```text
POST http://localhost:8089/upload | GET http://localhost:8089/assemble?id=abc&total=10
```

## Scripts Disponíveis
- `go run ./...` – executa em modo de desenvolvimento
- `go build` – gera binário de produção
- `go test ./...` – executa testes (se houver)

## Estrutura do Projeto
```
main.go
go.mod
uploads/ (gerado)
```

## Habilidades Demonstradas
I/O eficiente, protocolos de upload, organização de arquivos.
