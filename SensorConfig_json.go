package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type SensorConfig_json struct {
}
func (json SensorConfig_json) Type() any {
  var val SensorConfig
  return val
}
func (json SensorConfig_json) Unmarshal(iter *jsoniter.Iterator, out any) {
  SensorConfig_json_unmarshal(iter, out.(*SensorConfig))
}
func (json SensorConfig_json) Marshal(stream *jsoniter.Stream, val any) {
  SensorConfig_json_marshal(stream, val.(SensorConfig))
}
func SensorConfig_json_unmarshal(iter *jsoniter.Iterator, out *SensorConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !SensorConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func SensorConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *SensorConfig) bool {
  if EntityConfig_json_unmarshal_field(iter, field, &out.EntityConfig) { return true }
  switch {
  case field == `stat_cla`:
    iter.ReadString(&(*out).StateClass)
    return true
  case field == `unit_of_meas`:
    Unit_json_unmarshal(iter, &(*out).UnitOfMeasurement)
    return true
  case field == `sug_dsp_prc`:
    iter.ReadInt(&(*out).SuggestedDisplayPrecision)
    return true
  }
  return false
}
func SensorConfig_json_marshal(stream *jsoniter.Stream, val SensorConfig) {
    stream.WriteObjectHead()
    SensorConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func SensorConfig_json_marshal_field(stream *jsoniter.Stream, val SensorConfig) {
    EntityConfig_json_marshal_field(stream, val.EntityConfig)
    stream.WriteObjectField(`stat_cla`)
    stream.WriteString(val.StateClass)
    stream.WriteMore()
    stream.WriteObjectField(`unit_of_meas`)
    Unit_json_marshal(stream, val.UnitOfMeasurement)
    stream.WriteMore()
    stream.WriteObjectField(`sug_dsp_prc`)
    stream.WriteInt(val.SuggestedDisplayPrecision)
    stream.WriteMore()
}
