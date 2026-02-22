//go:build !baremetal

package bluetooth

import "testing"

func TestBlueZAdvertisementType(t *testing.T) {
	tests := []struct {
		name string
		typ  AdvertisingType
		want string
	}{
		{name: "connectable undirected", typ: AdvertisingTypeInd, want: "peripheral"},
		{name: "connectable directed", typ: AdvertisingTypeDirectInd, want: "peripheral"},
		{name: "scannable undirected", typ: AdvertisingTypeScanInd, want: "peripheral"},
		{name: "non connectable undirected", typ: AdvertisingTypeNonConnInd, want: "broadcast"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := bluezAdvertisementType(tc.typ)
			if got != tc.want {
				t.Fatalf("unexpected advertisement type: got=%q want=%q", got, tc.want)
			}
		})
	}
}
