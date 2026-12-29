package pinkman

import(
 "context"
 "encoding/json"
 "errors"
 "testing"
)

type toolChoiceFixture struct{}
func(toolChoiceFixture)ID()string{return "test"}
func(toolChoiceFixture)Discover(context.Context)([]Target,error){return nil,nil}
func(toolChoiceFixture)Execute(context.Context,Invocation)(Result,error){return Result{Status:StatusCompleted,Output:"done"},nil}

func TestToolChoiceValidationAcrossBackendContract(t *testing.T){
 i:=Invocation{Target:Target{Backend:"test",Model:"model",Transport:TransportResponses},Messages:[]Message{{Role:RoleUser,Text:"read"}},ToolChoice:ToolChoiceRequired}
 if !errors.Is(i.Validate(),ErrInvalidInvocation){t.Fatal("required without declared tools")}
 i.Tools=[]Tool{{Name:"read",Parameters:json.RawMessage(`{"type":"object"}`)}}
 i.ToolChoice="unknown"
 if !errors.Is(i.Validate(),ErrInvalidInvocation){t.Fatal("unknown selection accepted")}
 i.ToolChoice=ToolChoiceRequired
 c,err:=NewCatalog(toolChoiceFixture{});if err!=nil{t.Fatal(err)}
 if _,err:=c.Execute(context.Background(),i);!errors.Is(err,ErrProtocol){t.Fatalf("backend ignored required call: %v",err)}
 i.ToolChoice=ToolChoiceAuto
 if _,err:=c.Execute(context.Background(),i);err!=nil{t.Fatal(err)}
}
