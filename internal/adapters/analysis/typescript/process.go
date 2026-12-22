package typescript

import (
	"context"
	"encoding/json"
	"fmt"

	adaptercollector "github.com/soulcodex/valado/internal/adapters/analysis/collector"
)

const (
	maxRequestBytes = 1024 * 1024
)

type collectorRequest struct {
	Schema   string   `json:"schema"`
	Profile  string   `json:"profile"`
	Root     string   `json:"root"`
	Projects []string `json:"projects"`
}

func (a *Adapter) startChild(ctx context.Context, root string) (*adaptercollector.Process, error) {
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
	return adaptercollector.Start(ctx, adaptercollector.ProcessInput{
		Executable:      a.admission.executable,
		Arguments:       []string{"collect"},
		Directory:       root,
		Environment:     []string{},
		Request:         request,
		MaxRequestBytes: maxRequestBytes,
	})
}
