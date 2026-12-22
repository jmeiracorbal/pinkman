package openai
import (
 "context"
 "encoding/json"
 "net/http"
 "github.com/jmeiracorbal/pinkman"
)
type chatFunction struct { Name string `json:"name"`; Arguments string `json:"arguments"` }
type chatCall struct{ ID string `json:"id"`; Type string `json:"type"`; Function chatFunction `json:"function"` }
func(b *Backend)chat(ctx context.Context,i pinkman.Invocation)(pinkman.Result,error){
 if len(i.NativeContinuation)>0{return pinkman.Result{},pinkman.ErrUnsupported}
 ms:=[]any{}
 for _,m:=range i.Messages{v:=map[string]any{"role":m.Role,"content":m.Text};if m.Role==pinkman.RoleTool{v["tool_call_id"]=m.ToolCallID};if len(m.ToolCalls)>0{cs:=[]chatCall{};for _,c:=range m.ToolCalls{cs=append(cs,chatCall{ID:c.ID,Type:"function",Function:chatFunction{Name:c.Name,Arguments:string(c.Arguments)}})};v["tool_calls"]=cs};ms=append(ms,v)}
 p:=map[string]any{"model":i.Target.Model,"messages":ms,"n":1}
 if i.MaxOutputTokens!=nil{p["max_completion_tokens"]=i.MaxOutputTokens};if i.Temperature!=nil{p["temperature"]=i.Temperature}
 if i.OutputFormat!=nil{p["response_format"]=map[string]any{"type":"json_schema","json_schema":map[string]any{"name":i.OutputFormat.Name,"schema":i.OutputFormat.Schema,"strict":true}}}
 if len(i.Tools)>0{ts:=[]any{};for _,t:=range i.Tools{ts=append(ts,map[string]any{"type":"function","function":map[string]any{"name":t.Name,"description":t.Description,"parameters":t.Parameters}})};p["tools"]=ts}
 raw,e:=b.request(ctx,http.MethodPost,"/chat/completions",p);if e!=nil{return pinkman.Result{},e}
 var v struct{Choices []struct{Finish string `json:"finish_reason"`;Message struct{Role string;Content *string;Refusal *string;Calls []chatCall `json:"tool_calls"`}};Usage *struct{Input *int64 `json:"prompt_tokens"`;Output *int64 `json:"completion_tokens"`;Total *int64 `json:"total_tokens"`}}
 if json.Unmarshal(raw,&v)!=nil || len(v.Choices)!=1{return pinkman.Result{},pinkman.ErrProtocol}
 c:=v.Choices[0];if c.Message.Role!="assistant"{return pinkman.Result{},pinkman.ErrProtocol}
 r:=pinkman.Result{Raw:raw};if c.Message.Content!=nil{r.Output=*c.Message.Content}
 if v.Usage!=nil{r.Usage=&pinkman.Usage{InputTokens:v.Usage.Input,OutputTokens:v.Usage.Output,TotalTokens:v.Usage.Total}}
 for _,call:=range c.Message.Calls{if call.Type!="function"||call.ID==""||call.Function.Name==""||!json.Valid([]byte(call.Function.Arguments)){return pinkman.Result{},pinkman.ErrProtocol};r.ToolCalls=append(r.ToolCalls,pinkman.ToolCall{ID:call.ID,Name:call.Function.Name,Arguments:json.RawMessage(call.Function.Arguments)})}
 switch c.Finish{case "stop":r.Status=pinkman.StatusCompleted;if len(r.ToolCalls)>0{return pinkman.Result{},pinkman.ErrProtocol};if c.Message.Refusal!=nil && *c.Message.Refusal!=""{r.Status=pinkman.StatusRefused}else if r.Output==""{return pinkman.Result{},pinkman.ErrProtocol}
 case "length":r.Status=pinkman.StatusIncomplete
 case "content_filter":r.Status=pinkman.StatusRefused
 case "tool_calls":if len(r.ToolCalls)==0{return pinkman.Result{},pinkman.ErrProtocol};r.Status=pinkman.StatusToolCalls
 default:return pinkman.Result{},pinkman.ErrProtocol}
 return r,nil
}
