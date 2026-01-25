package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type SpeedUnit_json struct {
}
func (json SpeedUnit_json) Type() interface{} {
  var val SpeedUnit
  return val
}
func (json SpeedUnit_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  SpeedUnit_json_unmarshal(iter, out.(*SpeedUnit))
}
func (json SpeedUnit_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  SpeedUnit_json_marshal(stream, val.(SpeedUnit))
}
func SpeedUnit_json_unmarshal(iter *jsoniter.Iterator, out *SpeedUnit) {
    iter.ReadString((*string)(out))
}
func SpeedUnit_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *SpeedUnit) bool {
  if field == "SpeedUnit" {
    SpeedUnit_json_unmarshal(iter, out)
    return true
  }
  return false
}
func SpeedUnit_json_marshal(stream *jsoniter.Stream, val SpeedUnit) {
    stream.WriteString((string)(val))
}
func SpeedUnit_json_marshal_field(stream *jsoniter.Stream, val SpeedUnit) {
    stream.WriteObjectField("SpeedUnit")
    SpeedUnit_json_marshal(stream, val)
    stream.WriteMore()
}
