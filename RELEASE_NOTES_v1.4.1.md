# 231Dictionary v1.4.1 — Screen Translation Overlay Alignment Fix

Created by **Lee Sang Il** · Windows 10/11 (64-bit).

## Fixes

- Align full-screen translation labels to the **exact OCR source-line anchor (X/Y)** instead of shifting oversized popup boxes left or down.
- Replace the old fixed 200–470px label width with widths derived from the OCR text region and available screen space.
- Constrain label height against the next OCR line and label width against adjacent same-row table cells, reducing overlaps on dense PowerPoint slides.
- Apply a **black overlay background with 30% transparency (70% opacity)** using a layered window, while rendering white translated text on a separate fully opaque, color-keyed layer for readability.
- Reduce label text size from the previous ~15px to **9–12px**, depending on the available space and text length.
- Improve physical coordinate consistency on mixed-DPI monitors via Per-Monitor V2 DPI awareness where supported.
- Minimize the bottom-right ESC status label so it does not cover a large part of a document.

## Retained

- Full Translation from the tray menu, bilingual Korean ↔ English translations, and ESC to clear all on-screen labels.
- Regular mouse-selection translation, right-click copy of translation text only, draggable sentence popups, PDF Craft support, and tray-icon ON/OFF indicators.
- KakaoTalk exclusion, browser/PDF exception, existing encrypted Gemini API key and preferences.

## Limitations

Dense text, long expansions or very small table cells may not have space for the entire translation. Rather than cover nearby source lines, the display may clip the end of an unusually long result. OCR may fail for screenshots, tiny lettering, or some documents. Automated tests and Windows 64-bit cross-compilation passed, **but real Windows PPT layout/alpha behavior has not yet been tested on a target PC**.

Full Translation sends OCR-extracted screen text to Google Gemini (not screenshots). Do not use on confidential or personal data prohibited from external transmission. The executable is unsigned, and Windows security warnings can occur.
