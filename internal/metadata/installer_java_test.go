package metadata

import "testing"

func TestInstallerSupportsJavaByBundledASM(t *testing.T) {
	withASM := func(asm string) *VersionDetail {
		return &VersionDetail{Libraries: []Library{{Name: "org.ow2.asm:asm:" + asm}}}
	}
	if installerSupportsJava(withASM("9.5"), 25) {
		t.Error("ASM 9.5 must not support Java 25")
	}
	if !installerSupportsJava(withASM("9.10.1"), 25) {
		t.Error("ASM 9.10.1 must support Java 25")
	}
	if !installerSupportsJava(&VersionDetail{}, 25) {
		t.Error("installer without ASM metadata must be treated permissively")
	}
	if !installerSupportsJava(withASM("9.5"), 0) {
		t.Error("unknown Java major must be permissive")
	}
	if got := installerASMVersion(withASM("9.10.1@jar")); got != "9.10.1" {
		t.Errorf("installerASMVersion classifier form = %q, want 9.10.1", got)
	}
}
