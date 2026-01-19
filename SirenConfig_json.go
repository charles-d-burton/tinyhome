package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type SirenConfig_json struct {
}
func (json SirenConfig_json) Type() interface{} {
  var val SirenConfig
  return val
}
func (json SirenConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  SirenConfig_json_unmarshal(iter, out.(*SirenConfig))
}
func (json SirenConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  SirenConfig_json_marshal(stream, val.(SirenConfig))
}
func SirenConfig_json_unmarshal(iter *jsoniter.Iterator, out *SirenConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !SirenConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func SirenConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *SirenConfig) bool {
  if EntityConfig_json_unmarshal_field(iter, field, &out.EntityConfig) { return true }
  switch {
  case field == `cmd_t`:
    iter.ReadString(&(*out).CommandTopic)
    return true
  case field == `av_tones`:
    SirenConfig_array1_json_unmarshal(iter, &(*out).AvailableTones)
    return true
  case field == `ic`:
    iter.ReadString(&(*out).Icon)
    return true
  case field == `opt`:
    iter.ReadBool(&(*out).Optimistic)
    return true
  case field == `pl_avail`:
    iter.ReadString(&(*out).PayloadAvailable)
    return true
  case field == `pl_not_avail`:
    iter.ReadString(&(*out).PayloadNotAvailable)
    return true
  case field == `pl_off`:
    iter.ReadString(&(*out).PayloadOff)
    return true
  case field == `pl_on`:
    iter.ReadString(&(*out).PayloadOn)
    return true
  case field == `ret`:
    iter.ReadBool(&(*out).Retain)
    return true
  case field == `stat_off`:
    iter.ReadString(&(*out).StateOff)
    return true
  case field == `stat_on`:
    iter.ReadString(&(*out).StateOn)
    return true
  case field == `stat_t`:
    iter.ReadString(&(*out).StateTopic)
    return true
  case field == `sup_dur`:
    iter.ReadBool(&(*out).SupportDuration)
    return true
  case field == `sup_vol`:
    iter.ReadBool(&(*out).SupportVolume)
    return true
  }
  return false
}
func SirenConfig_array1_json_unmarshal (iter *jsoniter.Iterator, out *[]string) {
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
func SirenConfig_json_marshal(stream *jsoniter.Stream, val SirenConfig) {
    stream.WriteObjectHead()
    SirenConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func SirenConfig_json_marshal_field(stream *jsoniter.Stream, val SirenConfig) {
    EntityConfig_json_marshal_field(stream, val.EntityConfig)
    stream.WriteObjectField(`cmd_t`)
    stream.WriteString(val.CommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`av_tones`)
    SirenConfig_array2_json_marshal(stream, val.AvailableTones)
    stream.WriteMore()
    stream.WriteObjectField(`ic`)
    stream.WriteString(val.Icon)
    stream.WriteMore()
    stream.WriteObjectField(`opt`)
    stream.WriteBool(val.Optimistic)
    stream.WriteMore()
    stream.WriteObjectField(`pl_avail`)
    stream.WriteString(val.PayloadAvailable)
    stream.WriteMore()
    stream.WriteObjectField(`pl_not_avail`)
    stream.WriteString(val.PayloadNotAvailable)
    stream.WriteMore()
    stream.WriteObjectField(`pl_off`)
    stream.WriteString(val.PayloadOff)
    stream.WriteMore()
    stream.WriteObjectField(`pl_on`)
    stream.WriteString(val.PayloadOn)
    stream.WriteMore()
    stream.WriteObjectField(`ret`)
    stream.WriteBool(val.Retain)
    stream.WriteMore()
    stream.WriteObjectField(`stat_off`)
    stream.WriteString(val.StateOff)
    stream.WriteMore()
    stream.WriteObjectField(`stat_on`)
    stream.WriteString(val.StateOn)
    stream.WriteMore()
    stream.WriteObjectField(`stat_t`)
    stream.WriteString(val.StateTopic)
    stream.WriteMore()
    stream.WriteObjectField(`sup_dur`)
    stream.WriteBool(val.SupportDuration)
    stream.WriteMore()
    stream.WriteObjectField(`sup_vol`)
    stream.WriteBool(val.SupportVolume)
    stream.WriteMore()
}
func SirenConfig_array2_json_marshal (stream *jsoniter.Stream, val []string) {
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
