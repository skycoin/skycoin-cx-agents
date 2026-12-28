package agentserverapi

import "testing"

func TestUnitTokenCountsText(t *testing.T) {
	cases := []struct {
		totals Totals
		want   string
	}{
		{Totals{TokensIn: 10, TokensOut: 2}, "tokens: input 10, cached read not reported, cached written not reported, output 2"},
		{Totals{TokensIn: 10, TokensOut: 2, CacheReadReported: true, CacheWrite: 7, CacheWriteReported: true}, "tokens: input 10, cached read 0, cached written 7, output 2"},
	}
	for _, c := range cases {
		if got := c.totals.TokenCountsText(); got != c.want {
			t.Errorf("%q, want %q", got, c.want)
		}
	}
}
