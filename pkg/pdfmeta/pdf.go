package pdfmeta

import (
	"context"
	"io"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/validate"
)

// Result holds PDF document metadata.
type Result struct {
	PageCount int
	Author    string
}

// Extract reads PDF metadata from the reader.
// Returns nil if the input is not a valid PDF or metadata extraction fails.
func Extract(r io.ReadSeeker) *Result {
	ctx := context.Background()
	pdfCtx, err := api.ReadContext(ctx, r, model.NewDefaultConfiguration())
	if err != nil {
		return nil
	}

	if err := validate.XRefTable(ctx, pdfCtx); err != nil {
		return nil
	}

	return &Result{
		PageCount: pdfCtx.PageCount,
		Author:    pdfCtx.Author,
	}
}
