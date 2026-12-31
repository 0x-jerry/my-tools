package input

import "testing"

func TestSpecialKeysAndResolveKey(t *testing.T) {
	if SpecialForKey(0xA2) != SpecialCtrlLeft || SpecialForKey(0xA3) != SpecialCtrlRight {
		t.Fatal("left/right ctrl mapping")
	}
	if SpecialForKey(0x26) != SpecialUp || SpecialForKey(0x27) != SpecialRight {
		t.Fatal("arrow mapping")
	}
	if SpecialForKey(0x41) != SpecialNone {
		t.Fatal("letter should use layout")
	}
	lookup := func(vk uint32) string {
		if vk == 0x41 {
			return NormalizeChar('a')
		}
		return ""
	}
	key := ResolveKey(0x41, 0x1E, false, lookup)
	if key.Label.Text != "A" || key.Label.Special != SpecialNone || key.ID.Scan != 0x1E {
		t.Fatalf("letter key = %+v", key)
	}
	key = ResolveKey(0x26, 0x48, true, lookup)
	if key.Label.Special != SpecialUp || !key.ID.Extended {
		t.Fatalf("extended arrow = %+v", key)
	}
	key = ResolveKey(0xFF, 0x00, false, lookup)
	if key.Label.Special != SpecialUnknown {
		t.Fatalf("unknown = %+v", key)
	}
}

func TestInjectedAndMessages(t *testing.T) {
	if !IsInjected(0x10, true) || IsInjected(0x01, true) {
		t.Fatal("keyboard injected flag")
	}
	if !IsInjected(0x01, false) || IsInjected(0x10, false) {
		t.Fatal("mouse injected flag")
	}
	if kind, ok := KeyboardMessageKind(0x0100); !ok || kind != KeyDown {
		t.Fatal("key down message")
	}
	if kind, ok := KeyboardMessageKind(0x0105); !ok || kind != KeyUp {
		t.Fatal("syskey up message")
	}
	if _, ok := KeyboardMessageKind(0x0201); ok {
		t.Fatal("mouse message treated as keyboard")
	}
	if b, kind, ok := MouseButtonMessage(0x0207); !ok || b != ButtonMiddle || kind != MouseDown {
		t.Fatal("middle button message")
	}
	if b, kind, ok := MouseButtonMessage(0x0202); !ok || b != ButtonLeft || kind != MouseUp {
		t.Fatal("left up message")
	}
	if horizontal, delta, ok := WheelMessage(0x020A, uint32(0x00780000)); !ok || horizontal || delta != 120 {
		t.Fatalf("vertical wheel = %v %d %v", horizontal, delta, ok)
	}
	if horizontal, delta, ok := WheelMessage(0x020E, uint32(0xFF88<<16)); !ok || !horizontal || delta != -120 {
		t.Fatalf("horizontal wheel = %v %d %v", horizontal, delta, ok)
	}
	if _, _, ok := WheelMessage(0x0200, 0); ok {
		t.Fatal("mouse move treated as wheel")
	}
}

func TestWheelDirection(t *testing.T) {
	cases := []struct {
		v, h         int
		axis, direct int
	}{
		{120, 0, 0, 1},
		{-240, 0, 0, -1},
		{0, 120, 1, 1},
		{0, -120, 1, -1},
		{30, 100, 1, 1},
		{0, 0, 0, 0},
	}
	for _, tc := range cases {
		axis, dir := WheelDirection(tc.v, tc.h)
		if axis != tc.axis || dir != tc.direct {
			t.Fatalf("WheelDirection(%d,%d) = %d,%d", tc.v, tc.h, axis, dir)
		}
	}
}

func TestStartRejectsBadArguments(t *testing.T) {
	if _, err := Start(0, func(func()) {}, func(Event) {}); err == nil {
		t.Fatal("expected empty mask error")
	}
	if _, err := Start(MaskKeyboard, nil, func(Event) {}); err == nil {
		t.Fatal("expected missing post error")
	}
	if _, err := Start(MaskKeyboard, func(func()) {}, nil); err == nil {
		t.Fatal("expected missing deliver error")
	}
}
