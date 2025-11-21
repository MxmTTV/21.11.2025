package pdf_generator

import (
	"bytes"
	"github.com/jung-kurt/gofpdf"
	localstorage "reportService/local-storage"
)

func GenerateReport(tasks []*localstorage.Task) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	pdf.SetFont("Arial", "B", 12)
	pdf.Cell(100, 8, "URL")
	pdf.Cell(40, 8, "Status")
	pdf.Ln(10)

	pdf.SetFont("Arial", "", 10)
	for _, task := range tasks {
		for _, url := range task.URL {
			status := task.Status[url]
			if status == "" {
				status = "pending"
			}
			displayURL := url
			if len(url) > 60 {
				displayURL = url[:57] + "..."
			}

			pdf.Cell(100, 6, displayURL)
			pdf.Cell(40, 6, status)
			pdf.Ln(7)
		}
		pdf.Ln(3)
	}

	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
