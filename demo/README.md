# Phase 0 — AR Feasibility Demo

Standalone demo to validate AR.js + A-Frame marker tracking on mobile browsers.

## Quick start

Serve the `demo/` directory over HTTPS (required for camera access on mobile):

```bash
# Option 1: Python
cd demo && python3 -m http.server 8080

# Option 2: npx
npx serve demo
```

Then open `http://localhost:8080` on your device.

> **Mobile testing**: `localhost` allows camera access without HTTPS.
> For testing on a phone over LAN, you need HTTPS — use `npx serve --ssl` or a tunnel like `ngrok`.

## Files

| File | Purpose |
|------|---------|
| `index.html` | AR demo — camera + barcode marker detection |
| `markers.html` | Printable marker sheet |
| `markers/barcode-*.svg` | Individual barcode marker images (3x3_HAMMING63) |

## Testing

1. Open `markers.html` and print the marker sheet (or display on a second screen).
2. Open `index.html` on your phone.
3. Point the camera at a marker — a 3D shape should appear on it.

Each marker shows a different primitive:
- **Marker 0**: Blue box
- **Marker 1**: Red sphere
- **Marker 2**: Yellow cylinder
