package models

import "time"

type SystemMetrics struct {
	Timestamp   time.Time       `json:"timestamp"`
	CPUPercent  float64         `json:"cpuPercent"`
	PerCoreCPU  []float64       `json:"perCoreCpu"`
	MemoryUsed  uint64          `json:"memoryUsed"`
	MemoryTotal uint64          `json:"memoryTotal"`
	SwapUsed    uint64          `json:"swapUsed"`
	SwapTotal   uint64          `json:"swapTotal"`
	Disks       []DiskInfo      `json:"disks"`
	Host        HostInfo        `json:"host"`
	Thermal     TemperatureInfo `json:"thermal"`
}

type HostInfo struct {
	Hostname        string `json:"hostname"`
	OS              string `json:"os"`
	Platform        string `json:"platform"`
	PlatformVersion string `json:"platformVersion"`
	KernelVersion   string `json:"kernelVersion"`
	UptimeSeconds   uint64 `json:"uptimeSeconds"`
}

type TemperatureInfo struct {
	Available bool     `json:"available"`
	Source    string   `json:"source"`
	Celsius   *float64 `json:"celsius,omitempty"`
	Status    string   `json:"status,omitempty"`
}

type DiskInfo struct {
	Path        string  `json:"path"`
	FSType      string  `json:"fsType"`
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	Free        uint64  `json:"free"`
	UsedPercent float64 `json:"usedPercent"`
}

type DiskUsage = DiskInfo

type FileItem struct {
	Path       string    `json:"path"`
	Size       int64     `json:"size"`
	ModifiedAt time.Time `json:"modifiedAt"`
	IsDir      bool      `json:"isDir"`
}

type JunkItem struct {
	Category     string    `json:"category"`
	Path         string    `json:"path"`
	Size         int64     `json:"size"`
	LastModified time.Time `json:"lastModified"`
}

type DuplicateGroup struct {
	Hash  string     `json:"hash"`
	Size  int64      `json:"size"`
	Files []FileItem `json:"files"`
}

type CleanResult struct {
	DeletedPaths []string          `json:"deletedPaths"`
	Failed       map[string]string `json:"failed"`
	FreedBytes   uint64            `json:"freedBytes"`
	UsedTrash    bool              `json:"usedTrash"`
}
