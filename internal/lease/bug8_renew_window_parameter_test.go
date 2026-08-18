package lease

import "testing"

func TestRenewWindowUsesExistingLeaseTTL(t *testing.T) {
	m, clk := newManager(t)
	acquired, err := m.Acquire("renew-parameter", "holder-a", 100)
	if err != nil {
		t.Fatal(err)
	}
	clk.Advance(60)
	if _, err := m.Renew(acquired.LeaseID, acquired.FencingToken, 10); err != nil {
		t.Fatalf("renew should be allowed once the existing lease enters its window: %v", err)
	}
}
