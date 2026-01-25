package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type ConcentrationUnit_json struct {
}
func (json ConcentrationUnit_json) Type() interface{} {
  var val ConcentrationUnit
  return val
}
func (json ConcentrationUnit_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  ConcentrationUnit_json_unmarshal(iter, out.(*ConcentrationUnit))
}
func (json ConcentrationUnit_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  ConcentrationUnit_json_marshal(stream, val.(ConcentrationUnit))
}
func ConcentrationUnit_json_unmarshal(iter *jsoniter.Iterator, out *ConcentrationUnit) {
    iter.ReadString((*string)(out))
}
func ConcentrationUnit_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *ConcentrationUnit) bool {
  if field == "ConcentrationUnit" {
    ConcentrationUnit_json_unmarshal(iter, out)
    return true
  }
  return false
}
func ConcentrationUnit_json_marshal(stream *jsoniter.Stream, val ConcentrationUnit) {
    stream.WriteString((string)(val))
}
func ConcentrationUnit_json_marshal_field(stream *jsoniter.Stream, val ConcentrationUnit) {
    stream.WriteObjectField("ConcentrationUnit")
    ConcentrationUnit_json_marshal(stream, val)
    stream.WriteMore()
}
