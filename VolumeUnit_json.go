package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type VolumeUnit_json struct {
}
func (json VolumeUnit_json) Type() interface{} {
  var val VolumeUnit
  return val
}
func (json VolumeUnit_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  VolumeUnit_json_unmarshal(iter, out.(*VolumeUnit))
}
func (json VolumeUnit_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  VolumeUnit_json_marshal(stream, val.(VolumeUnit))
}
func VolumeUnit_json_unmarshal(iter *jsoniter.Iterator, out *VolumeUnit) {
    iter.ReadString((*string)(out))
}
func VolumeUnit_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *VolumeUnit) bool {
  if field == "VolumeUnit" {
    VolumeUnit_json_unmarshal(iter, out)
    return true
  }
  return false
}
func VolumeUnit_json_marshal(stream *jsoniter.Stream, val VolumeUnit) {
    stream.WriteString((string)(val))
}
func VolumeUnit_json_marshal_field(stream *jsoniter.Stream, val VolumeUnit) {
    stream.WriteObjectField("VolumeUnit")
    VolumeUnit_json_marshal(stream, val)
    stream.WriteMore()
}
