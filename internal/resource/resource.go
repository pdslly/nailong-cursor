package resource

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// AssetMeta describes an embedded cursor resource file.
type AssetMeta struct {
	FileName string `json:"fileName"`
	Size     int64  `json:"size"`
	SHA256   string `json:"sha256"`
}

// TargetInspection summarizes the state of cursor files in the target directory.
type TargetInspection struct {
	AllReady      bool     `json:"allReady"`
	MissingFiles  []string `json:"missingFiles"`
	ConflictFiles []string `json:"conflictFiles"`
	ValidFiles    []string `json:"validFiles"`
}

// ExtractResult describes the outcome of extracting cursor resources.
type ExtractResult struct {
	ExtractedFiles []string `json:"extractedFiles"`
	SkippedFiles   []string `json:"skippedFiles"`
	ConflictFiles  []string `json:"conflictFiles"`
}

// CleanupResult describes the outcome of removing managed cursor resources.
type CleanupResult struct {
	RemovedFiles   []string `json:"removedFiles"`
	PreservedFiles []string `json:"preservedFiles"`
}

// Manager handles embedded cursor resource validation, extraction, and cleanup.
type Manager struct {
	fs        fs.FS
	subDir    string
	fileNames []string
	metas     map[string]AssetMeta
}

// NewManager creates a resource Manager for the given embedded FS and expected filenames.
func NewManager(embedded fs.FS, subDir string, expectedFiles []string) (*Manager, error) {
	m := &Manager{
		fs:        embedded,
		subDir:    subDir,
		fileNames: append([]string(nil), expectedFiles...),
		metas:     make(map[string]AssetMeta, len(expectedFiles)),
	}
	if err := m.loadAndValidateEmbedded(); err != nil {
		return nil, err
	}
	return m, nil
}

func (m *Manager) loadAndValidateEmbedded() error {
	for _, name := range m.fileNames {
		if err := validateFileName(name); err != nil {
			return err
		}
		embedPath := m.subDir + "/" + name
		data, err := fs.ReadFile(m.fs, embedPath)
		if err != nil {
			return fmt.Errorf("missing embedded resource %q: %w", embedPath, err)
		}
		if len(data) == 0 {
			return fmt.Errorf("embedded resource %q is empty", embedPath)
		}
		sum := sha256.Sum256(data)
		m.metas[name] = AssetMeta{
			FileName: name,
			Size:     int64(len(data)),
			SHA256:   hex.EncodeToString(sum[:]),
		}
	}
	return nil
}

// ValidateEmbedded returns an error if any expected embedded resource is missing or invalid.
func (m *Manager) ValidateEmbedded() error {
	for _, name := range m.fileNames {
		meta, ok := m.metas[name]
		if !ok || meta.Size <= 0 || meta.SHA256 == "" {
			return fmt.Errorf("invalid embedded metadata for %q", name)
		}
	}
	return nil
}

// ExpectedCount returns the number of managed cursor files.
func (m *Manager) ExpectedCount() int {
	return len(m.fileNames)
}

// InspectTarget checks the target directory for missing or user-modified cursor files.
func (m *Manager) InspectTarget(targetDir string) (TargetInspection, error) {
	res := TargetInspection{
		MissingFiles:  []string{},
		ConflictFiles: []string{},
		ValidFiles:    []string{},
	}

	cleanTarget, err := filepath.Abs(filepath.Clean(targetDir))
	if err != nil {
		return res, fmt.Errorf("invalid target dir: %w", err)
	}

	for _, name := range m.fileNames {
		dst, err := safeTargetPath(cleanTarget, name)
		if err != nil {
			return res, err
		}
		meta := m.metas[name]
		matches, exists, err := fileMatchesMeta(dst, meta)
		if err != nil {
			return res, err
		}
		if !exists {
			res.MissingFiles = append(res.MissingFiles, name)
			continue
		}
		if !matches {
			res.ConflictFiles = append(res.ConflictFiles, name)
			continue
		}
		res.ValidFiles = append(res.ValidFiles, name)
	}

	res.AllReady = len(res.MissingFiles) == 0 && len(res.ConflictFiles) == 0
	return res, nil
}

// Extract writes embedded cursor resources into targetDir.
// Existing files with different SHA256 hashes are preserved unless overwriteConflicts is true.
// Any newly created files are cleaned up if an error occurs mid-extraction.
func (m *Manager) Extract(targetDir string, overwriteConflicts bool) (*ExtractResult, error) {
	if err := m.ValidateEmbedded(); err != nil {
		return nil, err
	}

	cleanTarget, err := filepath.Abs(filepath.Clean(targetDir))
	if err != nil {
		return nil, fmt.Errorf("invalid target directory: %w", err)
	}
	if err := os.MkdirAll(cleanTarget, 0o755); err != nil {
		return nil, fmt.Errorf("create cursor directory %q: %w", cleanTarget, err)
	}

	result := &ExtractResult{
		ExtractedFiles: []string{},
		SkippedFiles:   []string{},
		ConflictFiles:  []string{},
	}

	var createdThisRun []string
	cleanupOnFailure := func() {
		for _, p := range createdThisRun {
			_ = os.Remove(p)
		}
	}

	for _, name := range m.fileNames {
		dst, err := safeTargetPath(cleanTarget, name)
		if err != nil {
			cleanupOnFailure()
			return nil, err
		}
		meta := m.metas[name]
		matches, exists, err := fileMatchesMeta(dst, meta)
		if err != nil {
			cleanupOnFailure()
			return nil, err
		}

		if exists && matches {
			result.SkippedFiles = append(result.SkippedFiles, name)
			continue
		}
		if exists && !matches && !overwriteConflicts {
			// Never silently overwrite a user-modified file.
			result.ConflictFiles = append(result.ConflictFiles, name)
			result.SkippedFiles = append(result.SkippedFiles, name)
			continue
		}

		data, err := fs.ReadFile(m.fs, m.subDir+"/"+name)
		if err != nil {
			cleanupOnFailure()
			return nil, fmt.Errorf("read embedded %q: %w", name, err)
		}

		if err := writeFileVerified(dst, data, meta); err != nil {
			if !exists {
				createdThisRun = append(createdThisRun, dst)
			}
			cleanupOnFailure()
			return nil, fmt.Errorf("write %q: %w", dst, err)
		}

		if !exists {
			createdThisRun = append(createdThisRun, dst)
		}
		result.ExtractedFiles = append(result.ExtractedFiles, name)
	}

	return result, nil
}

// RemoveManagedFiles removes only the managed cursor files from targetDir,
// preserving any user-created files and cleaning up empty managed directories.
func (m *Manager) RemoveManagedFiles(targetDir string) (*CleanupResult, error) {
	result := &CleanupResult{
		RemovedFiles:   []string{},
		PreservedFiles: []string{},
	}

	cleanTarget, err := filepath.Abs(filepath.Clean(targetDir))
	if err != nil {
		return result, fmt.Errorf("invalid target dir: %w", err)
	}

	entries, err := os.ReadDir(cleanTarget)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return result, nil
		}
		return result, fmt.Errorf("read target dir %q: %w", cleanTarget, err)
	}

	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() {
			result.PreservedFiles = append(result.PreservedFiles, name)
			continue
		}
		if _, managed := m.metas[name]; !managed {
			result.PreservedFiles = append(result.PreservedFiles, name)
			continue
		}
		dst, err := safeTargetPath(cleanTarget, name)
		if err != nil {
			return result, err
		}
		if err := os.Remove(dst); err != nil && !errors.Is(err, os.ErrNotExist) {
			return result, fmt.Errorf("remove %q: %w", dst, err)
		}
		result.RemovedFiles = append(result.RemovedFiles, name)
	}

	// Remove targetDir only if it is now completely empty.
	remaining, err := os.ReadDir(cleanTarget)
	if err == nil && len(remaining) == 0 {
		_ = os.Remove(cleanTarget)
	}
	return result, nil
}

func validateFileName(name string) error {
	if name == "" || name == "." || name == ".." {
		return fmt.Errorf("invalid resource filename %q", name)
	}
	if strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("resource filename %q must not contain path separators", name)
	}
	return nil
}

func safeTargetPath(cleanTarget, fileName string) (string, error) {
	if err := validateFileName(fileName); err != nil {
		return "", err
	}
	dst := filepath.Clean(filepath.Join(cleanTarget, fileName))
	rel, err := filepath.Rel(cleanTarget, dst)
	if err != nil {
		return "", fmt.Errorf("resolve relative path for %q: %w", fileName, err)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("path traversal detected for %q", fileName)
	}
	return dst, nil
}

func fileMatchesMeta(path string, meta AssetMeta) (matches bool, exists bool, err error) {
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, false, nil
		}
		return false, false, fmt.Errorf("stat %q: %w", path, err)
	}
	if info.IsDir() {
		return false, true, nil
	}
	if info.Size() != meta.Size {
		return false, true, nil
	}
	sum, err := hashFileSHA256(path)
	if err != nil {
		return false, true, err
	}
	return sum == meta.SHA256, true, nil
}

func hashFileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open %q: %w", path, err)
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", fmt.Errorf("hash %q: %w", path, err)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func writeFileVerified(dst string, data []byte, meta AssetMeta) error {
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		return err
	}
	matches, exists, err := fileMatchesMeta(dst, meta)
	if err != nil {
		return err
	}
	if !exists || !matches {
		return fmt.Errorf("post-write SHA256 verification failed for %q", dst)
	}
	return nil
}
