package render

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
)

// ExtractPageText reads the PDF text layer in content order using PyMuPDF.
func (c Config) ExtractPageText(ctx context.Context, path string) ([]string, error) {
	cmd := exec.CommandContext(ctx, c.PythonCmd, "-c", extractTextScript, path)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("PyMuPDF text extraction: %w", err)
	}
	var pages []string
	if err := json.Unmarshal(output, &pages); err != nil {
		return nil, fmt.Errorf("decode extracted PDF text: %w", err)
	}
	return pages, nil
}

const extractTextScript = `import contextlib, json, sys
import pymupdf

with contextlib.redirect_stdout(sys.stderr), pymupdf.open(sys.argv[1]) as doc:
    pages = [page.get_text("text") for page in doc]
print(json.dumps(pages))
`
