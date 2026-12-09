//go:build darwin

package devnet

import (
	"context"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestRouteMsgInteresting(t *testing.T) {
	for _, typ := range []byte{
		unix.RTM_ADD, unix.RTM_DELETE, unix.RTM_CHANGE,
		unix.RTM_NEWADDR, unix.RTM_DELADDR,
		unix.RTM_IFINFO, unix.RTM_IFINFO2,
	} {
		if !routeMsgInteresting([]byte{0, 0, unix.RTM_VERSION, typ}) {
			t.Errorf("type %d should be interesting", typ)
		}
	}
	for _, typ := range []byte{unix.RTM_GET, unix.RTM_MISS, unix.RTM_RESOLVE} {
		if routeMsgInteresting([]byte{0, 0, unix.RTM_VERSION, typ}) {
			t.Errorf("type %d should be ignored", typ)
		}
	}
	if routeMsgInteresting([]byte{0, 0}) {
		t.Error("short message should be ignored")
	}
}

func TestWatchDarwinStartAndStop(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	ch := Watch(ctx)
	if ch == nil {
		t.Fatal("Watch returned nil on darwin")
	}
	cancel()
	select {
	case _, ok := <-ch:
		if ok {
			// Drain one buffered notification if any arrived before cancel.
			select {
			case _, ok2 := <-ch:
				if ok2 {
					t.Fatal("channel stayed open after cancel")
				}
			case <-time.After(time.Second):
				t.Fatal("channel did not close after cancel")
			}
		}
	case <-time.After(time.Second):
		t.Fatal("Watch channel did not close on ctx cancel")
	}
}
