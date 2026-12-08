package main

import (
	"fmt"
	"image"
	_ "image/png"
	"os/exec"
	"strings"

	hardware "github.com/nonamewe/cerofetch/gets/hardware"
	sys "github.com/nonamewe/cerofetch/gets/sys"
	logocheck "github.com/nonamewe/cerofetch/logocheck"
)

type SystemInfo struct {
	Init     string
	Packages string
	Locale   string
	Disk     string
	Upt      string
	Distro   string
	Logo     image.Image
	Name     string
	CPU      string
	GPU      string
	RAM      string
	Shell    string
	Distr    string
	Core     string
	Desc     string
}

func main() {
	info := SystemInfo{
		Init:     sys.InitCheck(),
		Packages: sys.Package(),
		Disk:     hardware.Disk(),
		Distro:   logocheck.Distro,
		Locale:   sys.Locale(),
		Logo:     logocheck.Image(),
		Upt:      sys.Uptime(),
		Name:     USER(),
		CPU:      hardware.CPU(),
		GPU:      hardware.GPU(),
		RAM:      hardware.RAM(),
		Shell:    sys.SHELL(),
		Distr:    sys.DISTRONAME(),
		Core:     sys.LINUX(),
		Desc:     sys.DESCTOP(),
	}
	logo := logocheck.RenderImage(info.Logo, 100)
	switch info.Distro {
	case "MX":
		logo = logocheck.RenderImage(info.Logo, 45)
	case "arch":
		logo = logocheck.RenderImage(info.Logo, 10)
	case "debian":
		logo = logocheck.RenderImage(info.Logo, 20)
	case "gentoo":
		logo = logocheck.RenderImage(info.Logo, 45)
	case "mint":
		logo = logocheck.RenderImage(info.Logo, 13)
	case "cachyos":
		logo = logocheck.RenderImage(info.Logo, 13)
	case "popos":
		logo = logocheck.RenderImage(info.Logo, 17)
	case "fedora":
		logo = logocheck.RenderImage(info.Logo, 125)
	case "zorin":
		logo = logocheck.RenderImage(info.Logo, 22)
	case "alpine":
		logo = logocheck.RenderImage(info.Logo, 15)
	case "artix":
		logo = logocheck.RenderImage(info.Logo, 10)
	case "nix":
		logo = logocheck.RenderImage(info.Logo, 11)
	case "ubuntu":
		logo = logocheck.RenderImage(info.Logo, 12)
	case "void":
		logo = logocheck.RenderImage(info.Logo, 5)
	case "devuan":
		logo = logocheck.RenderImage(info.Logo, 17)
	default:
		logo = logocheck.RenderImage(info.Logo, 15)

	}

	text := []string{
		info.Name,
		"---------------",
		"OS: " + info.Distr,
		"KERNEL: " + info.Core,
		"UPTIME: " + info.Upt,
		"PACKAGES: " + info.Packages,
		"DESKTOP: " + info.Desc,
		"LOCALE: " + info.Locale,
		"SHELL: " + info.Shell,
		"INIT: " + info.Init,
		"---------------",
		"CPU: " + info.CPU,
		"GPU: " + info.GPU,
		"RAM: " + info.RAM,
		"DISK: " + info.Disk,
	}
	maxLines := len(logo)
	if len(text) > maxLines {
		maxLines = len(text)
	}

	for i := 0; i < maxLines; i++ {
		left := ""
		right := ""

		if i < len(logo) {
			left = logo[i]
		}

		if i < len(text) {
			right = text[i]
		}

		fmt.Printf("%-40s   %s\n", left, right)
	}

}

func USER() string {
	usrname := exec.Command("whoami")
	usrnameo, err := usrname.Output()
	if err != nil {
		return "Unknown"
	}
	name := strings.TrimSpace(string(usrnameo))
	return name
}
