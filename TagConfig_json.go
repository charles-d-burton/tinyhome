package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type TagConfig_json struct {
}
func (json TagConfig_json) Type() interface{} {
  var val TagConfig
  return val
}
func (json TagConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  TagConfig_json_unmarshal(iter, out.(*TagConfig))
}
func (json TagConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  TagConfig_json_marshal(stream, val.(TagConfig))
}
func TagConfig_json_unmarshal(iter *jsoniter.Iterator, out *TagConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !TagConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func TagConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *TagConfig) bool {
  switch {
  case field == `topic`:
    iter.ReadString(&(*out).Topic)
    return true
  case field == `val_tpl`:
    iter.ReadString(&(*out).ValueTemplate)
    return true
  case field == `dev`:
    Device_json_unmarshal(iter, &(*out).Device)
    return true
  }
  return false
}
func TagConfig_json_marshal(stream *jsoniter.Stream, val TagConfig) {
    stream.WriteObjectHead()
    TagConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func TagConfig_json_marshal_field(stream *jsoniter.Stream, val TagConfig) {
    stream.WriteObjectField(`topic`)
    stream.WriteString(val.Topic)
    stream.WriteMore()
    stream.WriteObjectField(`val_tpl`)
    stream.WriteString(val.ValueTemplate)
    stream.WriteMore()
    stream.WriteObjectField(`dev`)
    Device_json_marshal(stream, val.Device)
    stream.WriteMore()
}
