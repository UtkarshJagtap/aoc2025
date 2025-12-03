package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

//part 2
func part2patterncheck(numb int) bool {
    if numb <= 9 {
        return false
    }

    s := strconv.Itoa(numb)
    n := len(s)

    // chunkLen is the length of the repeated token.
    // It must divide n and fit at least twice (so <= n/2).
    for chunkLen := 1; chunkLen <= n/2; chunkLen++ {
        if n%chunkLen != 0 {
            continue
        }

        //token is the first chunk
        token := s[:chunkLen]
        allEqual := true

        for i := chunkLen; i < n; i += chunkLen {
            if s[i:i+chunkLen] != token {
                allEqual = false
                break
            }
        }

        if allEqual {
            return true
        }
    }

    return false
}


//part 1 of the challenge
func determinepattern(numb int) bool{

  s:= strconv.Itoa(numb)

  if len(s) % 2 != 0{
    return false
  }

  mid := len(s)/2
  firsthalf := s[:mid]
  secondhalf := s[mid:]
  if firsthalf == secondhalf{
    return true
  }

  return false
  
}

func readandparseinput() ([][]int, error){

  file, err := os.Open("input.txt")
  if err != nil{
    return nil, err
  }

  allinput, err:= io.ReadAll(file)
  if err != nil{
    return nil, err
  }

  emptyintint :=[][]int{}

  splited := strings.SplitSeq(string(allinput), ",")
  for ranges := range splited {
    ranges = strings.TrimSpace(ranges)
    if ranges == "" {
        continue
    }  
    actual := strings.Split(ranges, "-")
    a, _ := strconv.Atoi(actual[0])
    b, _ := strconv.Atoi(actual[1])

    emptyint := []int{a, b}
    emptyintint = append(emptyintint,emptyint )
  }

  return emptyintint, nil
}




func main(){
  input, err := readandparseinput()
  if err != nil{
    fmt.Println(err)
    return
  }

  sumpart1 := 0

  sumpart2 := 0

  for _, inputs := range input{
    fmt.Println(inputs)
    start := inputs[0]
    end := inputs[1]

    for i := start ; i <= end; i++{
        if determinepattern(i){
          sumpart1 += i
        }

      if part2patterncheck(i){
        sumpart2 += i
      }
    }
  }
  fmt.Println("day 2: part1: ", sumpart1, " part2: ", sumpart2)
}
