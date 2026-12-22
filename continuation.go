package pinkman

import "encoding/json"

// Continuation holds provider-native history and is not a wire format.
type Continuation struct {
 backend string
 model string
 transport Transport
 history json.RawMessage
 pending []string
}

// NewContinuation is used by adapters to bind native history to a target.
func NewContinuation(target Target, history json.RawMessage, calls []ToolCall) (*Continuation,error) {
 if target.Backend=="" || target.Model=="" || target.Transport=="" || !json.Valid(history) || len(calls)==0 { return nil,ErrProtocol }
 c:=&Continuation{backend:target.Backend,model:target.Model,transport:target.Transport,history:append(json.RawMessage(nil),history...)}
 seen:=map[string]bool{}
 for _,call:=range calls {
  if call.ID=="" || seen[call.ID] {return nil,ErrProtocol}
  seen[call.ID]=true
  c.pending=append(c.pending,call.ID)
 }
 return c,nil
}

func(c *Continuation)Matches(t Target)bool{
 return c!=nil && c.backend==t.Backend && c.model==t.Model && c.transport==t.Transport
}

// Resume validates the complete set of tool results and copies native history.
func(c *Continuation)Resume(t Target,messages []Message)(json.RawMessage,error){
 if !c.Matches(t)||len(messages)!=len(c.pending){return nil,ErrInvalidInvocation}
 pending:=map[string]bool{}
 for _,id:=range c.pending{pending[id]=true}
 for _,m:=range messages{
  if m.Role!=RoleTool||!pending[m.ToolCallID]||len(m.ToolCalls)!=0{return nil,ErrInvalidInvocation}
  delete(pending,m.ToolCallID)
 }
 return append(json.RawMessage(nil),c.history...),nil
}

// ValidateHistory checks explicit histories without opaque continuation.
func ValidateHistory(messages []Message)error{
 pending:=map[string]bool{}
 seen:=map[string]bool{}
 for _,m:=range messages{
  if m.Role==RoleTool{
   if !pending[m.ToolCallID]{return ErrInvalidInvocation}
   delete(pending,m.ToolCallID)
   continue
  }
  if len(pending)>0{return ErrInvalidInvocation}
  for _,c:=range m.ToolCalls{
   if m.Role!=RoleAssistant||c.ID==""||seen[c.ID]{return ErrInvalidInvocation}
   seen[c.ID]=true;pending[c.ID]=true
  }
 }
 if len(pending)>0{return ErrInvalidInvocation}
 return nil
}
