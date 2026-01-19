package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type SceneConfig_json struct {
}
func (json SceneConfig_json) Type() interface{} {
  var val SceneConfig
  return val
}
func (json SceneConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  SceneConfig_json_unmarshal(iter, out.(*SceneConfig))
}
func (json SceneConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  SceneConfig_json_marshal(stream, val.(SceneConfig))
}
func SceneConfig_json_unmarshal(iter *jsoniter.Iterator, out *SceneConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !SceneConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func SceneConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *SceneConfig) bool {
  if EntityConfig_json_unmarshal_field(iter, field, &out.EntityConfig) { return true }
  switch {
  case field == `cmd_t`:
    iter.ReadString(&(*out).CommandTopic)
    return true
  case field == `pl_on`:
    iter.ReadString(&(*out).PayloadOn)
    return true
  }
  return false
}
func SceneConfig_json_marshal(stream *jsoniter.Stream, val SceneConfig) {
    stream.WriteObjectHead()
    SceneConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func SceneConfig_json_marshal_field(stream *jsoniter.Stream, val SceneConfig) {
    EntityConfig_json_marshal_field(stream, val.EntityConfig)
    stream.WriteObjectField(`cmd_t`)
    stream.WriteString(val.CommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`pl_on`)
    stream.WriteString(val.PayloadOn)
    stream.WriteMore()
}
