# CMLabs Backend Crawler Freelance Test

API crawler berbasis Go untuk mengambil HTML final dari website tipe SSR, SPA, dan PWA menggunakan headless browser, lalu menyimpannya ke file HTML per domain.

## Tech Stack

- Go (`net/http`) untuk API server yang ringan.
- `chromedp` untuk rendering JavaScript dan snapshot HTML final.
- Layered architecture: controller, service, repository.

## Arsitektur

```text
cmd/api/main.go
   -> controller (HTTP handler + request/response mapping)
   -> service (business flow crawling)
   -> crawler client (render HTML via headless browser)
   -> repository (persist output HTML ke filesystem)
```

### Layer responsibility

- `controller`: endpoint `/health`, `/api/crawl`, `/api/crawl/one`.
- `service`: validasi URL, panggil browser crawler, simpan hasil, return result.
- `repository`: tulis file `index.html` ke `output/<domain>/index.html`.

## Sequence Diagram Fitur Crawl

```mermaid
sequenceDiagram
    participant Client
    participant CrawlController
    participant CrawlService
    participant BrowserClient
    participant FileRepository

    Client->>CrawlController: POST /api/crawl
    CrawlController->>CrawlService: CrawlAll()
    loop forEachTarget
        CrawlService->>BrowserClient: RenderHTML(targetURL)
        BrowserClient-->>CrawlService: renderedHTML
        CrawlService->>FileRepository: SaveHTML(domain, renderedHTML)
        FileRepository-->>CrawlService: outputPath
    end
    CrawlService-->>CrawlController: results
    CrawlController-->>Client: JSON response
```

## Menjalankan Aplikasi

### 1) Install dependency

```bash
go mod tidy
```

### 2) Jalankan API

```bash
go run ./cmd/api
```

Default config:
- `APP_PORT=8080`
- `OUTPUT_DIR=output`
- `CRAWL_TIMEOUT_SEC=30`

## Endpoint API

### Health Check

```bash
curl -X GET http://127.0.0.1:8080/health
```

### Crawl semua target default

```bash
curl -X POST http://127.0.0.1:8080/api/crawl
```

Target default:
- `https://cmlabs.co`
- `https://sequence.day`
- `https://unsplash.com`

Catatan: jika target ketiga mendeteksi halaman akses ditolak (forbidden/bot-block), service akan mencoba fallback ke `https://www.pexels.com`.

### Crawl satu URL

```bash
curl -X POST http://127.0.0.1:8080/api/crawl/one \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com"}'
```

## Perilaku per situs

- **cmlabs.co**: cookie/consent dan banner dilucuti dari DOM sebelum snapshot. Prioritas interaksi adalah penolakan / “hanya esensial” bila ada; tidak ada langkah “Accept all” khusus. Modal umum ditutup dan elemen cookie SDK dibuang agar tidak ikut tersimpan di HTML.
- **sequence.day**: setelah lazy-load dan polling gambar, `src` / `srcset` gambar ditulis ulang ke URL absolut dan `<base href=".../">` disuntikkan. Tag `<script>` dan preload JS Next.js dibuang dari snapshot agar file yang disimpan tidak menjalankan hydration React (yang memicu *Application error* saat dibuka sebagai HTML statis). Yang tersisa adalah tampilan statis + stylesheet + gambar.
- **unsplash.com** (+ situs default lain): menunggu render stabil lalu normalisasi URL aset absolut + `<base>` seperti di atas agar hasil konsisten.

## Lokasi Output

Hasil crawl disimpan ke:

- `output/cmlabs.co/index.html`
- `output/sequence.day/index.html`
- `output/unsplash.com/index.html`

## Catatan Low Memory Idle

Server tidak menjalankan worker background permanen. Browser headless hanya diinisialisasi saat endpoint crawl dipanggil, lalu context browser ditutup setelah setiap proses crawling selesai.
