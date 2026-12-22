package pinkman

import (
 "context"
 "encoding/json"
 "errors"
 "fmt"
)

type Transport string
const (
 TransportResponses Transport = "responses"
 TransportChatCompletions Transport = "chat-completions"
 TransportCommand Transport = "command"
)
type Capability string
const (
 CapabilityText Capability = "text"
 CapabilityTools Capability = "tools"
 CapabilityCoding Capability = "coding"
 CapabilityStructuredOutput Capability = "structured-output"
)
type Target struct {
 Backend string
 Model string
 Transport Transport
 Capabilities []Capability
 Priority int
}
type RouteRequest struct {
 Backend string
 Model string
 RequiredCapabilities []Capability
}
type Candidate struct { Target Target; Score int }
type Role string
const (
 RoleSystem Role = "system"
 RoleDeveloper Role = "developer"
 RoleUser Role = "user"
 RoleAssistant Role = "assistant"
 RoleTool Role = "tool"
)
type Message struct {
 Role Role
 Text string
 ToolCalls []ToolCall
 ToolCallID string
}
type Tool struct {
 Name string
 Description string
 Parameters json.RawMessage
}
type ToolCall struct {
 ID string
 Name string
 Arguments json.RawMessage
}
type Usage struct {
 InputTokens *int64
 OutputTokens *int64
 TotalTokens *int64
}
type Status string
const (
 StatusCompleted Status = "completed"
 StatusIncomplete Status = "incomplete"
 StatusFailed Status = "failed"
 StatusCanceled Status = "canceled"
 StatusRefused Status = "refused"
 StatusToolCalls Status = "tool_calls"
)
type OutputFormat struct {
 Name string
 Schema json.RawMessage
}
type Invocation struct {
 Target Target
 Messages []Message
 Tools []Tool
 OutputFormat *OutputFormat
 RequiredCapabilities []Capability
 MaxOutputTokens *int
 Temperature *float64
 // Continuation carries native history bound to the original target.
 Continuation *Continuation
}
type Result struct {
 Output string
 Status Status
 ToolCalls []ToolCall
 Usage *Usage
 Continuation *Continuation
 Raw json.RawMessage
}
var ErrUnsupported = errors.New("pinkman: unsupported capability")
var ErrInvalidInvocation = errors.New("pinkman: invalid invocation")
var ErrProtocol = errors.New("pinkman: invalid protocol response")

func (i Invocation) Requirements() []Capability {
 r := append([]Capability{CapabilityText}, i.RequiredCapabilities...)
 if i.OutputFormat!=nil { r=append(r,CapabilityStructuredOutput) }
 if len(i.Tools)>0 || i.Continuation!=nil { r=append(r,CapabilityTools) }
 for _, m := range i.Messages { if m.Role==RoleTool || len(m.ToolCalls)>0 { r=append(r,CapabilityTools); break } }
 return r
}
func (i Invocation) Validate() error {
 if len(i.Messages)==0 { return fmt.Errorf("%w: messages required",ErrInvalidInvocation) }
 if i.MaxOutputTokens!=nil && *i.MaxOutputTokens<=0 { return ErrInvalidInvocation }
 for _,m:=range i.Messages {
  switch m.Role {
  case RoleSystem,RoleDeveloper,RoleUser,RoleAssistant,RoleTool:
  default: return ErrInvalidInvocation
  }
  if m.Role==RoleTool && m.ToolCallID=="" { return ErrInvalidInvocation }
  for _,c:=range m.ToolCalls { if m.Role!=RoleAssistant || c.ID=="" || c.Name=="" || !json.Valid(c.Arguments) { return ErrInvalidInvocation } }
 }
 seen:=map[string]bool{}
 for _,t:=range i.Tools { if t.Name=="" || seen[t.Name] || !json.Valid(t.Parameters) { return ErrInvalidInvocation }; seen[t.Name]=true }
 if i.OutputFormat!=nil { if i.OutputFormat.Name=="" || !json.Valid(i.OutputFormat.Schema) { return ErrInvalidInvocation } }
 if i.Continuation!=nil { if _,e:=i.Continuation.Resume(i.Target,i.Messages);e!=nil{return e} } else if e:=ValidateHistory(i.Messages);e!=nil{return e}
 return nil
}
func EffectiveCapabilities(declared, supported []Capability) []Capability {
 var out []Capability
 for _,c:=range supported { if hasAll(declared,[]Capability{c}) { out=append(out,c) } }
 return out
}
// Backend implementations must validate the exact discovered target and all invocation
// requirements before execution. VerifyTarget provides the shared implementation.
// Catalog does not repeat discovery performed by Execute.
type Backend interface {
 ID() string
 Discover(context.Context) ([]Target,error)
 Execute(context.Context,Invocation) (Result,error)
}
// DefaultTargetProvider must return an explicit default verified against current discovery.
type DefaultTargetProvider interface { DefaultTarget(context.Context) (Target,error) }
