package main

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	configv1 "github.com/kagent-dev/kagent/go/api/gen/kagent/config/v1"
)

type nsArgs struct {
	Namespace string `json:"namespace"`
}

func fakeServer(t *testing.T, mode string) string {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "fake", Version: "v1"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "pods_list_in_namespace", Description: "fake"},
		func(ctx context.Context, _ *mcp.CallToolRequest, in nsArgs) (*mcp.CallToolResult, any, error) {
			switch mode {
			case "iserror":
				return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: "namespaces \"" + in.Namespace + "\" not found"}}}, nil, nil
			case "slow":
				select {
				case <-time.After(40 * time.Second):
				case <-ctx.Done():
				}
				return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "late"}}}, nil, nil
			}
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "NAME READY\npod-a 1/1\npod-b 1/1"}}}, nil, nil
		})
	ts := httptest.NewServer(mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, nil))
	t.Cleanup(ts.Close)
	return ts.URL
}

func exec(url string) executor {
	return executor{agent: &configv1.ADKAgentConfig{HttpTools: []*configv1.ADKHTTPMCPServerConfig{{
		Params: &configv1.ADKHTTPConnectionParams{Url: url},
		Tools:  []string{"pods_list_in_namespace"},
	}}}}
}

func run(t *testing.T, name, url string) {
	out, took, err := exec(url).callTool(context.Background(), "pods_list_in_namespace", map[string]any{"namespace": "default"})
	t.Logf("CASE %-18s took=%-8s err=%v out=%q", name, took.Round(10*time.Millisecond), err, out)
}

func TestToolFailures(t *testing.T) {
	run(t, "ok", fakeServer(t, "ok"))
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	closed := "http://" + l.Addr().String()
	l.Close()
	run(t, "connection-refused", closed)
	run(t, "tool-reports-error", fakeServer(t, "iserror"))
	run(t, "tool-too-slow", fakeServer(t, "slow"))
	out, _, err := exec(fakeServer(t, "ok")).callTool(context.Background(), "other_tool", nil)
	t.Logf("CASE %-18s err=%v out=%q", "tool-not-allowed", err, out)
}
