package notelink

import (
	"github.com/gofiber/fiber/v3"
)

// SwaggerUIHandler returns a handler that serves the Swagger UI
// The Swagger UI is loaded from CDN and points to /api-docs/openapi.json
func (an *ApiNote) SwaggerUIHandler() fiber.Handler {
	return func(c fiber.Ctx) error {
		html := an.generateSwaggerHTML()
		c.Set("Content-Type", "text/html")
		return c.SendString(html)
	}
}

// ScalarUIHandler returns a handler that serves the Scalar API documentation UI
// Scalar is a modern alternative to Swagger UI with a cleaner interface
func (an *ApiNote) ScalarUIHandler() fiber.Handler {
	return func(c fiber.Ctx) error {
		html := an.generateScalarHTML()
		c.Set("Content-Type", "text/html")
		return c.SendString(html)
	}
}

// generateSwaggerHTML creates the Swagger UI HTML page
func (an *ApiNote) generateSwaggerHTML() string {
	return `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>` + an.config.Title + ` - Swagger UI</title>
    <link rel="icon" type="image/png" sizes="32x32" href="/icon.png">
    <link rel="stylesheet" type="text/css" href="https://unpkg.com/swagger-ui-dist@5.11.0/swagger-ui.css" integrity="sha384-+yyzNgM3K92sROwsXxYCxaiLWxWJ0G+v/9A+qIZ2rgefKgkdcmJI+L601cqPD/Ut" crossorigin="anonymous">
    <style>
        body {
            margin: 0;
            padding: 0;
        }
        .topbar {
            display: none;
        }
        .swagger-ui .info {
            margin: 20px 0;
        }
    </style>
</head>
<body>
    <div id="swagger-ui"></div>

    <script src="https://unpkg.com/swagger-ui-dist@5.11.0/swagger-ui-bundle.js" integrity="sha384-qn5tagrAjZi8cSmvZ+k3zk4+eDEEUcP9myuR2J6V+/H6rne++v6ChO7EeHAEzqxQ" crossorigin="anonymous"></script>
    <script src="https://unpkg.com/swagger-ui-dist@5.11.0/swagger-ui-standalone-preset.js" integrity="sha384-SiLF+uYBf9lVQW98s/XUYP14enXJN31bn0zu3BS1WFqr5hvnMF+w132WkE/v0uJw" crossorigin="anonymous"></script>
    <script>
        window.onload = function() {
            const ui = SwaggerUIBundle({
                url: "/api-docs/openapi.json",
                dom_id: '#swagger-ui',
                deepLinking: true,
                presets: [
                    SwaggerUIBundle.presets.apis,
                    SwaggerUIStandalonePreset
                ],
                plugins: [
                    SwaggerUIBundle.plugins.DownloadUrl
                ],
                layout: "StandaloneLayout",
                persistAuthorization: true,
                tryItOutEnabled: true
            });

            window.ui = ui;
        };
    </script>
</body>
</html>`
}

// generateScalarHTML creates the Scalar UI HTML page
func (an *ApiNote) generateScalarHTML() string {
	return `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>` + an.config.Title + ` - Scalar API Documentation</title>
    <link rel="icon" type="image/png" sizes="32x32" href="/icon.png">
    <style>
        body {
            margin: 0;
            padding: 0;
        }
    </style>
</head>
<body>
    <script
        id="api-reference"
        data-url="/api-docs/openapi.json"
        data-configuration='{"showToolbar":"never","theme":"mars","hideClientButton":true,"customCss":":root { --scalar-font: ui-sans-serif, system-ui; --scalar-radius: 14px; --scalar-primary: 265 84% 54%; } [data-theme=\"dark\"] { --scalar-background-1: 230 15% 10%; --scalar-text-1: 0 0% 98%; }"}'
    ></script>
    <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference@1.89.0/dist/browser/standalone.js" integrity="sha384-xe2T/vWpnA8/GyHv6E94/qAF/Ajwj9UzVI2Q5fRon0voFzu5RRIIc+3+XDsFp5zB" crossorigin="anonymous"></script>
</body>
</html>`
}
