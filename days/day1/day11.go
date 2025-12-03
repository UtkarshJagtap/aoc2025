package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func moveleft(current, steps, total int) (int, int) {

    visitedzero := 0
    destination := (current - (steps % total) + total) % total

    if steps >= current {
        if current == 0 {
            // first time we see 0 again is after total steps
            if steps >= total {
                stepsafterhittingzero := steps - total
                visitedzero = 1 + (stepsafterhittingzero / total)
            }
        } else {
            stepsafterhittingzero := steps - current
            visitedzero = 1 + (stepsafterhittingzero / total)
        }
    }

    return destination, visitedzero
}


func moveright(current, steps, total int) (int,int){
  destination := (current + steps) % total
  visitedzero :=  (current + steps)/ total
  return destination, visitedzero
}


func main(){

  dial := make([]int, 100)
  zerocount := 0

  for i:= 0; i < 100; i ++{
    dial[i] = i
  }

  starting := dial[50]

  file, err := os.Open("input.txt")
  if err != nil {
    fmt.Println(err)
    return 
  }

  defer file.Close()

  instructions, err := io.ReadAll(file)
  if err != nil{
    fmt.Println("error while reading file", err)
    return
  }

  allinstructions := string(instructions)
  splitedinstructions := strings.Split(allinstructions, "\n")
  fmt.Println(splitedinstructions[0])

  for _, instruction := range splitedinstructions{
    instruction = strings.TrimSpace(instruction)
    if instruction == "" {
        continue
    }
    dir := string(instruction[0])
    steps, err := strconv.Atoi(instruction[1:])
    if err != nil{
      fmt.Println("invalid instruction", err)
      return
    }

    if dir == "R" {
      st, count := moveright(starting, steps, 100)
      starting = st
      zerocount += count
    }else if dir == "L"{
      st, count := moveleft(starting, steps, 100)
      starting = st
      zerocount += count
    }else {
      fmt.Println("invalid direction")
      return
    }
  }

  fmt.Println("password:  ", zerocount)





}

