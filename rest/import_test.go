package rest

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pulumirpc "github.com/pulumi/pulumi/sdk/v3/proto/go"
)

func TestImportRecordsCreatePathParamsAsInputs(t *testing.T) {
	ctx := context.Background()

	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/tailnet/mytailnet/keys/kTaPCj2CNTRL", r.URL.Path)
		_, _ = io.WriteString(w, `{"id":"kTaPCj2CNTRL","created":"2023-04-24T02:19:42Z","capabilities":{"devices":{"create":{"reusable":true}}}}`)
	}))
	defer testServer.Close()

	p := makeTestTailscaleProvider(ctx, t, testServer, nil)

	resp, err := p.Read(ctx, &pulumirpc.ReadRequest{
		Id:  "/mytailnet/kTaPCj2CNTRL",
		Urn: "urn:pulumi:some-stack::some-project::tailscale-native:tailnet:Key::myAuthKey",
	})
	require.NoError(t, err)

	assert.Equal(t, map[string]any{
		"tailnet": "mytailnet",
		"capabilities": map[string]any{
			"devices": map[string]any{"create": map[string]any{"reusable": true}},
		},
	}, resp.GetInputs().AsMap())
}
