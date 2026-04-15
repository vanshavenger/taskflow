package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/vansh-chopra/taskflow/backend/internal/database"
	"github.com/vansh-chopra/taskflow/backend/internal/handler"
	"github.com/vansh-chopra/taskflow/backend/internal/middleware"
	"github.com/vansh-chopra/taskflow/backend/internal/repository"
	"github.com/vansh-chopra/taskflow/backend/internal/service"
)

var testServer *httptest.Server

func TestMain(m *testing.M) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://taskflow:taskflow_secret@localhost:5432/taskflow?sslmode=disable"
	}

	if err := database.RunMigrations(dbURL, "../../migrations"); err != nil {
		fmt.Fprintf(os.Stderr, "migrations failed: %v\n", err)
		os.Exit(1)
	}

	pool, err := database.Connect(context.Background(), dbURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "db connect failed: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	userRepo := repository.NewUserRepository(pool)
	projectRepo := repository.NewProjectRepository(pool)
	taskRepo := repository.NewTaskRepository(pool)

	authService := service.NewAuthService(userRepo, "test-jwt-secret-32chars-minimum!", 24*time.Hour, 4)

	authHandler := handler.NewAuthHandler(authService)
	projectHandler := handler.NewProjectHandler(projectRepo, taskRepo)
	taskHandler := handler.NewTaskHandler(taskRepo, projectRepo)
	userHandler := handler.NewUserHandler(userRepo)

	r := chi.NewRouter()

	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)
	})

	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth(authService))
		r.Route("/projects", func(r chi.Router) {
			r.Get("/", projectHandler.List)
			r.Post("/", projectHandler.Create)
			r.Get("/{id}", projectHandler.Get)
			r.Patch("/{id}", projectHandler.Update)
			r.Delete("/{id}", projectHandler.Delete)
			r.Get("/{id}/stats", projectHandler.Stats)
			r.Get("/{id}/tasks", taskHandler.List)
			r.Post("/{id}/tasks", taskHandler.Create)
		})
		r.Route("/tasks", func(r chi.Router) {
			r.Patch("/{id}", taskHandler.Update)
			r.Delete("/{id}", taskHandler.Delete)
		})
		r.Get("/users", userHandler.List)
	})

	testServer = httptest.NewServer(r)
	defer testServer.Close()

	os.Exit(m.Run())
}

func doJSON(t *testing.T, method, path string, body interface{}, token string) *http.Response {
	t.Helper()
	var reader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, testServer.URL+path, reader)
	if err != nil {
		t.Fatalf("request creation failed: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	return resp
}

func parseBody(t *testing.T, resp *http.Response) map[string]interface{} {
	t.Helper()
	defer resp.Body.Close()
	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to parse response body: %v", err)
	}
	return result
}

func registerUser(t *testing.T, name, email, password string) (string, string) {
	t.Helper()
	resp := doJSON(t, "POST", "/auth/register", map[string]string{
		"name": name, "email": email, "password": password,
	}, "")
	if resp.StatusCode == http.StatusBadRequest {
		resp.Body.Close()
		resp = doJSON(t, "POST", "/auth/login", map[string]string{
			"email": email, "password": password,
		}, "")
	}
	body := parseBody(t, resp)
	token, _ := body["token"].(string)
	user, _ := body["user"].(map[string]interface{})
	userID, _ := user["id"].(string)
	return token, userID
}

func TestRegister_Success(t *testing.T) {
	email := fmt.Sprintf("test-register-%d@example.com", time.Now().UnixNano())
	resp := doJSON(t, "POST", "/auth/register", map[string]string{
		"name": "Test Register", "email": email, "password": "password123!",
	}, "")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}

	body := parseBody(t, resp)
	if body["token"] == nil || body["token"] == "" {
		t.Fatal("response should contain a JWT token")
	}
	user, ok := body["user"].(map[string]interface{})
	if !ok {
		t.Fatal("response should contain user object")
	}
	if user["email"] != email {
		t.Fatalf("expected email %s, got %s", email, user["email"])
	}
	if user["password"] != nil {
		t.Fatal("password should not be in response")
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	email := fmt.Sprintf("test-dup-%d@example.com", time.Now().UnixNano())
	resp := doJSON(t, "POST", "/auth/register", map[string]string{
		"name": "Dup Test", "email": email, "password": "password123!",
	}, "")
	resp.Body.Close()

	resp = doJSON(t, "POST", "/auth/register", map[string]string{
		"name": "Dup Test 2", "email": email, "password": "password123!",
	}, "")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}

	body := parseBody(t, resp)
	fields, _ := body["fields"].(map[string]interface{})
	if fields["email"] != "already taken" {
		t.Fatalf("expected email already taken error, got %v", fields)
	}
}

func TestRegister_ValidationErrors(t *testing.T) {
	tests := []struct {
		name     string
		payload  map[string]string
		errField string
	}{
		{"missing name", map[string]string{"email": "a@b.com", "password": "password123!"}, "name"},
		{"missing email", map[string]string{"name": "Test", "password": "password123!"}, "email"},
		{"short password", map[string]string{"name": "Test", "email": "a@b.com", "password": "short"}, "password"},
		{"no number in password", map[string]string{"name": "Test", "email": "a@b.com", "password": "password!!"}, "password"},
		{"no special char", map[string]string{"name": "Test", "email": "a@b.com", "password": "password12"}, "password"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := doJSON(t, "POST", "/auth/register", tt.payload, "")
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d", resp.StatusCode)
			}
			body := parseBody(t, resp)
			if body["error"] != "validation failed" {
				t.Fatalf("expected 'validation failed', got %v", body["error"])
			}
			fields, _ := body["fields"].(map[string]interface{})
			if fields[tt.errField] == nil {
				t.Fatalf("expected error on field %q, got fields: %v", tt.errField, fields)
			}
		})
	}
}

func TestLogin_Success(t *testing.T) {
	email := fmt.Sprintf("test-login-%d@example.com", time.Now().UnixNano())
	resp := doJSON(t, "POST", "/auth/register", map[string]string{
		"name": "Login Test", "email": email, "password": "password123!",
	}, "")
	resp.Body.Close()

	resp = doJSON(t, "POST", "/auth/login", map[string]string{
		"email": email, "password": "password123!",
	}, "")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	body := parseBody(t, resp)
	if body["token"] == nil || body["token"] == "" {
		t.Fatal("response should contain a JWT token")
	}
}

func TestLogin_InvalidPassword(t *testing.T) {
	email := fmt.Sprintf("test-badlogin-%d@example.com", time.Now().UnixNano())
	resp := doJSON(t, "POST", "/auth/register", map[string]string{
		"name": "Bad Login", "email": email, "password": "password123!",
	}, "")
	resp.Body.Close()

	resp = doJSON(t, "POST", "/auth/login", map[string]string{
		"email": email, "password": "wrongpassword!",
	}, "")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

func TestLogin_NonexistentUser(t *testing.T) {
	resp := doJSON(t, "POST", "/auth/login", map[string]string{
		"email": "nobody-exists@example.com", "password": "password123!",
	}, "")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

func TestProtectedRoute_NoToken(t *testing.T) {
	resp := doJSON(t, "GET", "/projects", nil, "")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
	body := parseBody(t, resp)
	if body["error"] != "unauthorized" {
		t.Fatalf("expected 'unauthorized' error, got %v", body["error"])
	}
}

func TestProtectedRoute_InvalidToken(t *testing.T) {
	resp := doJSON(t, "GET", "/projects", nil, "invalid.token.here")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

func TestProjectCRUD(t *testing.T) {
	token, _ := registerUser(t, "Project CRUD",
		fmt.Sprintf("proj-crud-%d@test.com", time.Now().UnixNano()), "password123!")

	resp := doJSON(t, "POST", "/projects", map[string]string{
		"name": "Test Project", "description": "A test project",
	}, token)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create: expected 201, got %d", resp.StatusCode)
	}
	project := parseBody(t, resp)
	projectID, _ := project["id"].(string)
	if projectID == "" {
		t.Fatal("create: expected project ID")
	}

	resp = doJSON(t, "GET", "/projects", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list: expected 200, got %d", resp.StatusCode)
	}
	listBody := parseBody(t, resp)
	projects, _ := listBody["projects"].([]interface{})
	found := false
	for _, p := range projects {
		pm, _ := p.(map[string]interface{})
		if pm["id"] == projectID {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("list: created project not found in list")
	}

	resp = doJSON(t, "GET", "/projects/"+projectID, nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get: expected 200, got %d", resp.StatusCode)
	}
	getBody := parseBody(t, resp)
	if getBody["name"] != "Test Project" {
		t.Fatalf("get: expected name 'Test Project', got %v", getBody["name"])
	}

	resp = doJSON(t, "PATCH", "/projects/"+projectID, map[string]string{
		"name": "Updated Project",
	}, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("update: expected 200, got %d", resp.StatusCode)
	}
	updatedBody := parseBody(t, resp)
	if updatedBody["name"] != "Updated Project" {
		t.Fatalf("update: expected name 'Updated Project', got %v", updatedBody["name"])
	}

	resp = doJSON(t, "DELETE", "/projects/"+projectID, nil, token)
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete: expected 204, got %d", resp.StatusCode)
	}

	resp = doJSON(t, "GET", "/projects/"+projectID, nil, token)
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("get deleted: expected 404, got %d", resp.StatusCode)
	}
}

func TestProject_CreateValidation(t *testing.T) {
	token, _ := registerUser(t, "Proj Val",
		fmt.Sprintf("proj-val-%d@test.com", time.Now().UnixNano()), "password123!")

	resp := doJSON(t, "POST", "/projects", map[string]string{"name": ""}, token)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
	body := parseBody(t, resp)
	fields, _ := body["fields"].(map[string]interface{})
	if fields["name"] == nil {
		t.Fatal("expected name validation error")
	}
}

func TestProject_UpdateForbidden(t *testing.T) {
	ownerToken, _ := registerUser(t, "Owner",
		fmt.Sprintf("owner-%d@test.com", time.Now().UnixNano()), "password123!")
	otherToken, _ := registerUser(t, "Other",
		fmt.Sprintf("other-%d@test.com", time.Now().UnixNano()), "password123!")

	resp := doJSON(t, "POST", "/projects", map[string]string{"name": "Owner's Project"}, ownerToken)
	project := parseBody(t, resp)
	projectID, _ := project["id"].(string)

	resp = doJSON(t, "PATCH", "/projects/"+projectID, map[string]string{"name": "Hacked"}, otherToken)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", resp.StatusCode)
	}
	body := parseBody(t, resp)
	if body["error"] != "forbidden" {
		t.Fatalf("expected 'forbidden', got %v", body["error"])
	}
}

func TestProject_DeleteForbidden(t *testing.T) {
	ownerToken, _ := registerUser(t, "Del Owner",
		fmt.Sprintf("del-owner-%d@test.com", time.Now().UnixNano()), "password123!")
	otherToken, _ := registerUser(t, "Del Other",
		fmt.Sprintf("del-other-%d@test.com", time.Now().UnixNano()), "password123!")

	resp := doJSON(t, "POST", "/projects", map[string]string{"name": "Protected Project"}, ownerToken)
	project := parseBody(t, resp)
	projectID, _ := project["id"].(string)

	resp = doJSON(t, "DELETE", "/projects/"+projectID, nil, otherToken)
	resp.Body.Close()

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", resp.StatusCode)
	}
}

func TestProject_NotFound(t *testing.T) {
	token, _ := registerUser(t, "NF",
		fmt.Sprintf("nf-%d@test.com", time.Now().UnixNano()), "password123!")

	resp := doJSON(t, "GET", "/projects/00000000-0000-0000-0000-000000000000", nil, token)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}

func TestTaskCRUD(t *testing.T) {
	token, userID := registerUser(t, "Task CRUD",
		fmt.Sprintf("task-crud-%d@test.com", time.Now().UnixNano()), "password123!")

	resp := doJSON(t, "POST", "/projects", map[string]string{"name": "Task Project"}, token)
	project := parseBody(t, resp)
	projectID, _ := project["id"].(string)

	resp = doJSON(t, "POST", "/projects/"+projectID+"/tasks", map[string]interface{}{
		"title":       "Test Task",
		"description": "A test task",
		"priority":    "high",
		"assignee_id": userID,
		"due_date":    "2026-12-31",
	}, token)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create task: expected 201, got %d", resp.StatusCode)
	}
	task := parseBody(t, resp)
	taskID, _ := task["id"].(string)
	if taskID == "" {
		t.Fatal("create task: expected task ID")
	}
	if task["title"] != "Test Task" {
		t.Fatalf("create task: expected title 'Test Task', got %v", task["title"])
	}
	if task["status"] != "todo" {
		t.Fatalf("create task: expected default status 'todo', got %v", task["status"])
	}
	if task["priority"] != "high" {
		t.Fatalf("create task: expected priority 'high', got %v", task["priority"])
	}

	resp = doJSON(t, "GET", "/projects/"+projectID+"/tasks", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list tasks: expected 200, got %d", resp.StatusCode)
	}
	listBody := parseBody(t, resp)
	tasks, _ := listBody["tasks"].([]interface{})
	if len(tasks) == 0 {
		t.Fatal("list tasks: expected at least 1 task")
	}

	resp = doJSON(t, "PATCH", "/tasks/"+taskID, map[string]string{
		"status": "in_progress",
	}, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("update task: expected 200, got %d", resp.StatusCode)
	}
	updated := parseBody(t, resp)
	if updated["status"] != "in_progress" {
		t.Fatalf("update task: expected status 'in_progress', got %v", updated["status"])
	}

	resp = doJSON(t, "PATCH", "/tasks/"+taskID, map[string]string{
		"title":    "Updated Task",
		"priority": "low",
	}, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("update task fields: expected 200, got %d", resp.StatusCode)
	}
	updated = parseBody(t, resp)
	if updated["title"] != "Updated Task" {
		t.Fatalf("update task: expected title 'Updated Task', got %v", updated["title"])
	}
	if updated["priority"] != "low" {
		t.Fatalf("update task: expected priority 'low', got %v", updated["priority"])
	}

	resp = doJSON(t, "DELETE", "/tasks/"+taskID, nil, token)
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete task: expected 204, got %d", resp.StatusCode)
	}

	resp = doJSON(t, "PATCH", "/tasks/"+taskID, map[string]string{"title": "Ghost"}, token)
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("update deleted task: expected 404, got %d", resp.StatusCode)
	}
}

func TestTask_CreateValidation(t *testing.T) {
	token, _ := registerUser(t, "Task Val",
		fmt.Sprintf("task-val-%d@test.com", time.Now().UnixNano()), "password123!")

	resp := doJSON(t, "POST", "/projects", map[string]string{"name": "Val Project"}, token)
	project := parseBody(t, resp)
	projectID, _ := project["id"].(string)

	resp = doJSON(t, "POST", "/projects/"+projectID+"/tasks", map[string]string{
		"title": "", "priority": "high",
	}, token)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
	body := parseBody(t, resp)
	fields, _ := body["fields"].(map[string]interface{})
	if fields["title"] == nil {
		t.Fatal("expected title validation error")
	}

	resp = doJSON(t, "POST", "/projects/"+projectID+"/tasks", map[string]string{
		"title": "Task", "priority": "urgent",
	}, token)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid priority, got %d", resp.StatusCode)
	}
	body = parseBody(t, resp)
	fields, _ = body["fields"].(map[string]interface{})
	if fields["priority"] == nil {
		t.Fatal("expected priority validation error")
	}
}

func TestTask_UpdateValidation(t *testing.T) {
	token, _ := registerUser(t, "Task UpdVal",
		fmt.Sprintf("task-updval-%d@test.com", time.Now().UnixNano()), "password123!")

	resp := doJSON(t, "POST", "/projects", map[string]string{"name": "UpdVal Project"}, token)
	project := parseBody(t, resp)
	projectID, _ := project["id"].(string)

	resp = doJSON(t, "POST", "/projects/"+projectID+"/tasks", map[string]string{
		"title": "Valid Task",
	}, token)
	task := parseBody(t, resp)
	taskID, _ := task["id"].(string)

	resp = doJSON(t, "PATCH", "/tasks/"+taskID, map[string]string{"status": "invalid"}, token)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid status, got %d", resp.StatusCode)
	}

	resp = doJSON(t, "PATCH", "/tasks/"+taskID, map[string]string{"priority": "critical"}, token)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid priority, got %d", resp.StatusCode)
	}
}

func TestTask_FilterByStatus(t *testing.T) {
	token, _ := registerUser(t, "Filter",
		fmt.Sprintf("filter-%d@test.com", time.Now().UnixNano()), "password123!")

	resp := doJSON(t, "POST", "/projects", map[string]string{"name": "Filter Project"}, token)
	project := parseBody(t, resp)
	projectID, _ := project["id"].(string)

	resp = doJSON(t, "POST", "/projects/"+projectID+"/tasks", map[string]string{"title": "Todo Task"}, token)
	parseBody(t, resp)

	resp = doJSON(t, "POST", "/projects/"+projectID+"/tasks", map[string]string{"title": "Done Task"}, token)
	doneTask := parseBody(t, resp)
	doneTaskID, _ := doneTask["id"].(string)

	resp = doJSON(t, "PATCH", "/tasks/"+doneTaskID, map[string]string{"status": "done"}, token)
	resp.Body.Close()

	resp = doJSON(t, "GET", "/projects/"+projectID+"/tasks?status=todo", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	body := parseBody(t, resp)
	tasks, _ := body["tasks"].([]interface{})
	for _, tk := range tasks {
		tm, _ := tk.(map[string]interface{})
		if tm["status"] != "todo" {
			t.Fatalf("expected only todo tasks, got status %v", tm["status"])
		}
	}

	resp = doJSON(t, "GET", "/projects/"+projectID+"/tasks?status=done", nil, token)
	body = parseBody(t, resp)
	tasks, _ = body["tasks"].([]interface{})
	if len(tasks) != 1 {
		t.Fatalf("expected 1 done task, got %d", len(tasks))
	}
}

func TestTask_FilterByAssignee(t *testing.T) {
	token, userID := registerUser(t, "Assignee Filter",
		fmt.Sprintf("assign-filter-%d@test.com", time.Now().UnixNano()), "password123!")

	resp := doJSON(t, "POST", "/projects", map[string]string{"name": "Assign Project"}, token)
	project := parseBody(t, resp)
	projectID, _ := project["id"].(string)

	resp = doJSON(t, "POST", "/projects/"+projectID+"/tasks", map[string]interface{}{
		"title": "Assigned Task", "assignee_id": userID,
	}, token)
	parseBody(t, resp)

	resp = doJSON(t, "POST", "/projects/"+projectID+"/tasks", map[string]string{
		"title": "Unassigned Task",
	}, token)
	parseBody(t, resp)

	resp = doJSON(t, "GET", "/projects/"+projectID+"/tasks?assignee="+userID, nil, token)
	body := parseBody(t, resp)
	tasks, _ := body["tasks"].([]interface{})
	if len(tasks) != 1 {
		t.Fatalf("expected 1 assigned task, got %d", len(tasks))
	}
	tm, _ := tasks[0].(map[string]interface{})
	if tm["title"] != "Assigned Task" {
		t.Fatalf("expected 'Assigned Task', got %v", tm["title"])
	}
}

func TestTask_DeleteForbidden(t *testing.T) {
	ownerToken, _ := registerUser(t, "Task Owner",
		fmt.Sprintf("task-owner-%d@test.com", time.Now().UnixNano()), "password123!")
	otherToken, _ := registerUser(t, "Task Other",
		fmt.Sprintf("task-other-%d@test.com", time.Now().UnixNano()), "password123!")

	resp := doJSON(t, "POST", "/projects", map[string]string{"name": "Auth Project"}, ownerToken)
	project := parseBody(t, resp)
	projectID, _ := project["id"].(string)

	resp = doJSON(t, "POST", "/projects/"+projectID+"/tasks", map[string]string{
		"title": "Protected Task",
	}, ownerToken)
	task := parseBody(t, resp)
	taskID, _ := task["id"].(string)

	resp = doJSON(t, "DELETE", "/tasks/"+taskID, nil, otherToken)
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", resp.StatusCode)
	}
}

func TestProject_Stats(t *testing.T) {
	token, userID := registerUser(t, "Stats User",
		fmt.Sprintf("stats-%d@test.com", time.Now().UnixNano()), "password123!")

	resp := doJSON(t, "POST", "/projects", map[string]string{"name": "Stats Project"}, token)
	project := parseBody(t, resp)
	projectID, _ := project["id"].(string)

	for _, title := range []string{"Todo 1", "Todo 2"} {
		resp = doJSON(t, "POST", "/projects/"+projectID+"/tasks", map[string]string{"title": title}, token)
		resp.Body.Close()
	}

	resp = doJSON(t, "POST", "/projects/"+projectID+"/tasks", map[string]interface{}{
		"title": "In Prog", "assignee_id": userID,
	}, token)
	ipTask := parseBody(t, resp)
	ipTaskID, _ := ipTask["id"].(string)
	resp = doJSON(t, "PATCH", "/tasks/"+ipTaskID, map[string]string{"status": "in_progress"}, token)
	resp.Body.Close()

	resp = doJSON(t, "GET", "/projects/"+projectID+"/stats", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	body := parseBody(t, resp)

	byStatus, _ := body["by_status"].(map[string]interface{})
	if byStatus == nil {
		t.Fatal("expected by_status in stats")
	}
	todoCount, _ := byStatus["todo"].(float64)
	ipCount, _ := byStatus["in_progress"].(float64)
	if todoCount < 2 {
		t.Fatalf("expected at least 2 todo tasks, got %v", todoCount)
	}
	if ipCount < 1 {
		t.Fatalf("expected at least 1 in_progress task, got %v", ipCount)
	}
}

func TestUsers_List(t *testing.T) {
	token, _ := registerUser(t, "Users Lister",
		fmt.Sprintf("users-list-%d@test.com", time.Now().UnixNano()), "password123!")

	resp := doJSON(t, "GET", "/users", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	body := parseBody(t, resp)
	users, _ := body["users"].([]interface{})
	if len(users) == 0 {
		t.Fatal("expected at least 1 user")
	}

	for _, u := range users {
		um, _ := u.(map[string]interface{})
		if um["password"] != nil {
			t.Fatal("password should not be in user list response")
		}
	}
}
