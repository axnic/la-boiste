package memory

import "testing"

func TestSummarize(t *testing.T) {
	mn, md, p95, mx := summarize([]float64{4, 1, 3, 2})
	if mn != 1 || md != 2.5 || p95 != 4 || mx != 4 {
		t.Fatalf("got %v %v %v %v", mn, md, p95, mx)
	}
}

func TestParseCPUTime(t *testing.T) {
	if got := parseCPUTime("1:02:03.50"); got != 3723.5 {
		t.Fatalf("got %v", got)
	}
	if got := parseCPUTime("0:01.25"); got != 1.25 {
		t.Fatalf("got %v", got)
	}
}
