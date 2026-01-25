package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type FanConfig_json struct {
}
func (json FanConfig_json) Type() interface{} {
  var val FanConfig
  return val
}
func (json FanConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  FanConfig_json_unmarshal(iter, out.(*FanConfig))
}
func (json FanConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  FanConfig_json_marshal(stream, val.(FanConfig))
}
func FanConfig_json_unmarshal(iter *jsoniter.Iterator, out *FanConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !FanConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func FanConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *FanConfig) bool {
  if EntityConfig_json_unmarshal_field(iter, field, &out.EntityConfig) { return true }
  switch {
  case field == `cmd_t`:
    iter.ReadString(&(*out).CommandTopic)
    return true
  case field == `pct_cmd_t`:
    iter.ReadString(&(*out).PercentageCommandTopic)
    return true
  case field == `pct_stat_t`:
    iter.ReadString(&(*out).PercentageStateTopic)
    return true
  case field == `pres_mode_cmd_t`:
    iter.ReadString(&(*out).PresetModeCommandTopic)
    return true
  case field == `pres_mode_stat_t`:
    iter.ReadString(&(*out).PresetModeStateTopic)
    return true
  case field == `osc_cmd_t`:
    iter.ReadString(&(*out).OscillateCommandTopic)
    return true
  case field == `osc_stat_t`:
    iter.ReadString(&(*out).OscillateStateTopic)
    return true
  case field == `pl_off`:
    iter.ReadString(&(*out).PayloadOff)
    return true
  case field == `pl_on`:
    iter.ReadString(&(*out).PayloadOn)
    return true
  case field == `pl_osc_off`:
    iter.ReadString(&(*out).PayloadOscillateOff)
    return true
  case field == `pl_osc_on`:
    iter.ReadString(&(*out).PayloadOscillateOn)
    return true
  case field == `pl_rst_pct`:
    iter.ReadString(&(*out).PayloadResetPercentage)
    return true
  case field == `spd_rng_min`:
    iter.ReadInt(&(*out).SpeedRangeMin)
    return true
  case field == `spd_rng_max`:
    iter.ReadInt(&(*out).SpeedRangeMax)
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
func FanConfig_json_marshal(stream *jsoniter.Stream, val FanConfig) {
    stream.WriteObjectHead()
    FanConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func FanConfig_json_marshal_field(stream *jsoniter.Stream, val FanConfig) {
    EntityConfig_json_marshal_field(stream, val.EntityConfig)
    stream.WriteObjectField(`cmd_t`)
    stream.WriteString(val.CommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`pct_cmd_t`)
    stream.WriteString(val.PercentageCommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`pct_stat_t`)
    stream.WriteString(val.PercentageStateTopic)
    stream.WriteMore()
    stream.WriteObjectField(`pres_mode_cmd_t`)
    stream.WriteString(val.PresetModeCommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`pres_mode_stat_t`)
    stream.WriteString(val.PresetModeStateTopic)
    stream.WriteMore()
    stream.WriteObjectField(`osc_cmd_t`)
    stream.WriteString(val.OscillateCommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`osc_stat_t`)
    stream.WriteString(val.OscillateStateTopic)
    stream.WriteMore()
    stream.WriteObjectField(`pl_off`)
    stream.WriteString(val.PayloadOff)
    stream.WriteMore()
    stream.WriteObjectField(`pl_on`)
    stream.WriteString(val.PayloadOn)
    stream.WriteMore()
    stream.WriteObjectField(`pl_osc_off`)
    stream.WriteString(val.PayloadOscillateOff)
    stream.WriteMore()
    stream.WriteObjectField(`pl_osc_on`)
    stream.WriteString(val.PayloadOscillateOn)
    stream.WriteMore()
    stream.WriteObjectField(`pl_rst_pct`)
    stream.WriteString(val.PayloadResetPercentage)
    stream.WriteMore()
    stream.WriteObjectField(`spd_rng_min`)
    stream.WriteInt(val.SpeedRangeMin)
    stream.WriteMore()
    stream.WriteObjectField(`spd_rng_max`)
    stream.WriteInt(val.SpeedRangeMax)
    stream.WriteMore()
    stream.WriteObjectField(`opt`)
    stream.WriteBool(val.Optimistic)
    stream.WriteMore()
    stream.WriteObjectField(`ret`)
    stream.WriteBool(val.Retain)
    stream.WriteMore()
}
