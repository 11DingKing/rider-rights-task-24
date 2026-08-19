package domain

import "testing"

func TestBatchItemInheritsStationID(t *testing.T) {
	got, err := ResolveBatchItemWindow(" zhujiahu ", "")
	if err != nil {
		t.Fatalf("resolve station: %v", err)
	}
	if got != "zhujiahu" {
		t.Fatalf("item station = %q", got)
	}
}
