package projectinfo

import (
	"bytes"
	"context"
	"errors"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	maxGitOutputBytes = 8 << 20 // 8 MiB stdout cap for git commands
	dirtyCacheTTL     = 10 * time.Second
)

type limitedBuffer struct {
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func (l *limitedBuffer) Write(p []byte) (int, error) {
	rem := l.limit - l.buf.Len()
	if rem <= 0 {
		l.truncated = true
		return len(p), nil
	}
	if len(p) > rem {
		l.truncated = true
		_, _ = l.buf.Write(p[:rem])
		return len(p), nil
	}
	return l.buf.Write(p)
}

type gitStatsCacheKey struct {
	headSHA    string
	indexMtime int64
	indexSize  int64
}

type gitStatsCacheEntry struct {
	key      gitStatsCacheKey
	cachedAt time.Time
	dirty    bool
	stats    GitStats
}

var (
	statsCacheMu sync.RWMutex
	statsCache   = make(map[string]gitStatsCacheEntry)
)

// InvalidateCache clears cached GitStats for projectDir (or all entries if empty).
func InvalidateCache(projectDir string) {
	statsCacheMu.Lock()
	defer statsCacheMu.Unlock()
	if projectDir == "" {
		statsCache = make(map[string]gitStatsCacheEntry)
		return
	}
	delete(statsCache, projectDir)
}

func cloneGitStats(s GitStats) GitStats {
	cp := s
	if s.Languages != nil {
		cp.Languages = make([]LanguageStat, len(s.Languages))
		copy(cp.Languages, s.Languages)
	} else {
		cp.Languages = []LanguageStat{}
	}
	return cp
}

func buildCacheKey(ctx context.Context, projectDir string) (gitStatsCacheKey, bool) {
	var key gitStatsCacheKey
	headSHA, err := runGit(ctx, projectDir, "rev-parse", "HEAD")
	if err == nil {
		key.headSHA = strings.TrimSpace(headSHA)
	}
	gitDirOut, err := runGit(ctx, projectDir, "rev-parse", "--git-dir")
	if err != nil {
		return key, false
	}
	gitDir := strings.TrimSpace(gitDirOut)
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Join(projectDir, gitDir)
	}
	if fi, err := os.Stat(filepath.Join(gitDir, "index")); err == nil {
		key.indexMtime = fi.ModTime().UnixNano()
		key.indexSize = fi.Size()
	}
	return key, true
}

// CollectGitStats inspects a directory's Git metadata, tracked file size, and language makeup.
func CollectGitStats(ctx context.Context, projectDir string) GitStats {
	stats, _ := collectGitStatsWithPorcelain(ctx, projectDir)
	return stats
}

func collectGitStatsWithPorcelain(ctx context.Context, projectDir string) (GitStats, string) {
	stats := GitStats{
		Languages: []LanguageStat{},
	}

	if info, err := os.Stat(projectDir); err != nil || !info.IsDir() {
		return stats, ""
	}

	// Verify this directory is inside a git working tree
	inside, err := runGit(ctx, projectDir, "rev-parse", "--is-inside-work-tree")
	if err != nil || strings.TrimSpace(inside) != "true" {
		return stats, ""
	}
	stats.IsGitRepo = true

	// Always fetch fresh porcelain status so dirty counts/files stay live and reusable by Chronicle
	porcelain, _ := runGit(ctx, projectDir, "status", "--porcelain")
	trimmedPorcelain := strings.TrimRight(porcelain, "\r\n")
	dirtyCount := 0
	if trimmedPorcelain != "" {
		dirtyCount = len(strings.Split(trimmedPorcelain, "\n"))
	}
	stats.DirtyCount = dirtyCount

	cacheKey, hasKey := buildCacheKey(ctx, projectDir)
	if hasKey {
		statsCacheMu.RLock()
		entry, ok := statsCache[projectDir]
		statsCacheMu.RUnlock()
		if ok && entry.key == cacheKey {
			if dirtyCount == 0 && !entry.dirty {
				cached := cloneGitStats(entry.stats)
				cached.DirtyCount = 0
				return cached, trimmedPorcelain
			}
			if dirtyCount > 0 && time.Since(entry.cachedAt) < dirtyCacheTTL {
				cached := cloneGitStats(entry.stats)
				cached.DirtyCount = dirtyCount
				return cached, trimmedPorcelain
			}
		}
	}

	// Run independent git metadata queries concurrently
	var (
		wg            sync.WaitGroup
		branch        string
		commitCount   int
		lastCommitAt  string
		lastCommitMsg string
		lsOut         []byte
	)

	wg.Add(4)
	go func() {
		defer wg.Done()
		if bOut, err := runGit(ctx, projectDir, "rev-parse", "--abbrev-ref", "HEAD"); err == nil {
			b := strings.TrimSpace(bOut)
			if b == "HEAD" {
				if sha, shaErr := runGit(ctx, projectDir, "rev-parse", "--short", "HEAD"); shaErr == nil {
					b = strings.TrimSpace(sha)
				}
			}
			branch = b
		}
	}()
	go func() {
		defer wg.Done()
		if countStr, err := runGit(ctx, projectDir, "rev-list", "--count", "HEAD"); err == nil {
			if n, parseErr := strconv.Atoi(strings.TrimSpace(countStr)); parseErr == nil {
				commitCount = n
			}
		}
	}()
	go func() {
		defer wg.Done()
		if logLine, err := runGit(ctx, projectDir, "log", "-1", "--format=%cI%x1f%s"); err == nil {
			parts := strings.SplitN(strings.TrimSpace(logLine), "\x1f", 2)
			if len(parts) >= 1 {
				lastCommitAt = parts[0]
			}
			if len(parts) == 2 {
				lastCommitMsg = parts[1]
			}
		}
	}()
	go func() {
		defer wg.Done()
		if out, err := runGitRaw(ctx, projectDir, "ls-files", "-z"); err == nil && len(out) > 0 {
			lsOut = out
		}
	}()
	wg.Wait()

	stats.Branch = branch
	stats.CommitCount = commitCount
	stats.LastCommitAt = lastCommitAt
	stats.LastCommitMsg = lastCommitMsg

	if len(lsOut) > 0 {
		entries := bytes.Split(lsOut, []byte{0})
		stats.TrackedFiles, stats.TotalBytes, stats.TotalLines, stats.Languages = computeFileMakeup(projectDir, entries)
	}

	if hasKey {
		statsCacheMu.Lock()
		statsCache[projectDir] = gitStatsCacheEntry{
			key:      cacheKey,
			cachedAt: time.Now(),
			dirty:    dirtyCount > 0,
			stats:    cloneGitStats(stats),
		}
		statsCacheMu.Unlock()
	}

	return stats, trimmedPorcelain
}

func runGit(ctx context.Context, dir string, args ...string) (string, error) {
	raw, err := runGitRaw(ctx, dir, args...)
	return string(raw), err
}

func runGitRaw(ctx context.Context, dir string, args ...string) ([]byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	cmdCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	cmd := exec.CommandContext(cmdCtx, "git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")

	out := &limitedBuffer{limit: maxGitOutputBytes}
	cmd.Stdout = out
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	if out.truncated {
		return out.buf.Bytes(), errors.New("git output truncated at size limit")
	}
	return out.buf.Bytes(), nil
}

// sanitizeRemoteURL strips embedded userinfo credentials from standard URL-form Git remotes.
func sanitizeRemoteURL(raw string) string {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return ""
	}
	if strings.Contains(cleaned, "://") {
		if u, err := url.Parse(cleaned); err == nil && u.Host != "" {
			u.User = nil
			return u.String()
		}
	}
	return cleaned
}
