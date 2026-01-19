package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type TemperatureUnit_json struct {
}
func (json TemperatureUnit_json) Type() any {
  var val TemperatureUnit
  return val
}
func (json TemperatureUnit_json) Unmarshal(iter *jsoniter.Iterator, out any) {
  TemperatureUnit_json_unmarshal(iter, out.(*TemperatureUnit))
}
func (json TemperatureUnit_json) Marshal(stream *jsoniter.Stream, val any) {
  TemperatureUnit_json_marshal(stream, val.(TemperatureUnit))
}
func TemperatureUnit_json_unmarshal(iter *jsoniter.Iterator, out *TemperatureUnit) {
    iter.ReadString((*string)(out))
}
func TemperatureUnit_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *TemperatureUnit) bool {
  if field == "TemperatureUnit" {
    TemperatureUnit_json_unmarshal(iter, out)
    return true
  }
  return false
}
func TemperatureUnit_json_marshal(stream *jsoniter.Stream, val TemperatureUnit) {
    stream.WriteString((string)(val))
}
func TemperatureUnit_json_marshal_field(stream *jsoniter.Stream, val TemperatureUnit) {
    stream.WriteObjectField("TemperatureUnit")
    TemperatureUnit_json_marshal(stream, val)
    stream.WriteMore()
}
