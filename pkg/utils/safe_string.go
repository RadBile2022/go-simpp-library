package utils

import (
	"path/filepath"
	"regexp"
	"strings"
)

// SafeFilename sanitizes a filename by removing or replacing unsafe characters
func SafeFilename(filename string) string {
	if filename == "" {
		return "unnamed"
	}

	// Get just the filename, no path
	filename = filepath.Base(filename)

	// Replace unsafe characters with underscore
	unsafe := regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)
	cleaned := unsafe.ReplaceAllString(filename, "_")

	// Remove extra spaces and underscores
	cleaned = regexp.MustCompile(`[\s_]+`).ReplaceAllString(cleaned, "_")

	// Trim dots and spaces from ends
	cleaned = strings.Trim(cleaned, ". _")

	// Default if empty
	if cleaned == "" {
		cleaned = "unnamed"
	}

	// Limit length
	if len(cleaned) > 200 {
		cleaned = cleaned[:200]
	}

	return cleaned
}

// SafeFolderName removes unsafe characters from folder name
func SafeFolderName(foldername string) string {
	if foldername == "" {
		return "unnamed"
	}

	// Split by path separators to clean each part individually
	parts := strings.Split(foldername, "/")

	for i, part := range parts {
		if part == "" {
			continue
		}

		// Always trim spaces from left and right
		cleaned := strings.TrimSpace(part)

		// If prefix is period, remove it
		if strings.HasPrefix(cleaned, ".") {
			cleaned = strings.TrimPrefix(cleaned, ".")
		}

		// Replace unsafe characters with underscore (excluding / and spaces)
		unsafe := regexp.MustCompile(`[<>:"\\|?*\x00-\x1f]`)
		cleaned = unsafe.ReplaceAllString(cleaned, "_")

		// Remove extra underscores
		cleaned = regexp.MustCompile(`_+`).ReplaceAllString(cleaned, "_")

		// Trim underscores from ends
		cleaned = strings.Trim(cleaned, "_")

		// Default if empty
		if cleaned == "" {
			cleaned = "unnamed"
		}

		parts[i] = cleaned
	}

	return strings.Join(parts, "/")
}
