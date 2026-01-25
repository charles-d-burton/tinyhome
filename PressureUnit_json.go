package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type PressureUnit_json struct {
}
func (json PressureUnit_json) Type() interface{} {
  var val PressureUnit
  return val
}
func (json PressureUnit_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  PressureUnit_json_unmarshal(iter, out.(*PressureUnit))
}
func (json PressureUnit_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  PressureUnit_json_marshal(stream, val.(PressureUnit))
}
func PressureUnit_json_unmarshal(iter *jsoniter.Iterator, out *PressureUnit) {
    iter.ReadString((*string)(out))
}
func PressureUnit_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *PressureUnit) bool {
  if field == "PressureUnit" {
    PressureUnit_json_unmarshal(iter, out)
    return true
  }
  return false
}
func PressureUnit_json_marshal(stream *jsoniter.Stream, val PressureUnit) {
    stream.WriteString((string)(val))
}
func PressureUnit_json_marshal_field(stream *jsoniter.Stream, val PressureUnit) {
    stream.WriteObjectField("PressureUnit")
    PressureUnit_json_marshal(stream, val)
    stream.WriteMore()
}
