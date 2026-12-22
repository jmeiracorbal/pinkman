package openai

import (
 "bytes"
 "encoding/json"
 "fmt"

 "github.com/jmeiracorbal/pinkman"
 "github.com/santhosh-tekuri/jsonschema/v6"
)

func compileSchema(raw json.RawMessage) (*jsonschema.Schema,error) {
 var doc any
 dec:=json.NewDecoder(bytes.NewReader(raw))
 dec.UseNumber()
 if err:=dec.Decode(&doc);err!=nil{return nil,pinkman.ErrInvalidInvocation}
 compiler:=jsonschema.NewCompiler()
 // Only the supplied schema and built-in metaschemas may be loaded.
 compiler.UseLoader(denyExternalLoader{})
 if err:=compiler.AddResource("urn:pinkman:schema",doc);err!=nil{return nil,pinkman.ErrInvalidInvocation}
 schema,err:=compiler.Compile("urn:pinkman:schema")
 if err!=nil{return nil,pinkman.ErrInvalidInvocation}
 return schema,nil
}
type denyExternalLoader struct{}
func(denyExternalLoader)Load(string)(any,error){return nil,fmt.Errorf("external schema references are disabled")}
func validateSchemas(i pinkman.Invocation)error{
 if i.OutputFormat!=nil{if _,e:=compileSchema(i.OutputFormat.Schema);e!=nil{return e}}
 for _,t:=range i.Tools{if _,e:=compileSchema(t.Parameters);e!=nil{return e}}
 return nil
}
func validateJSON(schema *jsonschema.Schema,raw []byte)error{
 if !json.Valid(raw){return pinkman.ErrProtocol}
 var value any
 dec:=json.NewDecoder(bytes.NewReader(raw));dec.UseNumber()
 if dec.Decode(&value)!=nil || schema.Validate(value)!=nil{return pinkman.ErrProtocol}
 return nil
}
func validateResult(i pinkman.Invocation,r pinkman.Result)error{
 if r.Status==pinkman.StatusCompleted && i.OutputFormat!=nil{
  s,e:=compileSchema(i.OutputFormat.Schema);if e!=nil{return e}
  if e=validateJSON(s,[]byte(r.Output));e!=nil{return e}
 }
 if r.Status!=pinkman.StatusToolCalls{return nil}
 seen:=map[string]bool{}
 for _,call:=range r.ToolCalls{
  if seen[call.ID]{return pinkman.ErrProtocol};seen[call.ID]=true
  found:=false
  for _,tool:=range i.Tools{if tool.Name==call.Name{
    found=true;s,e:=compileSchema(tool.Parameters);if e!=nil{return e}
    if e=validateJSON(s,call.Arguments);e!=nil{return e};break
  }}
  if !found{return pinkman.ErrProtocol}
 }
 return nil
}
