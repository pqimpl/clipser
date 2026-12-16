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

type Listener struct {
	offers map[uint32]*offer
	callback ContentChangeCallback
	display *wlturbo.Display
}

func (listener *Listener) Start() error {
	for {
		if err := listener.display.Dispatch(); err != nil {
			return utils.ErrorWithInfo("display.Dispatch()", err)
		}
	}
}

func NewListener(callback ContentChangeCallback) (*Listener, error) {
	display, err := wl.Connect("")
	if err != nil {
		return nil, utils.ErrorWithInfo("wl.Connect()", err)
	}

	listener := &Listener{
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

	device.OnDataOffer(listener.onDataOffer)
	device.OnSelection(listener.onSelection)

	return listener, nil
}

func (listener *Listener) onDataOffer(proxy *extdatacontrol.ExtDataControlOffer) {
	offer := &offer{
		proxy: proxy,
	}

	listener.offers[proxy.ID()] = offer

	proxy.OnOffer(func(mime string) {
		offer.mimes = append(offer.mimes, mime)
	})
}

func (listener *Listener) onSelection(id uint32) {
	if id == 0 {
		return
	}

	offer, ok := listener.offers[id]
	if !ok {
		// TODO(vi): Log, no such data offer
		return
	}

	mime, content := listener.readDataOffer(offer)
	listener.callback(mime, content)

	delete(listener.offers, id)
	if err := offer.proxy.Destroy(); err != nil {
		// TODO(vi): Log, could not destroy data offer
	}
}

// TODO(vi): Error handling?
func (listener *Listener) readDataOffer(offer *offer) (string, []byte, /* error */) {
	// TODO(vi): Handle multiple formats?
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
