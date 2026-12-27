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
// compiledSchemas are scoped to one invocation and shared by request and result validation.
type compiledSchemas struct {
 output *jsonschema.Schema
 tools map[string]*jsonschema.Schema
}
func compileSchemas(i pinkman.Invocation)(compiledSchemas,error){
 c:=compiledSchemas{tools:make(map[string]*jsonschema.Schema,len(i.Tools))}
 if i.OutputFormat!=nil{
  s,e:=compileSchema(i.OutputFormat.Schema);if e!=nil{return compiledSchemas{},e};c.output=s
 }
 for _,t:=range i.Tools{
  s,e:=compileSchema(t.Parameters);if e!=nil{return compiledSchemas{},e};c.tools[t.Name]=s
 }
 return c,nil
}
func validateJSON(schema *jsonschema.Schema,raw []byte)error{
 if !json.Valid(raw){return protocolError("result is not valid JSON")}
 var value any
 dec:=json.NewDecoder(bytes.NewReader(raw));dec.UseNumber()
 if dec.Decode(&value)!=nil || schema.Validate(value)!=nil{return protocolError("result does not satisfy its declared JSON schema")}
 return nil
}
func(c compiledSchemas)validateResult(r pinkman.Result)error{
 if r.Status==pinkman.StatusCompleted && c.output!=nil{
  if e:=validateJSON(c.output,[]byte(r.Output));e!=nil{return fmt.Errorf("structured output: %w",e)}
 }
 if r.Status!=pinkman.StatusToolCalls{return nil}
 seen:=map[string]bool{}
 for _,call:=range r.ToolCalls{
  if seen[call.ID]{return protocolError("response reuses a tool call ID")};seen[call.ID]=true
  s,ok:=c.tools[call.Name];if !ok{return protocolError("response requests an undeclared tool")}
  if e:=validateJSON(s,call.Arguments);e!=nil{return fmt.Errorf("tool arguments: %w",e)}
 }
 return nil
}
