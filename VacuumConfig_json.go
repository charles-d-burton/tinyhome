package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type VacuumConfig_json struct {
}
func (json VacuumConfig_json) Type() interface{} {
  var val VacuumConfig
  return val
}
func (json VacuumConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  VacuumConfig_json_unmarshal(iter, out.(*VacuumConfig))
}
func (json VacuumConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  VacuumConfig_json_marshal(stream, val.(VacuumConfig))
}
func VacuumConfig_json_unmarshal(iter *jsoniter.Iterator, out *VacuumConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !VacuumConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func VacuumConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *VacuumConfig) bool {
  if EntityConfig_json_unmarshal_field(iter, field, &out.EntityConfig) { return true }
  switch {
  case field == `cmd_t`:
    iter.ReadString(&(*out).CommandTopic)
    return true
  case field == `bat_lev_t`:
    iter.ReadString(&(*out).BatteryLevelTopic)
    return true
  case field == `bat_lev_tpl`:
    iter.ReadString(&(*out).BatteryLevelTemplate)
    return true
  case field == `chrg_t`:
    iter.ReadString(&(*out).ChargingTopic)
    return true
  case field == `chrg_tpl`:
    iter.ReadString(&(*out).ChargingTemplate)
    return true
  case field == `cln_t`:
    iter.ReadString(&(*out).CleaningTopic)
    return true
  case field == `cln_tpl`:
    iter.ReadString(&(*out).CleaningTemplate)
    return true
  case field == `dock_t`:
    iter.ReadString(&(*out).DockedTopic)
    return true
  case field == `dock_tpl`:
    iter.ReadString(&(*out).DockedTemplate)
    return true
  case field == `err_t`:
    iter.ReadString(&(*out).ErrorTopic)
    return true
  case field == `err_tpl`:
    iter.ReadString(&(*out).ErrorTemplate)
    return true
  case field == `fanspd_t`:
    iter.ReadString(&(*out).FanSpeedTopic)
    return true
  case field == `fanspd_tpl`:
    iter.ReadString(&(*out).FanSpeedTemplate)
    return true
  case field == `fanspd_list`:
    VacuumConfig_array1_json_unmarshal(iter, &(*out).FanSpeedList)
    return true
  case field == `pl_cln_spot`:
    iter.ReadString(&(*out).PayloadCleanSpot)
    return true
  case field == `pl_loc`:
    iter.ReadString(&(*out).PayloadLocate)
    return true
  case field == `pl_ret`:
    iter.ReadString(&(*out).PayloadReturnToBase)
    return true
  case field == `pl_strt`:
    iter.ReadString(&(*out).PayloadStart)
    return true
  case field == `pl_stop`:
    iter.ReadString(&(*out).PayloadStop)
    return true
  case field == `pl_paus`:
    iter.ReadString(&(*out).PayloadPause)
    return true
  case field == `pl_on`:
    iter.ReadString(&(*out).PayloadTurnOn)
    return true
  case field == `pl_off`:
    iter.ReadString(&(*out).PayloadTurnOff)
    return true
  case field == `send_cmd_t`:
    iter.ReadString(&(*out).SendCommandTopic)
    return true
  case field == `set_fanspd_t`:
    iter.ReadString(&(*out).SetFanSpeedTopic)
    return true
  case field == `sup_feat`:
    VacuumConfig_array2_json_unmarshal(iter, &(*out).SupportedFeatures)
    return true
  }
  return false
}
func VacuumConfig_array1_json_unmarshal (iter *jsoniter.Iterator, out *[]string) {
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
func VacuumConfig_array2_json_unmarshal (iter *jsoniter.Iterator, out *[]string) {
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
func VacuumConfig_json_marshal(stream *jsoniter.Stream, val VacuumConfig) {
    stream.WriteObjectHead()
    VacuumConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func VacuumConfig_json_marshal_field(stream *jsoniter.Stream, val VacuumConfig) {
    EntityConfig_json_marshal_field(stream, val.EntityConfig)
    stream.WriteObjectField(`cmd_t`)
    stream.WriteString(val.CommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`bat_lev_t`)
    stream.WriteString(val.BatteryLevelTopic)
    stream.WriteMore()
    stream.WriteObjectField(`bat_lev_tpl`)
    stream.WriteString(val.BatteryLevelTemplate)
    stream.WriteMore()
    stream.WriteObjectField(`chrg_t`)
    stream.WriteString(val.ChargingTopic)
    stream.WriteMore()
    stream.WriteObjectField(`chrg_tpl`)
    stream.WriteString(val.ChargingTemplate)
    stream.WriteMore()
    stream.WriteObjectField(`cln_t`)
    stream.WriteString(val.CleaningTopic)
    stream.WriteMore()
    stream.WriteObjectField(`cln_tpl`)
    stream.WriteString(val.CleaningTemplate)
    stream.WriteMore()
    stream.WriteObjectField(`dock_t`)
    stream.WriteString(val.DockedTopic)
    stream.WriteMore()
    stream.WriteObjectField(`dock_tpl`)
    stream.WriteString(val.DockedTemplate)
    stream.WriteMore()
    stream.WriteObjectField(`err_t`)
    stream.WriteString(val.ErrorTopic)
    stream.WriteMore()
    stream.WriteObjectField(`err_tpl`)
    stream.WriteString(val.ErrorTemplate)
    stream.WriteMore()
    stream.WriteObjectField(`fanspd_t`)
    stream.WriteString(val.FanSpeedTopic)
    stream.WriteMore()
    stream.WriteObjectField(`fanspd_tpl`)
    stream.WriteString(val.FanSpeedTemplate)
    stream.WriteMore()
    stream.WriteObjectField(`fanspd_list`)
    VacuumConfig_array3_json_marshal(stream, val.FanSpeedList)
    stream.WriteMore()
    stream.WriteObjectField(`pl_cln_spot`)
    stream.WriteString(val.PayloadCleanSpot)
    stream.WriteMore()
    stream.WriteObjectField(`pl_loc`)
    stream.WriteString(val.PayloadLocate)
    stream.WriteMore()
    stream.WriteObjectField(`pl_ret`)
    stream.WriteString(val.PayloadReturnToBase)
    stream.WriteMore()
    stream.WriteObjectField(`pl_strt`)
    stream.WriteString(val.PayloadStart)
    stream.WriteMore()
    stream.WriteObjectField(`pl_stop`)
    stream.WriteString(val.PayloadStop)
    stream.WriteMore()
    stream.WriteObjectField(`pl_paus`)
    stream.WriteString(val.PayloadPause)
    stream.WriteMore()
    stream.WriteObjectField(`pl_on`)
    stream.WriteString(val.PayloadTurnOn)
    stream.WriteMore()
    stream.WriteObjectField(`pl_off`)
    stream.WriteString(val.PayloadTurnOff)
    stream.WriteMore()
    stream.WriteObjectField(`send_cmd_t`)
    stream.WriteString(val.SendCommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`set_fanspd_t`)
    stream.WriteString(val.SetFanSpeedTopic)
    stream.WriteMore()
    stream.WriteObjectField(`sup_feat`)
    VacuumConfig_array4_json_marshal(stream, val.SupportedFeatures)
    stream.WriteMore()
}
func VacuumConfig_array3_json_marshal (stream *jsoniter.Stream, val []string) {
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
func VacuumConfig_array4_json_marshal (stream *jsoniter.Stream, val []string) {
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
