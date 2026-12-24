package main

import (
	"fmt"
	"math"
)

func main() {
	var n, l int

	fmt.Scan(&n, &l)

	apple := make([]float64, n)
	minT := 999
	minI := 0
	for i, _ := range apple {
		apple[i] = float64(l + i)
		absT := int(math.Abs(apple[i]))
		if absT < minT {
			minT = absT
			minI = i
		}
	}
	apple[minI] = 0
	pietaste := 0
	for _, a := range apple {
		pietaste += int(a)
	}

	fmt.Println(pietaste)
}

/*AIが書いてくれたやつは配列無しでできてたしabs自作することで解決してた
package main

import "fmt"

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func main() {
	var n, l int
	fmt.Scan(&n, &l)

	sum := 0
	eaten := l

	for i := 0; i < n; i++ {
		taste := l + i
		sum += taste

		if abs(taste) < abs(eaten) {
			eaten = taste
		}
	}

	fmt.Println(sum - eaten)
}
*/
