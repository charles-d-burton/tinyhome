package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type ElectricCurrentUnit_json struct {
}
func (json ElectricCurrentUnit_json) Type() interface{} {
  var val ElectricCurrentUnit
  return val
}
func (json ElectricCurrentUnit_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  ElectricCurrentUnit_json_unmarshal(iter, out.(*ElectricCurrentUnit))
}
func (json ElectricCurrentUnit_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  ElectricCurrentUnit_json_marshal(stream, val.(ElectricCurrentUnit))
}
func ElectricCurrentUnit_json_unmarshal(iter *jsoniter.Iterator, out *ElectricCurrentUnit) {
    iter.ReadString((*string)(out))
}
func ElectricCurrentUnit_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *ElectricCurrentUnit) bool {
  if field == "ElectricCurrentUnit" {
    ElectricCurrentUnit_json_unmarshal(iter, out)
    return true
  }
  return false
}
func ElectricCurrentUnit_json_marshal(stream *jsoniter.Stream, val ElectricCurrentUnit) {
    stream.WriteString((string)(val))
}
func ElectricCurrentUnit_json_marshal_field(stream *jsoniter.Stream, val ElectricCurrentUnit) {
    stream.WriteObjectField("ElectricCurrentUnit")
    ElectricCurrentUnit_json_marshal(stream, val)
    stream.WriteMore()
}
