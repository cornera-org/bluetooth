package bluetooth

import (
	"reflect"
	"testing"
)

func TestMakeBlueZCharFlagsEncryptionOverridesPlain(t *testing.T) {
	flags := CharacteristicReadPermission |
		CharacteristicWritePermission |
		CharacteristicReadEncryptionRequiredPermission |
		CharacteristicWriteEncryptionRequiredPermission |
		CharacteristicNotifyPermission

	got := makeBlueZCharFlags(flags)
	want := []string{
		"encrypt-read",
		"encrypt-write",
		"notify",
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected BlueZ flags: got=%v want=%v", got, want)
	}
}
