package unit

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"paper-rag-backend/internal/render"
)

func TestExtractPageText_ContentOrder(t *testing.T) {
	if err := exec.Command("python", "-c", "import pymupdf").Run(); err != nil {
		t.Skipf("PyMuPDF unavailable: %v", err)
	}
	data := buildTestPDFWithStreams(`BT /F1 12 Tf 72 680 Td (Written first) Tj ET`,
		`BT /F1 12 Tf 72 720 Td (Written second) Tj ET`)
	path := filepath.Join(t.TempDir(), "text fixture.pdf")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := render.Config{PythonCmd: "python"}
	pages, err := cfg.ExtractPageText(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 1 || strings.TrimSpace(pages[0]) != "Written first\nWritten second" {
		t.Fatalf("unexpected extracted pages: %q", pages)
	}
}
