## Driver Searcher

Some of my work involves identifying vulnerable drivers and reporting them to the relevant platforms.


In this area, I first needed to perform an initial scan of a large number of drivers, and then, if I deemed it worthwhile, start reverse engineering them.



Therefore, I developed this tool, a powerful PE parser, which greatly assists me during the initial scanning phase and has become my right-hand assistant. Over time, I gradually add features that I consider necessary.

***
### Features

+ Viewing the imported functions in a driver.

+ Searching through the imported functions of a driver and its libraries.

+ Recursively copying all drivers in a folder, meaning it scans through all subdirectory levels.

+ Searching the imported functions of all drivers in a folder recursively.

*** 

### Usage
Below, you can see the program's flags, which I will explain in more detail later.

```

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

```

---
#### params:
```cmd

  params:
    --file string     Path to file to parse
    --dir string      Path to workspace directory
    --ext string      File extension to search              (default ".sys")

```

In this section, you choose whether you want to analyze a folder or a single file.


---
#### actions:
```cmd
  actions:
    --copy-files      Copy files to ./drivers/              (use with --dir  param)
    --print-all       Print all import functions            (use with --file param)
    --show-files      Show all files in directory           (use with --dir  param)
    --search string   Import function to search for         (use with --dir  and --file param)
    --tree            Explore target directory as a tree    (use with --dir  param)

```
In this section, you choose the action you want to perform.
You can search for function names or parts of them, regardless of case sensitivity.
You can view the results or copy the files found in your results to a folder next to the tool.
Additionally, you can choose whether your filter should work recursively through the target folder or only check the files directly inside it.

<br>

***
### Examples

```cmd
driver-searcher.exe --file "C:\Users\RustyJ0y\Downloads\some-drivers.sys" --search zwtermin
```

```cmd
driver-searcher.exe --file "C:\Users\RustyJ0y\Downloads\some-drivers.sys" --print-all
```

```cmd
driver-searcher.exe --dir "C:\Users\RustyJ0y\Downloads\all-loldrivers-files" --search zwtermin --tree --copy-files
```

```cmd
driver-searcher.exe --dir "C:\Program Files" --print-all --ext ".sys" --tree
```
***

```
       ┓   ┓    ┓      
 ┏┳┓┏┓┏┫┏┓ ┣┓┓┏ ┃┏┓┓┏┏┓
 ┛┗┗┗┻┗┻┗  ┗┛┗┫ ┗┗┛┗┛┗ 
              ┛         
  ┳┓┳┳┏┓┏┳┓┓┏  ┏┳┏┓┓┏     
  ┣┫┃┃┗┓ ┃ ┗┫   ┃┃┫┗┫     
  ┛┗┗┛┗┛ ┻ ┗┛  ┗┛┗┛┗┛ 
```