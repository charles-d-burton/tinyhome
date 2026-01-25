package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type Unit_json struct {
}
func (json Unit_json) Type() interface{} {
  var val Unit
  return val
}
func (json Unit_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  Unit_json_unmarshal(iter, out.(*Unit))
}
func (json Unit_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  Unit_json_marshal(stream, val.(Unit))
}
func Unit_json_unmarshal(iter *jsoniter.Iterator, out *Unit) {
    iter.ReadString((*string)(out))
}
func Unit_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *Unit) bool {
  if field == "Unit" {
    Unit_json_unmarshal(iter, out)
    return true
  }
  return false
}
func Unit_json_marshal(stream *jsoniter.Stream, val Unit) {
    stream.WriteString((string)(val))
}
func Unit_json_marshal_field(stream *jsoniter.Stream, val Unit) {
    stream.WriteObjectField("Unit")
    Unit_json_marshal(stream, val)
    stream.WriteMore()
}
