package exporter

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// RenderRmdoc converts a complete reMarkable archive using the rmdocs CLI.
func RenderRmdoc(input io.Reader) (io.ReadCloser, error) {
	command, err := exec.LookPath("rmdocs")
	if err != nil {
		return nil, err
	}
	workDir, err := os.MkdirTemp("", "rmfakecloud-rmdocs-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(workDir)

	inputPath := filepath.Join(workDir, "document.rmdoc")
	f, err := os.Create(inputPath)
	if err != nil {
		return nil, err
	}
	if _, err = io.Copy(f, input); err != nil {
		f.Close()
		return nil, err
	}
	if err = f.Close(); err != nil {
		return nil, err
	}
	outDir := filepath.Join(workDir, "out")
	if err := os.Mkdir(outDir, 0700); err != nil {
		return nil, err
	}
	cmd := exec.Command(command, inputPath, outDir)
	combined, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("rmdocs: %w: %s", err, strings.TrimSpace(string(combined)))
	}
	var pdfs []string
	err = filepath.WalkDir(outDir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !entry.IsDir() && strings.EqualFold(filepath.Ext(path), ".pdf") {
			pdfs = append(pdfs, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(pdfs) != 1 {
		return nil, fmt.Errorf("rmdocs produced %d PDF files", len(pdfs))
	}
	pdf, err := os.ReadFile(pdfs[0])
	if err != nil {
		return nil, err
	}
	if len(pdf) < 5 || !bytes.Equal(pdf[:5], []byte("%PDF-")) {
		return nil, fmt.Errorf("rmdocs produced an empty or invalid PDF")
	}
	return io.NopCloser(bytes.NewReader(pdf)), nil
}
