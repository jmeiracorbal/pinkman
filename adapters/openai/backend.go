package openai

import (
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net"
 "net/http"
 "net/url"
 "strings"
 "time"

 "github.com/jmeiracorbal/pinkman"
)
type Config struct {
 ID string
 BaseURL string
 APIKey string
 Protocol pinkman.Transport
 ModelCapabilities map[string][]pinkman.Capability
 Priority int
 Timeout time.Duration
 MaxResponseBytes int64
 HTTPClient *http.Client
}
type Backend struct { config Config; client *http.Client }
func New(c Config)(*Backend,error){
 u,e:=url.Parse(c.BaseURL)
 if c.ID=="" || e!=nil || u.Host=="" || (u.Scheme!="http" && u.Scheme!="https") || u.User!=nil || u.RawQuery!="" || u.Fragment!="" || c.Timeout<=0 || c.MaxResponseBytes<=0 {return nil,fmt.Errorf("openai: invalid configuration")}
 if c.Protocol!=pinkman.TransportResponses && c.Protocol!=pinkman.TransportChatCompletions{return nil,fmt.Errorf("openai: explicit protocol required")}
 client:=http.Client{};if c.HTTPClient!=nil{client=*c.HTTPClient};client.Timeout=c.Timeout
 client.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}
 caps:=make(map[string][]pinkman.Capability,len(c.ModelCapabilities));for id,v:=range c.ModelCapabilities{caps[id]=append([]pinkman.Capability(nil),v...)};c.ModelCapabilities=caps
 return &Backend{config:c,client:&client},nil
}
func(b *Backend)ID()string{return b.config.ID}
type HTTPError struct{ StatusCode int }
func(e *HTTPError)Error()string{return fmt.Sprintf("openai: HTTP status %d",e.StatusCode)}
func(b *Backend)request(ctx context.Context,method,path string,payload any)([]byte,error){
 var body io.Reader
 if payload!=nil{v,e:=json.Marshal(payload);if e!=nil{return nil,pinkman.ErrInvalidInvocation};body=bytes.NewReader(v)}
 r,e:=http.NewRequestWithContext(ctx,method,strings.TrimRight(b.config.BaseURL,"/")+path,body);if e!=nil{return nil,pinkman.ErrInvalidInvocation}
 if payload!=nil{r.Header.Set("Content-Type","application/json")}
 if b.config.APIKey!=""{r.Header.Set("Authorization","Bearer "+b.config.APIKey)}
 resp,e:=b.client.Do(r);if e!=nil{return nil,httpFailure(ctx,e,"transport")}
 defer resp.Body.Close()
 if resp.StatusCode<200 || resp.StatusCode>=300{return nil,&HTTPError{resp.StatusCode}}
 data,e:=io.ReadAll(io.LimitReader(resp.Body,b.config.MaxResponseBytes+1));if e!=nil{return nil,httpFailure(ctx,e,"response read")}
 if int64(len(data))>b.config.MaxResponseBytes{return nil,protocolError("HTTP response exceeds the configured bound")};if !json.Valid(data){return nil,protocolError("HTTP response is not valid JSON")}
 return data,nil
}
// Preserve cancellation/deadline classification without exposing the request
// URL or transport diagnostics. The caller owns uncertain-operation recovery.
func httpFailure(ctx context.Context,err error,stage string)error{
 if cause:=ctx.Err();cause!=nil{return cause}
 if errors.Is(err,context.Canceled){return fmt.Errorf("openai: HTTP %s canceled: %w",stage,context.Canceled)}
 var timeout net.Error
 if errors.Is(err,context.DeadlineExceeded)||(errors.As(err,&timeout)&&timeout.Timeout()){
  return fmt.Errorf("openai: HTTP %s timed out: %w",stage,context.DeadlineExceeded)
 }
 return fmt.Errorf("openai: HTTP %s failed",stage)
}

func(b *Backend)Discover(ctx context.Context)([]pinkman.Target,error){
 raw,e:=b.request(ctx,http.MethodGet,"/models",nil);if e!=nil{return nil,e}
 var p struct{Data []struct{ID string} }
 if json.Unmarshal(raw,&p)!=nil || p.Data==nil{return nil,protocolError("models response is not a valid data array")}
 out:=make([]pinkman.Target,0,len(p.Data));seen:=map[string]bool{}
 for _,m:=range p.Data{if strings.TrimSpace(m.ID)=="" || seen[m.ID]{return nil,protocolError("models response contains an empty or duplicate model ID")};seen[m.ID]=true
 out=append(out,pinkman.Target{Backend:b.ID(),Model:m.ID,Transport:b.config.Protocol,Priority:b.config.Priority,Capabilities:pinkman.EffectiveCapabilities(b.config.ModelCapabilities[m.ID],[]pinkman.Capability{pinkman.CapabilityText,pinkman.CapabilityTools,pinkman.CapabilityStructuredOutput})})}
 return out,nil
}
func(b *Backend)Execute(ctx context.Context,i pinkman.Invocation)(pinkman.Result,error){
 if e:=i.Validate();e!=nil{return pinkman.Result{},e}
 if i.Target.Backend!=b.ID() || i.Target.Transport!=b.config.Protocol || i.Target.Model==""{return pinkman.Result{},pinkman.ErrNoCompatibleTarget}
 t,e:=pinkman.VerifyTarget(ctx,b,i.Target,i.Requirements());if e!=nil{return pinkman.Result{},e}
 i.Target=t
 schemas,e:=compileSchemas(i);if e!=nil{return pinkman.Result{},e}
 var result pinkman.Result
 var err error
 if b.config.Protocol==pinkman.TransportResponses{result,err=b.responses(ctx,i)}else{result,err=b.chat(ctx,i)}
 if err!=nil{return pinkman.Result{},err}
 if e:=i.ValidateToolChoiceResult(result);e!=nil{return pinkman.Result{},e}
 if e:=schemas.validateResult(result);e!=nil{return pinkman.Result{},e}
 return result,nil
}
