package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type ButtonConfig_json struct {
}
func (json ButtonConfig_json) Type() interface{} {
  var val ButtonConfig
  return val
}
func (json ButtonConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  ButtonConfig_json_unmarshal(iter, out.(*ButtonConfig))
}
func (json ButtonConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  ButtonConfig_json_marshal(stream, val.(ButtonConfig))
}
func ButtonConfig_json_unmarshal(iter *jsoniter.Iterator, out *ButtonConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !ButtonConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func ButtonConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *ButtonConfig) bool {
  if EntityConfig_json_unmarshal_field(iter, field, &out.EntityConfig) { return true }
  switch {
  case field == `cmd_t`:
    iter.ReadString(&(*out).CommandTopic)
    return true
  case field == `payload_press`:
    iter.ReadString(&(*out).PayloadPress)
    return true
  }
  return false
}
func ButtonConfig_json_marshal(stream *jsoniter.Stream, val ButtonConfig) {
    stream.WriteObjectHead()
    ButtonConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func ButtonConfig_json_marshal_field(stream *jsoniter.Stream, val ButtonConfig) {
    EntityConfig_json_marshal_field(stream, val.EntityConfig)
    stream.WriteObjectField(`cmd_t`)
    stream.WriteString(val.CommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`payload_press`)
    stream.WriteString(val.PayloadPress)
    stream.WriteMore()
}
