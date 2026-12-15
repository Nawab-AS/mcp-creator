// Placeholder generated values. DO NOT EDIT OR COMMIT CHANGES TO THIS FILE.
// If you can see this, the values are intentionally placeholder so that gopls doesn't
// yell at you before first build. Running the build script will populate this file with
// the actual values, and the Taskfile marks it skip-worktree so the overwrite
// doesn't show up in git status.

package mcpServer

import _ "embed"

// placeholder embeds this file instead of a placeholder path so gopls doesn't complain about 'missing file'
//go:embed onnxruntime_embed.go
var onnxRuntimeLibrary []byte
const onnxRuntimeSHA256 = "PLACEHOLDER"

// same as above, but for the provider library
//go:embed onnxruntime_embed.go
var onnxRuntimeProviderLibrary []byte
const onnxRuntimeProviderSHA256 = "PLACEHOLDER"
