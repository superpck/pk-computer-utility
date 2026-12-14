//go:build !darwin

package monitor

import (
	"context"
	"fmt"

	"github.com/shirou/gopsutil/v4/sensors"

	"pk-computer-utility/internal/models"
)

func readTemperature(ctx context.Context) (models.TemperatureInfo, error) {
	temps, err := sensors.TemperaturesWithContext(ctx)
	if err != nil {
		return models.TemperatureInfo{}, err
	}
	if len(temps) == 0 {
		return models.TemperatureInfo{}, fmt.Errorf("no temperature sensors found")
	}

	total := 0.0
	count := 0.0
	for _, t := range temps {
		if t.Temperature <= 0 {
			continue
		}
		total += t.Temperature
		count++
	}
	if count == 0 {
		return models.TemperatureInfo{}, fmt.Errorf("no valid sensor values")
	}

	avg := total / count
	return models.TemperatureInfo{
		Available: true,
		Source:    "sensors",
		Celsius:   &avg,
	}, nil
}
