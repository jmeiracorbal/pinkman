package openai

import (
 "context"
 "errors"
 "fmt"
 "net/http"
 "net/http/httptest"
 "strings"
 "sync/atomic"
 "testing"
 "time"

 "github.com/jmeiracorbal/pinkman"
)

func TestHTTPClientDeadlineIsPreservedBeforeHeadersAndDuringBody(t *testing.T){
 for _,stage:=range []string{"headers","body"}{
  t.Run(stage,func(t *testing.T){
   var posts atomic.Int32
   server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
    if r.Method==http.MethodGet&&r.URL.Path=="/models"{fmt.Fprint(w,`{"data":[{"id":"model"}]}`);return}
    if r.Method!=http.MethodPost{http.NotFound(w,r);return}
    posts.Add(1)
    if stage=="body"{
     w.Header().Set("Content-Type","application/json")
     fmt.Fprint(w,`{"choices":[`)
     w.(http.Flusher).Flush()
    }
    select{case <-r.Context().Done():case <-time.After(5*time.Second):}
   }))
   defer server.Close()
   b,err:=New(Config{ID:"test",BaseURL:server.URL,Protocol:pinkman.TransportChatCompletions,Timeout:time.Second,MaxResponseBytes:65536,ModelCapabilities:map[string][]pinkman.Capability{"model":{pinkman.CapabilityText}}})
   if err!=nil{t.Fatal(err)}
   catalog,err:=pinkman.NewCatalog(b);if err!=nil{t.Fatal(err)}
   ctx,cancel:=context.WithTimeout(context.Background(),8*time.Second);defer cancel()
   result,err:=catalog.Execute(ctx,pinkman.Invocation{
    Target:pinkman.Target{Backend:"test",Model:"model",Transport:pinkman.TransportChatCompletions},
    Messages:[]pinkman.Message{{Role:pinkman.RoleUser,Text:"synthetic"}},
   })
   if ctx.Err()!=nil{t.Fatalf("outer context expired: %v",ctx.Err())}
   if !errors.Is(err,context.DeadlineExceeded){t.Fatalf("HTTP client deadline lost: %v",err)}
   want:="transport";if stage=="body"{want="response read"}
   if !strings.Contains(err.Error(),want){t.Fatalf("wrong timeout phase: %v",err)}
   if result.Status!=""||result.Continuation!=nil||posts.Load()!=1{t.Fatal("timeout was accepted or replayed")}
  })
 }
}

type syntheticTransportError struct{}
func(syntheticTransportError)Error()string{return "private transport diagnostic"}
func(syntheticTransportError)Timeout()bool{return true}
func(syntheticTransportError)Temporary()bool{return false}

func TestHTTPFailurePreservesCauseWithoutTransportDetails(t *testing.T){
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 if err:=httpFailure(ctx,errors.New("private diagnostic"),"transport");!errors.Is(err,context.Canceled){t.Fatalf("cancellation lost: %v",err)}
 for _,cause:=range []error{context.DeadlineExceeded,syntheticTransportError{}}{
  err:=httpFailure(context.Background(),cause,"transport")
  if !errors.Is(err,context.DeadlineExceeded)||strings.Contains(err.Error(),"private"){t.Fatalf("incorrect timeout classification: %v",err)}
 }
 err:=httpFailure(context.Background(),errors.New("private diagnostic"),"response read")
 if errors.Is(err,context.DeadlineExceeded)||errors.Is(err,context.Canceled)||strings.Contains(err.Error(),"private"){t.Fatalf("ordinary transport failure misclassified: %v",err)}
}
