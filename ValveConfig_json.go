package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type ValveConfig_json struct {
}
func (json ValveConfig_json) Type() interface{} {
  var val ValveConfig
  return val
}
func (json ValveConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  ValveConfig_json_unmarshal(iter, out.(*ValveConfig))
}
func (json ValveConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  ValveConfig_json_marshal(stream, val.(ValveConfig))
}
func ValveConfig_json_unmarshal(iter *jsoniter.Iterator, out *ValveConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !ValveConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func ValveConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *ValveConfig) bool {
  if EntityConfig_json_unmarshal_field(iter, field, &out.EntityConfig) { return true }
  switch {
  case field == `cmd_t`:
    iter.ReadString(&(*out).CommandTopic)
    return true
  case field == `pl_cls`:
    iter.ReadString(&(*out).PayloadClose)
    return true
  case field == `pl_open`:
    iter.ReadString(&(*out).PayloadOpen)
    return true
  case field == `pl_stop`:
    iter.ReadString(&(*out).PayloadStop)
    return true
  case field == `pos_t`:
    iter.ReadString(&(*out).PositionTopic)
    return true
  case field == `set_pos_t`:
    iter.ReadString(&(*out).SetPositionTopic)
    return true
  case field == `stat_closed`:
    iter.ReadString(&(*out).StateClosed)
    return true
  case field == `stat_closing`:
    iter.ReadString(&(*out).StateClosing)
    return true
  case field == `stat_open`:
    iter.ReadString(&(*out).StateOpen)
    return true
  case field == `stat_opening`:
    iter.ReadString(&(*out).StateOpening)
    return true
  case field == `stat_t`:
    iter.ReadString(&(*out).StateTopic)
    return true
  case field == `opt`:
    iter.ReadBool(&(*out).Optimistic)
    return true
  case field == `ret`:
    iter.ReadBool(&(*out).Retain)
    return true
  case field == `reports_position`:
    iter.ReadBool(&(*out).ReportsPosition)
    return true
  }
  return false
}
func ValveConfig_json_marshal(stream *jsoniter.Stream, val ValveConfig) {
    stream.WriteObjectHead()
    ValveConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func ValveConfig_json_marshal_field(stream *jsoniter.Stream, val ValveConfig) {
    EntityConfig_json_marshal_field(stream, val.EntityConfig)
    stream.WriteObjectField(`cmd_t`)
    stream.WriteString(val.CommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`pl_cls`)
    stream.WriteString(val.PayloadClose)
    stream.WriteMore()
    stream.WriteObjectField(`pl_open`)
    stream.WriteString(val.PayloadOpen)
    stream.WriteMore()
    stream.WriteObjectField(`pl_stop`)
    stream.WriteString(val.PayloadStop)
    stream.WriteMore()
    stream.WriteObjectField(`pos_t`)
    stream.WriteString(val.PositionTopic)
    stream.WriteMore()
    stream.WriteObjectField(`set_pos_t`)
    stream.WriteString(val.SetPositionTopic)
    stream.WriteMore()
    stream.WriteObjectField(`stat_closed`)
    stream.WriteString(val.StateClosed)
    stream.WriteMore()
    stream.WriteObjectField(`stat_closing`)
    stream.WriteString(val.StateClosing)
    stream.WriteMore()
    stream.WriteObjectField(`stat_open`)
    stream.WriteString(val.StateOpen)
    stream.WriteMore()
    stream.WriteObjectField(`stat_opening`)
    stream.WriteString(val.StateOpening)
    stream.WriteMore()
    stream.WriteObjectField(`stat_t`)
    stream.WriteString(val.StateTopic)
    stream.WriteMore()
    stream.WriteObjectField(`opt`)
    stream.WriteBool(val.Optimistic)
    stream.WriteMore()
    stream.WriteObjectField(`ret`)
    stream.WriteBool(val.Retain)
    stream.WriteMore()
    stream.WriteObjectField(`reports_position`)
    stream.WriteBool(val.ReportsPosition)
    stream.WriteMore()
}
