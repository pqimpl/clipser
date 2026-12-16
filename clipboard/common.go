package clipboard

// TOOD(vi): Move to custom MIME types
// TODO(vi): Add functions to write clipboard content in linux
// TODO(vi): Handle multiple formats?
// TODO(vi): Add functions to write clipboard content in windows

type ContentChangeCallback func(mime string, content []byte)
