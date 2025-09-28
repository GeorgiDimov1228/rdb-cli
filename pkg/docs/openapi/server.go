package openapi

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// SwaggerServer serves the OpenAPI spec with Swagger UI
type SwaggerServer struct {
	spec *OpenAPISpec
	port string
}

// NewSwaggerServer creates a new Swagger UI server
func NewSwaggerServer(spec *OpenAPISpec, port string) *SwaggerServer {
	return &SwaggerServer{
		spec: spec,
		port: port,
	}
}

// Start starts the Swagger UI server
func (s *SwaggerServer) Start() error {
	// Serve the OpenAPI spec
	http.HandleFunc("/openapi.json", s.handleSpec)

	// Serve Swagger UI
	http.HandleFunc("/", s.handleSwaggerUI)

	// Start server
	return http.ListenAndServe(":"+s.port, nil)
}

// handleSpec serves the OpenAPI specification
func (s *SwaggerServer) handleSpec(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if err := json.NewEncoder(w).Encode(s.spec); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// handleSwaggerUI serves the Swagger UI HTML
func (s *SwaggerServer) handleSwaggerUI(w http.ResponseWriter, r *http.Request) {
	html := fmt.Sprintf(`
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>RDB CLI API - Swagger UI</title>
    <link rel="stylesheet" type="text/css" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui.css" />
    <style>
        html { box-sizing: border-box; overflow: -moz-scrollbars-vertical; overflow-y: scroll; }
        *, *:before, *:after { box-sizing: inherit; }
        body { margin:0; background: #fafafa; }
        .swagger-ui .topbar { display: none; }
        .swagger-ui .info { margin: 50px 0; }
        .swagger-ui .info .title { font-size: 36px; }
    </style>
</head>
<body>
    <div id="swagger-ui"></div>
    <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
    <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui-standalone-preset.js"></script>
    <script>
    window.onload = function() {
        const ui = SwaggerUIBundle({
            url: "/openapi.json",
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
            tryItOutEnabled: true,
            requestInterceptor: (request) => {
                // Add bearer token to requests if available
                const token = localStorage.getItem('bearer_token');
                if (token) {
                    request.headers['Authorization'] = 'Bearer ' + token;
                }
                return request;
            },
            onComplete: () => {
                // Allow user to set bearer token
                const authWrapper = document.querySelector('.auth-wrapper');
                if (authWrapper) {
                    const tokenInput = document.createElement('div');
                    tokenInput.innerHTML = %s;
                    tokenInput.style.marginBottom = '20px';
                    authWrapper.parentNode.insertBefore(tokenInput, authWrapper);

                    document.getElementById('save-token').onclick = () => {
                        const token = document.getElementById('bearer-token').value;
                        localStorage.setItem('bearer_token', token);
                        alert('Token saved! It will be used for all API requests.');
                    };
                }
            }
        });
        window.ui = ui;
    }
    </script>
</body>
</html>
`, "`"+`
<div style="padding: 20px; background: #fff; border: 1px solid #ddd; border-radius: 4px;">
    <h3 style="margin-top: 0;">Authentication</h3>
    <p>Enter your bearer token to enable "Try it out" functionality:</p>
    <input type="text" id="bearer-token" placeholder="Your bearer token" style="width: 300px; padding: 8px; margin-right: 10px;">
    <button id="save-token" style="padding: 8px 16px; background: #61affe; color: white; border: none; border-radius: 4px; cursor: pointer;">Save Token</button>
</div>
`+"`")

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, html)
}