package opencode
import "testing"
func TestFinalStep(t *testing.T){
 raw:=[]byte("{\"type\":\"step_start\",\"sessionID\":\"s\"}\n{\"type\":\"text\",\"sessionID\":\"s\",\"part\":{\"type\":\"text\",\"text\":\"hello\"}}\n{\"type\":\"step_finish\",\"sessionID\":\"s\",\"part\":{\"reason\":\"stop\"}}")
 r,e:=parseEvents(raw);if e!=nil||r.Output!="hello"{t.Fatalf("output %q, error %v",r.Output,e)}
 if _,e=parseEvents([]byte("not json"));e==nil{t.Fatal("expected protocol error")}
}
