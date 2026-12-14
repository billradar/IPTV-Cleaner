// Verify the binary itself, not its filename. Called after linking, after
// packaging and again when assembling the same-run release bundle.
package main

import (
	"bytes"
	"debug/buildinfo"
	"debug/elf"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"slices"
)

func check(ok bool, msg string) {
	if !ok {
		log.Fatal(msg)
	}
}
func main() {
	if len(os.Args) != 4 {
		log.Fatal("usage: verify binary arm64|amd64 full-commit")
	}
	path, arch, sha := os.Args[1], os.Args[2], os.Args[3]
	check(regexp.MustCompile("^[0-9a-f]{40}([0-9a-f]{24})?$").MatchString(sha), "invalid commit")
	info, err := buildinfo.ReadFile(path)
	check(err == nil && info.Path == "github.com/billradar/IPTV-Cleaner/cmd/iptv-cleaner", "unknown program")
	settings := map[string]string{}
	for _, s := range info.Settings {
		settings[s.Key] = s.Value
	}
	for k, v := range map[string]string{"-buildmode": "pie", "GOOS": "android", "GOARCH": arch, "CGO_ENABLED": "1", "vcs": "git", "vcs.revision": sha, "vcs.modified": "false"} {
		check(settings[k] == v, "unexpected Go build setting "+k)
	}
	f, err := elf.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	machine, ok := map[string]elf.Machine{"arm64": elf.EM_AARCH64, "amd64": elf.EM_X86_64}[arch]
	check(ok && f.Class == elf.ELFCLASS64 && f.Data == elf.ELFDATA2LSB && f.Machine == machine && f.Type == elf.ET_DYN && f.Entry != 0, "not the requested 64-bit PIE")
	interp, loads := 0, 0
	for _, p := range f.Progs {
		switch p.Type {
		case elf.PT_LOAD:
			loads++
			check(p.Align >= 16384 && p.Off%16384 == p.Vaddr%16384, "not 16 KiB page compatible")
		case elf.PT_INTERP:
			interp++
			b, err := io.ReadAll(io.LimitReader(p.Open(), 128))
			check(err == nil && string(b) == "/system/bin/linker64\x00", "invalid interpreter")
		}
	}
	check(interp == 1 && loads > 0, "incomplete program headers")
	deps, err := f.ImportedLibraries()
	check(err == nil && slices.Contains(deps, "libc.so"), "Bionic libc required")
	for _, lib := range deps {
		check(slices.Contains([]string{"libc.so", "libdl.so", "libm.so", "liblog.so"}, lib), "unexpected dependency: "+lib)
	}
	for _, tag := range []elf.DynTag{elf.DT_RPATH, elf.DT_RUNPATH} {
		value, err := f.DynString(tag)
		check(err == nil && len(value) == 0, "unexpected library search path")
	}
	note := f.Section(".note.android.ident")
	check(note != nil && note.Size == 152, "missing Android NDK note")
	b, err := note.Data()
	check(err == nil && len(b) == 152 && bytes.Equal(b[12:20], []byte("Android\x00")) && binary.LittleEndian.Uint32(b[20:24]) == 28 &&
		string(bytes.TrimRight(b[24:88], "\x00")) == "r29" && string(bytes.TrimRight(b[88:], "\x00")) == "14206865", "invalid API/NDK")
	fmt.Printf("verified android/%s API 28 NDK r29 PIE %s %v\n", arch, sha, deps)
}
