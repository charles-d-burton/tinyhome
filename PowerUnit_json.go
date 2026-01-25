package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type PowerUnit_json struct {
}
func (json PowerUnit_json) Type() interface{} {
  var val PowerUnit
  return val
}
func (json PowerUnit_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  PowerUnit_json_unmarshal(iter, out.(*PowerUnit))
}
func (json PowerUnit_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  PowerUnit_json_marshal(stream, val.(PowerUnit))
}
func PowerUnit_json_unmarshal(iter *jsoniter.Iterator, out *PowerUnit) {
    iter.ReadString((*string)(out))
}
func PowerUnit_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *PowerUnit) bool {
  if field == "PowerUnit" {
    PowerUnit_json_unmarshal(iter, out)
    return true
  }
  return false
}
func PowerUnit_json_marshal(stream *jsoniter.Stream, val PowerUnit) {
    stream.WriteString((string)(val))
}
func PowerUnit_json_marshal_field(stream *jsoniter.Stream, val PowerUnit) {
    stream.WriteObjectField("PowerUnit")
    PowerUnit_json_marshal(stream, val)
    stream.WriteMore()
}
