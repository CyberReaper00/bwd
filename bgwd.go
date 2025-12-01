package main

import (
"os"
"fmt"
"log"
"flag"
"time"
_ "reflect"
"strconv"
"path/filepath"
)

func create_benchmark(dir_count, file_count, current_level int, current_dir string, template_contents []byte) {
if dir_count < 0 { return }

log.Println("creating files for:", current_dir)

for i := 0; i < file_count; i++ {
file, _ := os.Create( filepath.Join(current_dir, fmt.Sprintf("file%d", i+1)) )
if len(template_contents) > 0 { _, _ = file.Write(template_contents) }
file.Close()
}

for i := 0; i < dir_count; i++ {
dirname := fmt.Sprintf("dir%d%d", current_level, i+1)
dirpath := filepath.Join(current_dir, dirname)

log.Println("creating dir:", dirname)
_ = os.Mkdir( dirpath, os.FileMode(0755) )

create_benchmark(dir_count-1, file_count, current_level+1, dirpath, template_contents)
}
}

func main() {

help := "" +
"\nusage: [-options] <commands>" +
"\n\n\x1b[7m OPTIONS \x1b[0m" +
"\n  -h" +
"\n\tdisplays this message and exits" +
"\n  -i" +
"\n\tdisplays the number of directories and files to be created on the given" +
"\n\tparameters and exits" +
"\n  -f <FILENAME>" +
"\n\tlooks for the FILENAME provided by the user in the current directory, reads the contents" +
"\n\tof that file and writes those contents to every generated file in the benchmark" +
"\n\n\x1b[7m COMMANDS \x1b[0m" +
"\n  dir count" +
"\n\tthe number of top level directories for the benckmark" +
"\n  file count" +
"\n\tthe number of files to be placed in each directory"

flag.Usage = func() {
fmt.Println("" +
"SUMMARY: BWD" +
"\n\nBWD is a benckmark for walking directories, it is built for testing" +
"\ndifferent algorithms and measuring their speed on a deterministic/reproducible" +
"\namount of directories and files" +
"\n\nThis allows the user to create an n number of top-level directories with" +
"\nan n-1 number of directories inside of each top-level directory and following" +
"\ndirectories until n == 1" +
"\n" + help +
"")
return
}

i := flag.Bool("i", false, "")
f := flag.String("f", "", "")

flag.Parse()

Args := flag.Args()
if *f == "" && len(Args) < 1 { fmt.Println(help); return }
if !*i && len(Args) < 2      { fmt.Println(help); return }

dir_count, _  := strconv.Atoi(Args[0])
file_count, _ := strconv.Atoi(Args[1])
current_level := 1
current_dir, _:= os.Getwd()

var template_file string
var template_contents []byte

if *i {
term, index := 1, 2

for ; index <= dir_count; index++ { term = (index * (term + 1)) }

fmt.Println()
fmt.Println("directories:", term, "| files:", term*file_count)
fmt.Println("" +
"\nit is advised to not go above level 10 as the exponential nature of the" +
"\nprogram will also exponentially increase the time required to create all the" +
"\nfiles and directories, especially if data is being entered into each file" +
"")
return

} else if *f != "" {
entries, _ := os.ReadDir(".")

for _, entry := range entries {
if !entry.IsDir() && entry.Name() == *f { template_file = *f }
}

template_contents, _ = os.ReadFile(template_file)
}

//dir, _ := os.ReadDir(current_dir)
//if len(dir) > 0 {
//fmt.Println("removing existing items and clearing directory")
//for _, item := range dir {
//if item.Name() == "bwd.go" { continue }
//os.RemoveAll( filepath.Join(current_dir, item.Name()) )
//}
}

now := time.Now()
create_benchmark(dir_count, file_count, current_level, current_dir, template_contents)
fmt.Println()
fmt.Println("creation time:", time.Since(now))
}
