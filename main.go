package main

import (
	"driver-searcher/file_finder"
	"driver-searcher/parser"
	"flag"
	"fmt"
	"github.com/fatih/color"
)

var banner = `
┳┓  •        ┏┓       ┓     
┃┃┏┓┓┓┏┏┓┏┓  ┗┓┏┓┏┓┏┓┏┣┓┏┓┏┓
┻┛┛ ┗┗┛┗ ┛   ┗┛┗ ┗┻┛ ┗┛┗┗ ┛ 
                            
Driver Searcher                  
version: 2.0.1
made by love: RUSTY J0y

`
var helpText = `
┳┓  •        ┏┓       ┓     
┃┃┏┓┓┓┏┏┓┏┓  ┗┓┏┓┏┓┏┓┏┣┓┏┓┏┓
┻┛┛ ┗┗┛┗ ┛   ┗┛┗ ┗┻┛ ┗┛┗┗ ┛ 
							
Driver Searcher                  
version: 2.0.1
made by love: RUSTY J0y

  params:
    --file string     Path to file to parse
    --dir string      Path to workspace directory
    --ext string      File extension to search              (default ".sys")
  
  actions:
    --copy-files      Copy files to ./drivers/              (use with --dir  param)
    --print-all       Print all import functions            (use with --file param)
    --show-files      Show all files in directory           (use with --dir  param)
    --search string   Import function to search for         (use with --dir  and --file param)
    --tree            Explore target directory as a tree    (use with --dir  param)

`

func main() {

	filePath := flag.String("file", "", "")
	dirPath := flag.String("dir", "", "")
	search := flag.String("search", "", "")
	printAll := flag.Bool("print-all", false, "")
	showFiles := flag.Bool("show-files", false, "")
	ext := flag.String("ext", ".sys", "")
	copyFiles := flag.Bool("copy-files", false, "")
	tree := flag.Bool("tree", false, "")

	flag.Usage = func() {
		fmt.Println(helpText)
	}

	hasAction := *showFiles || *copyFiles || *search != "" || *printAll
	if *dirPath != "" && !hasAction {
		color.Red("Wrong usage of --dir")
		flag.Usage()
		return
	}
	hasAction2 := *search != "" || *printAll
	if *filePath != "" && !hasAction2 {
		color.Red("Wrong usage of --file")
		flag.Usage()
		return
	}
	if (hasAction && *dirPath == "") || (hasAction2 && *filePath == "") {
		color.Red("Wrong usage of Actions: {--copy-files, --print-all, --show-files, --search}")
		flag.Usage()
		return
	}

	flag.Parse()

	fmt.Println(banner)

	// file actions
	if *printAll && *filePath != "" {
		parser.SearchImports(*filePath, "", *copyFiles)
		return
	}

	if *filePath != "" && *search != "" {
		parser.SearchImports(*filePath, *search, *copyFiles)
		return
	}

	// folder actions
	if *copyFiles {
		file_finder.EnsureExists("./drivers/")
	}
	var err error
	if *dirPath != "" && *showFiles {
		if *tree {
			err = file_finder.ListOrCopyTree(*dirPath, *ext, false)
		} else {
			err = file_finder.ListOrCopy(*dirPath, *ext, false)
		}
	} else if *dirPath != "" && *copyFiles {
		if *search == "" {
			if *tree {
				err = file_finder.ListOrCopyTree(*dirPath, *ext, *copyFiles)
			} else {
				err = file_finder.ListOrCopy(*dirPath, *ext, *copyFiles)
			}
		} else {
			if *tree {
				err = file_finder.ParsFilesInDirTree(*dirPath, *ext, *search, *copyFiles)
			} else {
				err = file_finder.ParsFilesInDir(*dirPath, *ext, *search, *copyFiles)
			}
		}
	} else if *dirPath != "" && *search != "" {
		if *tree {
			err = file_finder.ParsFilesInDirTree(*dirPath, *ext, *search, *copyFiles)
		} else {
			err = file_finder.ParsFilesInDir(*dirPath, *ext, *search, *copyFiles)
		}
	}
	if *dirPath != "" && *printAll {
		if *tree {
			err = file_finder.ParsFilesInDirTree(*dirPath, *ext, "", *copyFiles)
		} else {
			err = file_finder.ParsFilesInDir(*dirPath, *ext, "", *copyFiles)
		}
	}

	if err != nil {
		color.Red(fmt.Sprintf("[!] %s", err))
	} else {
		color.Green("[+] Done.")
	}
}
