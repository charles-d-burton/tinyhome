package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type BinarySensorConfig_json struct {
}
func (json BinarySensorConfig_json) Type() interface{} {
  var val BinarySensorConfig
  return val
}
func (json BinarySensorConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  BinarySensorConfig_json_unmarshal(iter, out.(*BinarySensorConfig))
}
func (json BinarySensorConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  BinarySensorConfig_json_marshal(stream, val.(BinarySensorConfig))
}
func BinarySensorConfig_json_unmarshal(iter *jsoniter.Iterator, out *BinarySensorConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !BinarySensorConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func BinarySensorConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *BinarySensorConfig) bool {
  if EntityConfig_json_unmarshal_field(iter, field, &out.EntityConfig) { return true }
  switch {
  case field == `pl_off`:
    iter.ReadString(&(*out).PayloadOff)
    return true
  case field == `pl_on`:
    iter.ReadString(&(*out).PayloadOn)
    return true
  case field == `off_dly`:
    iter.ReadInt(&(*out).OffDelay)
    return true
  case field == `fa`:
    iter.ReadBool(&(*out).ForceUpdate)
    return true
  case field == `exp_aft`:
    iter.ReadInt(&(*out).ExpireAfter)
    return true
  }
  return false
}
func BinarySensorConfig_json_marshal(stream *jsoniter.Stream, val BinarySensorConfig) {
    stream.WriteObjectHead()
    BinarySensorConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func BinarySensorConfig_json_marshal_field(stream *jsoniter.Stream, val BinarySensorConfig) {
    EntityConfig_json_marshal_field(stream, val.EntityConfig)
    stream.WriteObjectField(`pl_off`)
    stream.WriteString(val.PayloadOff)
    stream.WriteMore()
    stream.WriteObjectField(`pl_on`)
    stream.WriteString(val.PayloadOn)
    stream.WriteMore()
    stream.WriteObjectField(`off_dly`)
    stream.WriteInt(val.OffDelay)
    stream.WriteMore()
    stream.WriteObjectField(`fa`)
    stream.WriteBool(val.ForceUpdate)
    stream.WriteMore()
    stream.WriteObjectField(`exp_aft`)
    stream.WriteInt(val.ExpireAfter)
    stream.WriteMore()
}
