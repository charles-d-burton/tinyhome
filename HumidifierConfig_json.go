package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type HumidifierConfig_json struct {
}
func (json HumidifierConfig_json) Type() interface{} {
  var val HumidifierConfig
  return val
}
func (json HumidifierConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  HumidifierConfig_json_unmarshal(iter, out.(*HumidifierConfig))
}
func (json HumidifierConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  HumidifierConfig_json_marshal(stream, val.(HumidifierConfig))
}
func HumidifierConfig_json_unmarshal(iter *jsoniter.Iterator, out *HumidifierConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !HumidifierConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func HumidifierConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *HumidifierConfig) bool {
  if EntityConfig_json_unmarshal_field(iter, field, &out.EntityConfig) { return true }
  switch {
  case field == `cmd_t`:
    iter.ReadString(&(*out).CommandTopic)
    return true
  case field == `tar_hum_cmd_t`:
    iter.ReadString(&(*out).TargetHumidityCommandTopic)
    return true
  case field == `tar_hum_stat_t`:
    iter.ReadString(&(*out).TargetHumidityStateTopic)
    return true
  case field == `mode_cmd_t`:
    iter.ReadString(&(*out).ModeCommandTopic)
    return true
  case field == `mode_stat_t`:
    iter.ReadString(&(*out).ModeStateTopic)
    return true
  case field == `min_hum`:
    iter.ReadInt(&(*out).MinHumidity)
    return true
  case field == `max_hum`:
    iter.ReadInt(&(*out).MaxHumidity)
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
  }
  return false
}
func HumidifierConfig_json_marshal(stream *jsoniter.Stream, val HumidifierConfig) {
    stream.WriteObjectHead()
    HumidifierConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func HumidifierConfig_json_marshal_field(stream *jsoniter.Stream, val HumidifierConfig) {
    EntityConfig_json_marshal_field(stream, val.EntityConfig)
    stream.WriteObjectField(`cmd_t`)
    stream.WriteString(val.CommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`tar_hum_cmd_t`)
    stream.WriteString(val.TargetHumidityCommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`tar_hum_stat_t`)
    stream.WriteString(val.TargetHumidityStateTopic)
    stream.WriteMore()
    stream.WriteObjectField(`mode_cmd_t`)
    stream.WriteString(val.ModeCommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`mode_stat_t`)
    stream.WriteString(val.ModeStateTopic)
    stream.WriteMore()
    stream.WriteObjectField(`min_hum`)
    stream.WriteInt(val.MinHumidity)
    stream.WriteMore()
    stream.WriteObjectField(`max_hum`)
    stream.WriteInt(val.MaxHumidity)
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
}
