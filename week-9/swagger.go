package main

import "net/http"

// handleOpenAPISpec serves the raw OpenAPI 3.0 specification as JSON.
// GET /docs/openapi.json
func handleOpenAPISpec(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(swaggerSpec))
}

// handleSwaggerDocs serves an interactive Swagger UI page rendering the spec.
// GET /docs
func handleSwaggerDocs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(swaggerUIPage))
}

// swaggerUIPage embeds Swagger UI (via CDN) pointed at our own /docs/openapi.json spec.
const swaggerUIPage = `<!DOCTYPE html>
<html>
<head>
  <title>News Backend API — Docs</title>
  <meta charset="utf-8" />
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" />
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    window.onload = () => {
      window.ui = SwaggerUIBundle({
        url: "/docs/openapi.json",
        dom_id: "#swagger-ui",
      });
    };
  </script>
</body>
</html>`

// swaggerSpec is the full OpenAPI 3.0 specification for this API.
const swaggerSpec = `{
  "openapi": "3.0.0",
  "info": {
    "title": "News Backend API",
    "description": "Full backend service integrating with NewsAPI.org.",
    "version": "1.0.0",
    "contact": { "name": "Emmanuel Ayodele" }
  },
  "servers": [
    { "url": "http://localhost:8080", "description": "Local development" }
  ],
  "components": {
    "securitySchemes": {
      "BearerAuth": {
        "type": "http",
        "scheme": "bearer",
        "bearerFormat": "JWT",
        "description": "JWT token obtained from /auth/login or /auth/register"
      }
    },
    "schemas": {
      "User": {
        "type": "object",
        "properties": {
          "id":         { "type": "integer" },
          "email":      { "type": "string" },
          "name":       { "type": "string" },
          "created_at": { "type": "string", "format": "date-time" }
        }
      },
      "Article": {
        "type": "object",
        "properties": {
          "id":          { "type": "integer" },
          "source_name": { "type": "string" },
          "author":      { "type": "string" },
          "title":       { "type": "string" },
          "description": { "type": "string" },
          "url":         { "type": "string" },
          "image_url":   { "type": "string" },
          "published_at":{ "type": "string", "format": "date-time" },
          "language":    { "type": "string" }
        }
      },
      "Favorite": {
        "type": "object",
        "properties": {
          "id":         { "type": "integer" },
          "user_id":    { "type": "integer" },
          "article_id": { "type": "integer" },
          "saved_at":   { "type": "string", "format": "date-time" },
          "article":    { "$ref": "#/components/schemas/Article" }
        }
      },
      "AuthResponse": {
        "type": "object",
        "properties": {
          "token": { "type": "string", "description": "JWT Bearer token" },
          "user":  { "$ref": "#/components/schemas/User" }
        }
      },
      "PaginatedResponse": {
        "type": "object",
        "properties": {
          "data":        { "type": "array", "items": {} },
          "page":        { "type": "integer" },
          "page_size":   { "type": "integer" },
          "total_count": { "type": "integer" },
          "total_pages": { "type": "integer" }
        }
      },
      "Error": {
        "type": "object",
        "properties": {
          "error":   { "type": "string" },
          "details": { "type": "object", "additionalProperties": { "type": "string" } }
        }
      }
    }
  },
  "paths": {
    "/health": {
      "get": {
        "summary": "Health check",
        "tags": ["System"],
        "responses": { "200": { "description": "Service is running" } }
      }
    },
    "/auth/register": {
      "post": {
        "summary": "Register a new account",
        "tags": ["Auth"],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "required": ["email","name","password"],
                "properties": {
                  "email":    { "type": "string" },
                  "name":     { "type": "string" },
                  "password": { "type": "string", "minLength": 8 }
                }
              }
            }
          }
        },
        "responses": {
          "201": { "description": "Account created", "content": { "application/json": { "schema": { "$ref": "#/components/schemas/AuthResponse" } } } },
          "409": { "description": "Email already registered" },
          "422": { "description": "Validation errors" }
        }
      }
    },
    "/auth/login": {
      "post": {
        "summary": "Login and receive a JWT",
        "tags": ["Auth"],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "required": ["email","password"],
                "properties": {
                  "email":    { "type": "string" },
                  "password": { "type": "string" }
                }
              }
            }
          }
        },
        "responses": {
          "200": { "description": "Login successful", "content": { "application/json": { "schema": { "$ref": "#/components/schemas/AuthResponse" } } } },
          "401": { "description": "Invalid credentials" }
        }
      }
    },
    "/auth/me": {
      "get": {
        "summary": "Get current user profile",
        "tags": ["Auth"],
        "security": [{ "BearerAuth": [] }],
        "responses": {
          "200": { "description": "Current user", "content": { "application/json": { "schema": { "$ref": "#/components/schemas/User" } } } },
          "401": { "description": "Unauthorized" }
        }
      }
    },
    "/news/fetch": {
      "get": {
        "summary": "Fetch articles from NewsAPI and store them",
        "tags": ["News"],
        "security": [{ "BearerAuth": [] }],
        "parameters": [
          { "name": "keyword",   "in": "query", "schema": { "type": "string" }, "description": "Search keyword" },
          { "name": "language",  "in": "query", "schema": { "type": "string", "example": "en" } },
          { "name": "from",      "in": "query", "schema": { "type": "string", "format": "date", "example": "2024-01-01" } },
          { "name": "to",        "in": "query", "schema": { "type": "string", "format": "date" } },
          { "name": "page",      "in": "query", "schema": { "type": "integer", "default": 1 } },
          { "name": "page_size", "in": "query", "schema": { "type": "integer", "default": 20 } }
        ],
        "responses": {
          "200": { "description": "Articles fetched and stored", "content": { "application/json": { "schema": { "$ref": "#/components/schemas/PaginatedResponse" } } } },
          "401": { "description": "Unauthorized" },
          "502": { "description": "NewsAPI unreachable" }
        }
      }
    },
    "/news": {
      "get": {
        "summary": "List stored articles with filtering and pagination",
        "tags": ["News"],
        "security": [{ "BearerAuth": [] }],
        "parameters": [
          { "name": "keyword",   "in": "query", "schema": { "type": "string" } },
          { "name": "language",  "in": "query", "schema": { "type": "string" } },
          { "name": "from",      "in": "query", "schema": { "type": "string", "format": "date" } },
          { "name": "to",        "in": "query", "schema": { "type": "string", "format": "date" } },
          { "name": "page",      "in": "query", "schema": { "type": "integer", "default": 1 } },
          { "name": "page_size", "in": "query", "schema": { "type": "integer", "default": 20 } }
        ],
        "responses": {
          "200": { "description": "Paginated article list" },
          "401": { "description": "Unauthorized" }
        }
      }
    },
    "/favorites": {
      "post": {
        "summary": "Save an article as a favorite",
        "tags": ["Favorites"],
        "security": [{ "BearerAuth": [] }],
        "requestBody": {
          "required": true,
          "content": { "application/json": { "schema": { "type": "object", "required": ["article_id"], "properties": { "article_id": { "type": "integer" } } } } }
        },
        "responses": {
          "201": { "description": "Saved", "content": { "application/json": { "schema": { "$ref": "#/components/schemas/Favorite" } } } },
          "409": { "description": "Already saved" }
        }
      },
      "get": {
        "summary": "List favorites (paginated)",
        "tags": ["Favorites"],
        "security": [{ "BearerAuth": [] }],
        "parameters": [
          { "name": "page",      "in": "query", "schema": { "type": "integer" } },
          { "name": "page_size", "in": "query", "schema": { "type": "integer" } }
        ],
        "responses": { "200": { "description": "Paginated favorites" } }
      }
    },
    "/favorites/{id}": {
      "get": {
        "summary": "Get one favorite by ID",
        "tags": ["Favorites"],
        "security": [{ "BearerAuth": [] }],
        "parameters": [{ "name": "id", "in": "path", "required": true, "schema": { "type": "integer" } }],
        "responses": {
          "200": { "description": "Favorite found", "content": { "application/json": { "schema": { "$ref": "#/components/schemas/Favorite" } } } },
          "404": { "description": "Not found" }
        }
      },
      "delete": {
        "summary": "Delete a favorite",
        "tags": ["Favorites"],
        "security": [{ "BearerAuth": [] }],
        "parameters": [{ "name": "id", "in": "path", "required": true, "schema": { "type": "integer" } }],
        "responses": {
          "204": { "description": "Deleted" },
          "404": { "description": "Not found" }
        }
      }
    }
  }
}`
