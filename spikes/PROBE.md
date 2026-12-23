# Catatan probe spike

Tanggal: 2026-12-22. Mesin probe: Linux (Wayland, DISPLAY=:0), Go 1.27.5 lokal.
Windows: cross-compile dari Linux, belum dijalankan di Windows nyata.

## Linux (terbukti)

- `go tool mygo build` sukses: binary 10,5 MB + .deb 4,6 MB + .rpm 4,6 MB +
  tar.gz 4,6 MB + PKGBUILD + install.sh + ikon. AppImage tidak dihasilkan
  (sesuai riset; keputusan ADR-M10 sebelum rilis tetap berlaku).
- `ldd` binary hanya menaut libc/libdl/libpthread. Tidak ada webkit/GTK sama
  sekali: syarat anti-webview terpenuhi murni di Linux.
- Binary jalan di sesi Wayland nyata: frame pertama 108 ms (present GPU
  Vulkan, 99 ms present pertama kali / pipeline compilation), layout 6 ms,
  paint 2,7 ms. Angka frame stabil belum diukur panjang; tidak ada klaim
  budget frame dari probe ini selain fakta warm-up tersebut.
- `CapturePage` terbukti: PNG 1024x640 berisi view probe dengan benar
  (judul + tombol primer). Screenshot matrix Fase 11/12 punya jalur otomatis.

## Windows (sebagian terbukti)

- `go tool mygo build -platform windows/amd64` sukses dari Linux: exe 11,3 MB.
- Installer dilewati: NSIS tidak terpasang di mesin probe
  (`Skipping the Windows installer`). Ini fakta lingkungan, bukan kegagalan
  framework (persis kriteria riset windows-packaging butir 3).
- BELUM terbukti: exe jalan di Windows 10+, ikon taskbar, mode portable dari
  folder acak, frame time D3D11. Tanpa mesin Windows, gerbang spike untuk
  Windows tidak bisa dinyatakan lulus. Probe ini hanya membuktikan
  cross-compile toolchain bersih.

## Overlay & glass (terbukti via ui.Tester)

- Dialog: buka via tombol, Escape menutup, fokus kembali (bawaan kit).
- Sheet sebagai DialogBase tepi kanan: scrim + panel 560px + tombol tutup
  bekerja dalam test headless.
- AlertDialog tutup-saat-jalan dengan tombol Keep open / Stop and close
  (destruktif) mencatat hasil ke signal; close-guard OnClose +
  PreventDefault terpasang di window nyata, dummy `sleep 300` membuktikan
  jalur start/kill di test.
- ToastViewport terpasang; c.Toast() (via ui.Current dalam handler) jalan.
- Glass plugin Material(glass.Glass{}) dan translusen token RGBA berdampingan
  di view yang sama tanpa error build/test. Keputusan per permukaan tetap
  milik Fase 12 (CF-001 belum diputus; probe hanya membuktikan keduanya bisa).
- Skin preview Draw: Painter.Fill dengan warna tema jalan; tabel atlas
  classic/slim produksi tetap pekerjaan Fase 9.

## Budget kerja (Stats, headless)

- Buka dialog: delta bindings 1, painted 11, made 7.
- Escape tutup dialog: delta bindings 2, painted 4.
- Resize 1600x900 ke 1024x640 mempertahankan view.

## Adaptive degrade (A-12)

Keputusan di HANDOFF: drop untuk spike ini. Frame warm-up 108 ms adalah
kompilasi pipeline pertama, bukan degradasi persisten; tidak ada bukti
frame time MyGo bermasalah yang tersisa setelah warm-up pada probe pendek
ini. Bila Fase 11 menemukan frame lambat persisten, A-12 dibuka lagi lewat
ADR baru dengan bukti Stats/frame-stats, bukan asumsi.

## Gate awal (FIND-002)

`go vet ./...` di root repo gagal di checkout segar karena embed
`frontend/dist` (main.go:29). Untuk spike ini gate yang dipakai:
`go vet ./...` + `go test ./...` + `go build ./...` di dalam spikes/, plus
`go test ./internal/...` di root sebagai bukti nol regresi backend.
Build frontend penuh tetap cara membuka gate root.