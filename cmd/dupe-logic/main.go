package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/raihan748/dupe-logic/pkg/clone"
	"github.com/raihan748/dupe-logic/pkg/report"
)

const version = "1.0.0"

func main() {
	var (
		pathFlag        = flag.String("path", ".", "Target directory or Go file to scan")
		minLinesFlag    = flag.Int("min-lines", 4, "Minimum lines of code for candidate AST blocks")
		minNodesFlag    = flag.Int("min-nodes", 15, "Minimum AST node count for candidate blocks")
		thresholdFlag   = flag.Float64("threshold", 0.85, "Similarity threshold for Type-3 clone detection [0.0 - 1.0]")
		formatFlag      = flag.String("format", "text", "Output format (text, json)")
		failOnCloneFlag = flag.Bool("fail-on-clone", false, "Exit with code 1 if duplicate code clones are found")
		ignoreTestsFlag = flag.Bool("ignore-tests", false, "Exclude *_test.go files from duplicate scan")
		blocksFlag      = flag.Bool("blocks", false, "Analyze nested control statement blocks (if/for/range)")
		verboseFlag     = flag.Bool("verbose", false, "Show detailed source snippet previews and logs")
		versionFlag     = flag.Bool("version", false, "Display dupe-logic version")
	)

	flag.Parse()

	if *versionFlag {
		fmt.Printf("dupe-logic v%s (Go AST Structural Clone & Redundant Logic Detector)\n", version)
		os.Exit(0)
	}

	if *thresholdFlag < 0.0 || *thresholdFlag > 1.0 {
		fmt.Fprintf(os.Stderr, "Error: --threshold must be between 0.0 and 1.0 (got %f)\n", *thresholdFlag)
		os.Exit(2)
	}

	format := strings.ToLower(strings.TrimSpace(*formatFlag))
	if format != "text" && format != "json" {
		fmt.Fprintf(os.Stderr, "Error: unsupported --format %q (supported: text, json)\n", *formatFlag)
		os.Exit(2)
	}

	opts := clone.DetectionOptions{
		Path:         *pathFlag,
		MinLines:     *minLinesFlag,
		MinNodes:     *minNodesFlag,
		Threshold:    *thresholdFlag,
		IgnoreTests:  *ignoreTestsFlag,
		DetectBlocks: *blocksFlag,
	}

	startTime := time.Now()

	blocks, _, err := clone.ParseDirectory(opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error scanning target: %v\n", err)
		os.Exit(1)
	}

	// Calculate unique files scanned
	fileSet := make(map[string]struct{})
	for _, b := range blocks {
		fileSet[b.FilePath] = struct{}{}
	}

	detector := clone.NewDetector(opts)
	pairs, err := detector.Detect(blocks)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error during clone detection: %v\n", err)
		os.Exit(1)
	}

	var type1Count, type2Count, type3Count int
	for _, p := range pairs {
		switch p.Type {
		case clone.Type1:
			type1Count++
		case clone.Type2:
			type2Count++
		case clone.Type3:
			type3Count++
		}
	}

	groups := clone.GroupPairs(pairs)
	elapsed := time.Since(startTime).Milliseconds()

	summary := &report.ReportSummary{
		TargetDirectory: *pathFlag,
		FilesScanned:    len(fileSet),
		BlocksAnalyzed:  len(blocks),
		ClonePairsFound: len(pairs),
		Type1Count:      type1Count,
		Type2Count:      type2Count,
		Type3Count:      type3Count,
		DurationMs:      elapsed,
		Pairs:           pairs,
		Groups:          groups,
	}

	var rep report.Reporter
	if format == "json" {
		rep = report.NewJSONReporter(true)
	} else {
		rep = report.NewTextReporter(*verboseFlag)
	}

	if err := rep.Render(os.Stdout, summary); err != nil {
		fmt.Fprintf(os.Stderr, "Error rendering report: %v\n", err)
		os.Exit(1)
	}

	if *failOnCloneFlag && len(pairs) > 0 {
		os.Exit(1)
	}
}
