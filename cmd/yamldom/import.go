package main

import (
	"github.com/rufreakde/yaml-dom/internal/compiler"
	"github.com/rufreakde/yaml-dom/internal/importer"
)

func runImport(htmlPath, outDir string) (*compiler.Result, error) {
	res, err := importer.Import(htmlPath, outDir)
	if res == nil {
		return nil, err
	}
	return &compiler.Result{Written: res.Written, Warnings: res.Warnings}, err
}
