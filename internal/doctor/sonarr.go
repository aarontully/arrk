package doctor

import (
	"context"
	"fmt"

	"github.com/aarontully/arrk/internal/connection"
)

type SonarrReport struct {
	Status connection.SystemStatus
	Health []connection.HealthIssue
}

func CheckSonarr(ctx context.Context, client *connection.SonarrClient) (SonarrReport, error) {
	status, err := client.SystemStatus(ctx)
	if err != nil {
		return SonarrReport{}, fmt.Errorf("Sonarr connection check failed: %w", err)
	}

	health, err := client.Health(ctx)
	if err != nil {
		return SonarrReport{}, fmt.Errorf("Sonarr health check failed: %w", err)
	}

	return SonarrReport{Status: status, Health: health}, nil
}
