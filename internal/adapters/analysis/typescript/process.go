package typescript

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/soulcodex/valado/internal/adapters/analysis/collector"
)

const (
	maxStderrBytes  = 64 * 1024
	maxRequestBytes = 1024 * 1024
)

type collectorRequest struct {
	Schema   string   `json:"schema"`
	Profile  string   `json:"profile"`
	Root     string   `json:"root"`
	Projects []string `json:"projects"`
}

func (a *Adapter) startChild(ctx context.Context, root string) (*collector.Process, error) {
	if err := a.checkSubjectRoots(ctx, root); err != nil {
		return nil, err
	}
	request, err := json.Marshal(collectorRequest{
		Schema:   protocolName,
		Profile:  profileName,
		Root:     root,
		Projects: a.projects,
	})
	if err != nil {
		return nil, fmt.Errorf("encode typescript request: %w", err)
	}
	request = append(request, '\n')
	return collector.Start(ctx, collector.ProcessInput{
		Executable:      a.admission.executable,
		Arguments:       []string{"collect"},
		Directory:       root,
		Environment:     []string{},
		Request:         request,
		MaxRequestBytes: maxRequestBytes,
		MaxStderrBytes:  maxStderrBytes,
	})
}
