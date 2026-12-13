package clipboard

type ClipboardChangeCallback func(mime string, content []byte)
