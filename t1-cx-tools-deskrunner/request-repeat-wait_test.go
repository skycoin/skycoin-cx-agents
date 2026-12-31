package main

import (
	"bytes"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	modelstub "github.com/skycoin/skycoin-cx-agents/modelstub-go"
)

// TestFunctionalRequestRepeatWait runs cx-agent on a stand in that is
// overloaded once. The wait before the repeat must let other goroutines run,
// which in a browser means that the page goes on.
func TestFunctionalRequestRepeatWait(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("TMPDIR", t.TempDir())
	var tickCount atomic.Int64
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	go func() {
		for range ticker.C {
			tickCount.Add(1)
		}
	}()
	var tickCountFirst int64
	client := &http.Client{Transport: roundTripObserved{
		next:  modelStandInTransport{attemptCounter: &modelstub.RequestAttemptCounter{}},
		first: func() { tickCountFirst = tickCount.Load() },
	}}
	var stdout, stderr bytes.Buffer
	code := programRun([]string{"--enable=file,net,osproc,clock", "cx-agent", "++task=[[status 529 retry-after 1]] [[next attempt]] [[say done]]"}, nil, &stdout, &stderr, client)
	if code != 0 || !strings.Contains(stdout.String(), "done") {
		t.Fatalf("exit %d\nstdout:\n%s\nstderr:\n%s", code, stdout.String(), stderr.String())
	}
	if waited := tickCount.Load() - tickCountFirst; waited < 20 {
		t.Fatalf("%d ticks passed in a wait of one second", waited)
	}
}

// roundTripObserved calls first at the end of each first attempt.
type roundTripObserved struct {
	next  http.RoundTripper
	first func()
}

func (transport roundTripObserved) RoundTrip(request *http.Request) (*http.Response, error) {
	response, err := transport.next.RoundTrip(request)
	if err == nil && response.StatusCode != http.StatusOK {
		transport.first()
	}
	return response, err
}
