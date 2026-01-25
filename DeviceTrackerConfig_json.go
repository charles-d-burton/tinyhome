package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type DeviceTrackerConfig_json struct {
}
func (json DeviceTrackerConfig_json) Type() interface{} {
  var val DeviceTrackerConfig
  return val
}
func (json DeviceTrackerConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  DeviceTrackerConfig_json_unmarshal(iter, out.(*DeviceTrackerConfig))
}
func (json DeviceTrackerConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  DeviceTrackerConfig_json_marshal(stream, val.(DeviceTrackerConfig))
}
func DeviceTrackerConfig_json_unmarshal(iter *jsoniter.Iterator, out *DeviceTrackerConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !DeviceTrackerConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func DeviceTrackerConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *DeviceTrackerConfig) bool {
  if EntityConfig_json_unmarshal_field(iter, field, &out.EntityConfig) { return true }
  switch {
  case field == `pl_home`:
    iter.ReadString(&(*out).PayloadHome)
    return true
  case field == `pl_not_home`:
    iter.ReadString(&(*out).PayloadNotHome)
    return true
  case field == `source_type`:
    iter.ReadString(&(*out).SourceType)
    return true
  case field == `json_attr_t`:
    iter.ReadString(&(*out).JsonAttributesTopic)
    return true
  case field == `gps_accuracy`:
    iter.ReadInt(&(*out).GpsAccuracy)
    return true
  }
  return false
}
func DeviceTrackerConfig_json_marshal(stream *jsoniter.Stream, val DeviceTrackerConfig) {
    stream.WriteObjectHead()
    DeviceTrackerConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func DeviceTrackerConfig_json_marshal_field(stream *jsoniter.Stream, val DeviceTrackerConfig) {
    EntityConfig_json_marshal_field(stream, val.EntityConfig)
    stream.WriteObjectField(`pl_home`)
    stream.WriteString(val.PayloadHome)
    stream.WriteMore()
    stream.WriteObjectField(`pl_not_home`)
    stream.WriteString(val.PayloadNotHome)
    stream.WriteMore()
    stream.WriteObjectField(`source_type`)
    stream.WriteString(val.SourceType)
    stream.WriteMore()
    stream.WriteObjectField(`json_attr_t`)
    stream.WriteString(val.JsonAttributesTopic)
    stream.WriteMore()
    stream.WriteObjectField(`gps_accuracy`)
    stream.WriteInt(val.GpsAccuracy)
    stream.WriteMore()
}
