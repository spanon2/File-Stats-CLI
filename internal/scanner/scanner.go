package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

func NewScanResult() *ScanResult {
	return &ScanResult{
		StatsByExt: make(map[string]*FileStats),
		Errors:     make([]error, 0),
	}
}

func (sr *ScanResult) processFile(path string, info os.FileInfo) {
	ext := filepath.Ext(path)
	if ext == "" {
		ext = "no_extension"
	}

	if _, exists := sr.StatsByExt[ext]; !exists {
		sr.StatsByExt[ext] = &FileStats{
			Extension: ext,
		}
	}

	stats := sr.StatsByExt[ext]
	stats.Count++
	stats.TotalSize += info.Size()
}

func (sr *ScanResult) calculateAverages() {
	for _, stats := range sr.StatsByExt {
		if stats.Count > 0 {
			stats.AverageSize = float64(stats.TotalSize) / float64(stats.Count)
		}
	}
}

func ScanDirectoryLinear(config ScanConfig) (*ScanResult, error) {
	result := NewScanResult()

	err := filepath.Walk(config.Dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			result.Errors = append(result.Errors, fmt.Errorf("error accessing %s: %v", path, err))
			return nil
		}

		if !info.Mode().IsRegular() {
			return nil
		}

		ext := filepath.Ext(path)
		if len(config.Extensions) > 0 {
			matched := false
			for _, targetExt := range config.Extensions {
				if ext == targetExt {
					matched = true
					break
				}
			}
			if !matched {
				return nil
			}
		}

		result.processFile(path, info)
		result.TotalFiles++
		result.TotalSize += info.Size()

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("error walking directory: %v", err)
	}

	result.calculateAverages()
	return result, nil
}

func ScanDirectoryParallel(config ScanConfig) (*ScanResult, error) {
	result := NewScanResult()
	var mu sync.Mutex
	var wg sync.WaitGroup

	jobs := make(chan string, 100)
	errors := make(chan error, 100)

	worker := func() {
		defer wg.Done()
		for path := range jobs {
			info, err := os.Stat(path)
			if err != nil {
				errors <- fmt.Errorf("error stating %s: %v", path, err)
				continue
			}

			if !info.Mode().IsRegular() {
				continue
			}

			ext := filepath.Ext(path)
			if len(config.Extensions) > 0 {
				matched := false
				for _, targetExt := range config.Extensions {
					if ext == targetExt {
						matched = true
						break
					}
				}
				if !matched {
					continue
				}
			}

			mu.Lock()
			result.processFile(path, info)
			result.TotalFiles++
			result.TotalSize += info.Size()
			mu.Unlock()
		}
	}

	for i := 0; i < config.MaxWorkers; i++ {
		wg.Add(1)
		go worker()
	}

	go func() {
		for err := range errors {
			result.Errors = append(result.Errors, err)
		}
	}()

	err := filepath.Walk(config.Dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			errors <- fmt.Errorf("error accessing %s: %v", path, err)
			return nil
		}

		if info.Mode().IsRegular() {
			jobs <- path
		}

		return nil
	})

	if err != nil {
		close(jobs)
		close(errors)
		return nil, fmt.Errorf("error walking directory: %v", err)
	}

	close(jobs)
	wg.Wait()
	close(errors)

	result.calculateAverages()
	return result, nil
}

func GetFileList(dir string, extensions []string) ([]string, error) {
	var files []string

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.Mode().IsRegular() {
			return nil
		}

		ext := filepath.Ext(path)
		if len(extensions) > 0 {
			matched := false
			for _, targetExt := range extensions {
				if ext == targetExt {
					matched = true
					break
				}
			}
			if !matched {
				return nil
			}
		}

		files = append(files, path)
		return nil
	})

	return files, err
}
