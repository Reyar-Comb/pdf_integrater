package main

import (
	"fmt"
	"os"

	"github.com/pdfcpu/pdfcpu/pkg/api"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: Pint <output.pdf> <input1.pdf> <input2.pdf> ...")
		return
	}

	outputFile := os.Args[1]
	inputFiles := os.Args[2:]

	fmt.Printf("Merging %d PDFs into %s\n", len(inputFiles), outputFile)
	err := MergePDFs(outputFile, inputFiles)
	if err != nil {
		fmt.Printf("Error merging PDFs: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("PDFs merged successfully!")
}

func MergePDFs(outputFile string, inputFiles []string) error {
	// 使用pdfcpu合并PDF文件
	err := api.MergeCreateFile(inputFiles, outputFile, nil)
	if err != nil {
		return fmt.Errorf("failed to merge PDFs: %v", err)
	}
	return nil
}
