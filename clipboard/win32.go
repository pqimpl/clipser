//go:build windows

package clipboard

import (
	"syscall"

	"github.com/gonutz/w32/v2"

	"github.com/pqimpl/clipser/utils"
)

type Listener struct {
	windowHandle w32.HWND
	callback ContentChangeCallback
}

func (listener *Listener) Start() error {
	var msg w32.MSG
	for w32.GetMessage(&msg, listener.windowHandle, 0, 0) > 0 {
		w32.TranslateMessage(&msg)
		w32.DispatchMessage(&msg)
	}
	return nil
}

func NewListener(callback ContentChangeCallback) (*Listener, error) {
	listener := &Listener{
		callback: callback,
	}

	class_name, err := syscall.UTF16PtrFromString("clipboard_monster") // He's gonna eat all your clipboard data
	class := w32.WNDCLASSEX{
		ClassName: class_name,
		WndProc: syscall.NewCallback(listener.windowProc),
		Instance: w32.GetModuleHandle(""),
	}
	w32.RegisterClassEx(&class)
	if err != nil {
		return nil, utils.ErrorWithInfo("syscall.UTF16FromString()", nil)
	}

	listener.windowHandle = w32.CreateWindow(class_name, class_name, w32.WS_DISABLED, 0, 0, 0, 0, 0, 0, 0, nil)
	w32.AddClipboardFormatListener(listener.windowHandle)
	// if !ok {
	// 	return nil, utils.ErrorWithInfo("w32.AddClipboardFormatListener()", nil)
	// }
	return listener, nil
}

func (listener *Listener) windowProc(hwnd w32.HWND, msg uint32, wParam, lParam uintptr) uintptr {
	if msg == w32.WM_CLIPBOARDUPDATE {

		listener.callback("", get_clipboard_text())
	}
	return w32.DefWindowProc(hwnd, msg, wParam, lParam)
}

// TODO(vi): Error handling?
func get_clipboard_text() []byte {
	if !w32.OpenClipboard(0) {
		return nil
	}
	defer w32.CloseClipboard()

	// TODO(vi): Handle multiple formats?
	format := w32.EnumClipboardFormats(0)
	handle := w32.GetClipboardData(format)
	if handle == 0 {
		return nil
	}

	text_uintptr := (*uint16)(w32.GlobalLock(w32.HGLOBAL(handle)))
	if text_uintptr == nil {
		return nil
	}
	text := w32.UTF16PtrToString(text_uintptr)
	w32.GlobalUnlock(w32.HGLOBAL(handle))

	return []byte(text)
}
