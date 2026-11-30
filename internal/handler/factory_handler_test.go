package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/openvibely/openvibely/internal/models"
	"github.com/openvibely/openvibely/internal/testutil/teststores"
	"github.com/stretchr/testify/require"
)

func newFactoryContext(e *echo.Echo, method, path, body string) (echo.Context, *httptest.ResponseRecorder) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	return e.NewContext(req, rec), rec
}

func decodeFactoryResponse(t *testing.T, rec *httptest.ResponseRecorder) FactoryRunResponse {
	t.Helper()
	require.Equal(t, http.StatusOK, rec.Code, "unexpected factory status: %s", rec.Body.String())
	var resp FactoryRunResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.NotEmpty(t, resp.TaskID)
	return resp
}

func parentSwarmConfig(t *testing.T, stores *teststores.Env, taskID string) models.SwarmConfig {
	t.Helper()
	ctx := context.Background()
	parent, err := stores.Tasks.GetByID(ctx, taskID)
	require.NoError(t, err)
	require.NotNil(t, parent)
	require.Equal(t, models.SwarmRoleParent, parent.SwarmRole)
	cfg, err := models.ParseSwarmConfig(parent.SwarmConfig)
	require.NoError(t, err)
	return cfg
}

func TestRunFactoryAcceptsTemplateAndTransmitsOptionsToSwarmConfig(t *testing.T) {
	h, e, _, stores := setupTestHandlerWithStores(t)
	project := &models.Project{Name: "factory-go"}
	require.NoError(t, stores.Projects.Create(context.Background(), project))

	body := `{"prompt":"Create a Go REST API","project_id":"` + project.ID + `","template":"go"}`
	c, rec := newFactoryContext(e, http.MethodPost, "/api/factory/run", body)
	require.NoError(t, h.RunFactory(c))
	resp := decodeFactoryResponse(t, rec)

	cfg := parentSwarmConfig(t, stores, resp.TaskID)
	require.True(t, cfg.ReviewerEnabled, "reviewer must be enabled for factory swarms")
	require.True(t, cfg.MergerEnabled, "merger must be enabled for factory swarms")
	require.Equal(t, 3, cfg.MaxWorkers)
	require.Equal(t, "worktree", cfg.DefaultWorkerIsolation)
	require.Equal(t, "go test ./...", cfg.TestCommand)
	require.Equal(t, "go vet ./...", cfg.LintCommand)
	require.Equal(t, "go build ./...", cfg.BuildCommand)
}

func TestRunFactoryLanguageAliasForTemplate(t *testing.T) {
	h, e, _, stores := setupTestHandlerWithStores(t)
	project := &models.Project{Name: "factory-py"}
	require.NoError(t, stores.Projects.Create(context.Background(), project))

	body := `{"prompt":"Add a Python script","project_id":"` + project.ID + `","language":"python"}`
	c, rec := newFactoryContext(e, http.MethodPost, "/api/factory/run", body)
	require.NoError(t, h.RunFactory(c))
	resp := decodeFactoryResponse(t, rec)

	cfg := parentSwarmConfig(t, stores, resp.TaskID)
	require.True(t, cfg.ReviewerEnabled)
	require.True(t, cfg.MergerEnabled)
	require.Equal(t, "python -m pytest", cfg.TestCommand)
	require.Equal(t, "ruff check .", cfg.LintCommand)
	require.Equal(t, "python -m build", cfg.BuildCommand)
}

func TestRunFactoryReviewerAndMergerAlwaysEnabled(t *testing.T) {
	h, e, _, stores := setupTestHandlerWithStores(t)
	project := &models.Project{Name: "factory-flags"}
	require.NoError(t, stores.Projects.Create(context.Background(), project))

	body := `{"prompt":"Do something","project_id":"` + project.ID + `","template":"node","reviewer_enabled":false,"merger_enabled":false}`
	c, rec := newFactoryContext(e, http.MethodPost, "/api/factory/run", body)
	require.NoError(t, h.RunFactory(c))
	resp := decodeFactoryResponse(t, rec)

	cfg := parentSwarmConfig(t, stores, resp.TaskID)
	require.True(t, cfg.ReviewerEnabled, "factory swarms force reviewer on even when disabled in request")
	require.True(t, cfg.MergerEnabled, "factory swarms force merger on even when disabled in request")
	require.Equal(t, "npm test", cfg.TestCommand)
	require.Equal(t, "npm run lint", cfg.LintCommand)
	require.Equal(t, "npm run build", cfg.BuildCommand)
}

func TestRunFactoryRequestOptionsOverrideTemplate(t *testing.T) {
	h, e, _, stores := setupTestHandlerWithStores(t)
	project := &models.Project{Name: "factory-override"}
	require.NoError(t, stores.Projects.Create(context.Background(), project))

	body := `{"prompt":"Custom build","project_id":"` + project.ID + `","template":"go","options":{"test_command":"go test -race ./...","max_workers":"5"}}`
	c, rec := newFactoryContext(e, http.MethodPost, "/api/factory/run", body)
	require.NoError(t, h.RunFactory(c))
	resp := decodeFactoryResponse(t, rec)

	cfg := parentSwarmConfig(t, stores, resp.TaskID)
	require.Equal(t, "go test -race ./...", cfg.TestCommand, "request option overrides template default")
	require.Equal(t, "go vet ./...", cfg.LintCommand, "unset request option falls back to template")
	require.Equal(t, "go build ./...", cfg.BuildCommand)
}
