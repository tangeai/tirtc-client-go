package tirtc

import (
	"errors"
	"testing"
)

func TestSendCommandRejectsReservedCommandIDs(t *testing.T) {
	connection := &Conn{}
	for _, commandID := range []uint32{0, 1, firstApplicationCommandID - 1} {
		if err := connection.SendCommand(commandID, nil); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("SendCommand(%#x) error = %v, want ErrInvalidArgument", commandID, err)
		}
	}
	if err := connection.SendCommand(firstApplicationCommandID, nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("SendCommand(%#x) error = %v, want lifecycle preflight", firstApplicationCommandID, err)
	}
}
