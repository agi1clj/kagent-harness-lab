// Command byolab is a minimal BYO harness for kagent: it answers one prompt with
// one model call through the compiled model config, and reports a turn counter,
// the process id and the process uptime. The counter shows whether process
// memory survives a Substrate suspend and resume.
package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"iter"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	a2atype "github.com/a2aproject/a2a-go/v2/a2a"
	"github.com/a2aproject/a2a-go/v2/a2asrv"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/kagent-dev/kagent/go/adk/pkg/app"
	"github.com/kagent-dev/kagent/go/adk/pkg/config"
	configv1 "github.com/kagent-dev/kagent/go/api/gen/kagent/config/v1"
	"github.com/kagent-dev/kagent/go/pkg/logging"
)

// credentialPlaceholder satisfies SDKs that need a key. The egress gateway
// replaces the header value with the real credential.
const credentialPlaceholder = "kagent-credential-injected"

var (
	started = time.Now()
	turns   atomic.Int64
)

type executor struct {
	model *configv1.ADKModelConfig
	agent *configv1.ADKAgentConfig
}

func promptText(message *a2atype.Message) string {
	if message == nil {
		return ""
	}
	var parts []string
	for _, part := range message.Parts {
		if text := part.Text(); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, "\n")
}

func (e executor) ask(ctx context.Context, system, prompt string) (string, time.Duration, error) {
	openai := e.model.GetOpenai()
	if openai == nil || openai.GetBaseUrl() == "" {
		return "no model configured, echo: " + prompt, 0, nil
	}
	messages := []map[string]string{{"role": "user", "content": prompt}}
	if system != "" {
		messages = append([]map[string]string{{"role": "system", "content": system}}, messages...)
	}
	body, err := json.Marshal(map[string]any{
		"model":      e.model.GetModel(),
		"max_tokens": 64,
		"messages":   messages,
	})
	if err != nil {
		return "", 0, err
	}
	url := strings.TrimRight(openai.GetBaseUrl(), "/") + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+credentialPlaceholder)
	for name, value := range e.model.GetHeaders() {
		req.Header.Set(name, value)
	}
	start := time.Now()
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	elapsed := time.Since(start)
	if err != nil {
		return "", elapsed, err
	}
	if resp.StatusCode != http.StatusOK {
		return "", elapsed, fmt.Errorf("model call failed: HTTP %d", resp.StatusCode)
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || len(out.Choices) == 0 {
		return "", elapsed, fmt.Errorf("unreadable model answer")
	}
	return strings.TrimSpace(out.Choices[0].Message.Content), elapsed, nil
}

// probe runs lab only checks: "env" reports the sandbox view, "fetch <url>" tests egress.
func probe(ctx context.Context, arg string) string {
	arg = strings.TrimSpace(arg)
	if strings.HasPrefix(arg, "fetch ") {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSpace(strings.TrimPrefix(arg, "fetch ")), nil)
		if err != nil {
			return "fetch error: " + err.Error()
		}
		client := &http.Client{Timeout: 8 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return "fetch error: " + err.Error()
		}
		defer resp.Body.Close()
		return fmt.Sprintf("fetch status: %d", resp.StatusCode)
	}
	if strings.HasPrefix(arg, "write ") {
		mb, _ := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(arg, "write ")))
		f, err := os.Create("/data/blob")
		if err != nil {
			return "write error: " + err.Error()
		}
		defer f.Close()
		chunk := make([]byte, 1<<20)
		start := time.Now()
		for i := 0; i < mb; i++ {
			_, _ = rand.Read(chunk)
			if _, err := f.Write(chunk); err != nil {
				return "write error: " + err.Error()
			}
		}
		_ = f.Sync()
		return fmt.Sprintf("wrote %d MB to /data in %d ms", mb, time.Since(start).Milliseconds())
	}
	_, rootErr := os.Create("/rootcheck")
	_, tmpErr := os.Create("/tmp/tmpcheck")
	_, shErr := os.Stat("/bin/sh")
	return fmt.Sprintf("uid=%d gid=%d key_is_placeholder=%t write_root=%t write_tmp=%t shell_present=%t", os.Getuid(), os.Getgid(), os.Getenv("OPENAI_API_KEY") == "kagent-credential-injected", rootErr == nil, tmpErr == nil, shErr == nil)
}

var branchPrompts = map[string]string{
	"question": "Answer in one short sentence.",
	"report":   "Acknowledge the report in one short sentence and name the first thing you would check.",
	"other":    "Reply in one short sentence.",
}

type headerTransport struct {
	headers map[string]string
}

func (h headerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	for k, v := range h.headers {
		req.Header.Set(k, v)
	}
	return http.DefaultTransport.RoundTrip(req)
}

// callTool calls one read only MCP tool that the compiled config lists. Any other name is refused.
func (e executor) callTool(ctx context.Context, name string, args map[string]any) (string, time.Duration, error) {
	start := time.Now()
	var transport mcp.Transport
	allowed := false
	if sse := e.agent.GetSseTools(); len(sse) > 0 {
		for _, t := range sse[0].GetTools() {
			allowed = allowed || t == name
		}
		client := &http.Client{Transport: headerTransport{sse[0].GetParams().GetHeaders()}}
		transport = &mcp.SSEClientTransport{Endpoint: sse[0].GetParams().GetUrl(), HTTPClient: client}
	} else if h := e.agent.GetHttpTools(); len(h) > 0 {
		for _, t := range h[0].GetTools() {
			allowed = allowed || t == name
		}
		client := &http.Client{Transport: headerTransport{h[0].GetParams().GetHeaders()}}
		transport = &mcp.StreamableClientTransport{Endpoint: h[0].GetParams().GetUrl(), HTTPClient: client}
	}
	if transport == nil || !allowed {
		return "", 0, fmt.Errorf("tool %q is not in the compiled tool list", name)
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	session, err := mcp.NewClient(&mcp.Implementation{Name: "byolab", Version: "v1"}, nil).Connect(ctx, transport, nil)
	if err != nil {
		return "", time.Since(start), err
	}
	defer session.Close()
	res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		return "", time.Since(start), err
	}
	var text strings.Builder
	for _, c := range res.Content {
		if t, ok := c.(*mcp.TextContent); ok {
			text.WriteString(t.Text)
		}
	}
	return text.String(), time.Since(start), nil
}

// toolStep runs "tool:<namespace>": the code calls the tool, counts the lines, and the model explains the count.
func (e executor) toolStep(ctx context.Context, namespace string) (string, time.Duration, string, error) {
	out, toolTime, err := e.callTool(ctx, "pods_list_in_namespace", map[string]any{"namespace": strings.TrimSpace(namespace)})
	if err != nil {
		return "", toolTime, "", err
	}
	lines := strings.Count(strings.TrimSpace(out), "\n")
	answer, modelTime, err := e.ask(ctx, "Reply in one short sentence.", fmt.Sprintf("A pod listing for namespace %s has %d lines. Say that.", namespace, lines))
	return answer, toolTime + modelTime, fmt.Sprintf("workflow=tool>answer tool_ms=%d model_ms=%d bytes=%d ", toolTime.Milliseconds(), modelTime.Milliseconds(), len(out)), err
}

const classFile = "/data/byolab-classes"

// workflow runs fixed steps: classify, branch in code, answer, count the class in /data.
func (e executor) workflow(ctx context.Context, prompt string) (string, time.Duration, string, error) {
	label, t1, err := e.ask(ctx, "Classify the request. Reply with exactly one word: question, report or other.", prompt)
	if err != nil {
		return "", t1, "", err
	}
	class := "other"
	if fields := strings.Fields(strings.ToLower(label)); len(fields) > 0 {
		if _, ok := branchPrompts[strings.Trim(fields[0], ".,:;!")]; ok {
			class = strings.Trim(fields[0], ".,:;!")
		}
	}
	answer, t2, err := e.ask(ctx, branchPrompts[class], prompt)
	if err != nil {
		return "", t1 + t2, "", err
	}
	counts := map[string]int{}
	if raw, err := os.ReadFile(classFile); err == nil {
		_ = json.Unmarshal(raw, &counts)
	}
	counts[class]++
	if raw, err := json.Marshal(counts); err == nil {
		_ = os.WriteFile(classFile, raw, 0o600)
	}
	return answer, t1 + t2, fmt.Sprintf("workflow=classify>answer class=%s class_count=%d model_ms=%d+%d ", class, counts[class], t1.Milliseconds(), t2.Milliseconds()), nil
}

const stateFile = "/data/byolab-turns"

func bumpFileTurn() string {
	n := 0
	if raw, err := os.ReadFile(stateFile); err == nil {
		n, _ = strconv.Atoi(strings.TrimSpace(string(raw)))
	}
	n++
	if err := os.WriteFile(stateFile, []byte(strconv.Itoa(n)), 0o600); err != nil {
		return "err:" + err.Error()
	}
	return strconv.Itoa(n)
}

func (e executor) Execute(ctx context.Context, request *a2asrv.ExecutorContext) iter.Seq2[a2atype.Event, error] {
	return func(yield func(a2atype.Event, error) bool) {
		if !yield(a2atype.NewSubmittedTask(request, request.Message), nil) {
			return
		}
		turn := turns.Add(1)
		fileTurn := bumpFileTurn()
		prompt := promptText(request.Message)
		var answer string
		var modelTime time.Duration
		var err error
		var detail string
		if strings.HasPrefix(prompt, "probe:") {
			answer = probe(ctx, strings.TrimPrefix(prompt, "probe:"))
		} else {
			if strings.HasPrefix(prompt, "tool:") {
				answer, modelTime, detail, err = e.toolStep(ctx, strings.TrimPrefix(prompt, "tool:"))
			} else {
				answer, modelTime, detail, err = e.workflow(ctx, prompt)
			}
		}
		state, text := a2atype.TaskStateCompleted, ""
		if err != nil {
			state, text = a2atype.TaskStateFailed, err.Error()
		} else {
			text = fmt.Sprintf("%s [%sturn=%d file_turn=%s pid=%d up=%ds model_ms=%d]", answer, detail, turn, fileTurn, os.Getpid(), int(time.Since(started).Seconds()), modelTime.Milliseconds())
		}
		message := a2atype.NewMessage(a2atype.MessageRoleAgent, a2atype.NewTextPart(text))
		message.ContextID, message.TaskID = request.ContextID, request.TaskID
		yield(a2atype.NewStatusUpdateEvent(request, state, message), nil)
	}
}

func (executor) Cancel(context.Context, *a2asrv.ExecutorContext) iter.Seq2[a2atype.Event, error] {
	return func(func(a2atype.Event, error) bool) {}
}

func main() {
	if err := config.MaterializeFromBootstrap(context.Background(), "/config"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	compiled, err := config.LoadAgentConfig("/config/config.json")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	runtime := config.ProcessConfig(compiled)
	logger, err := logging.New(os.Stderr, cmp.Or(runtime.LogLevel, "info"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	appConfig := app.AppConfig{
		ControlPlaneURL: runtime.ControlPlaneUrl, MaxContentLength: runtime.MaxContentLength,
		AgentCard: a2atype.AgentCard{Name: "byolab", Version: "v1", Capabilities: a2atype.AgentCapabilities{Streaming: true}},
		Port:      fmt.Sprint(cmp.Or(runtime.GetPort(), 80)), AppName: cmp.Or(runtime.Name, "byolab"), Logger: logger,
	}
	application, err := app.New(appConfig, executor{model: compiled.GetAgent().GetModel(), agent: compiled.GetAgent()})
	if err != nil {
		logger.Error("failed to create A2A application", "error", err)
		os.Exit(1)
	}
	if err := application.Run(); err != nil {
		logger.Error("A2A application stopped", "error", err)
	}
}
