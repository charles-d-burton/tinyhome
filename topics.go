package tinyhome

import "fmt"

// TopicBuilder helps construct structured MQTT topics.
// It follows the pattern: prefix/node_id/object_id/suffix
type TopicBuilder struct {
	Prefix string
	NodeID string
}

// NewTopicBuilder creates a new TopicBuilder.
func NewTopicBuilder(prefix, nodeID string) *TopicBuilder {
	return &TopicBuilder{
		Prefix: prefix,
		NodeID: nodeID,
	}
}

// StateTopic returns a topic for publishing state updates.
// Format: prefix/node_id/object_id/state
func (t *TopicBuilder) StateTopic(objectID string) string {
	return fmt.Sprintf("%s/%s/%s/state", t.Prefix, t.NodeID, objectID)
}

// CommandTopic returns a topic for receiving commands.
// Format: prefix/node_id/object_id/set
func (t *TopicBuilder) CommandTopic(objectID string) string {
	return fmt.Sprintf("%s/%s/%s/set", t.Prefix, t.NodeID, objectID)
}

// AvailabilityTopic returns a topic for device availability.
// Format: prefix/node_id/status
func (t *TopicBuilder) AvailabilityTopic() string {
	return fmt.Sprintf("%s/%s/status", t.Prefix, t.NodeID)
}

// Topic returns a custom topic with the given suffix.
// Format: prefix/node_id/object_id/suffix
func (t *TopicBuilder) Topic(objectID, suffix string) string {
	return fmt.Sprintf("%s/%s/%s/%s", t.Prefix, t.NodeID, objectID, suffix)
}
