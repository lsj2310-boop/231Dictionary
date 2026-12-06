# 231Dictionary v1.4.3 — Full Translation completeness fix

Created by **Lee Sang Il** · Windows 10/11 (64-bit)

## Fixed

- **Lower tables and chart captions skipped:** The visible-screen OCR pipeline previously kept only the first 60 recognized text lines from top to bottom. Increased the per-screen capacity to 160 and preserved mixed English/Korean headings from the English OCR result.
- **Untranslated entries after Gemini replies:** Gemini can return incomplete batches, omitting requested IDs. Missing IDs are now retried, and failed batches are subdivided to avoid dropping an entire screen region.
- **Lower-area prioritization:** Batches are processed from the top and bottom alternately so long screens are not translated only at the top when an API deadline is reached.
- **Small chart/table text:** Smaller screenshots are modestly upscaled (within the Windows OCR size cap) before OCR; coordinates are scaled back precisely for overlay placement.
- **Persistent status boxes removed:** The on-screen Full Translation / ESC close status badge is no longer painted. The tray menu and Escape key still operate as before.

## Still supported

- English ↔ Korean translation with Google Gemini using a personal API key.
- Screen translation with source-aligned compact labels and a black background with 30% transparency.
- Hold the left mouse button outside translations to reveal the original until release; ESC closes all full-screen translations.
- Drag sentence translation, popup right-click to copy only the translated sentence, and popup dragging.
- Tray icon ON/OFF, PDF Craft compatibility assistance, and Google AI Studio API-key shortcut.

## Limitations and security

This update improves recognition coverage and incomplete-response handling but does **not** guarantee perfect OCR of very small, rotated, image-only, or highly mixed Korean/English table content. Windows Korean OCR data must be installed for best Hangul recognition. Complex layouts may still have tightly constrained labels. This build was automatically tested and Windows cross-compiled but **not exercised on a physical Windows computer**.

Selected text (not the screenshot) is sent to Google Gemini during full translation. Do not translate confidential or restricted material contrary to organizational policies. The executable is unsigned; ZIP packaging does not bypass Microsoft SmartScreen.
