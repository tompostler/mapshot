package factorio

import "testing"

func TestDisableTreeSway(t *testing.T) {
	const want = "[path]\nwrite-data=x\n[graphics]\nshow-tree-distortion=false\nbrightness=50\n"
	for name, config := range map[string]string{
		"not set":     "[path]\nwrite-data=x\n[graphics]\nbrightness=50\n",
		"already set": "[path]\nwrite-data=x\n[graphics]\nbrightness=50\nshow-tree-distortion=true",
	} {
		if got := disableTreeSway(config); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}

	const wantNew = "[path]\nwrite-data=x\n[graphics]\nshow-tree-distortion=false\n"
	if got := disableTreeSway("[path]\nwrite-data=x"); got != wantNew {
		t.Errorf("no graphics section: got %q, want %q", got, wantNew)
	}
}
