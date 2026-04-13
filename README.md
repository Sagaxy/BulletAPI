# BulletAPI

## Tecnologias
- Go
- Gin
- SQLite
- GORM
- Docker

---

## Para rodar localmente

```bash
go mod tidy
export APP_ENCRYPTION_KEY=12345678901234567890123456789012
go run ./cmd/main.go
```

`APP_ENCRYPTION_KEY` precisa ter exatamente 32 caracteres.

## Para rodar com Docker

```bash
docker build -t bulletapi .
docker run --rm -p 8080:8080 --name bulletapi \
	-e APP_ENCRYPTION_KEY=12345678901234567890123456789012 \
	bulletapi
```

## Para rodar com Docker e persistir o SQLite

O banco SQLite e criado no arquivo `data.db` dentro de `/app`.
Para nao perder os dados ao recriar o container, monte um volume:

```bash
docker build -t bulletapi .
docker run --rm -p 8080:8080 --name bulletapi \
	-e APP_ENCRYPTION_KEY=12345678901234567890123456789012 \
	-v bulletapi_data:/app \
	bulletapi
```

## Rotas e Endpoints

Em API HTTP, "rota" e "endpoint" normalmente significam a mesma coisa: o caminho HTTP exposto pelo servidor.

- `GET /ping`: teste rapido de vida da API.
- `POST /secret`: salva uma chave criptografada por apelido.
- `GET /secret/:nickname`: busca no SQLite pelo apelido, descriptografa a chave e retorna no response.

### Exemplos

Criar segredo:

```bash
curl -X POST http://localhost:8080/secret \
	-H "Content-Type: application/json" \
	-d '{"nickname":"saga","key":"minha-chave-secreta"}'
```

Buscar segredo por apelido:

```bash
curl http://localhost:8080/secret/saga
```

## Teste rapido

```bash
curl http://localhost:8080/ping
```