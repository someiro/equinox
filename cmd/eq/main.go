package main

import (
  "fmt"
  "os"
  "strconv"
  "strings"
)

func main() {
  args := os.Args

  if len(args) != 2 {
    fmt.Println("err: 引数の数が正しくありません")
    os.Exit(1)
  }
  
  base := strings.Split(args[1], "")
  var sb strings.Builder
  var sbResult string
  var slice []string  
  
  for i := 0; i < len(base); i ++ {
    if base[i] == "+" || base[i] == "-" {
      sbResult = sb.String()
      slice = append(slice, sbResult)
      slice = append(slice, base[i])
      sb.Reset()
    } else if base[i] == " " || base[i] == "\n" || base[i] == "\t" {
      continue
    } else {
      sb.WriteString(base[i])
    }
  }
  
  sbResult = sb.String()
  slice = append(slice, sbResult)
  sb.Reset()

  var now, next, prev string

  for i := 0; i < len(slice); i ++ {
    now = slice[i]
    if i < len(slice)-1 {
      next = slice[i+1]
    }
    if i > 0 {
      prev = slice[i-1]
    }

    if now == "+" {
      fPrev, _ := strconv.ParseFloat(prev, 64)
      fNext, _ := strconv.ParseFloat(next, 64)
      fResult := fPrev + fNext
      sResult := strconv.FormatFloat(fResult, 'f', -1, 64) 
      slice[i+1] = sResult
    }
    if now == "-" {
      fPrev, _ := strconv.ParseFloat(prev, 64)
      fNext, _ := strconv.ParseFloat(next, 64)
      fResult := fPrev - fNext
      sResult := strconv.FormatFloat(fResult, 'f', -1, 64) 
      slice[i+1] = sResult
    } 
  }

  fmt.Println(slice[len(slice)-1])

}
