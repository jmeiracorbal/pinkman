package pinkman
import("encoding/json";"errors";"testing")
func TestContinuationCorrelation(t *testing.T){
 target:=Target{Backend:"b",Model:"m",Transport:TransportResponses}
 c,e:=NewContinuation(target,json.RawMessage("[]"),[]ToolCall{{ID:"a"},{ID:"b"}});if e!=nil{t.Fatal(e)}
 results:=[]Message{{Role:RoleTool,ToolCallID:"a"},{Role:RoleTool,ToolCallID:"b"}}
 if _,e=c.Resume(target,results);e!=nil{t.Fatal(e)}
 other:=target;other.Model="other"
 for _,tc:=range []struct{target Target;messages []Message}{{other,results},{target,results[:1]},{target,[]Message{results[0],results[0]}},{target,[]Message{results[0],{Role:RoleTool,ToolCallID:"unknown"}}}}{
  if _,e=c.Resume(tc.target,tc.messages);!errors.Is(e,ErrInvalidInvocation){t.Fatal("invalid continuation accepted")}
 }
}
func TestExplicitHistoryCorrelation(t *testing.T){
 history:=[]Message{{Role:RoleAssistant,ToolCalls:[]ToolCall{{ID:"a"}}},{Role:RoleTool,ToolCallID:"a"}}
 if e:=ValidateHistory(history);e!=nil{t.Fatal(e)}
 if e:=ValidateHistory(history[1:]);e==nil{t.Fatal("orphan result accepted")}
 if e:=ValidateHistory(history[:1]);e==nil{t.Fatal("missing result accepted")}
}
