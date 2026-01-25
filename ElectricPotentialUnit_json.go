package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type ElectricPotentialUnit_json struct {
}
func (json ElectricPotentialUnit_json) Type() interface{} {
  var val ElectricPotentialUnit
  return val
}
func (json ElectricPotentialUnit_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  ElectricPotentialUnit_json_unmarshal(iter, out.(*ElectricPotentialUnit))
}
func (json ElectricPotentialUnit_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  ElectricPotentialUnit_json_marshal(stream, val.(ElectricPotentialUnit))
}
func ElectricPotentialUnit_json_unmarshal(iter *jsoniter.Iterator, out *ElectricPotentialUnit) {
    iter.ReadString((*string)(out))
}
func ElectricPotentialUnit_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *ElectricPotentialUnit) bool {
  if field == "ElectricPotentialUnit" {
    ElectricPotentialUnit_json_unmarshal(iter, out)
    return true
  }
  return false
}
func ElectricPotentialUnit_json_marshal(stream *jsoniter.Stream, val ElectricPotentialUnit) {
    stream.WriteString((string)(val))
}
func ElectricPotentialUnit_json_marshal_field(stream *jsoniter.Stream, val ElectricPotentialUnit) {
    stream.WriteObjectField("ElectricPotentialUnit")
    ElectricPotentialUnit_json_marshal(stream, val)
    stream.WriteMore()
}
