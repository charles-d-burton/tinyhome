package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type EntityConfig_json struct {
}
func (json EntityConfig_json) Type() interface{} {
  var val EntityConfig
  return val
}
func (json EntityConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  EntityConfig_json_unmarshal(iter, out.(*EntityConfig))
}
func (json EntityConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  EntityConfig_json_marshal(stream, val.(EntityConfig))
}
func EntityConfig_json_unmarshal(iter *jsoniter.Iterator, out *EntityConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !EntityConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func EntityConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *EntityConfig) bool {
  switch {
  case field == `avty_t`:
    iter.ReadString(&(*out).AvailabilityTopic)
    return true
  case field == `dev`:
    Device_json_unmarshal(iter, &(*out).Device)
    return true
  case field == `dev_cla`:
    iter.ReadString(&(*out).DeviceClass)
    return true
  case field == `en`:
    iter.ReadBool(&(*out).EnabledByDefault)
    return true
  case field == `e`:
    iter.ReadString(&(*out).Encoding)
    return true
  case field == `ent_cat`:
    iter.ReadString(&(*out).EntityCategory)
    return true
  case field == `ic`:
    iter.ReadString(&(*out).Icon)
    return true
  case field == `name`:
    iter.ReadString(&(*out).Name)
    return true
  case field == `obj_id`:
    iter.ReadString(&(*out).ObjectID)
    return true
  case field == `stat_t`:
    iter.ReadString(&(*out).StateTopic)
    return true
  case field == `uniq_id`:
    iter.ReadString(&(*out).UniqueID)
    return true
  case field == `val_tpl`:
    iter.ReadString(&(*out).ValueTemplate)
    return true
  case field == `pl_avail`:
    iter.ReadString(&(*out).PayloadAvailable)
    return true
  case field == `pl_not_avail`:
    iter.ReadString(&(*out).PayloadNotAvailable)
    return true
  case field == `json_attr_t`:
    iter.ReadString(&(*out).JsonAttributesTopic)
    return true
  case field == `json_attr_tpl`:
    iter.ReadString(&(*out).JsonAttributesTemplate)
    return true
  }
  return false
}
func EntityConfig_json_marshal(stream *jsoniter.Stream, val EntityConfig) {
    stream.WriteObjectHead()
    EntityConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func EntityConfig_json_marshal_field(stream *jsoniter.Stream, val EntityConfig) {
    stream.WriteObjectField(`avty_t`)
    stream.WriteString(val.AvailabilityTopic)
    stream.WriteMore()
    stream.WriteObjectField(`dev`)
    Device_json_marshal(stream, val.Device)
    stream.WriteMore()
    stream.WriteObjectField(`dev_cla`)
    stream.WriteString(val.DeviceClass)
    stream.WriteMore()
    stream.WriteObjectField(`en`)
    stream.WriteBool(val.EnabledByDefault)
    stream.WriteMore()
    stream.WriteObjectField(`e`)
    stream.WriteString(val.Encoding)
    stream.WriteMore()
    stream.WriteObjectField(`ent_cat`)
    stream.WriteString(val.EntityCategory)
    stream.WriteMore()
    stream.WriteObjectField(`ic`)
    stream.WriteString(val.Icon)
    stream.WriteMore()
    stream.WriteObjectField(`name`)
    stream.WriteString(val.Name)
    stream.WriteMore()
    stream.WriteObjectField(`obj_id`)
    stream.WriteString(val.ObjectID)
    stream.WriteMore()
    stream.WriteObjectField(`stat_t`)
    stream.WriteString(val.StateTopic)
    stream.WriteMore()
    stream.WriteObjectField(`uniq_id`)
    stream.WriteString(val.UniqueID)
    stream.WriteMore()
    stream.WriteObjectField(`val_tpl`)
    stream.WriteString(val.ValueTemplate)
    stream.WriteMore()
    stream.WriteObjectField(`pl_avail`)
    stream.WriteString(val.PayloadAvailable)
    stream.WriteMore()
    stream.WriteObjectField(`pl_not_avail`)
    stream.WriteString(val.PayloadNotAvailable)
    stream.WriteMore()
    stream.WriteObjectField(`json_attr_t`)
    stream.WriteString(val.JsonAttributesTopic)
    stream.WriteMore()
    stream.WriteObjectField(`json_attr_tpl`)
    stream.WriteString(val.JsonAttributesTemplate)
    stream.WriteMore()
}
