> [!important]
> i dont use github anymore, i moved here: https://codeberg.org/CyberReaper00

# BGWD

BGWD is a benckmark genertor for walking directories, it is built for testing different algorithms and measuring their speed on a deterministic/reproducible amount of directories and files

This allows the user to create an n number of top-level directories with an n-1 number of directories inside of each top-level directory and the following directories until n == 1

## Quick Start
```console
# to generate 4 directories and 5 empty files in each directory
bgwd 4 5
```

>[!Warning]
> When BGWD is activated, it will first remove all files and sub-dirs from the current directory and then start creating new dirs and files
>
> It is advised to only use this utility in an empty directory

## Usage

`bgwd [<options>] <commands>`
- Options
    - -i
        - displays the number of directories and files to be created on the given parameters and exits
    - -f <FILENAME>
        - looks for the FILENAME provided by the user in the current directory, reads the contents of that file and writes those contents to every generated file in the benchmark

- Commands
    - dir count
        - the number of top level directories for the benckmark
    - file count
        - the number of files to be placed in each directory
