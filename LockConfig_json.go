package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type LockConfig_json struct {
}
func (json LockConfig_json) Type() interface{} {
  var val LockConfig
  return val
}
func (json LockConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  LockConfig_json_unmarshal(iter, out.(*LockConfig))
}
func (json LockConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  LockConfig_json_marshal(stream, val.(LockConfig))
}
func LockConfig_json_unmarshal(iter *jsoniter.Iterator, out *LockConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !LockConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func LockConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *LockConfig) bool {
  if EntityConfig_json_unmarshal_field(iter, field, &out.EntityConfig) { return true }
  switch {
  case field == `cmd_t`:
    iter.ReadString(&(*out).CommandTopic)
    return true
  case field == `pl_lock`:
    iter.ReadString(&(*out).PayloadLock)
    return true
  case field == `pl_unlk`:
    iter.ReadString(&(*out).PayloadUnlock)
    return true
  case field == `pl_open`:
    iter.ReadString(&(*out).PayloadOpen)
    return true
  case field == `stat_locked`:
    iter.ReadString(&(*out).StateLocked)
    return true
  case field == `stat_unlocked`:
    iter.ReadString(&(*out).StateUnlocked)
    return true
  case field == `stat_locking`:
    iter.ReadString(&(*out).StateLocking)
    return true
  case field == `stat_unlocking`:
    iter.ReadString(&(*out).StateUnlocking)
    return true
  case field == `stat_jamming`:
    iter.ReadString(&(*out).StateJamming)
    return true
  case field == `opt`:
    iter.ReadBool(&(*out).Optimistic)
    return true
  case field == `ret`:
    iter.ReadBool(&(*out).Retain)
    return true
  }
  return false
}
func LockConfig_json_marshal(stream *jsoniter.Stream, val LockConfig) {
    stream.WriteObjectHead()
    LockConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func LockConfig_json_marshal_field(stream *jsoniter.Stream, val LockConfig) {
    EntityConfig_json_marshal_field(stream, val.EntityConfig)
    stream.WriteObjectField(`cmd_t`)
    stream.WriteString(val.CommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`pl_lock`)
    stream.WriteString(val.PayloadLock)
    stream.WriteMore()
    stream.WriteObjectField(`pl_unlk`)
    stream.WriteString(val.PayloadUnlock)
    stream.WriteMore()
    stream.WriteObjectField(`pl_open`)
    stream.WriteString(val.PayloadOpen)
    stream.WriteMore()
    stream.WriteObjectField(`stat_locked`)
    stream.WriteString(val.StateLocked)
    stream.WriteMore()
    stream.WriteObjectField(`stat_unlocked`)
    stream.WriteString(val.StateUnlocked)
    stream.WriteMore()
    stream.WriteObjectField(`stat_locking`)
    stream.WriteString(val.StateLocking)
    stream.WriteMore()
    stream.WriteObjectField(`stat_unlocking`)
    stream.WriteString(val.StateUnlocking)
    stream.WriteMore()
    stream.WriteObjectField(`stat_jamming`)
    stream.WriteString(val.StateJamming)
    stream.WriteMore()
    stream.WriteObjectField(`opt`)
    stream.WriteBool(val.Optimistic)
    stream.WriteMore()
    stream.WriteObjectField(`ret`)
    stream.WriteBool(val.Retain)
    stream.WriteMore()
}
