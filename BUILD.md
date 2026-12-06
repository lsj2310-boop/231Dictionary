# 231Dictionary v1.4.4 — Windows x64 build

Build from Go source on a machine with Go 1.23+ and Python 3.

```bash
go test ./...
go vet ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags='-s -w -H windowsgui' -o 231Dictionary_Installer_v1.4.4.exe .
python3 add_pe_version.py 231Dictionary_Installer_v1.4.4.exe
```

The generated EXE is a per-user self-installer. It does not contain Gemini credentials. Retains existing user settings during update.

The temporary OCR/Gemini working badge appears only during full-screen translation. Its animated progress text is drawn by the same click-through overlay layers as the results; completion and ESC remove it. Behavior on real Windows PowerPoint/PDF viewers must still be accepted on a Windows PC.
