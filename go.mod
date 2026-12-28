module github.com/oalders/is

go 1.25.0

// Release and CI builds use this toolchain. Not tracked by Dependabot; bump by hand, along with the golang image in docker-compose.yml.
toolchain go1.26.12

require (
	github.com/alecthomas/kong v1.17.0
	github.com/charmbracelet/lipgloss v1.1.1
	github.com/charmbracelet/x/term v0.2.2
	github.com/distatus/battery v0.11.0
	github.com/hashicorp/go-version v1.9.0
	github.com/itchyny/volume-go v0.2.3
	github.com/posener/complete v1.2.3
	github.com/stretchr/testify v1.12.1
	github.com/willabides/kongplete v0.4.0
	gopkg.in/ini.v1 v1.68.0
)

require (
	github.com/aymanbagabas/go-osc52/v2 v2.0.1 // indirect
	github.com/charmbracelet/colorprofile v0.2.3-0.20250311203215-f60798e515dc // indirect
	github.com/charmbracelet/x/ansi v0.8.0 // indirect
	github.com/charmbracelet/x/cellbuf v0.0.13-0.20250311204145-2c3ea96c31dd // indirect
	github.com/charmbracelet/x/exp/golden v0.0.0-20241011142426-46044092ad91 // indirect
	github.com/go-ole/go-ole v1.3.0 // indirect
	github.com/hashicorp/errwrap v1.1.0 // indirect
	github.com/hashicorp/go-multierror v1.1.1 // indirect
	github.com/lucasb-eyer/go-colorful v1.2.0 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/mattn/go-runewidth v0.0.16 // indirect
	github.com/moutend/go-wca v0.3.0 // indirect
	github.com/muesli/termenv v0.16.0 // indirect
	github.com/rivo/uniseg v0.4.7 // indirect
	github.com/riywo/loginshell v0.0.0-20200815045211-7d26008be1ab // indirect
	github.com/xo/terminfo v0.0.0-20220910002029-abceb7e1c41e // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/sys v0.47.0 // indirect
	howett.net/plist v1.0.1 // indirect
)
