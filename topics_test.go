package tinyhome

import "testing"

func TestTopicBuilder(t *testing.T) {
	t.Parallel()
	tb := NewTopicBuilder("home", "living_room")

	expectedState := "home/living_room/temp/state"
	if got := tb.StateTopic("temp"); got != expectedState {
		t.Errorf("StateTopic: expected %s, got %s", expectedState, got)
	}

	expectedCmd := "home/living_room/light/set"
	if got := tb.CommandTopic("light"); got != expectedCmd {
		t.Errorf("CommandTopic: expected %s, got %s", expectedCmd, got)
	}

	expectedAvail := "home/living_room/status"
	if got := tb.AvailabilityTopic(); got != expectedAvail {
		t.Errorf("AvailabilityTopic: expected %s, got %s", expectedAvail, got)
	}
	
	expectedCustom := "home/living_room/camera/image"
	if got := tb.Topic("camera", "image"); got != expectedCustom {
		t.Errorf("Topic: expected %s, got %s", expectedCustom, got)
	}
}
