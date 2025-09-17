package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

// setupTestDir создает временную директорию для тестов
func setupTestDir(t *testing.T) string {
	tempDir, err := os.MkdirTemp("", "file-stats-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	// Создаем тестовые файлы
	testFiles := []struct {
		name    string
		size    int64
		content string
	}{
		{"file1.go", 100, "package main"},
		{"file2.go", 200, "package main\nfunc main() {}"},
		{"file3.txt", 50, "text content"},
		{"file4.txt", 75, "more text"},
		{"file5.md", 150, "# Markdown"},
		{"subdir/file6.go", 300, "package subdir"},
		{"subdir/file7.txt", 125, "subdir text"},
	}

	for _, tf := range testFiles {
		path := filepath.Join(tempDir, tf.name)
		err := os.MkdirAll(filepath.Dir(path), 0755)
		if err != nil {
			t.Fatalf("Failed to create subdir: %v", err)
		}

		err = os.WriteFile(path, []byte(tf.content), 0644)
		if err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
	}

	return tempDir
}

func TestScanDirectoryLinear(t *testing.T) {
	tempDir := setupTestDir(t)
	defer os.RemoveAll(tempDir)

	config := ScanConfig{
		Dir:        tempDir,
		Extensions: []string{".go", ".txt"},
		MaxWorkers: 2,
	}

	result, err := ScanDirectoryLinear(config)
	if err != nil {
		t.Fatalf("ScanDirectoryLinear failed: %v", err)
	}

	if result.TotalFiles != 6 {
		t.Errorf("Expected 6 files, got %d", result.TotalFiles)
	}

	if stats, exists := result.StatsByExt[".go"]; exists {
		if stats.Count != 3 {
			t.Errorf("Expected 3 .go files, got %d", stats.Count)
		}
		if stats.TotalSize != 600 {
			t.Errorf("Expected total size 600 for .go, got %d", stats.TotalSize)
		}
	} else {
		t.Error(".go stats not found")
	}
}

func TestScanDirectoryParallel(t *testing.T) {
	tempDir := setupTestDir(t)
	defer os.RemoveAll(tempDir)

	config := ScanConfig{
		Dir:        tempDir,
		Extensions: []string{".go", ".txt"},
		MaxWorkers: 2,
	}

	result, err := ScanDirectoryParallel(config)
	if err != nil {
		t.Fatalf("ScanDirectoryParallel failed: %v", err)
	}

	if result.TotalFiles != 6 {
		t.Errorf("Expected 6 files, got %d", result.TotalFiles)
	}
}

func BenchmarkScanDirectoryLinear(b *testing.B) {
	tempDir := setupTestDir(b)
	defer os.RemoveAll(tempDir)

	config := ScanConfig{
		Dir:        tempDir,
		Extensions: []string{},
		MaxWorkers: 2,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := ScanDirectoryLinear(config)
		if err != nil {
			b.Fatalf("ScanDirectoryLinear failed: %v", err)
		}
	}
}

func BenchmarkScanDirectoryParallel(b *testing.B) {
	tempDir := setupTestDir(b)
	defer os.RemoveAll(tempDir)

	config := ScanConfig{
		Dir:        tempDir,
		Extensions: []string{},
		MaxWorkers: 4,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := ScanDirectoryParallel(config)
		if err != nil {
			b.Fatalf("ScanDirectoryParallel failed: %v", err)
		}
	}
}

func BenchmarkScanDirectoryParallelManyWorkers(b *testing.B) {
	tempDir := setupTestDir(b)
	defer os.RemoveAll(tempDir)

	config := ScanConfig{
		Dir:        tempDir,
		Extensions: []string{},
		MaxWorkers: 16,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := ScanDirectoryParallel(config)
		if err != nil {
			b.Fatalf("ScanDirectoryParallel failed: %v", err)
		}
	}
}

func BenchmarkScanLargeDirectory(b *testing.B) {
	config := ScanConfig{
		Dir:        "/usr/include",
		Extensions: []string{".h"},
		MaxWorkers: 8,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := ScanDirectoryParallel(config)
		if err != nil {
			b.Fatalf("ScanDirectoryParallel failed: %v", err)
		}
	}
}
