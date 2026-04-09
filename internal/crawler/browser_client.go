package crawler

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

var ErrAccessDenied = errors.New("access denied")

type BrowserClient interface {
	RenderHTML(ctx context.Context, targetURL string) (string, error)
}

type chromedpClient struct {
	timeout time.Duration
}

func NewChromedpClient(timeout time.Duration) BrowserClient {
	return &chromedpClient{timeout: timeout}
}

func (c *chromedpClient) RenderHTML(ctx context.Context, targetURL string) (string, error) {
	opts := append(
		chromedp.DefaultExecAllocatorOptions[:],
		chromedp.NoFirstRun,
		chromedp.NoDefaultBrowserCheck,
		chromedp.Headless,
		chromedp.DisableGPU,
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("disable-background-networking", true),
		chromedp.Flag("disable-background-timer-throttling", true),
		chromedp.Flag("disable-breakpad", true),
		chromedp.Flag("disable-component-update", true),
		chromedp.Flag("disable-sync", true),
		chromedp.Flag("metrics-recording-only", true),
		chromedp.Flag("mute-audio", true),
		chromedp.Flag("no-sandbox", true),
	)

	allocCtx, cancelAllocator := chromedp.NewExecAllocator(ctx, opts...)
	defer cancelAllocator()

	browserCtx, cancelBrowser := chromedp.NewContext(allocCtx)
	defer cancelBrowser()

	timeoutCtx, cancelTimeout := context.WithTimeout(browserCtx, c.timeout)
	defer cancelTimeout()

	var html string
	err := chromedp.Run(timeoutCtx, buildActionsForURL(targetURL, &html)...)
	if err != nil {
		return "", fmt.Errorf("render html from %s: %w", targetURL, err)
	}

	if containsAccessDenied(html) {
		return "", fmt.Errorf("%w for %s", ErrAccessDenied, targetURL)
	}

	return html, nil
}

func buildActionsForURL(targetURL string, html *string) []chromedp.Action {
	actions := []chromedp.Action{
		network.Enable(),
		emulation.SetUserAgentOverride("Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"),
		network.SetExtraHTTPHeaders(network.Headers{
			"Accept-Language":           "en-US,en;q=0.9,id;q=0.8",
			"Upgrade-Insecure-Requests": "1",
		}),
		chromedp.EmulateViewport(1366, 768),
		chromedp.Navigate(targetURL),
		chromedp.WaitVisible("body", chromedp.ByQuery),
	}

	switch {
	case strings.Contains(targetURL, "cmlabs.co"):
		actions = append(actions, dismissCookiesAndConsentCmlabs()...)
		actions = append(actions, chromedp.Sleep(600*time.Millisecond))
		actions = append(actions, closeModalActions()...)
		actions = append(actions, stripCookieBannersFromDOM()...)
		actions = append(actions, chromedp.Sleep(2*time.Second))
	case strings.Contains(targetURL, "sequence.day"):
		actions = append(actions, triggerLazyLoadActions()...)
		actions = append(actions, waitImagesLoadedAction())
		actions = append(actions, chromedp.Sleep(1500*time.Millisecond))
		actions = append(actions, rewriteAssetURLsToAbsoluteAction())
		actions = append(actions, injectBaseTagOriginAction())
		// Saved file is opened offline / without app router; Next.js bundles would hydrate and throw.
		actions = append(actions, stripNextJSScriptsForStaticSnapshot())
	default:
		actions = append(actions, chromedp.Sleep(3*time.Second))
		actions = append(actions, rewriteAssetURLsToAbsoluteAction())
		actions = append(actions, injectBaseTagOriginAction())
	}

	actions = append(actions, chromedp.OuterHTML("html", html, chromedp.ByQuery))
	return actions
}

// dismissCookiesAndConsentCmlabs avoids persisting cookie banners: prefer non-invasive
// dismissal (Escape, remove overlays) over accepting tracking where possible.
func dismissCookiesAndConsentCmlabs() []chromedp.Action {
	return []chromedp.Action{
		chromedp.Sleep(800 * time.Millisecond),
		chromedp.Evaluate(`(() => {
			const tryClick = (sel) => {
				const el = document.querySelector(sel);
				if (el && el instanceof HTMLElement) { el.click(); return true; }
				return false;
			};
			const rejectTexts = /^(reject|tolak|hanya\s*yang\s*diperlukan|only\s*necessary|essential|necessary\s*only|deny|decline)$/i;
			const btns = Array.from(document.querySelectorAll('button, a[role="button"], [role="button"]'));
			for (const b of btns) {
				const t = (b.textContent || '').trim();
				if (t && rejectTexts.test(t)) { b.click(); return 'reject'; }
			}
			const oneTrustReject = document.querySelector('.ot-pc-refuse-all-handler, #onetrust-reject-all-handler, button[aria-label*="Reject"]');
			if (oneTrustReject && oneTrustReject instanceof HTMLElement) { oneTrustReject.click(); return 'onetrust-reject'; }
			if (tryClick('#onetrust-close-btn-container button')) return 'onetrust-close';
			for (let i = 0; i < 2; i++) {
				tryClick('.modal.show button[data-bs-dismiss="modal"]');
			}
			return 'none';
		})()`, nil),
		chromedp.Sleep(400 * time.Millisecond),
	}
}

func stripCookieBannersFromDOM() []chromedp.Action {
	return []chromedp.Action{
		chromedp.Evaluate(`(() => {
			const selectors = [
				'#onetrust-banner-sdk',
				'#onetrust-consent-sdk',
				'#onetrust-pc-sdk',
				'.onetrust-pc-dark-filter',
				'.ot-sdk-container',
				'#cookiescript_injected',
				'#CybotCookiebotDialog',
				'.cc-window',
				'.cc-overlay',
				'.cookie-consent',
				'.cookie-banner',
				'#cookie-bar',
				'#cookie-notice',
				'[aria-label*="cookie" i]',
				'[class*="cookie-consent" i]',
				'[id*="cookie-law" i]'
			];
			for (const sel of selectors) {
				document.querySelectorAll(sel).forEach((el) => el.remove());
			}
			document.querySelectorAll('.modal-backdrop').forEach((el) => el.remove());
			return true;
		})()`, nil),
	}
}

func closeModalActions() []chromedp.Action {
	return []chromedp.Action{
		chromedp.Sleep(1500 * time.Millisecond),
		chromedp.Evaluate(`(() => {
			const selectors = [
				'button[aria-label="Close"]',
				'button[aria-label="close"]',
				'[data-dismiss="modal"]',
				'.modal button.close',
				'.modal [class*="close"]',
				'.popup [class*="close"]'
			];
			for (const selector of selectors) {
				const element = document.querySelector(selector);
				if (element) {
					element.click();
					return true;
				}
			}
			return false;
		})()`, nil),
		chromedp.Evaluate(`(() => {
			document.querySelectorAll('.modal-backdrop').forEach((el) => el.remove());
			document.querySelectorAll('.modal.show,[role="dialog"]').forEach((el) => {
				el.classList.remove('show');
				el.setAttribute('aria-hidden', 'true');
				el.style.display = 'none';
			});
			document.body.classList.remove('modal-open');
			document.body.style.overflow = '';
			document.body.style.paddingRight = '';
			return true;
		})()`, nil),
	}
}

func waitImagesLoadedAction() chromedp.Action {
	return chromedp.Poll(`(() => {
		const images = Array.from(document.images || []);
		if (!images.length) return false;
		const loadedImages = images.filter((img) => {
			const src = img.currentSrc || img.src || "";
			return img.complete && img.naturalWidth > 0 && src.length > 0;
		});
		return loadedImages.length >= Math.min(3, images.length);
	})()`, nil, chromedp.WithPollingInterval(250*time.Millisecond), chromedp.WithPollingTimeout(12*time.Second))
}

func triggerLazyLoadActions() []chromedp.Action {
	return []chromedp.Action{
		chromedp.Evaluate(`window.scrollTo(0, document.body.scrollHeight * 0.5)`, nil),
		chromedp.Sleep(700 * time.Millisecond),
		chromedp.Evaluate(`window.scrollTo(0, document.body.scrollHeight)`, nil),
		chromedp.Sleep(900 * time.Millisecond),
		chromedp.Evaluate(`window.scrollTo(0, 0)`, nil),
	}
}

// rewriteAssetURLsToAbsoluteAction makes img/srcset and related URLs absolute so a saved
// index.html still loads images (Next.js /_next/image and relative paths work when opened locally).
func rewriteAssetURLsToAbsoluteAction() chromedp.Action {
	return chromedp.Evaluate(`(() => {
		const origin = location.origin;
		const abs = (u) => {
			if (!u || u.startsWith('data:') || u.startsWith('blob:')) return u;
			try { return new URL(u, origin).href; } catch { return u; }
		};
		const rewriteSrcset = (raw) => {
			if (!raw || !raw.trim()) return raw;
			return raw.split(',').map((part) => {
				const p = part.trim();
				if (!p) return p;
				const sp = p.split(/\s+/);
				const url = sp[0];
				const rest = sp.slice(1).join(' ');
				const resolved = abs(url);
				return rest ? resolved + ' ' + rest : resolved;
			}).join(', ');
		};
		document.querySelectorAll('img').forEach((img) => {
			const cur = img.currentSrc || img.getAttribute('src');
			if (cur) img.setAttribute('src', abs(cur));
			const ss = img.getAttribute('srcset');
			if (ss) img.setAttribute('srcset', rewriteSrcset(ss));
		});
		document.querySelectorAll('picture source').forEach((el) => {
			const s = el.getAttribute('src');
			if (s) el.setAttribute('src', abs(s));
			const ss = el.getAttribute('srcset');
			if (ss) el.setAttribute('srcset', rewriteSrcset(ss));
		});
		document.querySelectorAll('link[rel="preload"][as="image"]').forEach((el) => {
			const h = el.getAttribute('href');
			if (h) el.setAttribute('href', abs(h));
		});
		return true;
	})()`, nil)
}

func injectBaseTagOriginAction() chromedp.Action {
	return chromedp.Evaluate(`(() => {
		const { head } = document;
		if (!head) return;
		if (head.querySelector('base[data-crawler-injected]')) return;
		const b = document.createElement('base');
		b.href = location.origin + '/';
		b.setAttribute('data-crawler-injected', '1');
		head.insertBefore(b, head.firstChild);
	})()`, nil)
}

// stripNextJSScriptsForStaticSnapshot removes executable JS from the DOM so opening the saved
// HTML does not boot Next.js / React hydration (which fails without a matching server and router).
func stripNextJSScriptsForStaticSnapshot() chromedp.Action {
	return chromedp.Evaluate(`(() => {
		document.querySelectorAll('script').forEach((el) => el.remove());
		document.querySelectorAll('link').forEach((el) => {
			const rel = (el.getAttribute('rel') || '').toLowerCase();
			const as = (el.getAttribute('as') || '').toLowerCase();
			const href = el.getAttribute('href') || '';
			if (rel === 'modulepreload') { el.remove(); return; }
			if (as === 'script') { el.remove(); return; }
			if (rel === 'prefetch' && as === 'script') { el.remove(); return; }
			if (href.includes('/_next/static/chunks/') && href.endsWith('.js')) { el.remove(); }
		});
		return true;
	})()`, nil)
}

func containsAccessDenied(html string) bool {
	normalized := strings.ToLower(html)
	blockKeywords := []string{
		"access denied",
		"forbidden",
		"you don't have permission",
		"request blocked",
		"temporarily blocked",
	}

	for _, keyword := range blockKeywords {
		if strings.Contains(normalized, keyword) {
			return true
		}
	}

	return false
}
