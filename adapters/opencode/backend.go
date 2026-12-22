package opencode

import (
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "os/exec"
 "path/filepath"
 "runtime"
 "sort"
 "strings"
 "time"
 "github.com/jmeiracorbal/pinkman"
)
type Config struct{
 ID string
 Executable string
 Directory string
 Version string
 ModelCapabilities map[string][]pinkman.Capability
 Priority int
 Timeout time.Duration
 MaxOutputBytes int
}
type Backend struct{config Config;path string}
func New(c Config)(*Backend,error){
 if runtime.GOOS!="linux" && runtime.GOOS!="darwin" { return nil,pinkman.ErrUnsupported }
 if c.ID==""||c.Executable==""||!filepath.IsAbs(c.Directory)||c.Version==""||c.Timeout<=0||c.MaxOutputBytes<=0{return nil,fmt.Errorf("opencode: invalid configuration")}
 p,e:=exec.LookPath(c.Executable);if e!=nil{return nil,fmt.Errorf("opencode: executable unavailable")}
 p,e=filepath.Abs(p);if e!=nil{return nil,e}
 caps:=map[string][]pinkman.Capability{};for id,v:=range c.ModelCapabilities{caps[id]=append([]pinkman.Capability(nil),v...)};c.ModelCapabilities=caps
 return &Backend{config:c,path:p},nil
}
func(b *Backend)ID()string{return b.config.ID}
type boundedBuffer struct{bytes.Buffer;limit int}
func(w *boundedBuffer)Write(p []byte)(int,error){if len(p)>w.limit-w.Len(){return 0,pinkman.ErrProtocol};return w.Buffer.Write(p)}
func(b *Backend)run(ctx context.Context,args ...string)([]byte,error){
 ctx,cancel:=context.WithTimeout(ctx,b.config.Timeout);defer cancel()
 cmd:=exec.CommandContext(ctx,b.path,args...);cmd.Dir=b.config.Directory;cmd.WaitDelay=time.Second
 configureProcess(cmd)
 out:=&boundedBuffer{limit:b.config.MaxOutputBytes};stderr:=&boundedBuffer{limit:b.config.MaxOutputBytes};cmd.Stdout=out;cmd.Stderr=stderr
 if e:=cmd.Run();e!=nil{if ctx.Err()!=nil{return nil,ctx.Err()};return nil,fmt.Errorf("opencode: command failed")}
 return out.Bytes(),nil
}
func(b *Backend)checkVersion(ctx context.Context)error{v,e:=b.run(ctx,"--version");if e!=nil{return e};if strings.TrimSpace(string(v))!=b.config.Version{return fmt.Errorf("opencode: version mismatch")};return nil}
func(b *Backend)Discover(ctx context.Context)([]pinkman.Target,error){
 if e:=b.checkVersion(ctx);e!=nil{return nil,e}
 raw,e:=b.run(ctx,"models");if e!=nil{return nil,e}
 ms:=ParseModels(string(raw));if len(ms)==0{return nil,pinkman.ErrProtocol}
 out:=[]pinkman.Target{};for _,m:=range ms{out=append(out,pinkman.Target{Backend:b.ID(),Model:m,Transport:pinkman.TransportCommand,Priority:b.config.Priority,Capabilities:pinkman.EffectiveCapabilities(b.config.ModelCapabilities[m],[]pinkman.Capability{pinkman.CapabilityText,pinkman.CapabilityCoding})})};return out,nil
}
func(b *Backend)DefaultTarget(ctx context.Context)(pinkman.Target,error){
 raw,e:=b.run(ctx,"debug","config");if e!=nil{return pinkman.Target{},e};var c struct{Model string};if json.Unmarshal(raw,&c)!=nil||c.Model==""{return pinkman.Target{},pinkman.ErrProtocol}
 ts,e:=b.Discover(ctx);if e!=nil{return pinkman.Target{},e};for _,t:=range ts{if t.Model==c.Model{return t,nil}};return pinkman.Target{},pinkman.ErrNoCompatibleTarget
}
func(b *Backend)Execute(ctx context.Context,i pinkman.Invocation)(pinkman.Result,error){
 if e:=i.Validate();e!=nil{return pinkman.Result{},e}
 if i.Target.Backend!=b.ID()||i.Target.Model==""||i.Target.Transport!=pinkman.TransportCommand{return pinkman.Result{},pinkman.ErrNoCompatibleTarget}
 if len(i.Messages)!=1||i.Messages[0].Role!=pinkman.RoleUser||len(i.Tools)>0||i.OutputFormat!=nil||i.MaxOutputTokens!=nil||i.Temperature!=nil||i.Continuation!=nil{return pinkman.Result{},pinkman.ErrUnsupported}
 t,e:=pinkman.VerifyTarget(ctx,b,i.Target,i.Requirements());if e!=nil{return pinkman.Result{},e}
 i.Target=t
 raw,e:=b.run(ctx,"run","--format","json","--model",i.Target.Model,"--",i.Messages[0].Text);if e!=nil{return pinkman.Result{},e};return parseEvents(raw)
}
func ParseModels(raw string)[]string{
 seen:=map[string]bool{};for _,line:=range strings.Split(raw,"\n"){s:=strings.TrimSpace(line);p,m,ok:=strings.Cut(s,"/");if !ok||p==""||m==""||strings.ContainsAny(s," \t\r")||strings.ContainsAny(p,":\\"){continue};seen[s]=true}
 var out []string;for s:=range seen{out=append(out,s)};sort.Strings(out);return out
}
func parseEvents(raw []byte)(pinkman.Result,error){
 var session,output,stepText string;finished:=false;active:=false
 status:=pinkman.StatusCompleted
 for _,line:=range bytes.Split(raw,[]byte("\n")){if len(bytes.TrimSpace(line))==0{continue}
 var e struct{Type string;SessionID string `json:"sessionID"`;Part struct{Type string;Text string;Reason string;SessionID string `json:"sessionID"`}}
 if json.Unmarshal(line,&e)!=nil||e.SessionID==""||e.Type==""{return pinkman.Result{},pinkman.ErrProtocol}
 if session==""{session=e.SessionID};if session!=e.SessionID{return pinkman.Result{},pinkman.ErrProtocol}
 if e.Part.SessionID!=""&&e.Part.SessionID!=session{return pinkman.Result{},pinkman.ErrProtocol}
 if finished{return pinkman.Result{},pinkman.ErrProtocol}
 switch e.Type{case "step_start":if active{return pinkman.Result{},pinkman.ErrProtocol};active=true;stepText=""
 case "text":if !active||e.Part.Type!="text"{return pinkman.Result{},pinkman.ErrProtocol};stepText+=e.Part.Text
 case "step_finish":if !active{return pinkman.Result{},pinkman.ErrProtocol};active=false;if e.Part.Reason=="stop"{output=stepText;finished=true}else if e.Part.Reason=="length" || e.Part.Reason=="content-filter"{output=stepText;status=pinkman.StatusIncomplete;finished=true}else if e.Part.Reason!="tool-calls"{return pinkman.Result{},pinkman.ErrProtocol}
 case "error":return pinkman.Result{},fmt.Errorf("opencode: execution failed")
 case "tool_use","reasoning":if !active{return pinkman.Result{},pinkman.ErrProtocol}
 default:return pinkman.Result{},pinkman.ErrProtocol}
 }
 if !finished||active||(status==pinkman.StatusCompleted&&output==""){return pinkman.Result{},pinkman.ErrProtocol}
 return pinkman.Result{Output:output,Status:status},nil
}
