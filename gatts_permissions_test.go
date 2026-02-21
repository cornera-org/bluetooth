package bluetooth

import "testing"

func TestCharacteristicPermissionsEncryption(t *testing.T) {
	p := CharacteristicReadEncryptionRequiredPermission | CharacteristicWriteEncryptionRequiredPermission

	if !p.ReadEncryptionRequired() {
		t.Fatalf("expected ReadEncryptionRequired to be true")
	}
	if !p.WriteEncryptionRequired() {
		t.Fatalf("expected WriteEncryptionRequired to be true")
	}
	if p.Read() {
		t.Fatalf("did not expect Read to be true without CharacteristicReadPermission")
	}
	if p.Write() {
		t.Fatalf("did not expect Write to be true without CharacteristicWritePermission")
	}
}
