package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type CameraConfig_json struct {
}
func (json CameraConfig_json) Type() interface{} {
  var val CameraConfig
  return val
}
func (json CameraConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  CameraConfig_json_unmarshal(iter, out.(*CameraConfig))
}
func (json CameraConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  CameraConfig_json_marshal(stream, val.(CameraConfig))
}
func CameraConfig_json_unmarshal(iter *jsoniter.Iterator, out *CameraConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !CameraConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func CameraConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *CameraConfig) bool {
  if EntityConfig_json_unmarshal_field(iter, field, &out.EntityConfig) { return true }
  switch {
  case field == `topic`:
    iter.ReadString(&(*out).Topic)
    return true
  case field == `image_encoding`:
    iter.ReadString(&(*out).ImageEncoding)
    return true
  }
  return false
}
func CameraConfig_json_marshal(stream *jsoniter.Stream, val CameraConfig) {
    stream.WriteObjectHead()
    CameraConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func CameraConfig_json_marshal_field(stream *jsoniter.Stream, val CameraConfig) {
    EntityConfig_json_marshal_field(stream, val.EntityConfig)
    stream.WriteObjectField(`topic`)
    stream.WriteString(val.Topic)
    stream.WriteMore()
    stream.WriteObjectField(`image_encoding`)
    stream.WriteString(val.ImageEncoding)
    stream.WriteMore()
}
