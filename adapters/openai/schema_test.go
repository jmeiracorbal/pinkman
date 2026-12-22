package openai

import (
 "context"
 "encoding/json"
 "errors"
 "net/http"
 "net/http/httptest"
 "testing"
 "time"

 "github.com/jmeiracorbal/pinkman"
)
func TestStructuredOutput(t *testing.T){
 for _,protocol:=range []pinkman.Transport{pinkman.TransportResponses,pinkman.TransportChatCompletions}{
  for _,valid:=range []bool{true,false}{
   output:="{\"value\":1}";if !valid{output="{\"value\":\"wrong\"}"}
   server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
    if r.URL.Path=="/models"{w.Write([]byte("{\"data\":[{\"id\":\"m\"}]}"));return}
    var body map[string]any;if json.NewDecoder(r.Body).Decode(&body)!=nil{t.Error("invalid request")}
    var result any
    if protocol==pinkman.TransportResponses{
     if body["text"]==nil{t.Error("missing text.format")}
     result=map[string]any{"status":"completed","output":[]any{map[string]any{"type":"message","role":"assistant","content":[]any{map[string]any{"type":"output_text","text":output}}}}}
    }else{
     if body["response_format"]==nil{t.Error("missing response_format")}
     result=map[string]any{"choices":[]any{map[string]any{"finish_reason":"stop","message":map[string]any{"role":"assistant","content":output}}}}
    }
    json.NewEncoder(w).Encode(result)
   }))
   b,e:=New(Config{ID:"test",BaseURL:server.URL,Protocol:protocol,Timeout:time.Second,MaxResponseBytes:65536,ModelCapabilities:map[string][]pinkman.Capability{"m":{pinkman.CapabilityText,pinkman.CapabilityStructuredOutput}}});if e!=nil{t.Fatal(e)}
   _,e=b.Execute(context.Background(),pinkman.Invocation{Target:pinkman.Target{Backend:"test",Model:"m",Transport:protocol},Messages:[]pinkman.Message{{Role:pinkman.RoleUser,Text:"value"}},OutputFormat:&pinkman.OutputFormat{Name:"result",Schema:json.RawMessage("{\"type\":\"object\",\"properties\":{\"value\":{\"type\":\"integer\"}},\"required\":[\"value\"],\"additionalProperties\":false}")}})
   server.Close()
   if valid && e!=nil{t.Fatal(e)};if !valid&&!errors.Is(e,pinkman.ErrProtocol){t.Fatalf("expected protocol error, got %v",e)}
  }
 }
}
func TestExternalSchemaDenied(t *testing.T){
 if _,e:=compileSchema(json.RawMessage("{\"$ref\":\"https://example.com/schema\"}"));e==nil{t.Fatal("external schema accepted")}
}
