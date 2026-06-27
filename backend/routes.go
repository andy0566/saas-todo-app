package main

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"saas-todo-app/backend/ent"
	"saas-todo-app/backend/ent/predicate"
	"saas-todo-app/backend/ent/todo"

	"github.com/gofiber/fiber/v2"
)

// TenantClaims represents the decoded claims from our test JWT
type TenantClaims struct {
	TenantID string `json:"tenant_id"`
	UserID   string `json:"user_id"`
	ExpireAt int64  `json:"exp"`
}

// authMiddleware extracts tenant_id from Authorization header and injects into context
func authMiddleware(client *ent.Client) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization", "")
		if authHeader == "" {
			return c.Status(http.StatusUnauthorized).JSON(map[string]string{
				"error": "missing authorization header",
			})
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			return c.Status(http.StatusUnauthorized).JSON(map[string]string{
				"error": "invalid authorization format",
			})
		}

		token := parts[1]

		// For testing purposes, support both Base64-encoded JSON and simple token formats
		var tenantID string

		// Try to decode as base64-encoded JSON (our test JWT format)
		decoded, err := base64.StdEncoding.DecodeString(token)
		if err == nil {
			var claims TenantClaims
			if err := json.Unmarshal(decoded, &claims); err == nil {
				if claims.ExpireAt > 0 && time.Now().Unix() > claims.ExpireAt {
					return c.Status(http.StatusUnauthorized).JSON(map[string]string{
						"error": "token expired",
					})
				}
				tenantID = claims.TenantID
			}
		}

		// Fallback: treat the whole token as tenant_id (simple test mode)
		if tenantID == "" {
			tenantID = token
		}

		if tenantID == "" {
			return c.Status(http.StatusBadRequest).JSON(map[string]string{
				"error": "could not extract tenant_id from token",
			})
		}

		c.Locals("tenant_id", tenantID)
		return c.Next()
	}
}

func setupRoutes(app *fiber.App, client *ent.Client) {
	api := app.Group("/api/v1")

	// Apply auth middleware to all API routes
	api.Use(authMiddleware(client))

	todos := api.Group("/todos")

	// GET /api/v1/todos - List all todos for current tenant
	todos.Get("/", func(c *fiber.Ctx) error {
		tenantID := c.Locals("tenant_id").(string)

		allTodos, err := client.Todo.Query().
			Where(todo.TenantID(tenantID)).
			Order(ent.Desc(todo.FieldCreatedAt)).
			All(c.Context())
		if err != nil {
			return c.Status(http.StatusInternalServerError).JSON(map[string]string{
				"error": "failed to fetch todos",
			})
		}

		result := make([]map[string]interface{}, len(allTodos))
		for i, t := range allTodos {
			result[i] = map[string]interface{}{
				"id":           t.ID,
				"title":        t.Title,
				"is_completed": t.IsCompleted,
				"created_at":   t.CreatedAt,
			}
		}

		return c.JSON(result)
	})

	// POST /api/v1/todos - Create a new todo
	todos.Post("/", func(c *fiber.Ctx) error {
		tenantID := c.Locals("tenant_id").(string)

		var body struct {
			Title string `json:"title"`
		}
		if err := c.BodyParser(&body); err != nil {
			return c.Status(http.StatusBadRequest).JSON(map[string]string{
				"error": "invalid request body",
			})
		}

		if strings.TrimSpace(body.Title) == "" {
			return c.Status(http.StatusBadRequest).JSON(map[string]string{
				"error": "title is required",
			})
		}

		newTodo, err := client.Todo.Create().
			SetTenantID(tenantID).
			SetTitle(strings.TrimSpace(body.Title)).
			SetIsCompleted(false).
			Save(c.Context())
		if err != nil {
			return c.Status(http.StatusInternalServerError).JSON(map[string]string{
				"error": "failed to create todo",
			})
		}

		return c.Status(http.StatusCreated).JSON(map[string]interface{}{
			"id":           newTodo.ID,
			"title":        newTodo.Title,
			"is_completed": newTodo.IsCompleted,
			"created_at":   newTodo.CreatedAt,
		})
	})

	// PUT /api/v1/todos/:id - Toggle todo completion status
	todos.Put("/:id", func(c *fiber.Ctx) error {
		tenantID := c.Locals("tenant_id").(string)
		idStr := c.Params("id")

		id, err := strconv.Atoi(idStr)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(map[string]string{
				"error": "invalid todo id",
			})
		}

		// Fetch the todo and verify tenant ownership
		var existingPredicates []predicate.Todo
		existingPredicates = append(existingPredicates, todo.ID(id), todo.TenantID(tenantID))

		existingTodo, err := client.Todo.Query().
			Where(todo.And(existingPredicates...)).
			Only(c.Context())
		if err != nil {
			if strings.Contains(err.Error(), "not found") {
				return c.Status(http.StatusNotFound).JSON(map[string]string{
					"error": "todo not found or access denied",
				})
			}
			return c.Status(http.StatusInternalServerError).JSON(map[string]string{
				"error": "failed to fetch todo",
			})
		}

		// Toggle the completion status
		newStatus := !existingTodo.IsCompleted

		updatedTodo, err := client.Todo.UpdateOne(existingTodo).
			SetIsCompleted(newStatus).
			Save(c.Context())
		if err != nil {
			return c.Status(http.StatusInternalServerError).JSON(map[string]string{
				"error": "failed to update todo",
			})
		}

		return c.JSON(map[string]interface{}{
			"id":           updatedTodo.ID,
			"title":        updatedTodo.Title,
			"is_completed": updatedTodo.IsCompleted,
			"created_at":   updatedTodo.CreatedAt,
		})
	})
}
