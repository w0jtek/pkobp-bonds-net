package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"time"

	"github.com/w0jtek/pkobp-bonds-net/internal/web"
)

func openBrowser(url string) {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		return
	}

	go func() {
		time.Sleep(200 * time.Millisecond)
		_ = cmd.Start()
	}()
}

func main() {
	srv, err := web.NewServer()
	if err != nil {
		log.Fatal(err)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	url := fmt.Sprintf("http://%s", listener.Addr().String())
	openBrowser(url)

	log.Fatal(http.Serve(listener, srv.Handler()))
}
