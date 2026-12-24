package main

import (
	"yamldom/internal/compiler"
	"yamldom/internal/importer"
)

func runImport(htmlPath, outDir string) (*compiler.Result, error) {
	res, err := importer.Import(htmlPath, outDir)
	return (*compiler.Result)(res), err
}
