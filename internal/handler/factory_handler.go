package handler

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/openvibely/openvibely/internal/models"
	"github.com/openvibely/openvibely/internal/service"
)

// FactoryRunRequest represents the request body for the factory run endpoint.
type FactoryRunRequest struct {
	Prompt         string            `json:"prompt" validate:"required"`
	ProjectID      string            `json:"project_id,omitempty"`
	Title          string            `json:"title,omitempty"`
	Goal           string            `json:"goal,omitempty"`
	MaxWorkers     int               `json:"max_workers,omitempty"`
	WorkerIsolation string           `json:"worker_isolation,omitempty"`
	ReviewerEnabled bool             `json:"reviewer_enabled,omitempty"`
	MergerEnabled   bool             `json:"merger_enabled,omitempty"`
	Template       string            `json:"template,omitempty"` // e.g., "go", "python", "node"
	Language       string            `json:"language,omitempty"` // alias for template
	Options        map[string]string `json:"options,omitempty"` // Template-specific options
}

// FactoryRunResponse represents the response from the factory run endpoint.
type FactoryRunResponse struct {
	TaskID     string `json:"task_id"`
	Status     string `json:"status"`
	SwarmID    string `json:"swarm_id"`
	Message    string `json:"message"`
}

// RunFactory creates a swarm task from a single prompt and starts the planner.
// @Summary Run AI Software Factory from a single prompt
// @Tags factory
// @Accept json
// @Produce json
// @Param request body FactoryRunRequest true "Factory run request"
// @Success 200 {object} FactoryRunResponse
// @Router /api/factory/run [post]
func (h *Handler) RunFactory(c echo.Context) error {
	var req FactoryRunRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if strings.TrimSpace(req.Prompt) == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "prompt is required")
	}

	// Accept "language" as alias for "template" for backwards compatibility
	if req.Template == "" && req.Language != "" {
		req.Template = req.Language
	}

	// Resolve project ID
	projectID := req.ProjectID
	if projectID == "" {
		// Try to get default project
		if h.projectRepo != nil {
			projects, err := h.projectRepo.List(c.Request().Context())
			if err == nil && len(projects) > 0 {
				projectID = projects[0].ID
			}
		}
	}
	if projectID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "project_id is required (no default project found)")
	}

	// Apply template defaults if specified
	var templateOptions map[string]string
	if req.Template != "" {
		if tmpl, ok := factoryTemplates[req.Template]; ok {
			if req.MaxWorkers == 0 {
				req.MaxWorkers = tmpl.MaxWorkers
			}
			if req.WorkerIsolation == "" {
				req.WorkerIsolation = tmpl.WorkerIsolation
			}
			// Factory swarms always enable reviewer and merger
			req.ReviewerEnabled = true
			req.MergerEnabled = true
			// Apply template options
			templateOptions = tmpl.Options
			for k, v := range tmpl.Options {
				if _, exists := req.Options[k]; !exists {
					if req.Options == nil {
						req.Options = make(map[string]string)
					}
					req.Options[k] = v
				}
			}
		}
	}

	// Defaults
	if req.MaxWorkers <= 0 {
		req.MaxWorkers = 3
	}
	if req.WorkerIsolation == "" {
		req.WorkerIsolation = "worktree"
	}
	// Factory swarms always enable reviewer and merger
	req.ReviewerEnabled = true
	req.MergerEnabled = true
	if req.Title == "" {
		req.Title = "Factory: " + req.Prompt[:min(50, len(req.Prompt))]
	}

	// Resolve default agent config ID for the project
	var agentID *string
	if h.projectRepo != nil {
		if id, err := h.projectRepo.GetDefaultAgentConfigID(c.Request().Context(), projectID); err == nil && id != nil && *id != "" {
			agentID = id
		}
	}
	// Fallback to global default
	if agentID == nil && h.llmConfigRepo != nil {
		if id, err := h.llmConfigRepo.GetDefaultID(c.Request().Context()); err == nil && id != nil && *id != "" {
			agentID = id
		}
	}

	// Create swarm task
	if h.swarmSvc == nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "swarm service unavailable")
	}

	swarmReq := service.CreateSwarmTaskRequest{
		ProjectID:         projectID,
		Title:             req.Title,
		Prompt:            req.Prompt,
		Goal:              req.Goal,
		Category:          models.CategoryActive,
		Priority:          2,
		AgentID:           agentID,
		MaxWorkers:        req.MaxWorkers,
		WorkerIsolation:   req.WorkerIsolation,
		ReviewerEnabled:   req.ReviewerEnabled,
		MergerEnabled:     req.MergerEnabled,
		AutoMerge:         true,
		AutoMergeOnGoalAchieved: true,
		TestCommand:       getOption(templateOptions, req.Options, "test_command"),
		LintCommand:       getOption(templateOptions, req.Options, "lint_command"),
		BuildCommand:      getOption(templateOptions, req.Options, "build_command"),
	}

	parent, err := h.swarmSvc.CreateSwarmTask(c.Request().Context(), swarmReq)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to create factory task: "+err.Error())
	}

	return c.JSON(http.StatusOK, FactoryRunResponse{
		TaskID:  parent.ID,
		Status:  "started",
		SwarmID: parent.ID,
		Message: "Factory swarm created and planner started",
	})
}

// getOption returns the value from override options first, then template options.
func getOption(templateOpts, overrideOpts map[string]string, key string) string {
	if overrideOpts != nil {
		if v, ok := overrideOpts[key]; ok {
			return v
		}
	}
	if templateOpts != nil {
		if v, ok := templateOpts[key]; ok {
			return v
		}
	}
	return ""
}

// FactoryTemplate defines a project type template for the factory.
type FactoryTemplate struct {
	Name              string
	MaxWorkers        int
	WorkerIsolation   string
	ReviewerEnabled   bool
	MergerEnabled     bool
	Options           map[string]string
}

var factoryTemplates = map[string]FactoryTemplate{
	"go": {
		Name:            "Go Project",
		MaxWorkers:      3,
		WorkerIsolation: "worktree",
		ReviewerEnabled: true,
		MergerEnabled:   true,
		Options: map[string]string{
			"test_command": "go test ./...",
			"lint_command": "go vet ./...",
			"build_command": "go build ./...",
		},
	},
	"python": {
		Name:            "Python Project",
		MaxWorkers:      3,
		WorkerIsolation: "worktree",
		ReviewerEnabled: true,
		MergerEnabled:   true,
		Options: map[string]string{
			"test_command": "python -m pytest",
			"lint_command": "ruff check .",
			"build_command": "python -m build",
		},
	},
	"node": {
		Name:            "Node.js Project",
		MaxWorkers:      3,
		WorkerIsolation: "worktree",
		ReviewerEnabled: true,
		MergerEnabled:   true,
		Options: map[string]string{
			"test_command": "npm test",
			"lint_command": "npm run lint",
			"build_command": "npm run build",
		},
	},
	"rust": {
		Name:            "Rust Project",
		MaxWorkers:      3,
		WorkerIsolation: "worktree",
		ReviewerEnabled: true,
		MergerEnabled:   true,
		Options: map[string]string{
			"test_command": "cargo test",
			"lint_command": "cargo clippy",
			"build_command": "cargo build --release",
		},
	},
}

// RegisterFactoryRoutes registers the factory API routes.
func RegisterFactoryRoutes(e *echo.Echo, h *Handler) {
	e.POST("/api/factory/run", h.RunFactory)
	e.GET("/api/factory/templates", h.ListFactoryTemplates)
}

// ListFactoryTemplates returns available factory templates.
// @Summary List factory templates
// @Tags factory
// @Produce json
// @Success 200 {object} map[string]FactoryTemplate
// @Router /api/factory/templates [get]
func (h *Handler) ListFactoryTemplates(c echo.Context) error {
	templates := make(map[string]interface{})
	for k, v := range factoryTemplates {
		templates[k] = map[string]interface{}{
			"name":               v.Name,
			"max_workers":        v.MaxWorkers,
			"worker_isolation":   v.WorkerIsolation,
			"reviewer_enabled":   v.ReviewerEnabled,
			"merger_enabled":     v.MergerEnabled,
			"default_options":    v.Options,
		}
	}
	return c.JSON(http.StatusOK, templates)
}