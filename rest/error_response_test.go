package rest

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	pulumirpc "github.com/pulumi/pulumi/sdk/v3/proto/go"

	"github.com/cloudy-sky-software/pulumi-provider-framework/rest/rest_test"
)

func TestFailedRequestsReportResponseBody(t *testing.T) {
	ctx := context.Background()
	const errorBody = `{"error":"version mismatch"}`

	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = io.WriteString(w, errorBody)
	}))
	defer testServer.Close()

	p := makeTestGenericProvider(ctx, t, testServer, nil)
	oldState := getMarshaledProps(t, `{"id":"fake-id","simpleProp":"old value"}`)
	oldInputs := getMarshaledProps(t, `{"simpleProp":"old value","queryParams":{"delete":{"force":true}}}`)

	tests := []struct {
		name string
		call func() error
	}{
		{"update", func() error {
			_, err := p.Update(ctx, &pulumirpc.UpdateRequest{
				Id:        rest_test.FakeID,
				Urn:       rest_test.MyResourceURN,
				Olds:      oldState,
				OldInputs: oldInputs,
				News:      getMarshaledProps(t, `{"simpleProp":"new value","queryParams":{"delete":{"force":true}}}`),
			})
			return err
		}},
		{"delete", func() error {
			_, err := p.Delete(ctx, &pulumirpc.DeleteRequest{
				Id:         rest_test.FakeID,
				Urn:        rest_test.MyResourceURN,
				Properties: oldState,
				OldInputs:  oldInputs,
			})
			return err
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.EqualError(t, tt.call(), "http request failed (status: 409 Conflict): "+errorBody)
		})
	}
}
