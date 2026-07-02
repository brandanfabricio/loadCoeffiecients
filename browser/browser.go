package browser

import (
	"context"
	"fmt"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
)

// OpenPage inicia una instancia independiente de Chrome en modo headless.
// El llamador debe cerrar el browser cuando termine la consulta.
func OpenPage(ctx context.Context, url string) (*rod.Browser, *rod.Page, error) {
	path, found := launcher.LookPath()
	if !found {
		return nil, nil, fmt.Errorf("no se encontró una instalación de Chrome")
	}

	controlURL, err := launcher.New().
		Bin(path).
		Headless(true).
		NoSandbox(true).
		Leakless(false).
		Devtools(false).
		Set("disable-web-security").
		Set("disable-extensions").
		Set("disable-blink-features", "AutomationControlled").
		Launch()
	if err != nil {
		return nil, nil, fmt.Errorf("no se pudo iniciar Chrome: %w", err)
	}

	rodBrowser := rod.New().ControlURL(controlURL)
	if err := rodBrowser.Connect(); err != nil {
		return nil, nil, fmt.Errorf("no se pudo conectar con Chrome: %w", err)
	}

	page, err := rodBrowser.Timeout(60 * time.Second).Page(proto.TargetCreateTarget{URL: url})
	if err != nil {
		_ = rodBrowser.Close()
		return nil, nil, fmt.Errorf("no se pudo abrir la página: %w", err)
	}

	if err := page.SetUserAgent(&proto.NetworkSetUserAgentOverride{
		UserAgent:      "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
		AcceptLanguage: "es-AR,es;q=0.9",
		Platform:       "Windows",
	}); err != nil {
		_ = rodBrowser.Close()
		return nil, nil, fmt.Errorf("no se pudo configurar el navegador: %w", err)
	}

	select {
	case <-ctx.Done():
		_ = rodBrowser.Close()
		return nil, nil, ctx.Err()
	default:
		return rodBrowser, page, nil
	}
}
