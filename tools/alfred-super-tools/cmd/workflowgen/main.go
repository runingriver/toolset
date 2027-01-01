package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/runingriver/toolset/tools/alfred-super-tools/internal/catalog"
	"github.com/runingriver/toolset/tools/alfred-super-tools/internal/workflow"
)

func main() {
	outputPath := flag.String("output", "", "info.plist 输出路径；为空时写到标准输出")
	flag.Parse()

	if *outputPath == "" {
		if err := workflow.Generate(os.Stdout, catalog.New()); err != nil {
			fail(err)
		}
		return
	}
	if err := os.MkdirAll(filepath.Dir(*outputPath), 0o755); err != nil {
		fail(err)
	}
	file, err := os.Create(*outputPath)
	if err != nil {
		fail(err)
	}
	if err := workflow.Generate(file, catalog.New()); err != nil {
		_ = file.Close()
		fail(err)
	}
	if err := file.Close(); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
