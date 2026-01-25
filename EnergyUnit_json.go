package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type EnergyUnit_json struct {
}
func (json EnergyUnit_json) Type() interface{} {
  var val EnergyUnit
  return val
}
func (json EnergyUnit_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  EnergyUnit_json_unmarshal(iter, out.(*EnergyUnit))
}
func (json EnergyUnit_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  EnergyUnit_json_marshal(stream, val.(EnergyUnit))
}
func EnergyUnit_json_unmarshal(iter *jsoniter.Iterator, out *EnergyUnit) {
    iter.ReadString((*string)(out))
}
func EnergyUnit_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *EnergyUnit) bool {
  if field == "EnergyUnit" {
    EnergyUnit_json_unmarshal(iter, out)
    return true
  }
  return false
}
func EnergyUnit_json_marshal(stream *jsoniter.Stream, val EnergyUnit) {
    stream.WriteString((string)(val))
}
func EnergyUnit_json_marshal_field(stream *jsoniter.Stream, val EnergyUnit) {
    stream.WriteObjectField("EnergyUnit")
    EnergyUnit_json_marshal(stream, val)
    stream.WriteMore()
}
