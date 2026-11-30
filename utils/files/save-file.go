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
//		err := files.WriteStructToFile(data, "/absolute/path/to/file.json")
//		if err != nil {
//			fmt.Println("Error writing struct to file:", err)
//		} else {
//			fmt.Println("Struct written to file successfully")
//		}
//	}

func (f *Files) WriteStructToFile[T any](data T, filePath ...string) error {
	if len(filePath) == 0 {
		return fmt.Errorf("file path is required")
	}
	fullFilePath := f.GetFileStoragePath(filePath...)
	if filePath[len(filePath)-1] != "no-lock" {
		mutex := f.Mutex(fullFilePath).Lock()
		defer mutex.Unlock()
	} else {
		fullFilePath = f.GetFileStoragePath(filePath[:len(filePath)-1]...)
	}

	file, err := os.Create(fullFilePath)
	if err != nil {
		return fmt.Errorf("error creating file: %w", err)
	}
	defer file.Close()

	err = json.NewEncoder(file).Encode(data)
	if err != nil {
		return fmt.Errorf("error encoding JSON: %w", err)
	}
	return nil
}

func (f *Files) ReadStructFromFile[T any](filePath ...string) (T, error) {
	if len(filePath) == 0 {
		var data T
		return data, fmt.Errorf("file path is required")
	}
	fullFilePath := f.GetFileStoragePath(filePath...)
	if filePath[len(filePath)-1] != "no-lock" {
		mutex := f.Mutex(fullFilePath).Lock()
		defer mutex.Unlock()
	} else {
		fullFilePath = f.GetFileStoragePath(filePath[:len(filePath)-1]...)
	}

	var data T

	file, err := os.Open(fullFilePath)
	if err != nil {
		return data, fmt.Errorf("error opening/creating file: %w", err)
	}
	defer file.Close()

	err = json.NewDecoder(file).Decode(&data)
	if err != nil {
		return data, fmt.Errorf("error decoding JSON: %w", err)
	}
	return data, nil
}

// SyncStructToFile loads data from the file if it exists, otherwise writes data to it.
func (f *Files) SyncStructToFile[T any](data *T, filePath ...string) error {
	if len(filePath) == 0 {
		return fmt.Errorf("file path is required")
	}
	fullFilePath := f.GetFileStoragePath(filePath...)
	filePath = append(filePath, "no-lock")
	mutex := f.Mutex(fullFilePath).Lock()
	defer mutex.Unlock()

	// Check if the file exists
	if exists, err := Exists(fullFilePath); err != nil {
		return fmt.Errorf("error accessing file: %w", err)

	} else if exists { // File exists, load it
		dataFromFile, err := f.ReadStructFromFile[T](filePath...)
		if err != nil {
			return fmt.Errorf("error reading struct from file: %w", err)
		}
		*data = dataFromFile
	} else {

		// File does not exist, create it and write data to it
		if err := f.WriteStructToFile(data, filePath...); err != nil {
			return fmt.Errorf("error writing struct to file: %w", err)
		}
	}

	return nil
}
