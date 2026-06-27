package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"saas-todo-app/backend/ent"

	_ "github.com/mattn/go-sqlite3"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

// createTestClient creates an in-memory SQLite-backed test client
func createTestClient(t *testing.T) *ent.Client {
	t.Helper()
	client, err := ent.Open("sqlite3", "file:mem_test?mode=memory&_fk=1")
	if err != nil {
		t.Fatalf("failed opening connection: %v", err)
	}
	if err := client.Schema.Create(t.Context()); err != nil {
		t.Fatalf("failed creating schema resources: %v", err)
	}
	return client
}

// encodeTenantToken creates a base64-encoded JWT-like token for a given tenant
func encodeTenantToken(tenantID, userID string) string {
	claims := map[string]interface{}{
		"tenant_id": tenantID,
		"user_id":   userID,
		"exp":       time.Now().Add(24 * time.Hour).Unix(),
	}
	data, _ := json.Marshal(claims)
	return base64.StdEncoding.EncodeToString(data)
}

func TestTenantIsolation_ListTodos(t *testing.T) {
	client := createTestClient(t)
	defer client.Close()

	app := fiber.New()
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))
	setupRoutes(app, client)

	// Create a todo for tenant-A
	tokenA := encodeTenantToken("tenant-A", "user-1")
	bodyA, _ := json.Marshal(map[string]string{"title": "Todo for Tenant A"})
	reqA := httptest.NewRequest(http.MethodPost, "/api/v1/todos", bytes.NewReader(bodyA))
	reqA.Header.Set("Authorization", "Bearer "+tokenA)
	reqA.Header.Set("Content-Type", "application/json")
	respA, _ := app.Test(reqA)
	if respA.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", respA.StatusCode)
	}

	// Create a todo for tenant-B
	tokenB := encodeTenantToken("tenant-B", "user-2")
	bodyB, _ := json.Marshal(map[string]string{"title": "Todo for Tenant B"})
	reqB := httptest.NewRequest(http.MethodPost, "/api/v1/todos", bytes.NewReader(bodyB))
	reqB.Header.Set("Authorization", "Bearer "+tokenB)
	reqB.Header.Set("Content-Type", "application/json")
	respB, _ := app.Test(reqB)
	if respB.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", respB.StatusCode)
	}

	// Now verify: tenant-A should ONLY see their own todo
	reqListA := httptest.NewRequest(http.MethodGet, "/api/v1/todos", nil)
	reqListA.Header.Set("Authorization", "Bearer "+tokenA)
	respListA, _ := app.Test(reqListA)

	var todosA []map[string]interface{}
	json.NewDecoder(respListA.Body).Decode(&todosA)

	if len(todosA) != 1 {
		t.Fatalf("tenant-A should see 1 todo, got %d", len(todosA))
	}
	if todosA[0]["title"] != "Todo for Tenant A" {
		t.Errorf("expected 'Todo for Tenant A', got '%v'", todosA[0]["title"])
	}

	// tenant-B should ONLY see their own todo
	reqListB := httptest.NewRequest(http.MethodGet, "/api/v1/todos", nil)
	reqListB.Header.Set("Authorization", "Bearer "+tokenB)
	respListB, _ := app.Test(reqListB)

	var todosB []map[string]interface{}
	json.NewDecoder(respListB.Body).Decode(&todosB)

	if len(todosB) != 1 {
		t.Fatalf("tenant-B should see 1 todo, got %d", len(todosB))
	}
	if todosB[0]["title"] != "Todo for Tenant B" {
		t.Errorf("expected 'Todo for Tenant B', got '%v'", todosB[0]["title"])
	}

	t.Log("✅ Tenant isolation verified: A and B cannot see each other's todos")
}

func TestTenantIsolation_UpdateTodo(t *testing.T) {
	client := createTestClient(t)
	defer client.Close()

	app := fiber.New()
	setupRoutes(app, client)

	// Create a todo for tenant-A
	tokenA := encodeTenantToken("tenant-A", "user-1")
	bodyA, _ := json.Marshal(map[string]string{"title": "A's Important Task"})
	reqCreate, _ := http.NewRequest(http.MethodPost, "/api/v1/todos", bytes.NewReader(bodyA))
	reqCreate.Header.Set("Authorization", "Bearer "+tokenA)
	reqCreate.Header.Set("Content-Type", "application/json")
	respCreate, _ := app.Test(reqCreate)

	var created map[string]interface{}
	json.NewDecoder(respCreate.Body).Decode(&created)
	todoID := int(created["id"].(float64))

	// Try to update tenant-A's todo using tenant-B's token
	tokenB := encodeTenantToken("tenant-B", "user-2")
	reqUpdate, _ := http.NewRequest(http.MethodPut, "/api/v1/todos/"+string(rune('0'+todoID)), nil)
	reqUpdate.Header.Set("Authorization", "Bearer "+tokenB)
	respUpdate, _ := app.Test(reqUpdate)

	if respUpdate.StatusCode != http.StatusNotFound {
		t.Errorf("expected 404 (access denied), got %d", respUpdate.StatusCode)
	}

	t.Log("✅ Tenant update isolation verified: tenant-B cannot update tenant-A's todo")
}
