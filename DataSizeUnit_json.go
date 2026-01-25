package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type DataSizeUnit_json struct {
}
func (json DataSizeUnit_json) Type() interface{} {
  var val DataSizeUnit
  return val
}
func (json DataSizeUnit_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  DataSizeUnit_json_unmarshal(iter, out.(*DataSizeUnit))
}
func (json DataSizeUnit_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  DataSizeUnit_json_marshal(stream, val.(DataSizeUnit))
}
func DataSizeUnit_json_unmarshal(iter *jsoniter.Iterator, out *DataSizeUnit) {
    iter.ReadString((*string)(out))
}
func DataSizeUnit_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *DataSizeUnit) bool {
  if field == "DataSizeUnit" {
    DataSizeUnit_json_unmarshal(iter, out)
    return true
  }
  return false
}
func DataSizeUnit_json_marshal(stream *jsoniter.Stream, val DataSizeUnit) {
    stream.WriteString((string)(val))
}
func DataSizeUnit_json_marshal_field(stream *jsoniter.Stream, val DataSizeUnit) {
    stream.WriteObjectField("DataSizeUnit")
    DataSizeUnit_json_marshal(stream, val)
    stream.WriteMore()
}
