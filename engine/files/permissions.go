package files

import "os"

// FileType is the kind of filesystem entry a permission set applies to.
type FileType string

const (
	FileDir    FileType = "dir"
	FileFile   FileType = "file"
	FileScript FileType = "script"
)

// GetPermissions returns the file mode for the given filetype, tightened
// when the file holds sensitive data.
//
//	Example:
//		permissions := files.GetPermissions(files.FileDir, true)
func (f *Files) GetPermissions(filetype FileType, sensitive bool) os.FileMode {
	resolveSensitive := func(sensitiveValue int, nonSensitiveValue int) os.FileMode {
		if sensitive {
			return os.FileMode(sensitiveValue)
		}
		return os.FileMode(nonSensitiveValue)
	}

	switch filetype {
	case "dir":
		// 0700 = only owner can read/write/traverse
		// 0755 = owner can read/write/traverse, others can read/traverse
		return resolveSensitive(0700, 0755)

	case "file":
		// 0600 = only owner can read/write
		// 0644 = owner can read/write, others can read
		return resolveSensitive(0600, 0644)
	case "script":
		// 0700 = only owner can read/write/execute
		// 0755 = owner can read/write/execute, others can read/execute
		return resolveSensitive(0700, 0755)
	}

	// fallback
	// 0755 = owner can read/write/traverse/execute, others can read/traverse/execute
	return 0755
}
