# 231Dictionary v1.4.4 — Windows Korean-English Translator

**Created by Lee Sang Il** · Windows 10/11, 64-bit · Free for personal and business use.

231Dictionary translates English ↔ Korean text in supported Windows documents with Google Gemini. A personal Gemini API key is required for online translation.

## Features

- Hover over recognized English words for Korean word meanings.
- Drag-select a sentence to translate in either direction, with key expressions shown beneath it.
- Right-click the ordinary sentence-translation popup to copy **only the translated sentence**, not the original or word glossary. Left-drag this popup to move it.
- Click the Windows tray icon to turn translation on or off; the icon changes color.
- Use **전체 번역 (Full Translation)** from the tray menu to translate the visible document window and show results over their recognized source text. Backgrounds are black with 30% transparency; compact white text is displayed separately.
- **Peek at original:** While full-screen translations are displayed, press and hold the **left mouse button outside a translation label**. All full-screen translation labels and their backgrounds temporarily disappear, revealing the original document. Release the button to restore the same results without redoing OCR or Gemini translation. A press that starts inside a translation label does not hide the labels. Press **ESC** to dismiss all labels completely.
- **Google AI Studio link:** Tray right-click → **Google AI Studio 접속(API 키 생성)** opens https://aistudio.google.com/api-keys in your default web browser. Create a key there, then enter it in **Set / Change Gemini API Key**.
- **Improved in v1.4.3 — Dense slides:** Capture up to 160 OCR lines instead of the old 60-line ceiling; translate top and bottom sections in alternating batches and retry missing Gemini response entries. Small captions are OCR-upscaled when feasible.
- **New in v1.4.4 — Working status:** A compact bottom-right badge appears only while full-screen OCR/Gemini translation is running. It shows the OCR or AI translation stage and disappears when results appear or the task is cancelled. The old permanent Full Translation / ESC close badge stays removed.
- Browser webpages can be excluded while PDFs opened in browsers remain supported. KakaoTalk is excluded. PDF Craft has a text-selection fallback for supported editions.

## Installation

1. Exit an earlier running 231Dictionary from the notification area.
2. Run `231Dictionary_Installer_v1.4.4.exe` (or extract it from the ZIP and run it).
3. For first-time setup, use **Google AI Studio 접속(API 키 생성)** and sign in with your Google account to create a Gemini API key.
4. Return to 231Dictionary, select **Set / Change Gemini API Key**, and enter the API key; enable **Allow Online Translation**.
5. Open a supported PowerPoint or PDF document and choose **전체 번역 (Full Translation)** from the tray menu.
6. To compare with the original, hold the left mouse button anywhere **outside translation cards**; release to resume translations; press **ESC** to end full translation.

Previous encrypted Gemini API keys and user settings remain intact during updates.

## Security and limitations

- Full Translation uses local OCR to read visible text and sends the recognized **text** (not the screenshot) to Google Gemini. Do not use on confidential, personal or restricted documents without authorization. Follow your organization's AI and security policies.
- The installer is unsigned; Microsoft SmartScreen or your employer's endpoint protection may display warnings. ZIP packaging does not bypass security checks.
- OCR alignment, hover/drag input and mouse-peek behavior depend on Windows application behavior. Go tests and Windows cross-build were run, but actual Windows UI interaction was **not tested on a Windows PC** in this environment.
- See `LICENSE_231Dictionary_English.txt` and `LICENSE_MIT_MouseTooltipTranslator.txt` for applicable permissions and third-party notices.
