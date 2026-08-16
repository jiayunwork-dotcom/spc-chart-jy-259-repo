// Command spc-chart runs a basic individuals control chart (I-chart) over a
// series of process measurements read from a file: it reports the center line
// (mean), the population standard deviation, the sigma control limits, and
// flags any out-of-control points.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"spc-chart/internal/spc"
)

func main() {
	in := flag.String("in", "", "measurements file: one number per line (or a single CSV column) (required)")
	sigma := flag.Float64("sigma", 3, "control-limit width in standard deviations")
	out := flag.String("out", "", "output file; empty writes to stdout")
	flag.Parse()

	if *in == "" {
		fatal("missing required -in (measurements file)")
	}
	f, err := os.Open(*in)
	if err != nil {
		fatal("open %q: %v", *in, err)
	}
	defer f.Close()

	vals, err := spc.ParseValues(f)
	if err != nil {
		fatal("parse %q: %v", *in, err)
	}
	res, err := spc.Analyze(vals, *sigma)
	if err != nil {
		fatal("%v", err)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Individuals control chart (%d points, %.0f-sigma limits)\n",
		len(res.Points), res.Sigma)
	fmt.Fprintf(&b, "  center line (mean): %.4f\n", res.Mean)
	fmt.Fprintf(&b, "  std dev (pop)     : %.4f\n", res.StdDev)
	fmt.Fprintf(&b, "  UCL                : %.4f\n", res.UCL)
	fmt.Fprintf(&b, "  LCL                : %.4f\n", res.LCL)
	fmt.Fprintf(&b, "  out-of-control     : %d\n", res.Outlier)
	if res.Outlier > 0 {
		fmt.Fprintf(&b, "\nFlagged points (index:value):\n")
		for _, p := range res.Points {
			if p.Outlier {
				fmt.Fprintf(&b, "  [%d] %.4f\n", p.Index, p.Value)
			}
		}
	}

	if *out == "" {
		fmt.Print(b.String())
	} else if err := os.WriteFile(*out, []byte(b.String()), 0o644); err != nil {
		fatal("write %q: %v", *out, err)
	}
}

func fatal(format string, a ...interface{}) {
	fmt.Fprintf(os.Stderr, "spc-chart: "+format+"\n", a...)
	os.Exit(1)
}
