// Command genformula renders the Homebrew formula for a release from
// GoReleaser's checksums.txt (docs/27 "Homebrew"). GoReleaser's own brews
// section is deprecated in 2.x, so `make release-local` runs this instead,
// and the owner renders it from a published release's checksums.txt. It
// only writes a file; the owner copies it into the tap by hand.
package main

import (
	"bufio"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

//go:embed sinjal.rb.tmpl
var formulaTmpl string

// releaseURL is where the release workflow uploads the archives (the GitHub
// Release tagged v<version>); the names match archives.name_template in
// .goreleaser.yaml.
const releaseURL = "https://github.com/drilonrecica/sinjal/releases/download/v%s/%s"

type asset struct{ URL, SHA256 string }

type formula struct {
	Version                                          string
	DarwinARM64, DarwinAMD64, LinuxARM64, LinuxAMD64 asset
}

func main() {
	dist := flag.String("dist", "dist", "GoReleaser output directory (metadata.json and checksums.txt)")
	version := flag.String("version", "", "release version without v; read from <dist>/metadata.json when empty")
	checksums := flag.String("checksums", "", "checksums.txt to read (default <dist>/checksums.txt)")
	out := flag.String("out", "", "formula path (default <dist>/sinjal.rb)")
	flag.Parse()
	if err := run(*dist, *version, *checksums, *out); err != nil {
		fmt.Fprintln(os.Stderr, "genformula:", err)
		os.Exit(1)
	}
}

func run(dist, version, checksums, out string) error {
	if out == "" {
		out = filepath.Join(dist, "sinjal.rb")
	}
	if checksums == "" {
		checksums = filepath.Join(dist, "checksums.txt")
	}
	if version == "" {
		meta, err := os.ReadFile(filepath.Join(dist, "metadata.json"))
		if err != nil {
			return fmt.Errorf("read metadata: %w (run goreleaser first, or pass -version)", err)
		}
		var m struct {
			Version string `json:"version"`
		}
		if err := json.Unmarshal(meta, &m); err != nil {
			return fmt.Errorf("parse metadata.json: %w", err)
		}
		version = m.Version
	}
	sums, err := os.Open(checksums)
	if err != nil {
		return fmt.Errorf("open checksums: %w", err)
	}
	defer func() { _ = sums.Close() }()
	body, err := render(version, sums)
	if err != nil {
		return err
	}
	if err := os.WriteFile(out, body, 0o600); err != nil {
		return fmt.Errorf("write %s: %w", out, err)
	}
	fmt.Println("wrote", out)
	return nil
}

// render fills the formula template for version from a checksums.txt reader.
func render(version string, checksums io.Reader) ([]byte, error) {
	if version == "" {
		return nil, fmt.Errorf("empty version")
	}
	sums := map[string]string{}
	sc := bufio.NewScanner(checksums)
	for sc.Scan() {
		if f := strings.Fields(sc.Text()); len(f) == 2 {
			sums[f[1]] = f[0]
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read checksums: %w", err)
	}
	f := formula{Version: version}
	for _, t := range []struct {
		dst      *asset
		os, arch string
	}{
		{&f.DarwinARM64, "darwin", "arm64"},
		{&f.DarwinAMD64, "darwin", "amd64"},
		{&f.LinuxARM64, "linux", "arm64"},
		{&f.LinuxAMD64, "linux", "amd64"},
	} {
		name := fmt.Sprintf("sinjal_%s_%s_%s.tar.gz", version, t.os, t.arch)
		sum, ok := sums[name]
		if !ok {
			return nil, fmt.Errorf("checksums.txt has no entry for %s", name)
		}
		*t.dst = asset{URL: fmt.Sprintf(releaseURL, version, name), SHA256: sum}
	}
	var b strings.Builder
	if err := template.Must(template.New("sinjal.rb").Parse(formulaTmpl)).Execute(&b, f); err != nil {
		return nil, fmt.Errorf("render formula: %w", err)
	}
	return []byte(b.String()), nil
}
