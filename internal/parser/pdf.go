package parser

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"
)

// ExtractTextFromPDF mengekstrak teks mentah dari binary PDF menggunakan `pdftotext`
// (poppler-utils) secara lokal tanpa menulis file sementara ke disk.
func ExtractTextFromPDF(ctx context.Context, pdfBytes []byte) (string, error) {
	if len(pdfBytes) == 0 {
		return "", errors.New("berkas PDF kosong")
	}
	c, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	cmd := exec.CommandContext(c, "pdftotext", "-layout", "-", "-")
	cmd.Stdin = bytes.NewReader(pdfBytes)
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("pdftotext gagal: %w (%s)", err, errBuf.String())
	}
	return out.String(), nil
}
