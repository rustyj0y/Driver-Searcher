package file_finder

import (
	"driver-searcher/parser"
	"driver-searcher/utility"
	"fmt"
	"github.com/fatih/color"
	"os"
	"path/filepath"
)

func EnsureExists(dirPath string) error {
	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		fmt.Println("Directory does not exist, creating:", dirPath)
		err := os.MkdirAll(dirPath, 0755)
		if err != nil {
			return err
		}
	} else {
		return nil
	}
	return nil
}

func ListOrCopyTree(dir, ext string, copy bool) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			fullPath := filepath.Join(dir, entry.Name())
			if ext == filepath.Ext(fullPath) {
				if copy {
					err = utility.CopyFile(fullPath, "./drivers/"+filepath.Base(fullPath))
					if err != nil {
						color.Red(fmt.Sprintf("[!] %s \t err: %s", fullPath, err))
					} else {
						color.Green(fmt.Sprintf("[+] copy successful: %s", fullPath))
					}
				} else {
					fmt.Println(fullPath)
				}
			}
		} else {
			fullPath := filepath.Join(dir, entry.Name())
			ListOrCopyTree(fullPath, ext, copy)
		}
	}
	return nil
}

func ListOrCopy(dir, ext string, copy bool) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			fullPath := filepath.Join(dir, entry.Name())
			if ext == filepath.Ext(fullPath) {
				if copy {
					err = utility.CopyFile(fullPath, "./drivers/"+filepath.Base(fullPath))
					if err != nil {
						color.Red(fmt.Sprintf("[!] %s \t err: %s", fullPath, err))
					} else {
						color.Green(fmt.Sprintf("[+] copy successful: %s", fullPath))
					}
				} else {
					fmt.Println(fullPath)
				}
			}
		} else {
			fullPath := filepath.Join(dir, entry.Name())
			ListOrCopyTree(fullPath, ext, copy)
		}
	}
	return nil
}

func ParsFilesInDirTree(dir, ext, search string, copy bool) error {

	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			fullPath := filepath.Join(dir, entry.Name())
			if ext == filepath.Ext(fullPath) {
				parser.SearchImports(fullPath, search, copy)
			}
		} else {
			fullPath := filepath.Join(dir, entry.Name())
			ParsFilesInDirTree(fullPath, ext, search, copy)
		}
	}
	return nil
}

func ParsFilesInDir(dir, ext, search string, copy bool) error {

	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			fullPath := filepath.Join(dir, entry.Name())
			if ext == filepath.Ext(fullPath) {
				parser.SearchImports(fullPath, search, copy)
			}
		}
	}
	return nil
}
