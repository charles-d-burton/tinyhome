package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type IlluminanceUnit_json struct {
}
func (json IlluminanceUnit_json) Type() interface{} {
  var val IlluminanceUnit
  return val
}
func (json IlluminanceUnit_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  IlluminanceUnit_json_unmarshal(iter, out.(*IlluminanceUnit))
}
func (json IlluminanceUnit_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  IlluminanceUnit_json_marshal(stream, val.(IlluminanceUnit))
}
func IlluminanceUnit_json_unmarshal(iter *jsoniter.Iterator, out *IlluminanceUnit) {
    iter.ReadString((*string)(out))
}
func IlluminanceUnit_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *IlluminanceUnit) bool {
  if field == "IlluminanceUnit" {
    IlluminanceUnit_json_unmarshal(iter, out)
    return true
  }
  return false
}
func IlluminanceUnit_json_marshal(stream *jsoniter.Stream, val IlluminanceUnit) {
    stream.WriteString((string)(val))
}
func IlluminanceUnit_json_marshal_field(stream *jsoniter.Stream, val IlluminanceUnit) {
    stream.WriteObjectField("IlluminanceUnit")
    IlluminanceUnit_json_marshal(stream, val)
    stream.WriteMore()
}
