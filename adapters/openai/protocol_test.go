package openai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jmeiracorbal/pinkman"
)

func TestProtocolDiagnostics(t *testing.T) {
	const secret = "synthetic-private-payload"
	for _, tc := range []struct {
		name, body, reason string
	}{
		{"non-json", secret, "HTTP response is not valid JSON"},
		{"no-choice", `{"choices":[],"private":"`+secret+`"}`, "exactly one choice"},
		{"wrong-role", `{"choices":[{"finish_reason":"stop","message":{"role":"user","content":"`+secret+`"}}]}`, "assistant message"},
		{"bad-finish", `{"choices":[{"finish_reason":"`+secret+`","message":{"role":"assistant","content":"ok"}}]}`, "unsupported finish reason"},
		{"bad-arguments", `{"choices":[{"finish_reason":"tool_calls","message":{"role":"assistant","tool_calls":[{"id":"call","type":"function","function":{"name":"read","arguments":"`+secret+`"}}]}}]}`, "arguments are not valid JSON"},
		{"wrong-schema", `{"choices":[{"finish_reason":"tool_calls","message":{"role":"assistant","tool_calls":[{"id":"call","type":"function","function":{"name":"read","arguments":"{\"path\":1,\"private\":\"`+secret+`\"}"}}]}}]}`, "tool arguments"},
		{"undeclared-tool", `{"choices":[{"finish_reason":"tool_calls","message":{"role":"assistant","tool_calls":[{"id":"call","type":"function","function":{"name":"`+secret+`","arguments":"{}"}}]}}]}`, "undeclared tool"},
	} {
		t.Run(tc.name,func(t *testing.T){
			server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
				if r.URL.Path=="/models"{_,_=io.WriteString(w,`{"data":[{"id":"m"}]}`);return}
				_,_=io.WriteString(w,tc.body)
			}))
			defer server.Close()
			b,err:=New(Config{ID:"test",BaseURL:server.URL,Protocol:pinkman.TransportChatCompletions,Timeout:time.Second,MaxResponseBytes:65536,ModelCapabilities:map[string][]pinkman.Capability{"m":{pinkman.CapabilityText,pinkman.CapabilityTools}}})
			if err!=nil{t.Fatal(err)}
			_,err=b.Execute(context.Background(),pinkman.Invocation{
				Target:pinkman.Target{Backend:"test",Model:"m",Transport:pinkman.TransportChatCompletions},
				Messages:[]pinkman.Message{{Role:pinkman.RoleUser,Text:"read"}},
				Tools:[]pinkman.Tool{{Name:"read",Description:"Read a file",Parameters:json.RawMessage(`{"type":"object","properties":{"path":{"type":"string"}},"required":["path"],"additionalProperties":false}`)}},
			})
			if !errors.Is(err,pinkman.ErrProtocol)||!strings.Contains(err.Error(),tc.reason)||strings.Contains(err.Error(),secret){
				t.Fatalf("unexpected or unsafe protocol diagnostic: %v",err)
			}
		})
	}
}
