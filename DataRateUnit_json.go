package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type DataRateUnit_json struct {
}
func (json DataRateUnit_json) Type() interface{} {
  var val DataRateUnit
  return val
}
func (json DataRateUnit_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  DataRateUnit_json_unmarshal(iter, out.(*DataRateUnit))
}
func (json DataRateUnit_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  DataRateUnit_json_marshal(stream, val.(DataRateUnit))
}
func DataRateUnit_json_unmarshal(iter *jsoniter.Iterator, out *DataRateUnit) {
    iter.ReadString((*string)(out))
}
func DataRateUnit_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *DataRateUnit) bool {
  if field == "DataRateUnit" {
    DataRateUnit_json_unmarshal(iter, out)
    return true
  }
  return false
}
func DataRateUnit_json_marshal(stream *jsoniter.Stream, val DataRateUnit) {
    stream.WriteString((string)(val))
}
func DataRateUnit_json_marshal_field(stream *jsoniter.Stream, val DataRateUnit) {
    stream.WriteObjectField("DataRateUnit")
    DataRateUnit_json_marshal(stream, val)
    stream.WriteMore()
}
