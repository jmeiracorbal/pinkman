package openai
import("context";"errors";"net/http";"net/http/httptest";"testing";"time";"github.com/jmeiracorbal/pinkman")
func TestDirectExecuteRejectsUndiscoveredModel(t *testing.T){
 s:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.URL.Path!="/models"{t.Error("unexpected inference request");w.WriteHeader(500);return}
  w.Write([]byte("{\"data\":[{\"id\":\"present\"}]}"))
 }));defer s.Close()
 b,e:=New(Config{ID:"b",BaseURL:s.URL,Protocol:pinkman.TransportResponses,Timeout:time.Second,MaxResponseBytes:65536,ModelCapabilities:map[string][]pinkman.Capability{"missing":{pinkman.CapabilityText}}});if e!=nil{t.Fatal(e)}
 _,e=b.Execute(context.Background(),pinkman.Invocation{Target:pinkman.Target{Backend:"b",Model:"missing",Transport:pinkman.TransportResponses},Messages:[]pinkman.Message{{Role:pinkman.RoleUser,Text:"hi"}}})
 if !errors.Is(e,pinkman.ErrNoCompatibleTarget){t.Fatalf("unexpected error %v",e)}
}
