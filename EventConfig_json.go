package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type EventConfig_json struct {
}
func (json EventConfig_json) Type() interface{} {
  var val EventConfig
  return val
}
func (json EventConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  EventConfig_json_unmarshal(iter, out.(*EventConfig))
}
func (json EventConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  EventConfig_json_marshal(stream, val.(EventConfig))
}
func EventConfig_json_unmarshal(iter *jsoniter.Iterator, out *EventConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !EventConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func EventConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *EventConfig) bool {
  if EntityConfig_json_unmarshal_field(iter, field, &out.EntityConfig) { return true }
  switch {
  case field == `event_types`:
    EventConfig_array1_json_unmarshal(iter, &(*out).EventTypes)
    return true
  }
  return false
}
func EventConfig_array1_json_unmarshal (iter *jsoniter.Iterator, out *[]string) {
  i := 0
  val := *out
  more := iter.ReadArrayHead()
  for more {
    if i == len(val) {
      val = append(val, make([]string, 4)...)
    }
    iter.ReadString(&val[i])
    i++
    more = iter.ReadArrayMore()
  }
  if i == 0 {
    *out = []string{}
  } else {
    *out = val[:i]
  }
}
func EventConfig_json_marshal(stream *jsoniter.Stream, val EventConfig) {
    stream.WriteObjectHead()
    EventConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func EventConfig_json_marshal_field(stream *jsoniter.Stream, val EventConfig) {
    EntityConfig_json_marshal_field(stream, val.EntityConfig)
    stream.WriteObjectField(`event_types`)
    EventConfig_array2_json_marshal(stream, val.EventTypes)
    stream.WriteMore()
}
func EventConfig_array2_json_marshal (stream *jsoniter.Stream, val []string) {
  if len(val) == 0 {
    stream.WriteEmptyArray()
  } else {
    stream.WriteArrayHead()
    for i, elem := range val {
      if i != 0 { stream.WriteMore() }
    stream.WriteString(elem)
    }
    stream.WriteArrayTail()
  }
}
