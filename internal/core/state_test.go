package core

import (
	"reflect"
	"testing"
	"time"
)

type fake struct {
	keys []string
	x, y int
	down bool
}

func (f *fake) Apply(k []string, x, y int, d bool) {
	f.keys = append([]string{}, k...)
	f.x = x
	f.y = y
	f.down = d
}
func TestApprovalAndStale(t *testing.T) {
	f := &fake{}
	h := New(f, time.Second)
	h.Join("a")
	if h.Update("a", GuestState{Seq: 1}) != ErrDenied {
		t.Fatal("approval missing")
	}
	h.Approve("a", Permissions{Keyboard: true})
	if e := h.Update("a", GuestState{Seq: 3, Keys: []string{"KeyA"}}); e != nil {
		t.Fatal(e)
	}
	if h.Update("a", GuestState{Seq: 2}) != ErrStale {
		t.Fatal("accepted stale")
	}
	if !reflect.DeepEqual(f.keys, []string{"KeyA"}) {
		t.Fatal(f.keys)
	}
}
func TestSharedKeyReleaseDisconnect(t *testing.T) {
	f := &fake{}
	h := New(f, time.Second)
	for _, id := range []string{"a", "b"} {
		h.Join(id)
		h.Approve(id, Permissions{Keyboard: true})
	}
	h.Update("a", GuestState{Seq: 1, Keys: []string{"Space"}})
	h.Update("b", GuestState{Seq: 1, Keys: []string{"Space", "KeyB"}})
	h.Release("a")
	if !reflect.DeepEqual(f.keys, []string{"Space", "KeyB"}) {
		t.Fatal(f.keys)
	}
	h.Release("b")
	if len(f.keys) != 0 {
		t.Fatal(f.keys)
	}
}
func TestRevokeTimeoutReleaseAll(t *testing.T) {
	f := &fake{}
	h := New(f, time.Millisecond)
	h.Join("a")
	h.Approve("a", Permissions{Keyboard: true, Mouse: true})
	h.Update("a", GuestState{Seq: 1, Keys: []string{"KeyX"}, MouseDown: true})
	h.Revoke("a")
	if len(f.keys) != 0 || f.down {
		t.Fatal("revoke stuck")
	}
	h.Approve("a", Permissions{Keyboard: true})
	h.Update("a", GuestState{Seq: 2, Keys: []string{"KeyX"}})
	h.Expire(time.Now().Add(time.Second))
	if h.Count() != 0 || len(f.keys) > 0 {
		t.Fatal("timeout")
	}
	h.Join("z")
	h.Approve("z", Permissions{Keyboard: true})
	h.Update("z", GuestState{Seq: 1, Keys: []string{"KeyX"}})
	h.ReleaseAll()
	if len(f.keys) != 0 {
		t.Fatal("kill switch")
	}
}
