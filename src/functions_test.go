package fzf

import (
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestWriteTemporaryFile(t *testing.T) {
	tests := []struct {
		name     string
		data     []string
		printSep string
		check    func(t *testing.T, filename string, data []string, printSep string)
	}{
		{
			name:     "basic write",
			data:     []string{"line1", "line2", "line3"},
			printSep: "\n",
			check: func(t *testing.T, filename string, data []string, printSep string) {
				if filename == "" {
					t.Error("Expected non-empty filename")
				}
				defer os.Remove(filename)

				content, err := os.ReadFile(filename)
				if err != nil {
					t.Fatalf("Failed to read temp file: %v", err)
				}

				expected := strings.Join(data, printSep) + printSep
				if string(content) != expected {
					t.Errorf("Expected content %q, got %q", expected, string(content))
				}
			},
		},
		{
			name:     "empty data",
			data:     []string{},
			printSep: "\n",
			check: func(t *testing.T, filename string, data []string, printSep string) {
				if filename == "" {
					t.Error("Expected non-empty filename")
				}
				defer os.Remove(filename)

				content, err := os.ReadFile(filename)
				if err != nil {
					t.Fatalf("Failed to read temp file: %v", err)
				}

				// Function always adds trailing printSep, even for empty data
				expected := printSep
				if string(content) != expected {
					t.Errorf("Expected content %q, got %q", expected, string(content))
				}
			},
		},
		{
			name:     "single line",
			data:     []string{"hello world"},
			printSep: ",",
			check: func(t *testing.T, filename string, data []string, printSep string) {
				if filename == "" {
					t.Error("Expected non-empty filename")
				}
				defer os.Remove(filename)

				content, err := os.ReadFile(filename)
				if err != nil {
					t.Fatalf("Failed to read temp file: %v", err)
				}

				expected := data[0] + printSep
				if string(content) != expected {
					t.Errorf("Expected content %q, got %q", expected, string(content))
				}
			},
		},
		{
			name:     "custom separator",
			data:     []string{"a", "b", "c"},
			printSep: "|",
			check: func(t *testing.T, filename string, data []string, printSep string) {
				if filename == "" {
					t.Error("Expected non-empty filename")
				}
				defer os.Remove(filename)

				content, err := os.ReadFile(filename)
				if err != nil {
					t.Fatalf("Failed to read temp file: %v", err)
				}

				expected := "a|b|c|"
				if string(content) != expected {
					t.Errorf("Expected content %q, got %q", expected, string(content))
				}
			},
		},
		{
			name:     "empty strings in data",
			data:     []string{"", "non-empty", ""},
			printSep: "\n",
			check: func(t *testing.T, filename string, data []string, printSep string) {
				if filename == "" {
					t.Error("Expected non-empty filename")
				}
				defer os.Remove(filename)

				content, err := os.ReadFile(filename)
				if err != nil {
					t.Fatalf("Failed to read temp file: %v", err)
				}

				expected := "\nnon-empty\n\n"
				if string(content) != expected {
					t.Errorf("Expected content %q, got %q", expected, string(content))
				}
			},
		},
		{
			name:     "special characters",
			data:     []string{"hello\nworld", "with\ttab", "with\\backslash"},
			printSep: ";",
			check: func(t *testing.T, filename string, data []string, printSep string) {
				if filename == "" {
					t.Error("Expected non-empty filename")
				}
				defer os.Remove(filename)

				content, err := os.ReadFile(filename)
				if err != nil {
					t.Fatalf("Failed to read temp file: %v", err)
				}

				expected := "hello\nworld;with\ttab;with\\backslash;"
				if string(content) != expected {
					t.Errorf("Expected content %q, got %q", expected, string(content))
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filename := WriteTemporaryFile(tt.data, tt.printSep)
			tt.check(t, filename, tt.data, tt.printSep)
		})
	}
}

func TestRemoveFiles(t *testing.T) {
	t.Run("remove existing files", func(t *testing.T) {
		// Create temp files
		files := make([]string, 3)
		for i := range files {
			f, err := os.CreateTemp("", "test-remove-*")
			if err != nil {
				t.Fatalf("Failed to create temp file: %v", err)
			}
			f.Close()
			files[i] = f.Name()
		}

		// Verify files exist
		for _, f := range files {
			if _, err := os.Stat(f); err != nil {
				t.Fatalf("File should exist: %v", err)
			}
		}

		// Remove them
		removeFiles(files)

		// Verify files are gone
		for _, f := range files {
			if _, err := os.Stat(f); err == nil {
				t.Errorf("File should have been removed: %s", f)
			}
		}
	})

	t.Run("remove non-existent files", func(t *testing.T) {
		// Use temp directory to generate non-existent paths that are system-appropriate
		tempDir := os.TempDir()
		nonExistent1 := filepath.Join(tempDir, "fzf-test-non-existent-"+strconv.Itoa(rand.Intn(100000)))
		nonExistent2 := filepath.Join(tempDir, "fzf-test-non-existent-"+strconv.Itoa(100000+rand.Intn(100000)))

		// Double-check these don't exist
		if _, err := os.Stat(nonExistent1); err == nil {
			t.Skip("Random path collision, skipping")
		}
		if _, err := os.Stat(nonExistent2); err == nil {
			t.Skip("Random path collision, skipping")
		}

		// This should not panic or error
		files := []string{nonExistent1, nonExistent2}
		removeFiles(files)
	})

	t.Run("mixed existing and non-existing files", func(t *testing.T) {
		// Create one temp file
		f, err := os.CreateTemp("", "test-remove-mixed-*")
		if err != nil {
			t.Fatalf("Failed to create temp file: %v", err)
		}
		f.Close()
		existingFile := f.Name()

		// Generate a non-existent path
		tempDir := os.TempDir()
		nonExistent := filepath.Join(tempDir, "fzf-test-non-existent-"+strconv.Itoa(rand.Intn(100000)))
		if _, err := os.Stat(nonExistent); err == nil {
			t.Skip("Random path collision, skipping")
		}

		files := []string{existingFile, nonExistent}

		// Verify existing file exists
		if _, err := os.Stat(existingFile); err != nil {
			t.Fatalf("File should exist: %v", err)
		}

		// Remove them - should handle non-existent gracefully
		removeFiles(files)

		// Verify existing file is gone
		if _, err := os.Stat(existingFile); err == nil {
			t.Errorf("File should have been removed: %s", existingFile)
			os.Remove(existingFile) // Cleanup if test fails
		}
	})

	t.Run("empty file list", func(t *testing.T) {
		// Should not panic or error
		removeFiles([]string{})
	})

	t.Run("nil file list", func(t *testing.T) {
		// Should not panic or error
		removeFiles(nil)
	})
}

func TestStringBytesConversion(t *testing.T) {
	tests := []string{
		"",
		"hello",
		"hello world",
		"\x00\x01\x02\x03",
		"special chars: !@#$%^&*()",
		"unicode: 世界你好 🌍",
		"with newline\nand tab\t",
		strings.Repeat("a", 1000),
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			// Test string -> bytes
			b := stringBytes(input)
			if string(b) != input {
				t.Errorf("stringBytes: expected %q, got %q", input, string(b))
			}

			// Test bytes -> string
			s := byteString(b)
			if s != input {
				t.Errorf("byteString: expected %q, got %q", input, s)
			}

			// Round trip
			b2 := stringBytes(s)
			if string(b2) != input {
				t.Errorf("round trip: expected %q, got %q", input, string(b2))
			}
		})
	}
}

func TestStringBytesMutability(t *testing.T) {
	// Verify that the bytes slice is a view into the string data
	// (though in Go, strings are immutable, so modifying the bytes
	// should not be done, but we can verify the conversion works)
	input := "test string"
	b := stringBytes(input)

	if len(b) != len(input) {
		t.Errorf("Expected length %d, got %d", len(input), len(b))
	}

	for i := range input {
		if b[i] != input[i] {
			t.Errorf("Byte mismatch at position %d: expected %d, got %d", i, input[i], b[i])
		}
	}
}

func TestByteStringEmpty(t *testing.T) {
	emptyBytes := []byte{}
	result := byteString(emptyBytes)
	if result != "" {
		t.Errorf("Expected empty string, got %q", result)
	}
}

func TestWriteTemporaryFileLargeData(t *testing.T) {
	// Test with larger data to ensure no buffer issues
	largeData := make([]string, 100)
	for i := range largeData {
		largeData[i] = strings.Repeat("x", 100)
	}

	filename := WriteTemporaryFile(largeData, "\n")
	if filename == "" {
		t.Error("Expected non-empty filename for large data")
	}
	defer os.Remove(filename)

	content, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("Failed to read temp file: %v", err)
	}

	expectedLen := 100*100 + 100 // 100 lines * 100 chars + 100 newlines
	if len(content) != expectedLen {
		t.Errorf("Expected content length %d, got %d", expectedLen, len(content))
	}
}

func TestWriteTemporaryFilePathPattern(t *testing.T) {
	filename := WriteTemporaryFile([]string{"test"}, "\n")
	if filename == "" {
		t.Error("Expected non-empty filename")
	}
	defer os.Remove(filename)

	// Check that filename starts with the temp directory pattern
	if !strings.Contains(filename, "fzf-temp-") {
		t.Errorf("Expected filename to contain 'fzf-temp-', got: %s", filename)
	}
}

func TestRemoveFilesIdempotent(t *testing.T) {
	// Create a temp file
	f, err := os.CreateTemp("", "test-idempotent-*")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	f.Close()
	filename := f.Name()

	// First remove should work
	removeFiles([]string{filename})

	// Second remove should be safe (file doesn't exist)
	removeFiles([]string{filename})

	// Verify the file is still gone
	if _, err := os.Stat(filename); err == nil {
		t.Errorf("File should have been removed: %s", filename)
	}
}
