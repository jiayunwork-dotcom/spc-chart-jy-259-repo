package spc

import (
	"strings"
	"testing"
)

func TestAnalyzeBasic(t *testing.T) {
	// mean=10, population stddev = sqrt(((9-10)^2+(10-10)^2+(11-10)^2)/3)=sqrt(2/3)
	vals := []float64{9, 10, 11}
	res, err := Analyze(vals, 3)
	if err != nil {
		t.Fatal(err)
	}
	if res.Mean != 10 {
		t.Fatalf("mean = %v, want 10", res.Mean)
	}
	if !approx(res.StdDev, 0.8165, 1e-3) {
		t.Fatalf("stddev = %v, want ~0.8165", res.StdDev)
	}
	if !approx(res.UCL, 12.4495, 1e-3) || !approx(res.LCL, 7.5505, 1e-3) {
		t.Fatalf("UCL/LCL = %v/%v, want ~12.4495/7.5505", res.UCL, res.LCL)
	}
	if res.Outlier != 0 {
		t.Fatalf("expected 0 outliers, got %d", res.Outlier)
	}
}

func TestAnalyzeOutlier(t *testing.T) {
	// A tight cluster of 20 in-control points plus one extreme outlier.
	vals := make([]float64, 0, 21)
	for i := 0; i < 20; i++ {
		vals = append(vals, 10)
	}
	vals = append(vals, 100)
	res, err := Analyze(vals, 3)
	if err != nil {
		t.Fatal(err)
	}
	if res.Outlier != 1 {
		t.Fatalf("expected 1 outlier, got %d", res.Outlier)
	}
	if !res.Points[len(res.Points)-1].Outlier {
		t.Fatal("last point should be flagged outlier")
	}
}

func approx(a, b, eps float64) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d <= eps
}

func TestAnalyzeEmpty(t *testing.T) {
	if _, err := Analyze(nil, 3); err == nil {
		t.Fatal("expected error for empty input")
	}
}

func TestParseValues(t *testing.T) {
	in := "1.0\n2.0\n3.0\n"
	vals, err := ParseValues(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if len(vals) != 3 {
		t.Fatalf("parsed %d values, want 3", len(vals))
	}
	// mixed separators
	vals, _ = ParseValues(strings.NewReader("1, 2\n3\t4"))
	if len(vals) != 4 {
		t.Fatalf("mixed parse got %d, want 4", len(vals))
	}
}

func TestAnalyzeLowerOutlier(t *testing.T) {
	vals := make([]float64, 0, 21)
	for i := 0; i < 20; i++ {
		vals = append(vals, 10)
	}
	vals = append(vals, -80)
	res, err := Analyze(vals, 3)
	if err != nil {
		t.Fatal(err)
	}
	if res.Outlier != 1 {
		t.Fatalf("expected 1 outlier, got %d", res.Outlier)
	}
	if !res.Points[len(res.Points)-1].Outlier {
		t.Fatal("last point should be flagged outlier")
	}
}

func TestAnalyzeZeroSigma(t *testing.T) {
	if _, err := Analyze([]float64{1, 2, 3}, 0); err == nil {
		t.Fatal("expected error for sigma=0")
	}
}

func TestParseValuesRejectsGarbage(t *testing.T) {
	_, err := ParseValues(strings.NewReader("1.0\nnot-a-number\n2.0\n"))
	if err == nil {
		t.Fatal("expected error for non-numeric token")
	}
}

func TestAnalyzeOnLimitNotOutlier(t *testing.T) {
	res, err := Analyze([]float64{5, 5, 5, 5}, 3)
	if err != nil {
		t.Fatal(err)
	}
	if res.Outlier != 0 {
		t.Fatalf("points on the control line should not be outliers, got %d", res.Outlier)
	}
	for i, p := range res.Points {
		if p.Outlier {
			t.Fatalf("point %d on the limit flagged as outlier", i)
		}
	}
}

func TestAnalyzePointsIndependent(t *testing.T) {
	r1, err := Analyze([]float64{10, 10, 10, 100}, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(r1.Points) != 4 {
		t.Fatalf("first result Points = %d, want 4", len(r1.Points))
	}
	firstLast := r1.Points[3].Value
	first0 := r1.Points[0].Value

	r2, err := Analyze([]float64{1, 2, 3}, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(r2.Points) != 3 {
		t.Fatalf("second result Points = %d, want 3", len(r2.Points))
	}
	if len(r1.Points) != 4 {
		t.Fatalf("first result Points length changed to %d after second Analyze", len(r1.Points))
	}
	if r1.Points[0].Value != first0 || r1.Points[3].Value != firstLast {
		t.Fatalf("first result Points mutated by second Analyze: %+v", r1.Points)
	}
}
