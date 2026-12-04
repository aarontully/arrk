package sonarr

import (
	"context"
	"fmt"

	"github.com/aarontully/arrk/internal/connection"
)

type Report struct {
	Status connection.SystemStatus
	Health []connection.HealthIssue
}

func Check(ctx context.Context, client *connection.SonarrClient) (Report, error) {
	status, err := client.SystemStatus(ctx)
	if err != nil {
		return Report{}, fmt.Errorf("Sonarr connection check failed: %w", err)
	}

	health, err := client.Health(ctx)
	if err != nil {
		return Report{}, fmt.Errorf("Sonarr health check failed: %w", err)
	}

	return Report{Status: status, Health: health}, nil
}
