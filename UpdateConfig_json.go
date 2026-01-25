package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type UpdateConfig_json struct {
}
func (json UpdateConfig_json) Type() interface{} {
  var val UpdateConfig
  return val
}
func (json UpdateConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  UpdateConfig_json_unmarshal(iter, out.(*UpdateConfig))
}
func (json UpdateConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  UpdateConfig_json_marshal(stream, val.(UpdateConfig))
}
func UpdateConfig_json_unmarshal(iter *jsoniter.Iterator, out *UpdateConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !UpdateConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func UpdateConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *UpdateConfig) bool {
  if EntityConfig_json_unmarshal_field(iter, field, &out.EntityConfig) { return true }
  switch {
  case field == `cmd_t`:
    iter.ReadString(&(*out).CommandTopic)
    return true
  case field == `latest_ver_t`:
    iter.ReadString(&(*out).LatestVersionTopic)
    return true
  case field == `latest_ver_tpl`:
    iter.ReadString(&(*out).LatestVersionTemplate)
    return true
  case field == `pl_install`:
    iter.ReadString(&(*out).PayloadInstall)
    return true
  case field == `title`:
    iter.ReadString(&(*out).Title)
    return true
  case field == `rel_s`:
    iter.ReadString(&(*out).ReleaseSummary)
    return true
  case field == `ent_pic`:
    iter.ReadString(&(*out).EntityPicture)
    return true
  }
  return false
}
func UpdateConfig_json_marshal(stream *jsoniter.Stream, val UpdateConfig) {
    stream.WriteObjectHead()
    UpdateConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func UpdateConfig_json_marshal_field(stream *jsoniter.Stream, val UpdateConfig) {
    EntityConfig_json_marshal_field(stream, val.EntityConfig)
    stream.WriteObjectField(`cmd_t`)
    stream.WriteString(val.CommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`latest_ver_t`)
    stream.WriteString(val.LatestVersionTopic)
    stream.WriteMore()
    stream.WriteObjectField(`latest_ver_tpl`)
    stream.WriteString(val.LatestVersionTemplate)
    stream.WriteMore()
    stream.WriteObjectField(`pl_install`)
    stream.WriteString(val.PayloadInstall)
    stream.WriteMore()
    stream.WriteObjectField(`title`)
    stream.WriteString(val.Title)
    stream.WriteMore()
    stream.WriteObjectField(`rel_s`)
    stream.WriteString(val.ReleaseSummary)
    stream.WriteMore()
    stream.WriteObjectField(`ent_pic`)
    stream.WriteString(val.EntityPicture)
    stream.WriteMore()
}
