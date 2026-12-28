package modelstub

import (
	"encoding/json"
	"strings"
	"testing"
)

func requestOf(t *testing.T, userRequestText string) []byte {
	t.Helper()
	content, err := json.Marshal(userRequestText)
	if err != nil {
		t.Fatal(err)
	}
	return []byte(`{"messages":[{"role":"user","content":` + string(content) + `}]}`)
}

func TestUnitReplyForAttempt(t *testing.T) {
	body := requestOf(t, `[[status 529 retry-after 3]] [[next attempt]] [[drop connection]] [[next attempt]] [[say done]] [[then]] [[status 500]]`)
	var counter RequestAttemptCounter
	first, err := ReplyForAttempt(body, counter.AttemptCountNext("run", body))
	if err != nil || first.Status != 529 || first.RetryAfterText != "3" {
		t.Fatalf("attempt 1: %+v %v", first, err)
	}
	if other := counter.AttemptCountNext("other run", body); other != 1 {
		t.Fatalf("another scope starts at %d", other)
	}
	second, err := ReplyForAttempt(body, counter.AttemptCountNext("run", body))
	if err != nil || !second.ConnectionDropped {
		t.Fatalf("attempt 2: %+v %v", second, err)
	}
	for attemptIndex := 3; attemptIndex < 5; attemptIndex++ {
		reply, err := ReplyForAttempt(body, counter.AttemptCountNext("run", body))
		if err != nil || reply.Status != 200 || !strings.Contains(string(reply.Body), `"text":"done"`) || reply.RetryAfterText != "" {
			t.Fatalf("attempt %d: %+v %v", attemptIndex, reply, err)
		}
	}
	plain := requestOf(t, "[[status 502]]")
	if status, _, err := ReplyFor(plain); status != 502 || err != nil {
		t.Fatalf("status %d %v", status, err)
	}
}
