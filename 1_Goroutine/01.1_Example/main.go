package main

import (
	"fmt"
	"time"
)

func someFunc(num string) {
	fmt.Println(num)
}

func main() {
	go someFunc("1")
	go someFunc("2")
	go someFunc("3")

	time.Sleep(time.Second * 2)

	fmt.Println("hi")
}

/*
Thời gian →
────────────────────────────────────────────>

Main goroutine:
| start | go 1 | go 2 | go 3 |  Sleep 2s  | print "hi" | end |

Goroutine 1:
            | print "1" | end |

Goroutine 2:
            | print "2" | end |

Goroutine 3:
            | print "3" | end |
*/
