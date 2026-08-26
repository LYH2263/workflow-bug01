package workflow_test

import (
	"context"
	"errors"
	"testing"

	"github.com/LYH2263/go-workflow/internal/engine"
)

func TestBug01_RunPassesContextToStages(t *testing.T) {
	o := engine.New()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	wf := &engine.WorkflowInput{
		ID: "wf1",
		Steps: []engine.StepInput{{ID: "a", Name: "alpha"}},
	}
	_, err := o.Run(ctx, "run-1", wf)
	if err == nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled to abort run pipeline, got %v", err)
	}
}
