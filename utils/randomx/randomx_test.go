package randomx

import "testing"

// TestRandomIntRange 覆盖负数区间、单点区间与非法区间（返回 0）。
func TestRandomIntRange(t *testing.T) {
	ranges := [][2]int64{{-10, -1}, {0, 0}, {5, 5}, {1, 10}, {-5, 5}}
	for _, r := range ranges {
		for i := 0; i < 50; i++ {
			got := RandomInt(r[0], r[1])
			if got < r[0] || got > r[1] {
				t.Fatalf("RandomInt(%d,%d) = %d, out of range", r[0], r[1], got)
			}
		}
	}
	if got := RandomInt(10, 1); got != 0 {
		t.Fatalf("invalid range should return 0, got %d", got)
	}
}

// TestWorkerNextIdUnique 回归：连续生成 10000 个雪花 ID 不重复，且 workerId 越界被拒绝。
func TestWorkerNextIdUnique(t *testing.T) {
	w, err := NewWorker(1)
	if err != nil {
		t.Fatal(err)
	}
	seen := make(map[int64]struct{}, 10000)
	for i := 0; i < 10000; i++ {
		id := w.NextId()
		if _, ok := seen[id]; ok {
			t.Fatalf("duplicate id at iteration %d: %d", i, id)
		}
		seen[id] = struct{}{}
	}
	if _, err = NewWorker(1024); err == nil {
		t.Fatal("workerId beyond limit should be rejected")
	}
}
