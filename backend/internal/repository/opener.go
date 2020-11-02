package repository

import (
	"fmt"
	"os/exec"
	"runtime"
)

type (
	Opener struct{}
)

func NewOpener() *Opener {
	return &Opener{}
}

func (o Opener) File(path string) (err error) {
	switch runtime.GOOS {
	case "linux":
		err = exec.Command("xdg-open", path).Run()
	case "windows":
		err = exec.Command("rundll32", "url.dll,FileProtocolHandler", path).Run()
	case "darwin":
		err = exec.Command("open", path).Run()
	default:
		err = fmt.Errorf("unsupported platform")
	}
	return err
}

func (o Opener) Browser(url string) (err error) {
	url = "http://" + url
	switch runtime.GOOS {
	case "linux":
		err = exec.Command("xdg-open", url).Start()
	case "windows":
		err = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		err = exec.Command("open", url).Start()
	default:
		err = fmt.Errorf("unsupported platform")
	}
	return err
}
