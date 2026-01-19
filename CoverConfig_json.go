package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type CoverConfig_json struct {
}
func (json CoverConfig_json) Type() interface{} {
  var val CoverConfig
  return val
}
func (json CoverConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  CoverConfig_json_unmarshal(iter, out.(*CoverConfig))
}
func (json CoverConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  CoverConfig_json_marshal(stream, val.(CoverConfig))
}
func CoverConfig_json_unmarshal(iter *jsoniter.Iterator, out *CoverConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !CoverConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func CoverConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *CoverConfig) bool {
  if EntityConfig_json_unmarshal_field(iter, field, &out.EntityConfig) { return true }
  switch {
  case field == `cmd_t`:
    iter.ReadString(&(*out).CommandTopic)
    return true
  case field == `pl_open`:
    iter.ReadString(&(*out).PayloadOpen)
    return true
  case field == `pl_cls`:
    iter.ReadString(&(*out).PayloadClose)
    return true
  case field == `pl_stop`:
    iter.ReadString(&(*out).PayloadStop)
    return true
  case field == `state_open`:
    iter.ReadString(&(*out).StateOpen)
    return true
  case field == `state_closed`:
    iter.ReadString(&(*out).StateClosed)
    return true
  case field == `state_stopped`:
    iter.ReadString(&(*out).StateStopped)
    return true
  case field == `pos_t`:
    iter.ReadString(&(*out).PositionTopic)
    return true
  case field == `set_pos_t`:
    iter.ReadString(&(*out).SetPositionTopic)
    return true
  case field == `tilt_cmd_t`:
    iter.ReadString(&(*out).TiltCommandTopic)
    return true
  case field == `tilt_stat_t`:
    iter.ReadString(&(*out).TiltStatusTopic)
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
func CoverConfig_json_marshal(stream *jsoniter.Stream, val CoverConfig) {
    stream.WriteObjectHead()
    CoverConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func CoverConfig_json_marshal_field(stream *jsoniter.Stream, val CoverConfig) {
    EntityConfig_json_marshal_field(stream, val.EntityConfig)
    stream.WriteObjectField(`cmd_t`)
    stream.WriteString(val.CommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`pl_open`)
    stream.WriteString(val.PayloadOpen)
    stream.WriteMore()
    stream.WriteObjectField(`pl_cls`)
    stream.WriteString(val.PayloadClose)
    stream.WriteMore()
    stream.WriteObjectField(`pl_stop`)
    stream.WriteString(val.PayloadStop)
    stream.WriteMore()
    stream.WriteObjectField(`state_open`)
    stream.WriteString(val.StateOpen)
    stream.WriteMore()
    stream.WriteObjectField(`state_closed`)
    stream.WriteString(val.StateClosed)
    stream.WriteMore()
    stream.WriteObjectField(`state_stopped`)
    stream.WriteString(val.StateStopped)
    stream.WriteMore()
    stream.WriteObjectField(`pos_t`)
    stream.WriteString(val.PositionTopic)
    stream.WriteMore()
    stream.WriteObjectField(`set_pos_t`)
    stream.WriteString(val.SetPositionTopic)
    stream.WriteMore()
    stream.WriteObjectField(`tilt_cmd_t`)
    stream.WriteString(val.TiltCommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`tilt_stat_t`)
    stream.WriteString(val.TiltStatusTopic)
    stream.WriteMore()
    stream.WriteObjectField(`opt`)
    stream.WriteBool(val.Optimistic)
    stream.WriteMore()
    stream.WriteObjectField(`ret`)
    stream.WriteBool(val.Retain)
    stream.WriteMore()
}
