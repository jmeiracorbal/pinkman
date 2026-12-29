package openai

import (
 "context"
 "encoding/json"
 "net/http"
 "github.com/jmeiracorbal/pinkman"
)
type responseItem struct {
 Type string `json:"type"`
 Role string `json:"role"`
 CallID string `json:"call_id"`
 Name string `json:"name"`
 Arguments string `json:"arguments"`
 Content []struct{Type string;Text string} `json:"content"`
}
func(b *Backend)responses(ctx context.Context,i pinkman.Invocation)(pinkman.Result,error){
 input:=[]any{}
 if i.Continuation!=nil{history,e:=i.Continuation.Resume(i.Target,i.Messages);if e!=nil{return pinkman.Result{},e};var items []json.RawMessage;if json.Unmarshal(history,&items)!=nil{return pinkman.Result{},pinkman.ErrInvalidInvocation};for _,item:=range items{input=append(input,item)}}
 for _,m:=range i.Messages{
 if m.Role==pinkman.RoleTool{input=append(input,map[string]any{"type":"function_call_output","call_id":m.ToolCallID,"output":m.Text});continue}
 if m.Text!=""{input=append(input,map[string]any{"role":m.Role,"content":m.Text})}
 for _,c:=range m.ToolCalls{input=append(input,map[string]any{"type":"function_call","call_id":c.ID,"name":c.Name,"arguments":string(c.Arguments)})}
 }
 p:=map[string]any{"model":i.Target.Model,"input":input}
 if i.MaxOutputTokens!=nil{p["max_output_tokens"]=i.MaxOutputTokens};if i.Temperature!=nil{p["temperature"]=i.Temperature}
 if i.OutputFormat!=nil{p["text"]=map[string]any{"format":map[string]any{"type":"json_schema","name":i.OutputFormat.Name,"schema":i.OutputFormat.Schema,"strict":true}}}
 if i.ToolChoice!=""{p["tool_choice"]=i.ToolChoice}
 if len(i.Tools)>0{ts:=[]any{};for _,t:=range i.Tools{ts=append(ts,map[string]any{"type":"function","name":t.Name,"description":t.Description,"parameters":t.Parameters})};p["tools"]=ts}
 raw,e:=b.request(ctx,http.MethodPost,"/responses",p);if e!=nil{return pinkman.Result{},e}
 var v struct{Status string;Output []json.RawMessage;Usage *struct{Input *int64 `json:"input_tokens"`;Output *int64 `json:"output_tokens"`;Total *int64 `json:"total_tokens"`}}
 if json.Unmarshal(raw,&v)!=nil{return pinkman.Result{},protocolError("responses body does not match the response envelope")}
 r:=pinkman.Result{Raw:raw,Status:pinkman.Status(v.Status)}
 switch r.Status{case pinkman.StatusCompleted,pinkman.StatusIncomplete,pinkman.StatusFailed,pinkman.StatusCanceled:default:return pinkman.Result{},protocolError("responses status is unsupported")}
 if v.Usage!=nil{r.Usage=&pinkman.Usage{InputTokens:v.Usage.Input,OutputTokens:v.Usage.Output,TotalTokens:v.Usage.Total}}
 refused:=false
 for _,x:=range v.Output{var item responseItem;if json.Unmarshal(x,&item)!=nil || item.Type==""{return pinkman.Result{},protocolError("responses output item is invalid")}
 switch item.Type{case "message":if item.Role!="assistant"{return pinkman.Result{},protocolError("responses message role is not assistant")};for _,part:=range item.Content{switch part.Type{case "output_text":r.Output+=part.Text;case "refusal":refused=true}}
 case "function_call":if item.CallID==""||item.Name==""||!json.Valid([]byte(item.Arguments)){return pinkman.Result{},protocolError("responses function call is invalid")};r.ToolCalls=append(r.ToolCalls,pinkman.ToolCall{ID:item.CallID,Name:item.Name,Arguments:json.RawMessage(item.Arguments)})
 }}
 if r.Status==pinkman.StatusCompleted{if refused{r.Status=pinkman.StatusRefused}else if len(r.ToolCalls)>0{r.Status=pinkman.StatusToolCalls}else if r.Output==""{return pinkman.Result{},protocolError("completed response has neither text nor tool calls")}}
 if r.Status==pinkman.StatusToolCalls{continuation:=input;for _,x:=range v.Output{continuation=append(continuation,x)};history,e:=json.Marshal(continuation);if e!=nil{return pinkman.Result{},e};r.Continuation,e=pinkman.NewContinuation(i.Target,history,r.ToolCalls);if e!=nil{return pinkman.Result{},e}}
 return r,nil
}
