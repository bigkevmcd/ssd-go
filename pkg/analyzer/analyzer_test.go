package analyzer_test

import (
	"testing"

	"github.com/bigkevmcd/ssd/pkg/analyzer"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestSSDAnalyzer(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), analyzer.Analyzer, "violations")
}
