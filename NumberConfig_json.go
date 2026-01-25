package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type NumberConfig_json struct {
}
func (json NumberConfig_json) Type() interface{} {
  var val NumberConfig
  return val
}
func (json NumberConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  NumberConfig_json_unmarshal(iter, out.(*NumberConfig))
}
func (json NumberConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  NumberConfig_json_marshal(stream, val.(NumberConfig))
}
func NumberConfig_json_unmarshal(iter *jsoniter.Iterator, out *NumberConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !NumberConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func NumberConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *NumberConfig) bool {
  if EntityConfig_json_unmarshal_field(iter, field, &out.EntityConfig) { return true }
  switch {
  case field == `cmd_t`:
    iter.ReadString(&(*out).CommandTopic)
    return true
  case field == `min`:
    iter.ReadFloat64(&(*out).Min)
    return true
  case field == `max`:
    iter.ReadFloat64(&(*out).Max)
    return true
  case field == `step`:
    iter.ReadFloat64(&(*out).Step)
    return true
  case field == `mode`:
    iter.ReadString(&(*out).Mode)
    return true
  case field == `unit_of_meas`:
    Unit_json_unmarshal(iter, &(*out).UnitOfMeasurement)
    return true
  }
  return false
}
func NumberConfig_json_marshal(stream *jsoniter.Stream, val NumberConfig) {
    stream.WriteObjectHead()
    NumberConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func NumberConfig_json_marshal_field(stream *jsoniter.Stream, val NumberConfig) {
    EntityConfig_json_marshal_field(stream, val.EntityConfig)
    stream.WriteObjectField(`cmd_t`)
    stream.WriteString(val.CommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`min`)
    stream.WriteFloat64(val.Min)
    stream.WriteMore()
    stream.WriteObjectField(`max`)
    stream.WriteFloat64(val.Max)
    stream.WriteMore()
    stream.WriteObjectField(`step`)
    stream.WriteFloat64(val.Step)
    stream.WriteMore()
    stream.WriteObjectField(`mode`)
    stream.WriteString(val.Mode)
    stream.WriteMore()
    stream.WriteObjectField(`unit_of_meas`)
    Unit_json_marshal(stream, val.UnitOfMeasurement)
    stream.WriteMore()
}
