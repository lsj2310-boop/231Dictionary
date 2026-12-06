# 231Dictionary v1.4.4 — Working Status Restore

Created by **Lee Sang Il**. Windows 10/11 (64-bit).

## What's new

- While **전체 번역 (Full Translation)** is running, a compact status badge appears at the **lower-right corner of the active document window**.
- The badge shows **전체 번역 작업 중 · 문장 인식...** during local OCR and **전체 번역 작업 중 · AI 번역...** during Gemini translation. The trailing dots animate.
- Once translations are ready, the status badge **automatically disappears** and the translated labels appear immediately, without requiring a page refresh.
- The temporary badge also disappears on **ESC**, cancellation or error. The previously removed permanent **Full Translation / ESC close** label **does not return**.
- Existing translation overlays, the 30% transparent black backgrounds, hold-left-button-to-peek-original and other v1.4.3 features are retained.

## Installation

1. Exit the running 231Dictionary via the tray menu.
2. Run `231Dictionary_Installer_v1.4.4.exe` or download and extract the ZIP package first.
3. Right-click the tray icon and choose **전체 번역 (Full Translation)** on a supported PowerPoint/PDF window.
4. Watch the status at the bottom right until the translated labels appear. Press **ESC** to close the translation overlays.

## Security and verification

Full-screen OCR runs locally. Recognized text is sent to the Google Gemini API, not the image. Do not translate confidential or personal information unless approved by your organization. Your own API key is required and is not included.

The Windows x64 executable compiled successfully and automated Go tests passed. **Real Windows PowerPoint/PDF user-interface behavior has not been directly tested in this environment.** This is unsigned software; Windows SmartScreen may warn.
