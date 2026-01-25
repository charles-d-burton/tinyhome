package tinyhome

import jsoniter "github.com/json-iterator/tinygo"

type SelectConfig_json struct {
}
func (json SelectConfig_json) Type() interface{} {
  var val SelectConfig
  return val
}
func (json SelectConfig_json) Unmarshal(iter *jsoniter.Iterator, out interface{}) {
  SelectConfig_json_unmarshal(iter, out.(*SelectConfig))
}
func (json SelectConfig_json) Marshal(stream *jsoniter.Stream, val interface{}) {
  SelectConfig_json_marshal(stream, val.(SelectConfig))
}
func SelectConfig_json_unmarshal(iter *jsoniter.Iterator, out *SelectConfig) {
  more := iter.ReadObjectHead()
  for more {
    field := iter.ReadObjectField()
    if !SelectConfig_json_unmarshal_field(iter, field, out) {
      iter.Skip()
    }
    more = iter.ReadObjectMore()
  }
}
func SelectConfig_json_unmarshal_field(iter *jsoniter.Iterator, field string, out *SelectConfig) bool {
  if EntityConfig_json_unmarshal_field(iter, field, &out.EntityConfig) { return true }
  switch {
  case field == `cmd_t`:
    iter.ReadString(&(*out).CommandTopic)
    return true
  case field == `ops`:
    SelectConfig_array1_json_unmarshal(iter, &(*out).Options)
    return true
  }
  return false
}
func SelectConfig_array1_json_unmarshal (iter *jsoniter.Iterator, out *[]string) {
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
func SelectConfig_json_marshal(stream *jsoniter.Stream, val SelectConfig) {
    stream.WriteObjectHead()
    SelectConfig_json_marshal_field(stream, val)
    stream.WriteObjectTail()
}
func SelectConfig_json_marshal_field(stream *jsoniter.Stream, val SelectConfig) {
    EntityConfig_json_marshal_field(stream, val.EntityConfig)
    stream.WriteObjectField(`cmd_t`)
    stream.WriteString(val.CommandTopic)
    stream.WriteMore()
    stream.WriteObjectField(`ops`)
    SelectConfig_array2_json_marshal(stream, val.Options)
    stream.WriteMore()
}
func SelectConfig_array2_json_marshal (stream *jsoniter.Stream, val []string) {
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
