package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type NotifyConfig_json struct {
}
func (json NotifyConfig_json) Type() interface{} {
  var val NotifyConfig
  return val
}
func (json NotifyConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  NotifyConfig_json_unmarshal(iter, out.(*NotifyConfig))
}
func (json NotifyConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  NotifyConfig_json_marshal(stream, val.(NotifyConfig))
}
func NotifyConfig_json_unmarshal(iter *jsoniter.Iterator, out *NotifyConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !NotifyConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func NotifyConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *NotifyConfig) bool {
  if EntityConfig_json_unmarshal_field(iter, field, &out.EntityConfig) { return true }
  switch {
  case field == `cmd_t`:
    iter.ReadString(&(*out).CommandTopic)
    return true
  }
  return false
}
func NotifyConfig_json_marshal(stream *jsoniter.Stream, val NotifyConfig) {
    stream.WriteObjectHead()
    NotifyConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func NotifyConfig_json_marshal_field(stream *jsoniter.Stream, val NotifyConfig) {
    EntityConfig_json_marshal_field(stream, val.EntityConfig)
    stream.WriteObjectField(`cmd_t`)
    stream.WriteString(val.CommandTopic)
    stream.WriteMore()
}
