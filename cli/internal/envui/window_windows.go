//go:build windows

package envui

import (
	"context"
	"os"
	"path/filepath"

	webview2 "github.com/jchv/go-webview2"
)

// systemWindow shows the page with WebView2 (Windows 10/11). False when its runtime is not installed.
func (s *server) systemWindow(ctx context.Context) bool {
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:      filepath.Join(os.Getenv("LOCALAPPDATA"), "KXF", "env-window"),
		AutoFocus:     true,
		WindowOptions: webview2.WindowOptions{Title: "KaxaFirme — .env", Width: 1100, Height: 820, Center: true},
	})
	if w == nil {
		return false
	}
	defer w.Destroy()
	w.SetSize(640, 480, webview2.HintMin)
	closed := make(chan struct{})
	defer close(closed)
	go func() {
		select {
		case <-ctx.Done():
		case <-s.done:
		case <-closed:
			return
		}
		w.Dispatch(w.Terminate)
	}()
	w.Navigate(s.launchURL())
	w.Run()
	return true
}
