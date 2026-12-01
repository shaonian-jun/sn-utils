package bytex

import "testing"

func TestInt2BytesRoundTrip(t *testing.T) {
	for _, n := range []int{0, 1, -1, 123456789, -987654321} {
		if got := Bytes2Int(Int2Bytes(n)); got != n {
			t.Errorf("round trip %d -> %d", n, got)
		}
	}
	if got := Bytes2Int32(Int32ToBytes(-42)); got != -42 {
		t.Fatalf("int32 round trip = %d", got)
	}
}

func TestShortBuffersDoNotPanic(t *testing.T) {
	if got := Bytes2Int([]byte{1, 2}); got != 0 {
		t.Fatalf("Bytes2Int short = %d", got)
	}
	if got := Bytes2Int32([]byte{1}); got != 0 {
		t.Fatalf("Bytes2Int32 short = %d", got)
	}
	if got := BytesToInt(nil); got != 0 {
		t.Fatalf("BytesToInt nil = %d", got)
	}
}

func TestCombineAndXOR(t *testing.T) {
	got := Combine([]byte("ab"), []byte("cd"))
	if string(got) != "abcd" {
		t.Fatalf("Combine = %q", got)
	}
	in := []byte{0x00, 0xff}
	XOR(in)
	if in[0] != 0xff || in[1] != 0x00 {
		t.Fatalf("XOR = %v", in)
	}
}
