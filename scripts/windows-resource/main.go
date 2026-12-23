package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/tc-hib/winres"
	"github.com/tc-hib/winres/version"
)

func run() error {
	if len(os.Args) != 8 {
		return fmt.Errorf("usage: windows-resource arch icon manifest info output version elevate")
	}
	arch, ok := map[string]winres.Arch{"amd64": winres.ArchAMD64, "arm64": winres.ArchARM64}[os.Args[1]]
	if !ok {
		return fmt.Errorf("unsupported architecture")
	}
	f, err := os.Open(os.Args[2])
	if err != nil {
		return err
	}
	defer f.Close()
	ico, err := winres.LoadICO(f)
	if err != nil {
		return err
	}
	var rs winres.ResourceSet
	if err := rs.SetIcon(winres.ID(1), ico); err != nil {
		return err
	}
	manifest, err := os.ReadFile(os.Args[3])
	if err != nil {
		return err
	}
	if os.Args[7] == "admin" {
		manifest = []byte(strings.ReplaceAll(string(manifest), "asInvoker", "requireAdministrator"))
	}
	xml, err := winres.AppManifestFromXML(manifest)
	if err != nil {
		return err
	}
	rs.SetManifest(xml)
	info, err := os.ReadFile(os.Args[4])
	if err != nil {
		return err
	}
	var v version.Info
	info = []byte(strings.ReplaceAll(strings.ReplaceAll(string(info), "0.2.0", os.Args[6]), "0.3.0", os.Args[6]))
	if err := v.UnmarshalJSON(info); err != nil {
		return err
	}
	rs.SetVersionInfo(v)
	out, err := os.Create(os.Args[5])
	if err != nil {
		return err
	}
	err = rs.WriteObject(out, arch)
	if err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
