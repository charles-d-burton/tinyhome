package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type SignalStrengthUnit_json struct {
}
func (json SignalStrengthUnit_json) Type() interface{} {
  var val SignalStrengthUnit
  return val
}
func (json SignalStrengthUnit_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  SignalStrengthUnit_json_unmarshal(iter, out.(*SignalStrengthUnit))
}
func (json SignalStrengthUnit_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  SignalStrengthUnit_json_marshal(stream, val.(SignalStrengthUnit))
}
func SignalStrengthUnit_json_unmarshal(iter *jsoniter.Iterator, out *SignalStrengthUnit) {
    iter.ReadString((*string)(out))
}
func SignalStrengthUnit_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *SignalStrengthUnit) bool {
  if field == "SignalStrengthUnit" {
    SignalStrengthUnit_json_unmarshal(iter, out)
    return true
  }
  return false
}
func SignalStrengthUnit_json_marshal(stream *jsoniter.Stream, val SignalStrengthUnit) {
    stream.WriteString((string)(val))
}
func SignalStrengthUnit_json_marshal_field(stream *jsoniter.Stream, val SignalStrengthUnit) {
    stream.WriteObjectField("SignalStrengthUnit")
    SignalStrengthUnit_json_marshal(stream, val)
    stream.WriteMore()
}
