package main

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	qrcode "github.com/skip2/go-qrcode"
)

type TransferUI struct {
	app      fyne.App
	window   fyne.Window
	config   Config
	files    []CIAFile
	baseURL  string
	transfer *TransferServer

	qrImage   *canvas.Image
	urlLabel  *widget.Label
	fileLabel *widget.Label
	sizeLabel *widget.Label
	count     *widget.Label
	status    *widget.Label
	progress  *widget.ProgressBar
	button    *widget.Button

	current int
	done    chan struct{}
}

func centeredLabel(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.Alignment = fyne.TextAlignCenter
	return label
}

func generateQR(url string) (fyne.Resource, error) {
	data, err := qrcode.Encode(
		url,
		qrcode.Medium,
		512,
	)
	if err != nil {
		return nil, err
	}

	return fyne.NewStaticResource(
		fmt.Sprintf("qr-%d.png", time.Now().UnixNano()),
		data,
	), nil
}

func newTransferUI(
	a fyne.App,
	cfg Config,
	files []CIAFile,
	baseURL string,
	transfer *TransferServer,
) (*TransferUI, error) {
	w := a.NewWindow(appTitle)
	w.SetIcon(appIcon)

	firstURL := fileURL(baseURL, 0, len(files))

	resource, err := generateQR(firstURL)
	if err != nil {
		return nil, err
	}

	ui := &TransferUI{
		app:      a,
		window:   w,
		config:   cfg,
		files:    files,
		baseURL:  baseURL,
		transfer: transfer,
		current:  0,
		done:     make(chan struct{}),
	}
	
	logo := canvas.NewImageFromResource(appIcon)
	logo.FillMode = canvas.ImageFillContain
	logo.SetMinSize(fyne.NewSize(40, 40))

	title := widget.NewLabelWithStyle(
		appTitle,
		fyne.TextAlignCenter,
		fyne.TextStyle{Bold: true},
	)
	
	header := container.NewCenter(
		container.NewHBox(
			logo,
			title,
		),
	)
	
	instructions := centeredLabel(
		"FBI → Remote Install → Scan QR Code",
	)

	ui.qrImage = canvas.NewImageFromResource(resource)
	ui.qrImage.FillMode = canvas.ImageFillContain
	ui.qrImage.ScaleMode = canvas.ImageScalePixels
	ui.qrImage.SetMinSize(fyne.NewSize(340, 340))

	ui.urlLabel = widget.NewLabelWithStyle(
		firstURL,
		fyne.TextAlignCenter,
		fyne.TextStyle{Monospace: true},
	)

	ui.count = centeredLabel(
		fmt.Sprintf("File 1 of %d", len(files)),
	)

	ui.fileLabel = widget.NewLabelWithStyle(
		files[0].Name,
		fyne.TextAlignCenter,
		fyne.TextStyle{Bold: true},
	)
	ui.fileLabel.Wrapping = fyne.TextWrapBreak

	ui.sizeLabel = centeredLabel(
		formatSize(files[0].Size),
	)

	ui.progress = widget.NewProgressBar()
	ui.progress.SetValue(0)

	ui.status = centeredLabel(
		"Waiting for FBI to scan the QR code...",
	)
	ui.status.Wrapping = fyne.TextWrapWord

	ui.button = widget.NewButton(
		"Stop Server",
		func() {
			a.Quit()
		},
	)

	content := container.NewVBox(
		header,
		instructions,
		widget.NewSeparator(),

		container.NewCenter(ui.qrImage),

		ui.urlLabel,
		widget.NewSeparator(),

		ui.count,
		ui.fileLabel,
		ui.sizeLabel,
		ui.progress,
		ui.status,

		layout.NewSpacer(),

		container.NewCenter(ui.button),
	)


	w.SetContent(container.NewPadded(content))
	w.Resize(fyne.NewSize(500, 720))
	w.CenterOnScreen()

	return ui, nil
}

func (ui *TransferUI) selectFile(index int) {
	if index == ui.current {
		return
	}

	url := fileURL(
		ui.baseURL,
		index,
		len(ui.files),
	)

	resource, err := generateQR(url)
	if err != nil {
		ui.status.SetText(
			"Could not generate QR code: " + err.Error(),
		)
		return
	}

	ui.current = index

	ui.qrImage.Resource = resource
	ui.qrImage.Refresh()

	ui.urlLabel.SetText(url)

	ui.count.SetText(
		fmt.Sprintf(
			"File %d of %d",
			index+1,
			len(ui.files),
		),
	)

	ui.fileLabel.SetText(ui.files[index].Name)
	ui.sizeLabel.SetText(formatSize(ui.files[index].Size))
	ui.progress.SetValue(0)

	ui.status.SetText(
		"Previous download complete. Scan the next QR code.",
	)
}

func (ui *TransferUI) update(snapshot TransferSnapshot) {
	ui.selectFile(snapshot.Current)

	if snapshot.Total > 0 {
		progress := float64(snapshot.Sent) /
			float64(snapshot.Total)

		ui.progress.SetValue(progress)
	}

	if snapshot.Done {
		ui.progress.SetValue(1)

		ui.count.SetText(
			fmt.Sprintf(
				"%d of %d files downloaded",
				snapshot.Completed,
				len(ui.files),
			),
		)

		ui.status.SetText(
			"All downloads complete.",
		)

		ui.button.SetText("Close")
		return
	}

	switch {
	case snapshot.Active:
		ui.status.SetText(
			fmt.Sprintf(
				"Transferring: %s / %s",
				formatSize(snapshot.Sent),
				formatSize(snapshot.Total),
			),
		)

	case snapshot.Sent > 0:
		ui.status.SetText(
			"Transfer paused or interrupted. Waiting for FBI...",
		)

	case snapshot.Completed > 0:
		ui.status.SetText(
			"Scan the next QR code to continue.",
		)

	default:
		ui.status.SetText(
			"Waiting for FBI to scan the QR code...",
		)
	}
}

func (ui *TransferUI) monitor(server *http.Server) {
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	var closeAt time.Time

	for {
		select {
		case <-ui.done:
			return

		case <-ticker.C:
			snapshot := ui.transfer.Snapshot()

			if !snapshot.Done {
				closeAt = time.Time{}

				fyne.Do(func() {
					ui.update(snapshot)
				})

				continue
			}

			if !ui.config.AutoClose {
				fyne.Do(func() {
					ui.update(snapshot)
					ui.status.SetText(
						"All downloads complete. You may close this window.",
					)
				})
				continue
			}

			if closeAt.IsZero() {
				closeAt = time.Now().Add(ui.config.CloseDelay)
			}

			remaining := time.Until(closeAt)

			if remaining > 0 {
				seconds := int(math.Ceil(remaining.Seconds()))

				fyne.Do(func() {
					ui.update(snapshot)

					ui.status.SetText(
						fmt.Sprintf(
							"Download complete. Closing in %d seconds...",
							seconds,
						),
					)
				})

				continue
			}

			fyne.Do(func() {
				ui.progress.SetValue(1)
				ui.status.SetText("Shutting down server...")
				ui.button.Disable()
			})

			ctx, cancel := context.WithTimeout(
				context.Background(),
				10*time.Second,
			)

			err := server.Shutdown(ctx)
			cancel()

			if err != nil {
				_ = server.Close()
			}

			fyne.Do(func() {
				ui.app.Quit()
			})

			return
		}
	}
}

func (ui *TransferUI) run(server *http.Server) {
	go ui.monitor(server)

	ui.window.ShowAndRun()

	close(ui.done)
}
