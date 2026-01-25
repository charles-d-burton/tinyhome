package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type LawnMowerConfig_json struct {
}
func (json LawnMowerConfig_json) Type() interface{} {
  var val LawnMowerConfig
  return val
}
func (json LawnMowerConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  LawnMowerConfig_json_unmarshal(iter, out.(*LawnMowerConfig))
}
func (json LawnMowerConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  LawnMowerConfig_json_marshal(stream, val.(LawnMowerConfig))
}
func LawnMowerConfig_json_unmarshal(iter *jsoniter.Iterator, out *LawnMowerConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !LawnMowerConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func LawnMowerConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *LawnMowerConfig) bool {
  if EntityConfig_json_unmarshal_field(iter, field, &out.EntityConfig) { return true }
  switch {
  case field == `act_stat_t`:
    iter.ReadString(&(*out).ActivityStateTopic)
    return true
  case field == `dock_cmd_t`:
    iter.ReadString(&(*out).DockCommandTopic)
    return true
  case field == `pause_cmd_t`:
    iter.ReadString(&(*out).PauseCommandTopic)
    return true
  case field == `start_mow_cmd_t`:
    iter.ReadString(&(*out).StartMowingCommandTopic)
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
func LawnMowerConfig_json_marshal(stream *jsoniter.Stream, val LawnMowerConfig) {
    stream.WriteObjectHead()
    LawnMowerConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func LawnMowerConfig_json_marshal_field(stream *jsoniter.Stream, val LawnMowerConfig) {
    EntityConfig_json_marshal_field(stream, val.EntityConfig)
    stream.WriteObjectField(`act_stat_t`)
    stream.WriteString(val.ActivityStateTopic)
    stream.WriteMore()
    stream.WriteObjectField(`dock_cmd_t`)
    stream.WriteString(val.DockCommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`pause_cmd_t`)
    stream.WriteString(val.PauseCommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`start_mow_cmd_t`)
    stream.WriteString(val.StartMowingCommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`opt`)
    stream.WriteBool(val.Optimistic)
    stream.WriteMore()
    stream.WriteObjectField(`ret`)
    stream.WriteBool(val.Retain)
    stream.WriteMore()
}
