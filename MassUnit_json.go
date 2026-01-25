package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type MassUnit_json struct {
}
func (json MassUnit_json) Type() interface{} {
  var val MassUnit
  return val
}
func (json MassUnit_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  MassUnit_json_unmarshal(iter, out.(*MassUnit))
}
func (json MassUnit_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  MassUnit_json_marshal(stream, val.(MassUnit))
}
func MassUnit_json_unmarshal(iter *jsoniter.Iterator, out *MassUnit) {
    iter.ReadString((*string)(out))
}
func MassUnit_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *MassUnit) bool {
  if field == "MassUnit" {
    MassUnit_json_unmarshal(iter, out)
    return true
  }
  return false
}
func MassUnit_json_marshal(stream *jsoniter.Stream, val MassUnit) {
    stream.WriteString((string)(val))
}
func MassUnit_json_marshal_field(stream *jsoniter.Stream, val MassUnit) {
    stream.WriteObjectField("MassUnit")
    MassUnit_json_marshal(stream, val)
    stream.WriteMore()
}
