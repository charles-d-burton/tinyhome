package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type ClimateConfig_json struct {
}
func (json ClimateConfig_json) Type() interface{} {
  var val ClimateConfig
  return val
}
func (json ClimateConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  ClimateConfig_json_unmarshal(iter, out.(*ClimateConfig))
}
func (json ClimateConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  ClimateConfig_json_marshal(stream, val.(ClimateConfig))
}
func ClimateConfig_json_unmarshal(iter *jsoniter.Iterator, out *ClimateConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !ClimateConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func ClimateConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *ClimateConfig) bool {
  if EntityConfig_json_unmarshal_field(iter, field, &out.EntityConfig) { return true }
  switch {
  case field == `act_t`:
    iter.ReadString(&(*out).ActionTopic)
    return true
  case field == `act_tpl`:
    iter.ReadString(&(*out).ActionTemplate)
    return true
  case field == `avty_mode`:
    iter.ReadString(&(*out).AvailabilityMode)
    return true
  case field == `curr_hum_t`:
    iter.ReadString(&(*out).CurrentHumidityTopic)
    return true
  case field == `curr_hum_tpl`:
    iter.ReadString(&(*out).CurrentHumidityTemplate)
    return true
  case field == `curr_temp_t`:
    iter.ReadString(&(*out).CurrentTemperatureTopic)
    return true
  case field == `curr_temp_tpl`:
    iter.ReadString(&(*out).CurrentTemperatureTemplate)
    return true
  case field == `temp_max`:
    iter.ReadFloat64(&(*out).MaxTemp)
    return true
  case field == `temp_min`:
    iter.ReadFloat64(&(*out).MinTemp)
    return true
  case field == `mode_cmd_t`:
    iter.ReadString(&(*out).ModeCommandTopic)
    return true
  case field == `mode_stat_t`:
    iter.ReadString(&(*out).ModeStateTopic)
    return true
  case field == `pres_mode_cmd_t`:
    iter.ReadString(&(*out).PresetModeCommandTopic)
    return true
  case field == `pres_mode_stat_t`:
    iter.ReadString(&(*out).PresetModeStateTopic)
    return true
  case field == `ret`:
    iter.ReadBool(&(*out).Retain)
    return true
  case field == `opt`:
    iter.ReadBool(&(*out).Optimistic)
    return true
  case field == `temp_cmd_t`:
    iter.ReadString(&(*out).TemperatureCommandTopic)
    return true
  case field == `temp_stat_t`:
    iter.ReadString(&(*out).TemperatureStateTopic)
    return true
  case field == `temp_unit`:
    TemperatureUnit_json_unmarshal(iter, &(*out).TemperatureUnit)
    return true
  case field == `fan_mode_cmd_t`:
    iter.ReadString(&(*out).FanModeCommandTopic)
    return true
  case field == `fan_mode_stat_t`:
    iter.ReadString(&(*out).FanModeStateTopic)
    return true
  case field == `swing_mode_cmd_t`:
    iter.ReadString(&(*out).SwingModeCommandTopic)
    return true
  case field == `swing_mode_stat_t`:
    iter.ReadString(&(*out).SwingModeStateTopic)
    return true
  case field == `precision`:
    iter.ReadFloat64(&(*out).Precision)
    return true
  case field == `temp_step`:
    iter.ReadFloat64(&(*out).TempStep)
    return true
  }
  return false
}
func ClimateConfig_json_marshal(stream *jsoniter.Stream, val ClimateConfig) {
    stream.WriteObjectHead()
    ClimateConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func ClimateConfig_json_marshal_field(stream *jsoniter.Stream, val ClimateConfig) {
    EntityConfig_json_marshal_field(stream, val.EntityConfig)
    stream.WriteObjectField(`act_t`)
    stream.WriteString(val.ActionTopic)
    stream.WriteMore()
    stream.WriteObjectField(`act_tpl`)
    stream.WriteString(val.ActionTemplate)
    stream.WriteMore()
    stream.WriteObjectField(`avty_mode`)
    stream.WriteString(val.AvailabilityMode)
    stream.WriteMore()
    stream.WriteObjectField(`curr_hum_t`)
    stream.WriteString(val.CurrentHumidityTopic)
    stream.WriteMore()
    stream.WriteObjectField(`curr_hum_tpl`)
    stream.WriteString(val.CurrentHumidityTemplate)
    stream.WriteMore()
    stream.WriteObjectField(`curr_temp_t`)
    stream.WriteString(val.CurrentTemperatureTopic)
    stream.WriteMore()
    stream.WriteObjectField(`curr_temp_tpl`)
    stream.WriteString(val.CurrentTemperatureTemplate)
    stream.WriteMore()
    stream.WriteObjectField(`temp_max`)
    stream.WriteFloat64(val.MaxTemp)
    stream.WriteMore()
    stream.WriteObjectField(`temp_min`)
    stream.WriteFloat64(val.MinTemp)
    stream.WriteMore()
    stream.WriteObjectField(`mode_cmd_t`)
    stream.WriteString(val.ModeCommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`mode_stat_t`)
    stream.WriteString(val.ModeStateTopic)
    stream.WriteMore()
    stream.WriteObjectField(`pres_mode_cmd_t`)
    stream.WriteString(val.PresetModeCommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`pres_mode_stat_t`)
    stream.WriteString(val.PresetModeStateTopic)
    stream.WriteMore()
    stream.WriteObjectField(`ret`)
    stream.WriteBool(val.Retain)
    stream.WriteMore()
    stream.WriteObjectField(`opt`)
    stream.WriteBool(val.Optimistic)
    stream.WriteMore()
    stream.WriteObjectField(`temp_cmd_t`)
    stream.WriteString(val.TemperatureCommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`temp_stat_t`)
    stream.WriteString(val.TemperatureStateTopic)
    stream.WriteMore()
    stream.WriteObjectField(`temp_unit`)
    TemperatureUnit_json_marshal(stream, val.TemperatureUnit)
    stream.WriteMore()
    stream.WriteObjectField(`fan_mode_cmd_t`)
    stream.WriteString(val.FanModeCommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`fan_mode_stat_t`)
    stream.WriteString(val.FanModeStateTopic)
    stream.WriteMore()
    stream.WriteObjectField(`swing_mode_cmd_t`)
    stream.WriteString(val.SwingModeCommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`swing_mode_stat_t`)
    stream.WriteString(val.SwingModeStateTopic)
    stream.WriteMore()
    stream.WriteObjectField(`precision`)
    stream.WriteFloat64(val.Precision)
    stream.WriteMore()
    stream.WriteObjectField(`temp_step`)
    stream.WriteFloat64(val.TempStep)
    stream.WriteMore()
}
