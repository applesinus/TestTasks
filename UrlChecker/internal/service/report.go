package service

import (
	"UrlChecker/internal/model"
	"bytes"
	"fmt"
	"log"

	"github.com/jung-kurt/gofpdf"
)

func GeneratePDF(results []model.UrlAvaliabilityChunk) []byte {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	pdf.SetFont("Arial", "B", 20)
	pdf.Cell(40, 10, "Web site availability statuses")
	pdf.Ln(12)

	for _, chunk := range results {
		if len(chunk.Urls) != 0 {
			pdf.SetFont("Arial", "", 16)
			pdf.Cell(0, 10, fmt.Sprintf("Chunk #%d of %d urls", chunk.Id, len(chunk.Urls)))
			pdf.Ln(8)

			pdf.SetFont("Arial", "", 8)
			pdf.Cell(0, 10, fmt.Sprintf("Checked at %s", chunk.TimeStamp.Format("2006-01-02 15:04:05")))
			pdf.Ln(8)

			pdf.SetFont("Arial", "", 12)
			for url, status := range chunk.Urls {
				text := fmt.Sprintf("%s: %s", url, status)

				pdf.Cell(0, 10, text)
				pdf.Ln(8)
			}
		} else {
			pdf.SetFont("Arial", "", 16)
			pdf.Cell(0, 10, fmt.Sprintf("Chunk #%d not found or empty", chunk.Id))
			pdf.Ln(8)
		}

	}

	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		log.Printf("PDF generation error: %v", err)
		return nil
	}

	return buf.Bytes()
}
