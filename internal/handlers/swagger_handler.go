package handlers

import (
	_ "embed"
	"net/http"

	"github.com/gin-gonic/gin"
)

// openapiSpec is the OpenAPI 3.0 contract for the StockWise API. It is
// embedded at build time so the binary is self-contained — no extra file
// to ship alongside the server.
//
//go:embed openapi.yaml
var openapiSpec []byte

// swaggerUIHTML renders Swagger UI via CDN against /openapi.yaml. We use
// the pinned 5.x bundle from JSDelivr so the page works without a build step.
// Kept inline (rather than a separate template file) so the handler has zero
// filesystem dependencies in production.
const swaggerUIHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>StockWise API — Reference</title>
  <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5.17.14/swagger-ui.css" />
  <style>
    body { margin: 0; background: #fafafa; }
    .topbar { display: none; }
  </style>
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5.17.14/swagger-ui-bundle.js" crossorigin></script>
  <script>
    window.addEventListener('load', function () {
      window.ui = SwaggerUIBundle({
        url: '/openapi.yaml',
        dom_id: '#swagger-ui',
        presets: [SwaggerUIBundle.presets.apis],
        layout: 'BaseLayout',
        deepLinking: true,
        persistAuthorization: true,
        tryItOutEnabled: true
      });
    });
  </script>
</body>
</html>`

// ServeOpenAPISpec writes the embedded OpenAPI YAML to the client.
// Content-Type is `application/yaml` per the OpenAPI media-type registration.
func ServeOpenAPISpec(c *gin.Context) {
	c.Data(http.StatusOK, "application/yaml; charset=utf-8", openapiSpec)
}

// ServeSwaggerUI renders Swagger UI pointing at /openapi.yaml. Cache disabled
// so developers always get the latest spec without a hard refresh.
func ServeSwaggerUI(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(swaggerUIHTML))
}
