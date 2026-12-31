package reports

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/constants"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
)

type ChartVisuals struct {
	Engine string            `json:"engine"`
	Charts map[string]string `json:"charts"`
	Error  string            `json:"error,omitempty"`
}

func (s *Service) ChartVisuals(ctx context.Context, actor middleware.Principal, query analyticsQuery) (ChartVisuals, error) {
	if actor.Role != constants.RoleAdmin && actor.Role != constants.RoleOperator {
		return ChartVisuals{}, apperrors.ErrPermissionDenied
	}
	var analytics Analytics
	var err error
	if query.Custom {
		analytics, err = s.AnalyticsBetween(ctx, actor, query.From, query.To)
	} else {
		analytics, err = s.Analytics(ctx, actor, query.MonthsBack)
	}
	if err != nil {
		return ChartVisuals{}, err
	}
	visuals, err := renderAnalyticsPython(ctx, analytics)
	if err != nil {
		return ChartVisuals{Engine: "fallback", Charts: map[string]string{}, Error: err.Error()}, nil
	}
	return visuals, nil
}

func (s *Service) MilkYieldVisual(ctx context.Context, actor middleware.Principal, period string, anchorRaw string) (ChartVisuals, error) {
	if actor.Role != constants.RoleAdmin && actor.Role != constants.RoleOperator {
		return ChartVisuals{}, apperrors.ErrPermissionDenied
	}
	yield, err := s.MilkYield(ctx, actor, period, anchorRaw)
	if err != nil {
		return ChartVisuals{}, err
	}
	payload := map[string]any{
		"kind":    "milk_yield",
		"payload": yield,
	}
	visuals, err := invokePythonCharts(ctx, payload)
	if err != nil {
		return ChartVisuals{Engine: "fallback", Charts: map[string]string{}, Error: err.Error()}, nil
	}
	return visuals, nil
}

func renderAnalyticsPython(ctx context.Context, analytics Analytics) (ChartVisuals, error) {
	return invokePythonCharts(ctx, map[string]any{
		"kind":      "analytics",
		"analytics": analytics,
	})
}

func invokePythonCharts(ctx context.Context, payload any) (ChartVisuals, error) {
	script := pythonScriptPath()
	if _, err := os.Stat(script); err != nil {
		return ChartVisuals{}, fmt.Errorf("chart script missing: %w", err)
	}
	python := resolvePythonBin()
	body, err := json.Marshal(payload)
	if err != nil {
		return ChartVisuals{}, err
	}
	runCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(runCtx, python, script)
	cmd.Stdin = bytes.NewReader(body)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return ChartVisuals{}, fmt.Errorf("python render: %s", msg)
	}
	var result ChartVisuals
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		return ChartVisuals{}, fmt.Errorf("parse python output: %w", err)
	}
	if result.Engine == "" {
		result.Engine = "python"
	}
	if result.Charts == nil {
		result.Charts = map[string]string{}
	}
	return result, nil
}

func pythonScriptPath() string {
	if custom := os.Getenv("REPORT_VISUALS_SCRIPT"); custom != "" {
		return custom
	}
	return filepath.Join("..", "scripts", "report_visuals", "render_analytics.py")
}

func resolvePythonBin() string {
	if custom := os.Getenv("REPORT_VISUALS_PYTHON_BIN"); custom != "" {
		return custom
	}
	venvPython := filepath.Join("..", "scripts", "report_visuals", ".venv", "bin", "python3")
	if _, err := os.Stat(venvPython); err == nil {
		return venvPython
	}
	return "python3"
}
