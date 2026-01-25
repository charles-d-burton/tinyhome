package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type TimeUnit_json struct {
}
func (json TimeUnit_json) Type() interface{} {
  var val TimeUnit
  return val
}
func (json TimeUnit_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  TimeUnit_json_unmarshal(iter, out.(*TimeUnit))
}
func (json TimeUnit_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  TimeUnit_json_marshal(stream, val.(TimeUnit))
}
func TimeUnit_json_unmarshal(iter *jsoniter.Iterator, out *TimeUnit) {
    iter.ReadString((*string)(out))
}
func TimeUnit_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *TimeUnit) bool {
  if field == "TimeUnit" {
    TimeUnit_json_unmarshal(iter, out)
    return true
  }
  return false
}
func TimeUnit_json_marshal(stream *jsoniter.Stream, val TimeUnit) {
    stream.WriteString((string)(val))
}
func TimeUnit_json_marshal_field(stream *jsoniter.Stream, val TimeUnit) {
    stream.WriteObjectField("TimeUnit")
    TimeUnit_json_marshal(stream, val)
    stream.WriteMore()
}
