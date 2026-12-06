# 231Dictionary v1.4.0 — Full Translation (screen overlay)

Created by **Lee Sang Il** · Windows 10/11 64-bit.

## New

- Right-click the notification-area icon and choose **전체 번역 (Full Translation)**.
- The application takes a one-time screenshot of the **last active application window**, locally identifies visible text lines using Windows English/Korean OCR, and requests Korean-to-English and English-to-Korean translations using your configured Gemini API key.
- Translations are displayed in dark text labels **near their original screen locations**, with a transparent, click-through overlay. The original PPT/PDF/document is not modified.
- **ESC** hides every translation label and cancels an in-progress full-screen translation. Moving to another application or resizing the document window dismisses the overlay.
- The screenshot PNG is local and removed after OCR; the recognized text, **not the screenshot image**, is sent to Gemini. The feature requires a one-time additional privacy acknowledgment.

## Retained

- Normal word tooltip, drag-select sentence translation, contextual glossary and original-line preservation.
- v1.3.2 translation-only popup right-click copy and clipboard protection.
- Tray-click ON/OFF with colored icons, global configurable shortcut, popup repositioning, PDF Craft workaround, browser/PDF exclusion, and KakaoTalk exclusion.
- Existing Gemini API key and stored user preferences.

## Use and limitations

1. Focus a PowerPoint, PDF or other permitted application window.
2. Right-click the 231Dictionary tray icon, then choose **전체 번역 (Full Translation)**.
3. Read the translated text overlaid on the current screen. Press **ESC** to clear everything.
4. Run the command again after changing the slide or scrolling the document; this is a snapshot, not continuous live translation.

Windows OCR language capability must be installed. Korean text recognition requires the **Korean OCR language pack**; English text requires English OCR. OCR may miss text in low-resolution, image-heavy or protected applications. Translated labels may wrap, overlap or cover the original where there is insufficient space. Only the last active application's visible area is processed; other monitors/apps are not scanned at the same time.

Text recognized from the window can include confidential or personal content. **Do not use Full Translation on restricted documents.** Gemini API fees and usage limits may apply. The program and binaries are not code-signed; your organization may block an unsigned EXE.

Build and unit tests were performed on Linux using Windows cross-compilation; **real Windows/PPT/PDF full-screen rendering and keyboard behavior were not exercised**. See the verification report.
