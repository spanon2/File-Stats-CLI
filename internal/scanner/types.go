package scanner

// FileStats содержит статистику по файлам
type FileStats struct {
	Extension   string
	Count       int
	TotalSize   int64
	AverageSize float64
}

// ScanConfig содержит конфигурацию для сканирования
type ScanConfig struct {
	Dir        string
	Extensions []string
	MaxWorkers int
}

// ScanResult содержит результаты сканирования
type ScanResult struct {
	StatsByExt map[string]*FileStats
	TotalFiles int
	TotalSize  int64
	Errors     []error
}
