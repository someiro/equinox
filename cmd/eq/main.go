package main

import (
  "fmt"
  "os"
)

func main() {
  args := os.Args

  if len(args) != 2 {
    fmt.Println("err: 引数の数が正しくありません")
    os.Exit(1)
  }

  fmt.Println(args[1])
}
