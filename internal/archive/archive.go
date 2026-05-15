package archive

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/cldsty/log-parser/internal/domain"
	"github.com/cldsty/log-parser/internal/parser"
)

const (
	// RequiredDBCSVInArchive is the expected db_csv path inside the archive.
	RequiredDBCSVInArchive = "log/ibdiagnet2.db_csv"

	// RequiredSharpInfoInArchive is the expected sharp_an_info path inside the archive.
	RequiredSharpInfoInArchive = "log/ibdiagnet2.sharp_an_info"
)

// Extractor validates and extracts diagnostic log archives.
type Extractor struct {
	DataDir  string
	TempRoot string
}

// ExtractedFiles contains temporary paths for files extracted from an archive.
type ExtractedFiles struct {
	Dir           string
	DBCSVPath     string
	SharpInfoPath string
}

// Cleanup removes the temporary extraction directory.
func (f ExtractedFiles) Cleanup() error {
	if f.Dir == "" {
		return nil
	}

	return os.RemoveAll(f.Dir)
}

// NewExtractor creates an archive extractor for the given data directory.
func NewExtractor(dataDir string) Extractor {
	return Extractor{DataDir: dataDir}
}

// ParseArchive extracts and parses the required files from a zip archive.
func (e Extractor) ParseArchive(archivePath string) (domain.ParsedLog, error) {
	extracted, err := e.Extract(archivePath)
	if err != nil {
		return domain.ParsedLog{}, err
	}
	defer func() {
		_ = extracted.Cleanup()
	}()

	parsed, err := parser.ParseDBCSVFile(extracted.DBCSVPath)
	if err != nil {
		return domain.ParsedLog{}, err
	}

	sharpInfos, err := parser.ParseSharpInfoFile(extracted.SharpInfoPath)
	if err != nil {
		return domain.ParsedLog{}, err
	}
	parsed.SharpInfos = sharpInfos

	return parsed, nil
}

// Extract validates a zip archive and copies required files to a temporary directory.
func (e Extractor) Extract(archivePath string) (ExtractedFiles, error) {
	zipPath, err := e.resolveArchivePath(archivePath)
	if err != nil {
		return ExtractedFiles{}, err
	}

	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return ExtractedFiles{}, fmt.Errorf("%w: open zip archive: %w", ErrInvalidArchive, err)
	}
	defer reader.Close()

	entries := indexZipEntries(reader.File)
	dbCSV, ok := entries[RequiredDBCSVInArchive]
	if !ok {
		return ExtractedFiles{}, &RequiredFileMissingError{Path: RequiredDBCSVInArchive}
	}

	sharpInfo, ok := entries[RequiredSharpInfoInArchive]
	if !ok {
		return ExtractedFiles{}, &RequiredFileMissingError{Path: RequiredSharpInfoInArchive}
	}

	tempDir, err := os.MkdirTemp(e.tempRoot(), "log-parser-*")
	if err != nil {
		return ExtractedFiles{}, fmt.Errorf("create temp directory: %w", err)
	}

	extracted := ExtractedFiles{
		Dir:           tempDir,
		DBCSVPath:     filepath.Join(tempDir, filepath.Base(RequiredDBCSVInArchive)),
		SharpInfoPath: filepath.Join(tempDir, filepath.Base(RequiredSharpInfoInArchive)),
	}

	if err := extractZipFile(dbCSV, extracted.DBCSVPath, tempDir); err != nil {
		extracted.Cleanup()
		return ExtractedFiles{}, err
	}
	if err := extractZipFile(sharpInfo, extracted.SharpInfoPath, tempDir); err != nil {
		extracted.Cleanup()
		return ExtractedFiles{}, err
	}

	return extracted, nil
}

func (e Extractor) resolveArchivePath(archivePath string) (string, error) {
	if strings.TrimSpace(archivePath) == "" {
		return "", fmt.Errorf("%w: archive path is empty", ErrInvalidArchivePath)
	}
	if strings.TrimSpace(e.DataDir) == "" {
		return "", fmt.Errorf("%w: data directory is empty", ErrInvalidArchivePath)
	}
	if !strings.EqualFold(filepath.Ext(archivePath), ".zip") {
		return "", fmt.Errorf("%w: archive path must point to .zip file", ErrInvalidArchivePath)
	}

	dataDir, err := filepath.Abs(e.DataDir)
	if err != nil {
		return "", fmt.Errorf("resolve data directory: %w", err)
	}

	absArchivePath, err := filepath.Abs(archivePath)
	if err != nil {
		return "", fmt.Errorf("resolve archive path: %w", err)
	}

	if !isInsideDir(dataDir, absArchivePath) {
		return "", fmt.Errorf("%w: archive path must be inside data directory", ErrArchiveOutsideDataDir)
	}

	info, err := os.Stat(absArchivePath)
	if err != nil {
		return "", fmt.Errorf("stat archive file: %w", err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("%w: archive path points to directory, expected file", ErrInvalidArchivePath)
	}

	return absArchivePath, nil
}

func (e Extractor) tempRoot() string {
	if strings.TrimSpace(e.TempRoot) == "" {
		return os.TempDir()
	}

	return e.TempRoot
}

func indexZipEntries(files []*zip.File) map[string]*zip.File {
	entries := make(map[string]*zip.File, len(files))
	for _, file := range files {
		if file.FileInfo().IsDir() {
			continue
		}

		entries[normalizeZipPath(file.Name)] = file
	}

	return entries
}

func normalizeZipPath(path string) string {
	path = strings.ReplaceAll(path, "\\", "/")
	path = strings.TrimPrefix(path, "./")

	return path
}

func extractZipFile(file *zip.File, destination, allowedDir string) error {
	if !isInsideDir(allowedDir, destination) {
		return fmt.Errorf("destination path escapes temp directory")
	}

	source, err := file.Open()
	if err != nil {
		return fmt.Errorf("open file %s in zip: %w", file.Name, err)
	}
	defer source.Close()

	target, err := os.Create(destination)
	if err != nil {
		return fmt.Errorf("create extracted file: %w", err)
	}
	defer target.Close()

	if _, err := io.Copy(target, source); err != nil {
		return fmt.Errorf("copy extracted file: %w", err)
	}

	return nil
}

func isInsideDir(baseDir, path string) bool {
	baseDir = filepath.Clean(baseDir)
	path = filepath.Clean(path)

	relative, err := filepath.Rel(baseDir, path)
	if err != nil {
		return false
	}

	return relative == "." || (relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)))
}
