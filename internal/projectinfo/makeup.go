package projectinfo

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type langMeta struct {
	name  string
	color string
}

// Jewel-toned Art Nouveau harmonious palette for language makeup bars.
var extLanguages = map[string]langMeta{
	".go":     {name: "Go", color: "#46d9ec"},
	".svelte": {name: "Svelte", color: "#e65d38"},
	".ts":     {name: "TypeScript", color: "#569cd6"},
	".tsx":    {name: "TypeScript", color: "#569cd6"},
	".mts":    {name: "TypeScript", color: "#569cd6"},
	".js":     {name: "JavaScript", color: "#f6d388"},
	".jsx":    {name: "JavaScript", color: "#f6d388"},
	".mjs":    {name: "JavaScript", color: "#f6d388"},
	".cjs":    {name: "JavaScript", color: "#f6d388"},
	".py":     {name: "Python", color: "#6bb594"},
	".rs":     {name: "Rust", color: "#c46d34"},
	".swift":  {name: "Swift", color: "#eb7b46"},
	".rb":     {name: "Ruby", color: "#d65a6f"},
	".java":   {name: "Java", color: "#dca248"},
	".kt":     {name: "Kotlin", color: "#9f79c8"},
	".kts":    {name: "Kotlin", color: "#9f79c8"},
	".c":      {name: "C/C++", color: "#7ca5c8"},
	".h":      {name: "C/C++", color: "#7ca5c8"},
	".cc":     {name: "C/C++", color: "#7ca5c8"},
	".cpp":    {name: "C/C++", color: "#7ca5c8"},
	".hpp":    {name: "C/C++", color: "#7ca5c8"},
	".cs":     {name: "C#", color: "#47b881"},
	".php":    {name: "PHP", color: "#8c7ae6"},
	".css":    {name: "CSS", color: "#9f79c8"},
	".scss":   {name: "CSS", color: "#9f79c8"},
	".less":   {name: "CSS", color: "#9f79c8"},
	".html":   {name: "HTML", color: "#d97757"},
	".htm":    {name: "HTML", color: "#d97757"},
	".vue":    {name: "Vue", color: "#42b883"},
	".sh":     {name: "Shell", color: "#2f9e7a"},
	".zsh":    {name: "Shell", color: "#2f9e7a"},
	".bash":   {name: "Shell", color: "#2f9e7a"},
	".sql":    {name: "SQL", color: "#3b9ab2"},
	".yaml":   {name: "YAML", color: "#b89f6d"},
	".yml":    {name: "YAML", color: "#b89f6d"},
	".toml":   {name: "TOML", color: "#b89f6d"},
	".json":   {name: "JSON", color: "#9db4ab"},
	".md":     {name: "Markdown", color: "#8aa79f"},
	".mdx":    {name: "Markdown", color: "#8aa79f"},
	".zig":    {name: "Zig", color: "#e5a93c"},
	".ex":     {name: "Elixir", color: "#a57bd6"},
	".exs":    {name: "Elixir", color: "#a57bd6"},
	".lua":    {name: "Lua", color: "#5c85d6"},
	".dart":   {name: "Dart", color: "#29b6f6"},
	".r":      {name: "R", color: "#5b8fd9"},
}

var skipMakeupFiles = map[string]bool{
	"package-lock.json": true,
	"yarn.lock":         true,
	"pnpm-lock.yaml":    true,
	"go.sum":            true,
	"Cargo.lock":        true,
	"poetry.lock":       true,
	"composer.lock":     true,
	"Gemfile.lock":      true,
}

var skipMakeupExts = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true,
	".ico": true, ".icns": true, ".svg": true, ".pdf": true, ".zip": true,
	".tar": true, ".gz": true, ".woff": true, ".woff2": true, ".ttf": true,
	".otf": true, ".eot": true, ".mp3": true, ".mp4": true, ".mov": true,
	".wav": true, ".wasm": true, ".exe": true, ".dll": true, ".so": true,
	".dylib": true, ".bin": true, ".lock": true,
}

const maxLineCountFileBytes = 2 * 1024 * 1024 // 2 MiB guard against giant generated bundles

func computeFileMakeup(projectDir string, relPaths [][]byte) (int, int64, int64, []LanguageStat) {
	type bucket struct {
		color string
		bytes int64
		lines int64
		files int
	}
	byLang := make(map[string]*bucket)
	var trackedCount int
	var totalBytes int64
	var totalLines int64
	var makeupBytes int64
	lineBuf := make([]byte, 32*1024)

	for _, raw := range relPaths {
		if len(raw) == 0 {
			continue
		}
		rel := string(raw)
		full := filepath.Join(projectDir, rel)
		// Use Lstat and require regular files so symlinks escaping projectDir or FIFOs are skipped.
		fi, err := os.Lstat(full)
		if err != nil || !fi.Mode().IsRegular() {
			continue
		}
		sz := fi.Size()
		trackedCount++
		totalBytes += sz

		base := filepath.Base(rel)
		if skipMakeupFiles[base] {
			continue
		}
		ext := strings.ToLower(filepath.Ext(base))
		if skipMakeupExts[ext] {
			continue
		}

		meta, ok := classifyFile(base, ext)
		if !ok {
			continue
		}
		b, exists := byLang[meta.name]
		if !exists {
			b = &bucket{color: meta.color}
			byLang[meta.name] = b
		}
		b.bytes += sz
		b.files++
		makeupBytes += sz

		if sz > 0 && sz <= maxLineCountFileBytes {
			if n, err := countFileLines(full, lineBuf); err == nil {
				b.lines += n
				totalLines += n
			}
		}
	}

	if makeupBytes == 0 || len(byLang) == 0 {
		return trackedCount, totalBytes, totalLines, []LanguageStat{}
	}

	all := make([]LanguageStat, 0, len(byLang))
	for name, b := range byLang {
		pct := float64(b.bytes) * 100.0 / float64(makeupBytes)
		all = append(all, LanguageStat{
			Name:    name,
			Color:   b.color,
			Bytes:   b.bytes,
			Lines:   b.lines,
			Files:   b.files,
			Percent: roundOneDecimal(pct),
		})
	}

	sort.Slice(all, func(i, j int) bool {
		if all[i].Bytes != all[j].Bytes {
			return all[i].Bytes > all[j].Bytes
		}
		return all[i].Name < all[j].Name
	})

	const maxSegments = 5
	if len(all) > maxSegments {
		top := all[:maxSegments]
		var otherBytes int64
		var otherLines int64
		var otherFiles int
		for _, rest := range all[maxSegments:] {
			otherBytes += rest.Bytes
			otherLines += rest.Lines
			otherFiles += rest.Files
		}
		if otherBytes > 0 {
			top = append(top, LanguageStat{
				Name:    "Other",
				Color:   "#6b847e",
				Bytes:   otherBytes,
				Lines:   otherLines,
				Files:   otherFiles,
				Percent: roundOneDecimal(float64(otherBytes) * 100.0 / float64(makeupBytes)),
			})
		}
		all = top
	}

	return trackedCount, totalBytes, totalLines, all
}

func countFileLines(path string, buf []byte) (int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	var lines int64
	var lastByte byte
	var totalRead int64
	firstChunk := true

	for {
		n, readErr := f.Read(buf)
		if n > 0 {
			chunk := buf[:n]
			if firstChunk {
				firstChunk = false
				if bytes.IndexByte(chunk, 0) >= 0 {
					return 0, nil // skip binary content
				}
			}
			lines += int64(bytes.Count(chunk, []byte{'\n'}))
			lastByte = chunk[n-1]
			totalRead += int64(n)
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return lines, readErr
		}
	}

	if totalRead > 0 && lastByte != '\n' {
		lines++
	}
	return lines, nil
}

func classifyFile(base, ext string) (langMeta, bool) {
	if meta, ok := extLanguages[ext]; ok {
		return meta, true
	}
	switch strings.ToLower(base) {
	case "makefile", "gnumakefile":
		return langMeta{name: "Makefile", color: "#7ca59a"}, true
	case "dockerfile":
		return langMeta{name: "Docker", color: "#3b9ab2"}, true
	}
	return langMeta{}, false
}

func roundOneDecimal(v float64) float64 {
	return float64(int(v*10+0.5)) / 10.0
}
