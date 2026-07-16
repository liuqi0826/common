package clipboard

import "testing"

func TestAPI(t *testing.T) {
	_, err := GetString()
	if err != nil && err != ErrNotSupported {
		t.Logf("get: %v", err)
	}
	_ = SetString("common-clipboard-test")
}
