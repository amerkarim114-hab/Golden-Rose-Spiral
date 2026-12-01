// Golden Rose Spiral. Author: Amer Karim
package main

import (
	"fmt"
	"strconv"
)

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func fill(a []int, v int) []int {
	for i := range a {
		a[i] = v
	}
	return a
}

func ang(i int) int {
  return ((i * 13750)%36000)
}
func isq(n int) int {
  r := 0
  for (((r + 1) * (r + 1)) <= n) {
    r = (r + 1)
  }
  return r
}
func rad(i int) int {
  return isq((i * 10000))
}
func sectors(n int) string {
  c := fill(make([]int, 8), 0)
  s := 0
  for i := 1; i < (n + 1); i++ {
    k := (ang(i)/4500)
    c[k] = (c[k] + 1)
    s = (((s + (rad(i) * 7)) + ang(i))%1000003)
  }
  o := ""
  for k := 0; k < 8; k++ {
    o = ((o + strconv.Itoa(c[k])) + " ")
  }
  return ((o + "checksum ") + strconv.Itoa(s))
}
func main() {
  fmt.Println(sectors(300))
  fmt.Println(sectors(800))
}

var _ = strconv.Itoa
