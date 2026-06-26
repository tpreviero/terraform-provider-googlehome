package foyer

import (
	"os"
	"path/filepath"
	"testing"
)

// goldenDir points at the YAML the legacy Kotlin generator produced. The encoder must
// reproduce these byte-for-byte from the equivalent typed model.
const goldenDir = "../../../indahouse-google-home"

func TestRenderYAML_OkGoogleAndOnOff(t *testing.T) {
	// Mirrors "🔼 tapparella grande camera.yml".
	a := Automation{
		Name:        "Raise tapparella grande camera roller shutter",
		Description: "Automation to raise tapparella grande roller shutter for room camera",
		Starters: []Starter{
			{OkGoogle: "alza  la tapparella grande della camera"},
			{OkGoogle: "tira su  la tapparella grande della camera"},
		},
		Actions: []Action{
			{OnOff: &OnOff{On: false, Devices: []string{"tapparella grande lower - camera"}}},
			{OnOff: &OnOff{On: true, Devices: []string{"tapparella grande raise - camera"}}},
			{DelaySeconds: 20},
			{OnOff: &OnOff{On: false, Devices: []string{"tapparella grande raise - camera"}}},
		},
	}
	assertGolden(t, "🔼 tapparella grande camera.yml", a)
}

func TestRenderYAML_MultiDevice(t *testing.T) {
	// Mirrors "🔼 sera.yml".
	devLower := []string{
		"tapparella lower - cameretta",
		"tapparella grande lower - camera",
		"tapparella piccola lower - camera",
		"tapparella lower - bagno vecchio",
	}
	devRaise := []string{
		"tapparella raise - cameretta",
		"tapparella grande raise - camera",
		"tapparella piccola raise - camera",
		"tapparella raise - bagno vecchio",
	}
	a := Automation{
		Name:        "Raise sera roller shutters",
		Description: "Automation to raise roller shutters for group sera",
		Starters: []Starter{
			{OkGoogle: "alza le tapparelle del gruppo sera"},
			{OkGoogle: "tira su le tapparelle del gruppo sera"},
		},
		Actions: []Action{
			{OnOff: &OnOff{On: false, Devices: devLower}},
			{OnOff: &OnOff{On: true, Devices: devRaise}},
			{DelaySeconds: 20},
			{OnOff: &OnOff{On: false, Devices: devRaise}},
		},
	}
	assertGolden(t, "🔼 sera.yml", a)
}

func assertGolden(t *testing.T, filename string, a Automation) {
	t.Helper()
	want, err := os.ReadFile(filepath.Join(goldenDir, filename))
	if err != nil {
		t.Skipf("golden file unavailable (%v); skipping byte-identity check", err)
		return
	}
	got := RenderYAML(a)
	if got != string(want) {
		t.Errorf("RenderYAML mismatch for %s\n--- got ---\n%s\n--- want ---\n%s", filename, got, string(want))
	}
}
