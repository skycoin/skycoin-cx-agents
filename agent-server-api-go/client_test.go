package agentserverapi

import "testing"

func TestFunctionalRoutePath(t *testing.T) {
	cases := []struct {
		route  Route
		values []string
		want   string
	}{
		{RouteServerShow, nil, "/v1/server"},
		{RouteSandboxShow, []string{"work"}, "/v1/sandboxes/work"},
		{RouteFileRead, []string{"work", "/spiffs/a b/c.txt"}, "/v1/sandboxes/work/files/spiffs/a%20b/c.txt"},
	}
	for _, c := range cases {
		if got := RoutePath(c.route, c.values...); got != c.want {
			t.Errorf("RoutePath(%s, %q) = %q, want %q", c.route.Path, c.values, got, c.want)
		}
	}
}

func TestFunctionalErrorCodesHaveStatus(t *testing.T) {
	for code, status := range CodeStatus {
		if err := ErrorMake(code, "x"); err.Status != status {
			t.Errorf("%s: status %d, want %d", code, err.Status, status)
		}
	}
}
