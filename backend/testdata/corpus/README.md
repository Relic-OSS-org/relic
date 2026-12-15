# Real-file corpus

Drop real camera and phone files here (RAW from different makes, HEIC, MP4/MOV,
PNG, TIFF, odd JPEGs). `go test ./internal/codec/` archives and restores every
file in this folder and fails if a single byte differs.

Everything except this README is git-ignored, so big or private files are never
committed. Only add files you have the right to keep on disk. CI runs without
them, so the synthetic cases in `roundtrip_test.go` are what guards `main`.
