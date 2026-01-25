package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type LengthUnit_json struct {
}
func (json LengthUnit_json) Type() interface{} {
  var val LengthUnit
  return val
}
func (json LengthUnit_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  LengthUnit_json_unmarshal(iter, out.(*LengthUnit))
}
func (json LengthUnit_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  LengthUnit_json_marshal(stream, val.(LengthUnit))
}
func LengthUnit_json_unmarshal(iter *jsoniter.Iterator, out *LengthUnit) {
    iter.ReadString((*string)(out))
}
func LengthUnit_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *LengthUnit) bool {
  if field == "LengthUnit" {
    LengthUnit_json_unmarshal(iter, out)
    return true
  }
  return false
}
func LengthUnit_json_marshal(stream *jsoniter.Stream, val LengthUnit) {
    stream.WriteString((string)(val))
}
func LengthUnit_json_marshal_field(stream *jsoniter.Stream, val LengthUnit) {
    stream.WriteObjectField("LengthUnit")
    LengthUnit_json_marshal(stream, val)
    stream.WriteMore()
}
