package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type ImageConfig_json struct {
}
func (json ImageConfig_json) Type() interface{} {
  var val ImageConfig
  return val
}
func (json ImageConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  ImageConfig_json_unmarshal(iter, out.(*ImageConfig))
}
func (json ImageConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  ImageConfig_json_marshal(stream, val.(ImageConfig))
}
func ImageConfig_json_unmarshal(iter *jsoniter.Iterator, out *ImageConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !ImageConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func ImageConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *ImageConfig) bool {
  if EntityConfig_json_unmarshal_field(iter, field, &out.EntityConfig) { return true }
  switch {
  case field == `content_type`:
    iter.ReadString(&(*out).ContentType)
    return true
  case field == `image_topic`:
    iter.ReadString(&(*out).ImageTopic)
    return true
  case field == `image_url`:
    iter.ReadString(&(*out).ImageURL)
    return true
  case field == `url_topic`:
    iter.ReadString(&(*out).UrlTopic)
    return true
  }
  return false
}
func ImageConfig_json_marshal(stream *jsoniter.Stream, val ImageConfig) {
    stream.WriteObjectHead()
    ImageConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func ImageConfig_json_marshal_field(stream *jsoniter.Stream, val ImageConfig) {
    EntityConfig_json_marshal_field(stream, val.EntityConfig)
    stream.WriteObjectField(`content_type`)
    stream.WriteString(val.ContentType)
    stream.WriteMore()
    stream.WriteObjectField(`image_topic`)
    stream.WriteString(val.ImageTopic)
    stream.WriteMore()
    stream.WriteObjectField(`image_url`)
    stream.WriteString(val.ImageURL)
    stream.WriteMore()
    stream.WriteObjectField(`url_topic`)
    stream.WriteString(val.UrlTopic)
    stream.WriteMore()
}
