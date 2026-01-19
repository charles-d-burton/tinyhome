package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type SwitchConfig_json struct {
}
func (json SwitchConfig_json) Type() interface{} {
  var val SwitchConfig
  return val
}
func (json SwitchConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  SwitchConfig_json_unmarshal(iter, out.(*SwitchConfig))
}
func (json SwitchConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  SwitchConfig_json_marshal(stream, val.(SwitchConfig))
}
func SwitchConfig_json_unmarshal(iter *jsoniter.Iterator, out *SwitchConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !SwitchConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func SwitchConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *SwitchConfig) bool {
  if EntityConfig_json_unmarshal_field(iter, field, &out.EntityConfig) { return true }
  switch {
  case field == `cmd_t`:
    iter.ReadString(&(*out).CommandTopic)
    return true
  case field == `pl_off`:
    iter.ReadString(&(*out).PayloadOff)
    return true
  case field == `pl_on`:
    iter.ReadString(&(*out).PayloadOn)
    return true
  case field == `stat_off`:
    iter.ReadString(&(*out).StateOff)
    return true
  case field == `stat_on`:
    iter.ReadString(&(*out).StateOn)
    return true
  case field == `opt`:
    iter.ReadBool(&(*out).Optimistic)
    return true
  case field == `ret`:
    iter.ReadBool(&(*out).Retain)
    return true
  }
  return false
}
func SwitchConfig_json_marshal(stream *jsoniter.Stream, val SwitchConfig) {
    stream.WriteObjectHead()
    SwitchConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func SwitchConfig_json_marshal_field(stream *jsoniter.Stream, val SwitchConfig) {
    EntityConfig_json_marshal_field(stream, val.EntityConfig)
    stream.WriteObjectField(`cmd_t`)
    stream.WriteString(val.CommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`pl_off`)
    stream.WriteString(val.PayloadOff)
    stream.WriteMore()
    stream.WriteObjectField(`pl_on`)
    stream.WriteString(val.PayloadOn)
    stream.WriteMore()
    stream.WriteObjectField(`stat_off`)
    stream.WriteString(val.StateOff)
    stream.WriteMore()
    stream.WriteObjectField(`stat_on`)
    stream.WriteString(val.StateOn)
    stream.WriteMore()
    stream.WriteObjectField(`opt`)
    stream.WriteBool(val.Optimistic)
    stream.WriteMore()
    stream.WriteObjectField(`ret`)
    stream.WriteBool(val.Retain)
    stream.WriteMore()
}
