package main

import (
	"strings"
	"testing"
)

const fakeSums = `aaaa  sinjal_0.1.0_darwin_amd64.tar.gz
bbbb  sinjal_0.1.0_darwin_arm64.tar.gz
cccc  sinjal_0.1.0_linux_amd64.tar.gz
dddd  sinjal_0.1.0_linux_arm64.tar.gz
`

func TestRender(t *testing.T) {
	got, err := render("0.1.0", strings.NewReader(fakeSums))
	if err != nil {
		t.Fatal(err)
	}
	s := string(got)
	for _, want := range []string{
		`class Sinjal < Formula`,
		`version "0.1.0"`,
		"on_macos do\n    if Hardware::CPU.arm?\n      url \"https://github.com/drilonrecica/sinjal/releases/download/v0.1.0/sinjal_0.1.0_darwin_arm64.tar.gz\"\n      sha256 \"bbbb\"\n    else\n      url \"https://github.com/drilonrecica/sinjal/releases/download/v0.1.0/sinjal_0.1.0_darwin_amd64.tar.gz\"\n      sha256 \"aaaa\"",
		"on_linux do\n    if Hardware::CPU.arm?\n      url \"https://github.com/drilonrecica/sinjal/releases/download/v0.1.0/sinjal_0.1.0_linux_arm64.tar.gz\"\n      sha256 \"dddd\"\n    else\n      url \"https://github.com/drilonrecica/sinjal/releases/download/v0.1.0/sinjal_0.1.0_linux_amd64.tar.gz\"\n      sha256 \"cccc\"",
		`bin.install "sinjal"`,
		`shell_output("#{bin}/sinjal version")`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("formula missing %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "{{") {
		t.Errorf("unrendered template action:\n%s", s)
	}
}

func TestRenderErrors(t *testing.T) {
	if _, err := render("0.1.0", strings.NewReader("aaaa  sinjal_0.1.0_darwin_amd64.tar.gz\n")); err == nil || !strings.Contains(err.Error(), "sinjal_0.1.0_darwin_arm64.tar.gz") {
		t.Errorf("missing checksum: err = %v", err)
	}
	if _, err := render("", strings.NewReader(fakeSums)); err == nil {
		t.Error("empty version: want error")
	}
}

// checksums.txt also lists an SBOM per archive; the formula takes the
// archives' sums only.
func TestRenderIgnoresSBOMs(t *testing.T) {
	sums := ""
	for _, l := range strings.SplitAfter(fakeSums, "\n") {
		if f := strings.Fields(l); len(f) == 2 {
			sums += l + "ffff  " + f[1] + ".sbom.json\n"
		}
	}
	got, err := render("0.1.0", strings.NewReader(sums))
	if err != nil {
		t.Fatal(err)
	}
	if s := string(got); strings.Contains(s, "ffff") || strings.Contains(s, ".sbom.json") || !strings.Contains(s, `sha256 "bbbb"`) {
		t.Errorf("formula uses an SBOM line:\n%s", s)
	}
}
