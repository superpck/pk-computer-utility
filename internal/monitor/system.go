package monitor

import (
	"context"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"

	"pk-computer-utility/internal/models"
)

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) CollectSystemMetrics(ctx context.Context) (models.SystemMetrics, error) {
	totalCPU, err := cpu.PercentWithContext(ctx, 0, false)
	if err != nil {
		return models.SystemMetrics{}, err
	}

	perCoreCPU, err := cpu.PercentWithContext(ctx, 0, true)
	if err != nil {
		return models.SystemMetrics{}, err
	}

	vm, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return models.SystemMetrics{}, err
	}

	sm, err := mem.SwapMemoryWithContext(ctx)
	if err != nil {
		return models.SystemMetrics{}, err
	}

	hostInfo, err := host.InfoWithContext(ctx)
	if err != nil {
		return models.SystemMetrics{}, err
	}

	partitions, err := disk.PartitionsWithContext(ctx, false)
	if err != nil {
		return models.SystemMetrics{}, err
	}

	disks := make([]models.DiskUsage, 0, len(partitions))
	seen := map[string]struct{}{}
	for _, p := range partitions {
		if _, ok := seen[p.Mountpoint]; ok {
			continue
		}
		seen[p.Mountpoint] = struct{}{}

		u, usageErr := disk.UsageWithContext(ctx, p.Mountpoint)
		if usageErr != nil {
			continue
		}
		disks = append(disks, models.DiskUsage{
			Path:        p.Mountpoint,
			FSType:      p.Fstype,
			Total:       u.Total,
			Used:        u.Used,
			Free:        u.Free,
			UsedPercent: u.UsedPercent,
		})
	}

	thermal, err := readTemperature(ctx)
	if err != nil {
		thermal = models.TemperatureInfo{
			Available: false,
			Source:    "unavailable",
			Status:    err.Error(),
		}
	}

	cpuPercent := 0.0
	if len(totalCPU) > 0 {
		cpuPercent = totalCPU[0]
	}

	return models.SystemMetrics{
		Timestamp:   time.Now(),
		CPUPercent:  cpuPercent,
		PerCoreCPU:  perCoreCPU,
		MemoryUsed:  vm.Used,
		MemoryTotal: vm.Total,
		SwapUsed:    sm.Used,
		SwapTotal:   sm.Total,
		Disks:       disks,
		Host: models.HostInfo{
			Hostname:        hostInfo.Hostname,
			OS:              hostInfo.OS,
			Platform:        hostInfo.Platform,
			PlatformVersion: hostInfo.PlatformVersion,
			KernelVersion:   hostInfo.KernelVersion,
			UptimeSeconds:   hostInfo.Uptime,
		},
		Thermal: thermal,
	}, nil
}
