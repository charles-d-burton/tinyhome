package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type DeviceTriggerConfig_json struct {
}
func (json DeviceTriggerConfig_json) Type() interface{} {
  var val DeviceTriggerConfig
  return val
}
func (json DeviceTriggerConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  DeviceTriggerConfig_json_unmarshal(iter, out.(*DeviceTriggerConfig))
}
func (json DeviceTriggerConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  DeviceTriggerConfig_json_marshal(stream, val.(DeviceTriggerConfig))
}
func DeviceTriggerConfig_json_unmarshal(iter *jsoniter.Iterator, out *DeviceTriggerConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !DeviceTriggerConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func DeviceTriggerConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *DeviceTriggerConfig) bool {
  switch {
  case field == `atype`:
    iter.ReadString(&(*out).AutomationType)
    return true
  case field == `pl`:
    iter.ReadString(&(*out).Payload)
    return true
  case field == `t`:
    iter.ReadString(&(*out).Topic)
    return true
  case field == `type`:
    iter.ReadString(&(*out).Type)
    return true
  case field == `stype`:
    iter.ReadString(&(*out).SubType)
    return true
  case field == `dev`:
    Device_json_unmarshal(iter, &(*out).Device)
    return true
  }
  return false
}
func DeviceTriggerConfig_json_marshal(stream *jsoniter.Stream, val DeviceTriggerConfig) {
    stream.WriteObjectHead()
    DeviceTriggerConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func DeviceTriggerConfig_json_marshal_field(stream *jsoniter.Stream, val DeviceTriggerConfig) {
    stream.WriteObjectField(`atype`)
    stream.WriteString(val.AutomationType)
    stream.WriteMore()
    stream.WriteObjectField(`pl`)
    stream.WriteString(val.Payload)
    stream.WriteMore()
    stream.WriteObjectField(`t`)
    stream.WriteString(val.Topic)
    stream.WriteMore()
    stream.WriteObjectField(`type`)
    stream.WriteString(val.Type)
    stream.WriteMore()
    stream.WriteObjectField(`stype`)
    stream.WriteString(val.SubType)
    stream.WriteMore()
    stream.WriteObjectField(`dev`)
    Device_json_marshal(stream, val.Device)
    stream.WriteMore()
}
