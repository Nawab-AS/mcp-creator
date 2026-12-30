package files

import (
	"encoding/json"
	"fmt"
	"os"
)

// save-file.go - File writing utility functions
// Example usage:
//
//	func someFunction() {
//		data := MyStruct{Field1: "value1", Field2: 42}
//		files.WriteStructToFile(data, "/absolute/path/to/file.json")
//	}

func (f *Files) WriteStructToFile[T any](data T, filePath ...string) {
	if len(filePath) == 0 {
		return
	}

	fullFilePath := f.GetFileStoragePath(filePath...)
	mutex := f.Mutex(fullFilePath).Lock()
	defer mutex.Unlock()

	file, err := os.Create(fullFilePath)
	if err != nil {
		panic(fmt.Sprintf("Error creating file %s: %v", fullFilePath, err))
	}
	defer file.Close()

	err = json.NewEncoder(file).Encode(data)
	if err != nil {
		panic(fmt.Sprintf("Error encoding JSON: %v", err))
	}
}

func (f *Files) ReadStructFromFile[T any](filePath ...string) (T, error) {
	var data T
	if len(filePath) == 0 {
		return data, fmt.Errorf("file path is required")
	}

	fullFilePath := f.GetFileStoragePath(filePath...)
	mutex := f.Mutex(fullFilePath).Lock()
	defer mutex.Unlock()

	file, err := os.Open(fullFilePath)
	if err != nil {
		return data, fmt.Errorf("error opening/creating file: %w", err)
	}
	defer file.Close()

	if err = json.NewDecoder(file).Decode(&data); err != nil {
		return data, fmt.Errorf("error decoding JSON: %w", err)
	}
	return data, nil
}

// LoadOrInitStructToFile loads data from the file if it exists, otherwise writes default data to it.
func (f *Files) LoadOrInitStructToFile[T any](defaultData *T, filePath ...string) error {
	if len(filePath) == 0 {
		return fmt.Errorf("file path is required")
	}
	fullFilePath := f.GetFileStoragePath(filePath...)

	// Check if the file exists
	if exists, err := Exists(fullFilePath); err != nil {
		return fmt.Errorf("error accessing file: %w", err)

	} else if exists { // File exists, load it
		fileData, err := f.ReadStructFromFile[T](filePath...)
		if err != nil {
			f.WriteStructToFile(defaultData, filePath...)
			return fmt.Errorf("error reading struct from file: %w", err)
		}
		*defaultData = fileData

	} else { // File does not exist, create it and write data to it
		f.WriteStructToFile(defaultData, filePath...)
	}

	return nil
}
