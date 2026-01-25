package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type PercentageUnit_json struct {
}
func (json PercentageUnit_json) Type() interface{} {
  var val PercentageUnit
  return val
}
func (json PercentageUnit_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  PercentageUnit_json_unmarshal(iter, out.(*PercentageUnit))
}
func (json PercentageUnit_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  PercentageUnit_json_marshal(stream, val.(PercentageUnit))
}
func PercentageUnit_json_unmarshal(iter *jsoniter.Iterator, out *PercentageUnit) {
    iter.ReadString((*string)(out))
}
func PercentageUnit_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *PercentageUnit) bool {
  if field == "PercentageUnit" {
    PercentageUnit_json_unmarshal(iter, out)
    return true
  }
  return false
}
func PercentageUnit_json_marshal(stream *jsoniter.Stream, val PercentageUnit) {
    stream.WriteString((string)(val))
}
func PercentageUnit_json_marshal_field(stream *jsoniter.Stream, val PercentageUnit) {
    stream.WriteObjectField("PercentageUnit")
    PercentageUnit_json_marshal(stream, val)
    stream.WriteMore()
}
