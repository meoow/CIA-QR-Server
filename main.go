package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

const (
	appTitle       = "CIA QR Server"
	defaultPort    = 8080
	defaultDelay   = 5
	portSearchLimit = 50
)

type Config struct {
	IP         string
	Port       int
	CloseDelay time.Duration
	AutoClose  bool
}

func executableName() string {
	exe, err := os.Executable()
	if err != nil {
		return filepath.Base(os.Args[0])
	}

	return filepath.Base(exe)
}


func envOrDefault(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func parseConfig() (Config, []string, error) {
	var cfg Config

	port, err := strconv.Atoi(
		envOrDefault("CIA_QR_PORT", strconv.Itoa(defaultPort)),
	)
	if err != nil {
		return cfg, nil, errors.New("invalid CIA_QR_PORT")
	}

	delay, err := strconv.ParseFloat(
		envOrDefault("CIA_QR_CLOSE_DELAY", strconv.Itoa(defaultDelay)),
		64,
	)
	if err != nil {
		return cfg, nil, errors.New("invalid CIA_QR_CLOSE_DELAY")
	}

	autoClose := true

	switch strings.ToLower(envOrDefault("CIA_QR_AUTO_CLOSE", "1")) {
	case "0", "false", "no", "off":
		autoClose = false
	}

	flags := flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	ip := flags.String(
		"ip",
		os.Getenv("CIA_QR_IP"),
		"LAN IPv4 address",
	)

	portFlag := flags.Int(
		"port",
		port,
		"Starting HTTP port",
	)

	delayFlag := flags.Float64(
		"close-delay",
		delay,
		"Shutdown delay in seconds",
	)

	noAutoClose := flags.Bool(
		"no-auto-close",
		!autoClose,
		"Disable automatic shutdown",
	)

	if err := flags.Parse(os.Args[1:]); err != nil {
		return cfg, nil, err
	}

	if *portFlag < 0 || *portFlag > 65535 {
		return cfg, nil, errors.New(
			"port must be between 0 and 65535",
		)
	}

	if *delayFlag < 0 || *delayFlag > 86400 ||
		math.IsNaN(*delayFlag) || math.IsInf(*delayFlag, 0) {
		return cfg, nil, errors.New(
			"close delay must be between 0 and 86400 seconds",
		)
	}

	cfg = Config{
		IP:         strings.TrimSpace(*ip),
		Port:       *portFlag,
		CloseDelay: time.Duration(*delayFlag * float64(time.Second)),
		AutoClose:  !*noAutoClose,
	}

	return cfg, flags.Args(), nil
}

func showError(a fyne.App, err error) {
	w := a.NewWindow(appTitle)
	w.SetIcon(appIcon)

	message := widget.NewLabel(err.Error())
	message.Wrapping = fyne.TextWrapWord

	w.SetContent(container.NewVBox(
		widget.NewLabelWithStyle(
			appTitle,
			fyne.TextAlignCenter,
			fyne.TextStyle{Bold: true},
		),
		widget.NewSeparator(),
		message,
		widget.NewButton("Close", func() {
			a.Quit()
		}),
	))

	w.Resize(fyne.NewSize(460, 200))
	w.CenterOnScreen()
	w.ShowAndRun()
}


func main() {
	a := app.NewWithID("top.arch64.ciaqr")
	a.SetIcon(appIcon)

	cfg, paths, err := parseConfig()
	if err != nil {
		showError(a, err)
		return
	}

	if len(paths) == 0 {
		showError(a, fmt.Errorf(
			"Drag one or more .cia files, or a folder containing "+
				".cia files, onto %s to start.",
			executableName(),
		))
		return
	}

	files, err := collectCIAFiles(paths)
	if err != nil {
		showError(a, err)
		return
	}

	ip, err := detectLANIP(cfg.IP)
	if err != nil {
		showError(a, err)
		return
	}

	listener, err := findAvailablePort(ip, cfg.Port)
	if err != nil {
		showError(a, err)
		return
	}

	baseURL := "http://" + listener.Addr().String()

	transfer := newTransferServer(files)

	server := &http.Server{
		Handler:           transfer,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       30 * time.Second,
		MaxHeaderBytes:    64 * 1024,
	}

	defer server.Close()
	defer listener.Close()

	ui, err := newTransferUI(
		a,
		cfg,
		files,
		baseURL,
		transfer,
	)
	if err != nil {
		showError(a, err)
		return
	}

	go func() {
		err := server.Serve(listener)

		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			fyne.Do(func() {
				ui.status.SetText(
					fmt.Sprintf("Server error: %v", err),
				)
			})
		}
	}()

	ui.run(server)
}
