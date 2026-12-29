package llmexecutor

import (
	"context"
	"net/http"

	modelbackend "github.com/skycoin/skycoin-cx-agents/modelbackend-go"
)

// ProviderRequestSender returns an ExecutorOptionsRequestSend for a provider of
// modelbackend. apiKeyRead gives the key for each request.
func ProviderRequestSender(client *http.Client, provider string, upstreamURL string, apiVersion string, apiKeyRead func() string) func(ctx context.Context, body []byte) (modelbackend.ProviderReply, error) {
	return func(ctx context.Context, body []byte) (modelbackend.ProviderReply, error) {
		cancelableClient := *client
		cancelableClient.Transport = contextTransport{ctx, client.Transport}
		return modelbackend.ForwardThrough(&cancelableClient, provider, upstreamURL, apiKeyRead(), apiVersion, body)
	}
}

// contextTransport ends its requests with a context.
type contextTransport struct {
	contextTransportContext context.Context
	contextTransportInner   http.RoundTripper
}

func (transport contextTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	inner := transport.contextTransportInner
	if inner == nil {
		inner = http.DefaultTransport
	}
	return inner.RoundTrip(request.WithContext(transport.contextTransportContext))
}
