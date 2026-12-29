package gui

import "strings"

// speedBalls рисует шкалу скорости: ●●●○○
func speedBalls(n int) string {
	var b strings.Builder
	for i := 1; i <= maxSpeed; i++ {
		if i <= n {
			b.WriteString("●")
		} else {
			b.WriteString("○")
		}
	}
	return b.String()
}
