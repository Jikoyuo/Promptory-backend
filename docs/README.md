# StockWise API Docs

The canonical OpenAPI spec lives at [`internal/handlers/openapi.yaml`](../internal/handlers/openapi.yaml). It is embedded into the server binary at compile time via `//go:embed`.

The copy at [`docs/openapi.yaml`](./openapi.yaml) is a convenience snapshot for tools that prefer reading from `docs/` (e.g. some CI lint jobs, doc generators). **If you edit one, copy to the other** — or delete this copy and only keep the embedded one.

## How to view

With the server running:

- Swagger UI: <http://localhost:8080/docs>
- Raw spec: <http://localhost:8080/openapi.yaml>

## How to regenerate clients

Any OpenAPI 3.0 generator works. Example using `openapi-generator-cli`:

```sh
openapi-generator-cli generate \
  -i internal/handlers/openapi.yaml \
  -g typescript-fetch \
  -o ../stockwise-frontend/src/api
```
