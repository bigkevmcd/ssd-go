package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/bigkevmcd/ssd/pkg/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
