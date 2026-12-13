package clipboard

// TODO(vi): Add windows support
// TOOD(vi): Move to custom MIME types
// TODO(vi): Add functions to write clipboard content in linux and windows
// TODO(vi): Rename apis

type ContentChangeCallback func(mime string, content []byte)
