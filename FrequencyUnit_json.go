package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type FrequencyUnit_json struct {
}
func (json FrequencyUnit_json) Type() interface{} {
  var val FrequencyUnit
  return val
}
func (json FrequencyUnit_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  FrequencyUnit_json_unmarshal(iter, out.(*FrequencyUnit))
}
func (json FrequencyUnit_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  FrequencyUnit_json_marshal(stream, val.(FrequencyUnit))
}
func FrequencyUnit_json_unmarshal(iter *jsoniter.Iterator, out *FrequencyUnit) {
    iter.ReadString((*string)(out))
}
func FrequencyUnit_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *FrequencyUnit) bool {
  if field == "FrequencyUnit" {
    FrequencyUnit_json_unmarshal(iter, out)
    return true
  }
  return false
}
func FrequencyUnit_json_marshal(stream *jsoniter.Stream, val FrequencyUnit) {
    stream.WriteString((string)(val))
}
func FrequencyUnit_json_marshal_field(stream *jsoniter.Stream, val FrequencyUnit) {
    stream.WriteObjectField("FrequencyUnit")
    FrequencyUnit_json_marshal(stream, val)
    stream.WriteMore()
}
