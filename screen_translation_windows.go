//go:build windows

package main

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const (
	CMD_FULL_TRANSLATION = 230
	WM_SCREEN_TRANSLATED = WM_APP + 30
	WM_SCREEN_CLOSE      = WM_APP + 31
	WM_SCREEN_PROGRESS   = WM_APP + 32
	overlayEscHotkeyID   = 333
	VK_ESCAPE            = 0x1B
	WS_EX_LAYERED        = 0x80000
	LWA_COLORKEY         = 0x00000001
	LWA_ALPHA            = 0x00000002
	overlayOpacity       = 179 // 70%% opacity = 30% transparency
	WH_KEYBOARD_LL       = 13
	WM_KEYDOWN           = 0x0100
	WM_SYSKEYDOWN        = 0x0104
)

var (
	pSetLayeredWindowAttributes = user32.NewProc("SetLayeredWindowAttributes")
	pSetWindowsHookEx           = user32.NewProc("SetWindowsHookExW")
	pUnhookWindowsHookEx        = user32.NewProc("UnhookWindowsHookEx")
	pCallNextHookEx             = user32.NewProc("CallNextHookEx")
	pIsWindow                   = user32.NewProc("IsWindow")
	pIsIconic                   = user32.NewProc("IsIconic")
	pGetCurrentProcess          = kernel32.NewProc("GetCurrentProcess")
	pReadProcessMemory          = kernel32.NewProc("ReadProcessMemory")
	screenHWND                  uintptr
	screenTextHWND              uintptr
	screenKeyHook               uintptr
	screenHotkey                bool
	screenTarget                uintptr
	screenMostRecentExternal    uintptr
	screenCaptureRect           rect
	screenItems                 []screenDrawItem
	screenSession               uint64
	screenContextCancel         context.CancelFunc
	screenResultsMu             sync.Mutex
	screenWorkerResult          screenWorkResult
	screenStartedAt             time.Time
	screenProgress              screenProgressPhase
	screenProgressPulse         int
	screenProgressLastPulse     time.Time
	screenLastEscapePressed     bool
	screenPeekWasDown           bool // left mouse button down in previous timer tick
	screenPeekHidden            bool // hide both background and text layers while held
	screenItemFonts             [4]uintptr
	screenBrushDark             uintptr
	screenBrushKey              uintptr
)

type screenWorkResult struct {
	session      uint64
	translations []ScreenTranslation
	capture      rect
	scale        float64
	err          string
}

type screenDrawItem struct {
	text       string
	position   rect // relative to overlay origin
	fontPixels int
}

// Preserve the last actual application window before Windows activates the
// notification area / shell menu. Menu() foregrounds our hidden window.
func rememberScreenForeground() {
	fg, _, _ := pGetForegroundWindow.Call()
	if fg == 0 || fg == mainHWND || fg == tipHWND || fg == screenHWND || fg == screenTextHWND {
		return
	}
	fg = rootWindow(fg)
	if fg == 0 || fg == mainHWND || fg == screenHWND || fg == screenTextHWND {
		return
	}
	path := executableForWindow(fg)
	if path == "" || strings.EqualFold(path, "explorer.exe") || strings.EqualFold(path, "shellexperiencehost.exe") {
		return
	}
	if isKakaoTalkExecutable(path) {
		return
	}
	if visible, _, _ := pIsIconic.Call(fg); visible != 0 {
		return
	}
	screenMostRecentExternal = fg
}

// Consume Escape only when screen translation is active so the underlying PPT
// slideshow does not accidentally close. Remove the hook immediately on exit.
func screenEscapeHook(nCode, wp, lp uintptr) uintptr {
	if int32(nCode) >= 0 && (wp == WM_KEYDOWN || wp == WM_SYSKEYDOWN) && screenTarget != 0 {
		// KBDLLHOOKSTRUCT.vkCode is the first 4 bytes at lp. Read it
		// through Win32 rather than converting an unmanaged uintptr into
		// a Go pointer (which confuses Go's pointer provenance checks).
		var vk uint32
		h, _, _ := pGetCurrentProcess.Call()
		ok, _, _ := pReadProcessMemory.Call(h, lp, uintptr(unsafe.Pointer(&vk)), 4, 0)
		if ok != 0 && vk == VK_ESCAPE {
			pPostMessage.Call(mainHWND, WM_SCREEN_CLOSE, 0, 0)
			return 1
		}
	}
	next, _, _ := pCallNextHookEx.Call(0, nCode, wp, lp)
	return next
}

func registerScreenEscape() {
	cb := syscall.NewCallback(screenEscapeHook)
	module, _, _ := pGetModuleHandle.Call(0)
	hook, _, e := pSetWindowsHookEx.Call(WH_KEYBOARD_LL, cb, module, 0)
	if hook != 0 {
		screenKeyHook = hook
		return
	}
	appendDiagnostic("Screen overlay escape hook unavailable: " + fmt.Sprint(e))
	// Fallback to RegisterHotKey if a corporate security policy blocks hooks.
	if r, _, _ := pRegisterHotKey.Call(mainHWND, overlayEscHotkeyID, 0, VK_ESCAPE); r != 0 {
		screenHotkey = true
	} else {
		appendDiagnostic("Screen overlay Escape global registration unavailable; timer fallback enabled")
	}
}
func unregisterScreenEscape() {
	if screenKeyHook != 0 {
		pUnhookWindowsHookEx.Call(screenKeyHook)
		screenKeyHook = 0
	}
	if screenHotkey {
		pUnregisterHotKey.Call(mainHWND, overlayEscHotkeyID)
		screenHotkey = false
	}
	screenLastEscapePressed = false
}

func closeScreenTranslation() {
	screenSession++ // invalidate results from any previously launched request
	if screenContextCancel != nil {
		screenContextCancel()
		screenContextCancel = nil
	}
	if screenHWND != 0 {
		pShowWindow.Call(screenHWND, SW_HIDE)
	}
	if screenTextHWND != 0 {
		pShowWindow.Call(screenTextHWND, SW_HIDE)
	}
	// Return to the normal polling interval after leaving full translation.
	if mainHWND != 0 {
		pSetTimer.Call(mainHWND, 1, 60, 0)
	}
	screenTarget = 0
	screenPeekWasDown = false
	screenPeekHidden = false
	screenItems = nil
	screenProgress = screenProgressNone
	screenProgressPulse = 0
	unregisterScreenEscape()
	lastMoved = time.Now()
}

func screenIsActive() bool { return screenTarget != 0 && screenHWND != 0 }

func screenWindowBounds(hwnd uintptr) (rect, error) {
	if hwnd == 0 {
		return rect{}, errors.New("No active document window was found. Focus PowerPoint/PDF first and then click Full Translation")
	}
	valid, _, _ := pIsWindow.Call(hwnd)
	if valid == 0 {
		return rect{}, errors.New("The previous document window is no longer open")
	}
	minimized, _, _ := pIsIconic.Call(hwnd)
	if minimized != 0 {
		return rect{}, errors.New("Restore the document window before using Full Translation")
	}
	var bounds rect
	if ok, _, _ := pGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&bounds))); ok == 0 {
		return bounds, errors.New("Cannot obtain document screen bounds")
	}
	sx, _, _ := pGetSystemMetrics.Call(SM_XVIRTUALSCREEN)
	sy, _, _ := pGetSystemMetrics.Call(SM_YVIRTUALSCREEN)
	sw, _, _ := pGetSystemMetrics.Call(SM_CXVIRTUALSCREEN)
	sh, _, _ := pGetSystemMetrics.Call(SM_CYVIRTUALSCREEN)
	screen := rect{int32(sx), int32(sy), int32(sx) + int32(sw), int32(sy) + int32(sh)}
	if bounds.Left < screen.Left {
		bounds.Left = screen.Left
	}
	if bounds.Top < screen.Top {
		bounds.Top = screen.Top
	}
	if bounds.Right > screen.Right {
		bounds.Right = screen.Right
	}
	if bounds.Bottom > screen.Bottom {
		bounds.Bottom = screen.Bottom
	}
	if bounds.Right-bounds.Left < 240 || bounds.Bottom-bounds.Top < 120 {
		return bounds, errors.New("The visible application window is too small")
	}
	return bounds, nil
}

func createScreenWindow() error {
	if screenHWND != 0 {
		return nil
	}
	instance, _, _ := pGetModuleHandle.Call(0)
	cls := ptr("231DictionaryWindow")
	hwnd, _, e := pCreateWindow.Call(WS_EX_TOPMOST|WS_EX_TOOLWINDOW|WS_EX_NOACTIVATE|WS_EX_TRANSPARENT|WS_EX_LAYERED,
		uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(ptr("231Dictionary Screen Translation"))), WS_POPUP,
		0, 0, 100, 100, mainHWND, 0, instance, 0)
	if hwnd == 0 {
		return fmt.Errorf("Cannot create translation overlay: %v", e)
	}
	screenHWND = hwnd
	// Split the rendering into TWO click-through layered windows: one draws
	// only the translucent black cards; the other draws fully opaque white
	// text on a color-keyed transparent background. This applies the user's
	// 30% transparency to the background only, not the lettering.
	if ok, _, e := pSetLayeredWindowAttributes.Call(hwnd, color(1, 2, 3), overlayOpacity, LWA_COLORKEY|LWA_ALPHA); ok == 0 {
		user32.NewProc("DestroyWindow").Call(hwnd)
		screenHWND = 0
		return fmt.Errorf("Could not set transparent overlay: %v", e)
	}
	textHWND, _, te := pCreateWindow.Call(WS_EX_TOPMOST|WS_EX_TOOLWINDOW|WS_EX_NOACTIVATE|WS_EX_TRANSPARENT|WS_EX_LAYERED,
		uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(ptr("231Dictionary Screen Translation Text"))), WS_POPUP,
		0, 0, 100, 100, mainHWND, 0, instance, 0)
	if textHWND == 0 {
		user32.NewProc("DestroyWindow").Call(hwnd)
		screenHWND = 0
		return fmt.Errorf("Cannot create the overlay text surface: %v", te)
	}
	screenTextHWND = textHWND
	if ok, _, te := pSetLayeredWindowAttributes.Call(textHWND, color(1, 2, 3), 255, LWA_COLORKEY); ok == 0 {
		user32.NewProc("DestroyWindow").Call(textHWND)
		user32.NewProc("DestroyWindow").Call(hwnd)
		screenHWND, screenTextHWND = 0, 0
		return fmt.Errorf("Could not set transparent text surface: %v", te)
	}
	for i := range screenItemFonts {
		pixels := int32(i + 9) // 9-12 pixel compact text
		screenItemFonts[i], _, _ = pCreateFont.Call(uintptr(-pixels), 0, 0, 0, 600, 0, 0, 0, 0, 0, 0, 0, 0, uintptr(unsafe.Pointer(ptr("Malgun Gothic"))))
	}
	screenBrushKey, _, _ = pCreateBrush.Call(color(1, 2, 3))
	screenBrushDark, _, _ = pCreateBrush.Call(color(8, 8, 8))
	return nil
}

func startFullScreenTranslation() {
	// This feature is explicitly requested, but still respects the app's
	// existing online-translation consent and the KakaoTalk exclusion.
	target := screenMostRecentExternal
	if target == 0 || target == screenHWND || target == screenTextHWND || target == mainHWND {
		callMessage("Open a PowerPoint/PDF or another document, then select Full Translation from the tray icon.", MB_ICONWARNING)
		return
	}
	process := executableForWindow(target)
	if isKakaoTalkExecutable(process) {
		callMessage("KakaoTalk is excluded from all translation functions.", MB_ICONWARNING)
		return
	}
	if shouldSuppressApplication(process, browserExclusion, browserWindowIsPDF(target)) {
		callMessage("Translation on web pages is disabled. PDF documents opened in browsers are allowed when recognized.", MB_ICONWARNING)
		return
	}
	if !active {
		callMessage("Word Tooltips are paused. Click the tray icon to enable translation before running Full Translation.", MB_ICONINFORMATION)
		return
	}
	if !sentenceOnlineAllowed {
		if !requestConsent() {
			return
		}
	}
	if !geminiKeyRegistered() {
		callMessage("Register your Gemini API key using Set / Change Gemini API Key before using Full Translation.", MB_ICONWARNING)
		return
	}
	consentFile := filepath.Join(dirPath(), "full_translation_screen_consent_v14.txt")
	if _, err := os.Stat(consentFile); err != nil {
		if callMessage("Full Translation reads ALL visible English/Korean text in the current application window and sends recognized text to Google Gemini for translation.\n\nDO NOT use it on confidential company slides, personal data, or other content that must not be sent outside your organization.\n\nNo screen image is sent to Gemini, and temporary screenshots are deleted.\n\nAllow this feature?", MB_YESNO|MB_ICONQUESTION) != IDYES {
			return
		}
		_ = os.WriteFile(consentFile, []byte("yes\n"), 0600)
	}
	bounds, err := screenWindowBounds(target)
	if err != nil {
		callMessage(err.Error(), MB_ICONWARNING)
		return
	}
	closeScreenTranslation()
	hide231Dictionary()
	selectionSequence++
	hoverGeneration++
	dragDown = false
	selectionBusy = false
	sentenceShown = false
	working = false
	if err := createScreenWindow(); err != nil {
		callMessage(err.Error(), MB_ICONWARNING)
		return
	}
	screenTarget = target
	// The mouse button may still be down after choosing the tray command.
	// It must be released before a new press can temporarily hide translations.
	screenPeekWasDown = screenLeftButtonDown()
	screenPeekHidden = false
	screenCaptureRect = bounds
	screenStartedAt = time.Now()
	// Fast, low-overhead polling while the overlay is displayed makes the
	// temporary original preview react promptly to mouse down/up.
	pSetTimer.Call(mainHWND, 1, 25, 0)
	ctx, cancel := context.WithCancel(context.Background())
	screenContextCancel = cancel
	session := screenSession
	// Capture *before* the overlay becomes visible, or OCR will translate our
	// own status label instead of the application's text.
	shot := filepath.Join(os.TempDir(), fmt.Sprintf("231-screen-%d-%d.png", os.Getpid(), session))
	scale, e := captureVisibleDocument(bounds, shot)
	if e != nil {
		_ = os.Remove(shot)
		closeScreenTranslation()
		callMessage("Could not read the current window: "+e.Error(), MB_ICONWARNING)
		return
	}
	screenItems = nil
	// Show a bottom-right working badge immediately after the screenshot.
	// The screenshot itself is captured first so it cannot contain this badge.
	screenProgress = screenProgressReading
	screenProgressPulse = 0
	screenProgressLastPulse = time.Now()
	pSetWindowPos.Call(screenHWND, HWND_TOPMOST, uintptr(bounds.Left), uintptr(bounds.Top), uintptr(bounds.Right-bounds.Left), uintptr(bounds.Bottom-bounds.Top), SWP_NOACTIVATE|SWP_SHOWWINDOW)
	// Show the fully opaque text layer *after* the background layer, keeping
	// both at the same physical location.
	pSetWindowPos.Call(screenTextHWND, HWND_TOPMOST, uintptr(bounds.Left), uintptr(bounds.Top), uintptr(bounds.Right-bounds.Left), uintptr(bounds.Bottom-bounds.Top), SWP_NOACTIVATE|SWP_SHOWWINDOW)
	pInvalidate.Call(screenHWND, 0, 1)
	pInvalidate.Call(screenTextHWND, 0, 1)
	registerScreenEscape()
	// Return keyboard focus to the document; overlay itself never activates.
	pSetForeground.Call(target)
	go func() {
		defer os.Remove(shot)
		output := screenWorkResult{session: session, capture: bounds, scale: scale}
		var e error
		if ocrEngine == nil {
			e = errors.New("OCR service not initialized")
		} else {
			var result workerAnswer
			result, e = ocrEngine.readRequest(map[string]any{"mode": "screen", "path": shot, "warmup": false, "selftest": false})
			// Local OCR is complete: remove the PNG before sending text to Gemini.
			_ = os.Remove(shot)
			if e == nil && !result.OK {
				e = errors.New(result.Error)
			}
			if e == nil {
				source := prepareScreenLines(result.Lines)
				if len(source) == 0 {
					detail := "No readable English/Korean sentences found on the current screen."
					if result.OCRError != "" {
						detail += " Korean OCR may require a Windows language pack: " + result.OCRError
					}
					e = errors.New(detail)
				} else {
					// Notify the UI thread that OCR has completed; never alter
					// the overlay state directly from this worker goroutine.
					pPostMessage.Call(mainHWND, WM_SCREEN_PROGRESS, uintptr(screenProgressTranslating), uintptr(session))
					reqCtx, done := context.WithTimeout(ctx, 180*time.Second)
					output.translations, e = translateScreenLines(reqCtx, source)
					done()
				}
			}
		}
		if e != nil {
			output.err = e.Error()
		}
		screenResultsMu.Lock()
		screenWorkerResult = output
		screenResultsMu.Unlock()
		pPostMessage.Call(mainHWND, WM_SCREEN_TRANSLATED, 0, 0)
	}()
}

func captureVisibleDocument(r rect, path string) (float64, error) {
	w, h := int(r.Right-r.Left), int(r.Bottom-r.Top)
	if w <= 0 || h <= 0 {
		return 0, errors.New("Invalid screenshot bounds")
	}
	// WinRT OCR recognizes small slide/chart labels better with slight
	// upscaling. Stay below its image-dimension limit and transform the OCR
	// rectangles back using this exact scale before painting overlays.
	scale := screenCaptureScale(w, h)
	ow, oh := int(math.Round(float64(w)*scale)), int(math.Round(float64(h)*scale))
	if ow < 1 || oh < 1 {
		return 0, errors.New("Screenshot too small")
	}
	dc, _, _ := pGetDC.Call(0)
	if dc == 0 {
		return 0, errors.New("Could not capture Windows screen")
	}
	defer pReleaseDC.Call(0, dc)
	mem, _, _ := pCreateCompatibleDC.Call(dc)
	if mem == 0 {
		return 0, errors.New("Could not create image buffer")
	}
	defer pDeleteDC.Call(mem)
	bmp, _, _ := pCreateCompatibleBitmap.Call(dc, uintptr(ow), uintptr(oh))
	if bmp == 0 {
		return 0, errors.New("Could not allocate screen image")
	}
	defer pDeleteObject.Call(bmp)
	old, _, _ := pSelectObject.Call(mem, bmp)
	pSetStretchBltMode.Call(mem, HALFTONE)
	ok, _, _ := pStretchBlt.Call(mem, 0, 0, uintptr(ow), uintptr(oh), dc,
		uintptr(r.Left), uintptr(r.Top), uintptr(w), uintptr(h), SRCCOPY)
	pSelectObject.Call(mem, old)
	if ok == 0 {
		return 0, errors.New("Screen capture failed")
	}
	pixels := make([]byte, ow*oh*4)
	bmi := bitmapInfo{Header: bitmapInfoHeader{Size: 40, Width: int32(ow), Height: -int32(oh), Planes: 1, BitCount: 32, Compression: BI_RGB}}
	scan, _, _ := pGetDIBits.Call(mem, bmp, 0, uintptr(oh), uintptr(unsafe.Pointer(&pixels[0])), uintptr(unsafe.Pointer(&bmi)), DIB_RGB_COLORS)
	if scan == 0 {
		return 0, errors.New("Could not read captured pixels")
	}
	img := image.NewRGBA(image.Rect(0, 0, ow, oh))
	for i := 0; i < ow*oh; i++ {
		j := i * 4
		img.Pix[j] = pixels[j+2]
		img.Pix[j+1] = pixels[j+1]
		img.Pix[j+2] = pixels[j]
		img.Pix[j+3] = 255
	}
	f, e := os.Create(path)
	if e != nil {
		return 0, e
	}
	defer f.Close()
	if e = png.Encode(f, img); e != nil {
		return 0, e
	}
	return scale, nil
}

// The session token prevents a cancelled/older OCR worker from reviving its
// progress indicator after ESC or after a new translation begins.
func applyScreenProgressMessage(phase screenProgressPhase, session uint64) {
	if !screenIsActive() || screenSession != session || screenProgress == screenProgressNone {
		return
	}
	if phase != screenProgressReading && phase != screenProgressTranslating {
		return
	}
	screenProgress = phase
	screenProgressPulse = 0
	screenProgressLastPulse = time.Now()
	pInvalidate.Call(screenTextHWND, 0, 1)
}

func applyScreenWorkerResult() {
	screenResultsMu.Lock()
	result := screenWorkerResult
	screenResultsMu.Unlock()
	if !screenIsActive() || result.session != screenSession {
		return
	}
	if result.err != "" {
		appendDiagnostic("Full Translation error: " + result.err)
		closeScreenTranslation()
		callMessage("Full Translation could not complete: "+result.err, MB_ICONWARNING)
		return
	}
	if result.scale <= 0 {
		closeScreenTranslation()
		callMessage("Full Translation could not map image positions.", MB_ICONWARNING)
		return
	}
	screenItems = buildScreenDrawItems(result.translations, result.scale, result.capture)
	// Remove only the temporary working badge; finished results remain.
	screenProgress = screenProgressNone
	screenProgressPulse = 0
	// A worker result arrives asynchronously; without explicit invalidation,
	// the overlay may stay blank until Windows happens to repaint it.
	pInvalidate.Call(screenHWND, 0, 1)
	pInvalidate.Call(screenTextHWND, 0, 1)
	appendDiagnostic(fmt.Sprintf("Full Translation rendered %d text lines (text not logged)", len(screenItems)))
}

func buildScreenDrawItems(items []ScreenTranslation, scale float64, r rect) []screenDrawItem {
	width := int(r.Right - r.Left)
	height := int(r.Bottom - r.Top)
	placements := planScreenOverlays(items, scale, width, height)
	drawn := make([]screenDrawItem, 0, len(placements))
	for _, p := range placements {
		drawn = append(drawn, screenDrawItem{
			text: p.Text, position: rect{int32(p.X), int32(p.Y), int32(p.X + p.W), int32(p.Y + p.H)}, fontPixels: p.FontPixels,
		})
	}
	return drawn
}

func paintScreenTranslation(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	defer pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	width := screenCaptureRect.Right - screenCaptureRect.Left
	height := screenCaptureRect.Bottom - screenCaptureRect.Top
	background := rect{0, 0, width, height}
	pFillRect.Call(hdc, uintptr(unsafe.Pointer(&background)), screenBrushKey)
	textLayer := hwnd == screenTextHWND
	if textLayer {
		pSetBkMode.Call(hdc, TRANSPARENT)
		pSetTextColor.Call(hdc, color(253, 253, 253))
	}
	for _, item := range screenItems {
		r := item.position
		if !textLayer {
			pFillRect.Call(hdc, uintptr(unsafe.Pointer(&r)), screenBrushDark)
			continue
		}
		if item.fontPixels >= 9 && item.fontPixels <= 12 && screenItemFonts[item.fontPixels-9] != 0 {
			pSelectObject.Call(hdc, screenItemFonts[item.fontPixels-9])
		}
		inset := rect{r.Left + 4, r.Top + 2, r.Right - 4, r.Bottom - 2}
		u := syscall.StringToUTF16(item.text)
		if len(u) > 1 {
			pDrawText.Call(hdc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&inset)), DT_WORDBREAK|DT_NOPREFIX|DT_END_ELLIPSIS)
		}
	}
	// Show an unobtrusive working badge only *while* OCR/Gemini is running.
	// There is no persistent "Full Translation / ESC close" indicator.
	if label := screenProgressText(screenProgress, screenProgressPulse); label != "" {
		x, y, w, h := screenProgressPlacement(int(width), int(height))
		status := rect{int32(x), int32(y), int32(x + w), int32(y + h)}
		if !textLayer {
			pFillRect.Call(hdc, uintptr(unsafe.Pointer(&status)), screenBrushDark)
		} else {
			if font := screenItemFonts[2]; font != 0 { // 11px Malgun Gothic
				pSelectObject.Call(hdc, font)
			}
			status.Left += 9
			status.Top += 9
			status.Right -= 6
			status.Bottom -= 3
			u := syscall.StringToUTF16(label)
			pDrawText.Call(hdc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&status)), DT_SINGLELINE|DT_NOPREFIX|DT_END_ELLIPSIS)
		}
	}
}

// screenLeftButtonDown reads the live button state, including when the pointer
// is over another process or over our click-through layered windows.
func screenLeftButtonDown() bool {
	const VK_LBUTTON = 0x01
	state, _, _ := pGetAsyncKeyState.Call(VK_LBUTTON)
	return state&0x8000 != 0
}

// screenPointerOverTranslation uses the *visible translation rectangles*, not
// the full-screen transparent window bounds. A press on a translation label
// should leave the label visible; a press elsewhere reveals the source text.
func screenPointerOverTranslation(pt point) bool {
	x := int(pt.X - screenCaptureRect.Left)
	y := int(pt.Y - screenCaptureRect.Top)
	for _, item := range screenItems {
		r := item.position
		if x >= int(r.Left) && x < int(r.Right) && y >= int(r.Top) && y < int(r.Bottom) {
			return true
		}
	}
	return false
}

// updateScreenPeek changes visibility only at the transition from button up
// to button down, then keeps it unchanged until release. Translation results
// continue to exist in memory; there is no new OCR or Gemini API request.
func updateScreenPeek() {
	down := screenLeftButtonDown()
	outsideOnPress := false
	if down && !screenPeekWasDown && len(screenItems) > 0 {
		outsideOnPress = !screenPointerOverTranslation(mouse())
	}
	nextDown, nextHidden := nextOverlayPeekState(screenPeekWasDown, screenPeekHidden, down, outsideOnPress)
	screenPeekWasDown = nextDown
	if nextHidden == screenPeekHidden {
		return
	}
	screenPeekHidden = nextHidden
	if nextHidden {
		// Hide both translucent cards and the separate opaque text layer.
		pShowWindow.Call(screenTextHWND, SW_HIDE)
		pShowWindow.Call(screenHWND, SW_HIDE)
		return
	}
	// Restore without stealing keyboard focus from the document. Re-show
	// background first, then text, preserving the layer order and opacity.
	r := screenCaptureRect
	pSetWindowPos.Call(screenHWND, HWND_TOPMOST, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), SWP_NOACTIVATE|SWP_SHOWWINDOW)
	pSetWindowPos.Call(screenTextHWND, HWND_TOPMOST, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), SWP_NOACTIVATE|SWP_SHOWWINDOW)
}

func screenTranslationTimer() bool {
	if !screenIsActive() {
		return false
	}
	updateScreenPeek()
	if screenProgress != screenProgressNone && time.Since(screenProgressLastPulse) >= 500*time.Millisecond {
		screenProgressPulse = (screenProgressPulse + 1) % 4
		screenProgressLastPulse = time.Now()
		pInvalidate.Call(screenTextHWND, 0, 1)
	}
	// Backup detection when a global keyboard hook/hotkey is blocked by policy.
	state, _, _ := pGetAsyncKeyState.Call(VK_ESCAPE)
	down := state&0x8000 != 0
	if down && !screenLastEscapePressed {
		closeScreenTranslation()
		return true
	}
	screenLastEscapePressed = down
	if time.Since(screenStartedAt) > 1200*time.Millisecond {
		fg, _, _ := pGetForegroundWindow.Call()
		if fg != 0 && fg != screenTarget && fg != mainHWND && fg != screenHWND && fg != screenTextHWND && fg != tipHWND {
			// Don't leave translated labels floating over other windows.
			closeScreenTranslation()
			return true
		}
		now, e := screenWindowBounds(screenTarget)
		if e != nil || now != screenCaptureRect {
			closeScreenTranslation()
			return true
		}
	}
	return true // suspend normal hover/selection popups while screen overlay exists
}
