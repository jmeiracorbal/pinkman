package pinkman

import (
 "context"
 "fmt"
 "reflect"
 "sort"
 "strings"
)
type Discovery struct { Targets []Target; Errors map[string]error }
type Catalog struct { backends map[string]Backend }
func NewCatalog(backends ...Backend)(*Catalog,error){
 c:=&Catalog{backends:make(map[string]Backend)}
 for _,b:=range backends {
  if b==nil || strings.TrimSpace(b.ID())=="" {return nil,fmt.Errorf("pinkman: invalid backend")}
  if _,ok:=c.backends[b.ID()];ok{return nil,fmt.Errorf("pinkman: duplicate backend")}
  c.backends[b.ID()]=b
 }
 return c,nil
}
func discover(ctx context.Context,b Backend)([]Target,error){
 ts,err:=b.Discover(ctx); if err!=nil{return nil,err}
 seen:=map[string]Target{}
 for _,t:=range ts{
  if t.Backend!=b.ID() || strings.TrimSpace(t.Model)=="" || t.Transport=="" {return nil,ErrProtocol}
  if old,ok:=seen[t.Model];ok && !reflect.DeepEqual(old,t){return nil,ErrProtocol}
  seen[t.Model]=t
 }
 out:=make([]Target,0,len(seen))
 for _,t:=range seen{out=append(out,t)}
 sort.Slice(out,func(i,j int)bool{return out[i].Model<out[j].Model})
 return out,nil
}
func(c *Catalog)Discover(ctx context.Context)Discovery{
 d:=Discovery{Errors:map[string]error{}}
 ids:=make([]string,0,len(c.backends));for id:=range c.backends{ids=append(ids,id)};sort.Strings(ids)
 for _,id:=range ids{ts,e:=discover(ctx,c.backends[id]);if e!=nil{d.Errors[id]=e;continue};d.Targets=append(d.Targets,ts...)}
 return d
}
func(c *Catalog)DefaultTarget(ctx context.Context,id string)(Target,error){
 b,ok:=c.backends[id];if !ok{return Target{},ErrNoCompatibleTarget}
 p,ok:=b.(DefaultTargetProvider);if !ok{return Target{},ErrNoCompatibleTarget}
 t,e:=p.DefaultTarget(ctx);if e!=nil{return Target{},e}
 if t.Backend!=id || strings.TrimSpace(t.Model)=="" || t.Transport==""{return Target{},ErrProtocol}
 return t,nil
}
// VerifyTarget refreshes discovery and checks the requested identity and capabilities.
func VerifyTarget(ctx context.Context,b Backend,want Target,required []Capability)(Target,error){
 ts,e:=discover(ctx,b);if e!=nil{return Target{},e}
 for _,t:=range ts{if t.Backend==want.Backend && t.Model==want.Model && t.Transport==want.Transport{
  if !hasAll(t.Capabilities,required){return Target{},ErrUnsupported};return t,nil
 }}
 return Target{},ErrNoCompatibleTarget
}
func(c *Catalog)Execute(ctx context.Context,i Invocation)(Result,error){
 if e:=i.Validate();e!=nil{return Result{},e}
 b,ok:=c.backends[i.Target.Backend];if !ok{return Result{},ErrNoCompatibleTarget}
 if strings.TrimSpace(i.Target.Model)==""||i.Target.Transport==""{return Result{},ErrNoCompatibleTarget}
 r,e:=b.Execute(ctx,i);if e!=nil{return Result{},e}
 if e:=i.ValidateToolChoiceResult(r);e!=nil{return Result{},e}
 return r,nil
}
