package openai
import("context";"encoding/json";"net/http";"net/http/httptest";"testing";"time";"github.com/jmeiracorbal/pinkman")
func TestProtocols(t *testing.T){
 for _,p:=range []pinkman.Transport{pinkman.TransportResponses,pinkman.TransportChatCompletions}{t.Run(string(p),func(t *testing.T){
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 switch r.URL.Path{case "/v1/models":w.Write([]byte("{\"data\":[{\"id\":\"m\"}]}"))
 case "/v1/responses":if p!=pinkman.TransportResponses{t.Error("wrong protocol")};w.Write([]byte("{\"status\":\"completed\",\"output\":[{\"type\":\"message\",\"role\":\"assistant\",\"content\":[{\"type\":\"output_text\",\"text\":\"hello\"}]}]}"))
 case "/v1/chat/completions":if p!=pinkman.TransportChatCompletions{t.Error("wrong protocol")};var request struct{Stream *bool `json:"stream"`};if err:=json.NewDecoder(r.Body).Decode(&request);err!=nil||request.Stream==nil||*request.Stream{t.Errorf("chat completions must explicitly request stream=false: %v",err);w.WriteHeader(http.StatusBadRequest);return};w.Write([]byte("{\"choices\":[{\"finish_reason\":\"stop\",\"message\":{\"role\":\"assistant\",\"content\":\"hello\"}}]}"))
 default:t.Error("unexpected path");w.WriteHeader(404)}
 }));defer server.Close()
 b,e:=New(Config{ID:"test",BaseURL:server.URL+"/v1",Protocol:p,Timeout:time.Second,MaxResponseBytes:65536,ModelCapabilities:map[string][]pinkman.Capability{"m":{pinkman.CapabilityText}}});if e!=nil{t.Fatal(e)}
 c,e:=pinkman.NewCatalog(b);if e!=nil{t.Fatal(e)};d:=c.Discover(context.Background());if len(d.Targets)!=1{t.Fatal(d.Errors)}
 result,e:=c.Execute(context.Background(),pinkman.Invocation{Target:d.Targets[0],Messages:[]pinkman.Message{{Role:pinkman.RoleUser,Text:"hi"}}});if e!=nil||result.Output!="hello"||result.Status!=pinkman.StatusCompleted{t.Fatalf("result %v error %v",result.Status,e)}
 })}
}
