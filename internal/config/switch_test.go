package config

import "testing"

func TestSwitchStartsAsGiven(t *testing.T) {
	if !NewSwitch(true).On() || NewSwitch(false).On() {
		t.Error("switch should report its initial state")
	}
}

func TestSwitchSetFlipsOn(t *testing.T) {
	sw := NewSwitch(true)
	sw.Set(false)
	if sw.On() {
		t.Error("switch should be off after Set(false)")
	}
	sw.Set(true)
	if !sw.On() {
		t.Error("switch should be on after Set(true)")
	}
}

func TestNilSwitchIsOn(t *testing.T) {
	if !IsOn(nil) {
		t.Error("a nil Switch should read as on")
	}
	if IsOn(NewSwitch(false)) {
		t.Error("an off Switch should read as off")
	}
}
