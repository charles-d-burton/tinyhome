package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type TextConfig_json struct {
}
func (json TextConfig_json) Type() interface{} {
  var val TextConfig
  return val
}
func (json TextConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  TextConfig_json_unmarshal(iter, out.(*TextConfig))
}
func (json TextConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  TextConfig_json_marshal(stream, val.(TextConfig))
}
func TextConfig_json_unmarshal(iter *jsoniter.Iterator, out *TextConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !TextConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func TextConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *TextConfig) bool {
  if EntityConfig_json_unmarshal_field(iter, field, &out.EntityConfig) { return true }
  switch {
  case field == `cmd_t`:
    iter.ReadString(&(*out).CommandTopic)
    return true
  case field == `cmd_tpl`:
    iter.ReadString(&(*out).CommandTemplate)
    return true
  case field == `min`:
    iter.ReadInt(&(*out).Min)
    return true
  case field == `max`:
    iter.ReadInt(&(*out).Max)
    return true
  case field == `mode`:
    iter.ReadString(&(*out).Mode)
    return true
  case field == `pattern`:
    iter.ReadString(&(*out).Pattern)
    return true
  }
  return false
}
func TextConfig_json_marshal(stream *jsoniter.Stream, val TextConfig) {
    stream.WriteObjectHead()
    TextConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func TextConfig_json_marshal_field(stream *jsoniter.Stream, val TextConfig) {
    EntityConfig_json_marshal_field(stream, val.EntityConfig)
    stream.WriteObjectField(`cmd_t`)
    stream.WriteString(val.CommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`cmd_tpl`)
    stream.WriteString(val.CommandTemplate)
    stream.WriteMore()
    stream.WriteObjectField(`min`)
    stream.WriteInt(val.Min)
    stream.WriteMore()
    stream.WriteObjectField(`max`)
    stream.WriteInt(val.Max)
    stream.WriteMore()
    stream.WriteObjectField(`mode`)
    stream.WriteString(val.Mode)
    stream.WriteMore()
    stream.WriteObjectField(`pattern`)
    stream.WriteString(val.Pattern)
    stream.WriteMore()
}
