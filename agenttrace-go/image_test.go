package agenttrace

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"
)

func TestFunctionalImagesRedactedFromTheTrace(t *testing.T) {
	data := []byte("\x89PNG\r\n\x1a\n not really an image")
	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])
	request := `{"model":"m","messages":[{"role":"user","content":[{"type":"image","source":{"type":"base64","media_type":"image/png","data":"` + base64.StdEncoding.EncodeToString(data) + `"}},{"type":"text","text":"What is it?"}]}]}`
	events := ExchangeTracerMake(SourceModel).ExchangeEvents(Exchange{URL: "u", Request: []byte(request), Status: 200, Reply: []byte(`{"content":[{"type":"text","text":"a square"}]}`),
		Images: []Image{{Path: "/spiffs/a.png", SHA256: hash, Bytes: len(data), MediaType: "image/png"}}})
	llm := events[len(events)-1]
	if strings.Contains(llm.Request, base64.StdEncoding.EncodeToString(data)) || !strings.Contains(llm.Request, `"sha256":"`+hash+`","bytes":`) {
		t.Fatalf("request in the trace: %s", llm.Request)
	}
	if len(llm.Images) != 1 || llm.Images[0] != (Image{Path: "/spiffs/a.png", SHA256: hash, Bytes: len(data), MediaType: "image/png"}) {
		t.Fatalf("images %+v", llm.Images)
	}

	tape := "inbound\ttelegram\t1\tWhat is it?\nnet-image\t/spiffs/a.png\t" + hash + "\t27\timage/png\n" +
		`net-request	u	{"model":"m","messages":[{"role":"user","content":[{"type":"image","source":{"type":"spiffs","path":"/spiffs/a.png"}},{"type":"text","text":"What is it?"}]}]}` + "\n" +
		`net-reply	200	{"content":[{"type":"text","text":"a square"}],"usage":{"input_tokens":30,"output_tokens":3}}` + "\n"
	read, err := TapeEventsRead(strings.NewReader(tape), "femtoclaw")
	if err != nil {
		t.Fatal(err)
	}
	llm = read[len(read)-1]
	if llm.Kind != KindLLM || len(llm.Images) != 1 || llm.Images[0].SHA256 != hash || llm.Images[0].Bytes != 27 || llm.TokensIn != 30 {
		t.Fatalf("tape llm event %+v", llm)
	}
}
