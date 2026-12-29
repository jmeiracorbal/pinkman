package openai

import (
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "net/http"
 "net/http/httptest"
 "testing"
 "time"

 "github.com/jmeiracorbal/pinkman"
)

func TestExplicitToolChoiceWithStructuredOutput(t *testing.T){
 for _,transport:=range []pinkman.Transport{pinkman.TransportResponses,pinkman.TransportChatCompletions}{
  for _,tc:=range []struct{choice pinkman.ToolChoice;calls bool;reject bool}{
   {pinkman.ToolChoiceRequired,true,false},
   {pinkman.ToolChoiceRequired,false,true},
   {pinkman.ToolChoiceNone,true,true},
   {pinkman.ToolChoiceNone,false,false},
   {pinkman.ToolChoiceAuto,false,false},
  }{
   t.Run(fmt.Sprintf("%s/%s/calls=%t",transport,tc.choice,tc.calls),func(t *testing.T){
    posts:=0
    server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
     w.Header().Set("Content-Type","application/json")
     if r.Method==http.MethodGet&&r.URL.Path=="/models"{fmt.Fprint(w,`{"data":[{"id":"model"}]}`);return}
     if r.Method!=http.MethodPost{http.NotFound(w,r);return}
     posts++
     var body map[string]json.RawMessage
     if json.NewDecoder(r.Body).Decode(&body)!=nil{t.Error("invalid request");http.Error(w,"invalid",400);return}
     if string(body["tool_choice"])!=fmt.Sprintf("%q",tc.choice){t.Error("native tool choice missing")}
     if transport==pinkman.TransportResponses{
      if len(body["text"])==0{t.Error("schema omitted")}
      if tc.calls{fmt.Fprint(w,`{"status":"completed","output":[{"type":"function_call","call_id":"c","name":"read","arguments":"{}"}]}`)}else{fmt.Fprint(w,`{"status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"{\"value\":\"done\"}"}]}]}`)}
     }else{
      if len(body["response_format"])==0{t.Error("schema omitted")}
      if tc.calls{fmt.Fprint(w,`{"choices":[{"finish_reason":"tool_calls","message":{"role":"assistant","tool_calls":[{"id":"c","type":"function","function":{"name":"read","arguments":"{}"}}]}}]}`)}else{fmt.Fprint(w,`{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"{\"value\":\"done\"}"}}]}`)}
     }
    }))
    defer server.Close()
    b,err:=New(Config{ID:"test",BaseURL:server.URL,Protocol:transport,Timeout:5*time.Second,MaxResponseBytes:65536,ModelCapabilities:map[string][]pinkman.Capability{"model":{pinkman.CapabilityText,pinkman.CapabilityTools,pinkman.CapabilityStructuredOutput}}})
    if err!=nil{t.Fatal(err)}
    result,err:=b.Execute(context.Background(),pinkman.Invocation{Target:pinkman.Target{Backend:"test",Model:"model",Transport:transport},Messages:[]pinkman.Message{{Role:pinkman.RoleUser,Text:"test"}},ToolChoice:tc.choice,Tools:[]pinkman.Tool{{Name:"read",Parameters:json.RawMessage(`{"type":"object","additionalProperties":false}`)}},OutputFormat:&pinkman.OutputFormat{Name:"result",Schema:json.RawMessage(`{"type":"object","properties":{"value":{"type":"string"}},"required":["value"],"additionalProperties":false}`)}})
    if tc.reject {if !errors.Is(err,pinkman.ErrProtocol){t.Fatalf("expected selection violation: %v",err)}}else if err!=nil{t.Fatal(err)}else if tc.calls!=(result.Status==pinkman.StatusToolCalls){t.Fatal("incorrect status")}
    if posts!=1{t.Fatalf("unexpected replay: %d",posts)}
   })
  }
 }
}
