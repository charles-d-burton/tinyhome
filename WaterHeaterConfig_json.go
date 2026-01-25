package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type WaterHeaterConfig_json struct {
}
func (json WaterHeaterConfig_json) Type() interface{} {
  var val WaterHeaterConfig
  return val
}
func (json WaterHeaterConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  WaterHeaterConfig_json_unmarshal(iter, out.(*WaterHeaterConfig))
}
func (json WaterHeaterConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  WaterHeaterConfig_json_marshal(stream, val.(WaterHeaterConfig))
}
func WaterHeaterConfig_json_unmarshal(iter *jsoniter.Iterator, out *WaterHeaterConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !WaterHeaterConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func WaterHeaterConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *WaterHeaterConfig) bool {
  if EntityConfig_json_unmarshal_field(iter, field, &out.EntityConfig) { return true }
  switch {
  case field == `mode_cmd_t`:
    iter.ReadString(&(*out).ModeCommandTopic)
    return true
  case field == `mode_stat_t`:
    iter.ReadString(&(*out).ModeStateTopic)
    return true
  case field == `pow_cmd_t`:
    iter.ReadString(&(*out).PowerCommandTopic)
    return true
  case field == `pow_stat_t`:
    iter.ReadString(&(*out).PowerStateTopic)
    return true
  case field == `temp_cmd_t`:
    iter.ReadString(&(*out).TemperatureCommandTopic)
    return true
  case field == `temp_stat_t`:
    iter.ReadString(&(*out).TemperatureStateTopic)
    return true
  case field == `curr_temp_t`:
    iter.ReadString(&(*out).CurrentTemperatureTopic)
    return true
  case field == `curr_temp_tpl`:
    iter.ReadString(&(*out).CurrentTemperatureTemplate)
    return true
  case field == `temp_min`:
    iter.ReadFloat64(&(*out).MinTemp)
    return true
  case field == `temp_max`:
    iter.ReadFloat64(&(*out).MaxTemp)
    return true
  case field == `precision`:
    iter.ReadFloat64(&(*out).Precision)
    return true
  case field == `temp_unit`:
    TemperatureUnit_json_unmarshal(iter, &(*out).TemperatureUnit)
    return true
  case field == `modes`:
    WaterHeaterConfig_array1_json_unmarshal(iter, &(*out).Modes)
    return true
  }
  return false
}
func WaterHeaterConfig_array1_json_unmarshal (iter *jsoniter.Iterator, out *[]string) {
  i := 0
  val := *out
  more := iter.ReadArrayHead()
  for more {
    if i == len(val) {
      val = append(val, make([]string, 4)...)
    }
    iter.ReadString(&val[i])
    i++
    more = iter.ReadArrayMore()
  }
  if i == 0 {
    *out = []string{}
  } else {
    *out = val[:i]
  }
}
func WaterHeaterConfig_json_marshal(stream *jsoniter.Stream, val WaterHeaterConfig) {
    stream.WriteObjectHead()
    WaterHeaterConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func WaterHeaterConfig_json_marshal_field(stream *jsoniter.Stream, val WaterHeaterConfig) {
    EntityConfig_json_marshal_field(stream, val.EntityConfig)
    stream.WriteObjectField(`mode_cmd_t`)
    stream.WriteString(val.ModeCommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`mode_stat_t`)
    stream.WriteString(val.ModeStateTopic)
    stream.WriteMore()
    stream.WriteObjectField(`pow_cmd_t`)
    stream.WriteString(val.PowerCommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`pow_stat_t`)
    stream.WriteString(val.PowerStateTopic)
    stream.WriteMore()
    stream.WriteObjectField(`temp_cmd_t`)
    stream.WriteString(val.TemperatureCommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`temp_stat_t`)
    stream.WriteString(val.TemperatureStateTopic)
    stream.WriteMore()
    stream.WriteObjectField(`curr_temp_t`)
    stream.WriteString(val.CurrentTemperatureTopic)
    stream.WriteMore()
    stream.WriteObjectField(`curr_temp_tpl`)
    stream.WriteString(val.CurrentTemperatureTemplate)
    stream.WriteMore()
    stream.WriteObjectField(`temp_min`)
    stream.WriteFloat64(val.MinTemp)
    stream.WriteMore()
    stream.WriteObjectField(`temp_max`)
    stream.WriteFloat64(val.MaxTemp)
    stream.WriteMore()
    stream.WriteObjectField(`precision`)
    stream.WriteFloat64(val.Precision)
    stream.WriteMore()
    stream.WriteObjectField(`temp_unit`)
    TemperatureUnit_json_marshal(stream, val.TemperatureUnit)
    stream.WriteMore()
    stream.WriteObjectField(`modes`)
    WaterHeaterConfig_array2_json_marshal(stream, val.Modes)
    stream.WriteMore()
}
func WaterHeaterConfig_array2_json_marshal (stream *jsoniter.Stream, val []string) {
  if len(val) == 0 {
    stream.WriteEmptyArray()
  } else {
    stream.WriteArrayHead()
    for i, elem := range val {
      if i != 0 { stream.WriteMore() }
    stream.WriteString(elem)
    }
    stream.WriteArrayTail()
  }
}
