//go:build linux

package clipboard

import (
	"io"
	"os"
	"syscall"

	"bnema.dev/go-wayland-bindings/client/extdatacontrol"
	"bnema.dev/go-wayland-bindings/client/wayland"
	"bnema.dev/wlturbo"
	"bnema.dev/wlturbo/wl"

	"github.com/pqimpl/clipser/utils"
)

type offer struct {
	proxy *extdatacontrol.ExtDataControlOffer
	mimes []string
}

type ClipboardListener struct {
	offers map[uint32]*offer
	callback ClipboardChangeCallback
	display *wlturbo.Display
}

func (ctx *ClipboardListener) Start() error {
	for {
		if err := ctx.display.Dispatch(); err != nil {
			return utils.ErrorWithInfo("display.Dispatch()", err)
		}
	}
}

func NewClipboardListener(callback ClipboardChangeCallback) (*ClipboardListener, error) {
	display, err := wl.Connect("")
	if err != nil {
		return nil, utils.ErrorWithInfo("wl.Connect()", err)
	}

	ctx := &ClipboardListener{
		offers: make(map[uint32]*offer),
		callback: callback,
		display: display,
	}

	registry := display.Registry()
	if err := display.Roundtrip(); err != nil {
		return nil, utils.ErrorWithInfo("display.RoundTrip()", err)
	}

	globalSeat, ok := registry.FindGlobal(wayland.SeatInterface)
	if !ok {
		return nil, utils.ErrorWithInfo("wl_seat unavailable", nil)
	}

	seat := wayland.NewSeat(display.Context())
	if err := registry.Bind(globalSeat.Name, wayland.SeatInterface, 1, seat); err != nil {
		return nil, utils.ErrorWithInfo("registry.Bind()", err)
	}

	globalManager, ok := registry.FindGlobal(extdatacontrol.ExtDataControlManagerInterface)
	if !ok {
		return nil, utils.ErrorWithInfo("ext_data_control_manager_v1 unavailable", nil)
	}

	manager := extdatacontrol.NewExtDataControlManager(display.Context())
	if err := registry.Bind(globalManager.Name, extdatacontrol.ExtDataControlManagerInterface, 1, manager); err != nil {
		return nil, utils.ErrorWithInfo("registry.Bind()", err)
	}

	if err := display.Roundtrip(); err != nil {
		return nil, utils.ErrorWithInfo("display.RoundTrip()", err)
	}

	device, err := manager.GetDataDevice(seat)
	if err != nil {
		return nil, utils.ErrorWithInfo("manager.GetDataDevice()", err)
	}

	device.OnDataOffer(ctx.onDataOffer)
	device.OnSelection(ctx.onSelection)

	return ctx, nil
}

func (ctx *ClipboardListener) onDataOffer(proxy *extdatacontrol.ExtDataControlOffer) {
	offer := &offer{
		proxy: proxy,
	}

	ctx.offers[proxy.ID()] = offer

	proxy.OnOffer(func(mime string) {
		offer.mimes = append(offer.mimes, mime)
	})
}

func (ctx *ClipboardListener) onSelection(id uint32) {
	if id == 0 {
		return
	}

	offer, ok := ctx.offers[id]
	if !ok {
		// TODO(vi): Log, no such data offer
		return
	}

	mime, content := ctx.readDataOffer(offer)
	ctx.callback(mime, content)

	delete(ctx.offers, id)
	if err := offer.proxy.Destroy(); err != nil {
		// TODO(vi): Log, could not destroy data offer
	}
}

func (ctx *ClipboardListener) readDataOffer(offer *offer) (string, []byte, /* error */) {
	mimeType := offer.mimes[0]

	fds := []int{0, 0}
	if err := syscall.Pipe(fds); err != nil {
		// TODO(vi): Error handling
		return "", nil
	}

	readFD, writeFD := fds[0], fds[1]

	if err := offer.proxy.Receive(mimeType, writeFD); err != nil {
		syscall.Close(readFD)
		syscall.Close(writeFD)
		// TODO(vi): Error handling
		return "", nil
	}

	syscall.Close(writeFD)

	file := os.NewFile(uintptr(readFD), "clipboard")
	if file == nil {
		syscall.Close(readFD)
		return "", nil
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		// TODO(vi): Error handling
		return "", nil
	}
	return mimeType, content
}
