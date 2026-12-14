//go:build darwin

package monitor

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"github.com/shirou/gopsutil/v4/sensors"

	"pk-computer-utility/internal/models"
)

func readTemperature(ctx context.Context) (models.TemperatureInfo, error) {
	temps, err := sensors.TemperaturesWithContext(ctx)
	if err == nil && len(temps) > 0 {
		total := 0.0
		count := 0.0
		for _, t := range temps {
			if t.Temperature <= 0 {
				continue
			}
			total += t.Temperature
			count++
		}
		if count > 0 {
			avg := total / count
			return models.TemperatureInfo{
				Available: true,
				Source:    "sensors",
				Celsius:   &avg,
			}, nil
		}
	}

	// Fallback for macOS systems where raw SMC sensors are unavailable or require root.
	out, cmdErr := exec.CommandContext(ctx, "pmset", "-g", "therm").Output()
	if cmdErr == nil {
		status := strings.TrimSpace(string(out))
		if status != "" {
			return models.TemperatureInfo{
				Available: true,
				Source:    "thermal_pressure",
				Status:    status,
			}, nil
		}
	}

	levelOut, levelErr := exec.CommandContext(ctx, "sysctl", "-n", "kern.thermal_pressure").Output()
	if levelErr == nil {
		levelText := strings.TrimSpace(string(levelOut))
		if _, parseErr := strconv.Atoi(levelText); parseErr == nil {
			return models.TemperatureInfo{
				Available: true,
				Source:    "thermal_pressure",
				Status:    fmt.Sprintf("thermal level: %s", levelText),
			}, nil
		}
	}

	return models.TemperatureInfo{}, fmt.Errorf("temperature unavailable on darwin")
}
