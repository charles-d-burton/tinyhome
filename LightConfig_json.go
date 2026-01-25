package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type LightConfig_json struct {
}
func (json LightConfig_json) Type() interface{} {
  var val LightConfig
  return val
}
func (json LightConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  LightConfig_json_unmarshal(iter, out.(*LightConfig))
}
func (json LightConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  LightConfig_json_marshal(stream, val.(LightConfig))
}
func LightConfig_json_unmarshal(iter *jsoniter.Iterator, out *LightConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !LightConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func LightConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *LightConfig) bool {
  if EntityConfig_json_unmarshal_field(iter, field, &out.EntityConfig) { return true }
  switch {
  case field == `cmd_t`:
    iter.ReadString(&(*out).CommandTopic)
    return true
  case field == `bri_cmd_t`:
    iter.ReadString(&(*out).BrightnessCommandTopic)
    return true
  case field == `bri_scl`:
    iter.ReadInt(&(*out).BrightnessScale)
    return true
  case field == `bri_stat_t`:
    iter.ReadString(&(*out).BrightnessStateTopic)
    return true
  case field == `clrm`:
    iter.ReadBool(&(*out).ColorMode)
    return true
  case field == `clr_temp_cmd_t`:
    iter.ReadString(&(*out).ColorTempCommandTopic)
    return true
  case field == `clr_temp_stat_t`:
    iter.ReadString(&(*out).ColorTempStateTopic)
    return true
  case field == `fx_cmd_t`:
    iter.ReadString(&(*out).EffectCommandTopic)
    return true
  case field == `fx_list`:
    LightConfig_array1_json_unmarshal(iter, &(*out).EffectList)
    return true
  case field == `fx_stat_t`:
    iter.ReadString(&(*out).EffectStateTopic)
    return true
  case field == `hs_cmd_t`:
    iter.ReadString(&(*out).HsCommandTopic)
    return true
  case field == `hs_stat_t`:
    iter.ReadString(&(*out).HsStateTopic)
    return true
  case field == `on_cmd_type`:
    iter.ReadString(&(*out).OnCommandType)
    return true
  case field == `pl_off`:
    iter.ReadString(&(*out).PayloadOff)
    return true
  case field == `pl_on`:
    iter.ReadString(&(*out).PayloadOn)
    return true
  case field == `rgb_cmd_t`:
    iter.ReadString(&(*out).RgbCommandTopic)
    return true
  case field == `rgb_stat_t`:
    iter.ReadString(&(*out).RgbStateTopic)
    return true
  case field == `xy_cmd_t`:
    iter.ReadString(&(*out).XyCommandTopic)
    return true
  case field == `xy_stat_t`:
    iter.ReadString(&(*out).XyStateTopic)
    return true
  case field == `whit_cmd_t`:
    iter.ReadString(&(*out).WhiteCommandTopic)
    return true
  case field == `sup_clrm`:
    LightConfig_array2_json_unmarshal(iter, &(*out).SupportedColorModes)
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
func LightConfig_array1_json_unmarshal (iter *jsoniter.Iterator, out *[]string) {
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
func LightConfig_array2_json_unmarshal (iter *jsoniter.Iterator, out *[]string) {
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
func LightConfig_json_marshal(stream *jsoniter.Stream, val LightConfig) {
    stream.WriteObjectHead()
    LightConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func LightConfig_json_marshal_field(stream *jsoniter.Stream, val LightConfig) {
    EntityConfig_json_marshal_field(stream, val.EntityConfig)
    stream.WriteObjectField(`cmd_t`)
    stream.WriteString(val.CommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`bri_cmd_t`)
    stream.WriteString(val.BrightnessCommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`bri_scl`)
    stream.WriteInt(val.BrightnessScale)
    stream.WriteMore()
    stream.WriteObjectField(`bri_stat_t`)
    stream.WriteString(val.BrightnessStateTopic)
    stream.WriteMore()
    stream.WriteObjectField(`clrm`)
    stream.WriteBool(val.ColorMode)
    stream.WriteMore()
    stream.WriteObjectField(`clr_temp_cmd_t`)
    stream.WriteString(val.ColorTempCommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`clr_temp_stat_t`)
    stream.WriteString(val.ColorTempStateTopic)
    stream.WriteMore()
    stream.WriteObjectField(`fx_cmd_t`)
    stream.WriteString(val.EffectCommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`fx_list`)
    LightConfig_array3_json_marshal(stream, val.EffectList)
    stream.WriteMore()
    stream.WriteObjectField(`fx_stat_t`)
    stream.WriteString(val.EffectStateTopic)
    stream.WriteMore()
    stream.WriteObjectField(`hs_cmd_t`)
    stream.WriteString(val.HsCommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`hs_stat_t`)
    stream.WriteString(val.HsStateTopic)
    stream.WriteMore()
    stream.WriteObjectField(`on_cmd_type`)
    stream.WriteString(val.OnCommandType)
    stream.WriteMore()
    stream.WriteObjectField(`pl_off`)
    stream.WriteString(val.PayloadOff)
    stream.WriteMore()
    stream.WriteObjectField(`pl_on`)
    stream.WriteString(val.PayloadOn)
    stream.WriteMore()
    stream.WriteObjectField(`rgb_cmd_t`)
    stream.WriteString(val.RgbCommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`rgb_stat_t`)
    stream.WriteString(val.RgbStateTopic)
    stream.WriteMore()
    stream.WriteObjectField(`xy_cmd_t`)
    stream.WriteString(val.XyCommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`xy_stat_t`)
    stream.WriteString(val.XyStateTopic)
    stream.WriteMore()
    stream.WriteObjectField(`whit_cmd_t`)
    stream.WriteString(val.WhiteCommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`sup_clrm`)
    LightConfig_array4_json_marshal(stream, val.SupportedColorModes)
    stream.WriteMore()
    stream.WriteObjectField(`opt`)
    stream.WriteBool(val.Optimistic)
    stream.WriteMore()
    stream.WriteObjectField(`ret`)
    stream.WriteBool(val.Retain)
    stream.WriteMore()
}
func LightConfig_array3_json_marshal (stream *jsoniter.Stream, val []string) {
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
func LightConfig_array4_json_marshal (stream *jsoniter.Stream, val []string) {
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
