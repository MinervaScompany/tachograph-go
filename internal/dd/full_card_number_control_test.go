package dd

import (
	"testing"

	ddv1 "github.com/way-platform/tachograph-go/proto/gen/go/wayplatform/connect/tachograph/dd/v1"
)

func TestUnmarshalFullCardNumber_ControlCard(t *testing.T) {
	data := append([]byte{0x03, 0x1A}, []byte("I123456789012345")...)
	got, err := UnmarshalOptions{}.UnmarshalFullCardNumber(data)
	if err != nil {
		t.Fatal(err)
	}
	if got.GetCardType() != ddv1.EquipmentType_CONTROL_CARD || got.GetOwnerIdentification() == nil {
		t.Fatalf("got %v", got)
	}
}
