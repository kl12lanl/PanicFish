package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// handlePosition — разбирает команду "position startpos [moves ...]"
func handlePosition(args []string) Position {
	p := Initial()

	if len(args) == 0 || args[0] != "startpos" {
		return p
	}

	i := 1
	if i < len(args) && args[i] == "moves" {
		i++
		for ; i < len(args); i++ {
			m, ok := parseMove(&p, args[i])
			if !ok {
				fmt.Fprintln(os.Stderr, "не понял ход:", args[i])
				break
			}
			p = p.applyMove(m)
		}
	}

	return p
}

func main() {
	p := Initial()
	sc := bufio.NewScanner(os.Stdin)

	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}

		parts := strings.Fields(line)

		switch parts[0] {

		// Рукопожатие UCI
		case "uci":
			fmt.Println("id name GoMailboxEngine")
			fmt.Println("id author you")
			fmt.Println("uciok")

		// Готовность
		case "isready":
			fmt.Println("readyok")

		// Установка позиции
		case "position":
			p = handlePosition(parts[1:])

		// Команды запуска
		case "go":
			// Поддерживаем только "go perft N"
			if len(parts) >= 3 && parts[1] == "perft" {
				depth, err := strconv.Atoi(parts[2])
				if err != nil || depth < 0 {
					fmt.Println("info string bad depth")
					continue
				}
				fmt.Println(perft(p, depth))
			} else {
				fmt.Println("info string supported: go perft N")
			}

		// Выход
		case "quit":
			return

		default:
			fmt.Println("info string unknown command")
		}
	}
}
