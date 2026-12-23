package main

// Смещения для коня
var knightOffsets = [][2]int{
	{1, 2}, {2, 1}, {-1, 2}, {-2, 1},
	{1, -2}, {2, -1}, {-1, -2}, {-2, -1},
}

// Смещения для короля
var kingOffsets = [][2]int{
	{1, 0}, {-1, 0}, {0, 1}, {0, -1},
	{1, 1}, {1, -1}, {-1, 1}, {-1, -1},
}

// Диагональные направления (слон/ферзь)
var bishopDirs = [][2]int{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}}

// Прямые направления (ладья/ферзь)
var rookDirs = [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

// Все 8 направлений ферзя
var queenDirs = [][2]int{
	{1, 1}, {1, -1}, {-1, 1}, {-1, -1},
	{1, 0}, {-1, 0}, {0, 1}, {0, -1},
}

// isAttacked — бьёт ли сторона by поле target.
// Проверяем обратные направления: кто мог бы побить target.
func (p *Position) isAttacked(target int, by Color) bool {
	f, r := file(target), rank(target)

	// Пешки: белая бьёт вверх (r-1), чёрная вниз (r+1)
	if by == White {
		for _, df := range []int{-1, 1} {
			pf, pr := f+df, r-1
			if onBoard(pf, pr) {
				pc := p.Board[sq(pf, pr)]
				if pc.Color == White && pc.Type == Pawn {
					return true
				}
			}
		}
	} else {
		for _, df := range []int{-1, 1} {
			pf, pr := f+df, r+1
			if onBoard(pf, pr) {
				pc := p.Board[sq(pf, pr)]
				if pc.Color == Black && pc.Type == Pawn {
					return true
				}
			}
		}
	}

	// Кони
	for _, d := range knightOffsets {
		nf, nr := f+d[0], r+d[1]
		if onBoard(nf, nr) {
			pc := p.Board[sq(nf, nr)]
			if pc.Color == by && pc.Type == Knight {
				return true
			}
		}
	}

	// Король
	for _, d := range kingOffsets {
		kf, kr := f+d[0], r+d[1]
		if onBoard(kf, kr) {
			pc := p.Board[sq(kf, kr)]
			if pc.Color == by && pc.Type == King {
				return true
			}
		}
	}

	// Ладьи / ферзи по прямым
	for _, d := range rookDirs {
		cf, cr := f+d[0], r+d[1]
		for onBoard(cf, cr) {
			pc := p.Board[sq(cf, cr)]
			if !pc.Empty() {
				if pc.Color == by && (pc.Type == Rook || pc.Type == Queen) {
					return true
				}
				break
			}
			cf += d[0]
			cr += d[1]
		}
	}

	// Слоны / ферзи по диагоналям
	for _, d := range bishopDirs {
		cf, cr := f+d[0], r+d[1]
		for onBoard(cf, cr) {
			pc := p.Board[sq(cf, cr)]
			if !pc.Empty() {
				if pc.Color == by && (pc.Type == Bishop || pc.Type == Queen) {
					return true
				}
				break
			}
			cf += d[0]
			cr += d[1]
		}
	}

	return false
}

// addPromos — добавить 4 хода превращения (Ф, Л, С, К)
func addPromos(from, to int, flag MoveFlag, out []Move) []Move {
	for _, pr := range []PieceType{Queen, Rook, Bishop, Knight} {
		out = append(out, Move{From: from, To: to, Promo: pr, Flag: flag})
	}
	return out
}

// pseudoMoves — все ходы по правилам движения фигур,
// без фильтра "свой король под шахом".
func (p *Position) pseudoMoves() []Move {
	var moves []Move

	for from := 0; from < 64; from++ {
		pc := p.Board[from]
		if pc.Empty() || pc.Color != p.Side {
			continue
		}

		f, r := file(from), rank(from)

		switch pc.Type {
		case Pawn:
			// Белая идёт вверх (+1), чёрная вниз (-1)
			dir := 1
			startRank := 1
			promoRank := 7
			if pc.Color == Black {
				dir = -1
				startRank = 6
				promoRank = 0
			}

			nr := r + dir
			if nr >= 0 && nr < 8 {
				// Ход на одну клетку вперёд
				to := sq(f, nr)
				if p.Board[to].Empty() {
					if nr == promoRank {
						moves = addPromos(from, to, Normal, moves)
					} else {
						moves = append(moves, Move{From: from, To: to, Flag: Normal})
					}

					// Двойной ход со стартовой горизонтали
					if r == startRank {
						to2 := sq(f, r+2*dir)
						if p.Board[to2].Empty() {
							moves = append(moves, Move{From: from, To: to2, Flag: DoublePawn})
						}
					}
				}

				// Взятия по диагонали и взятие на проходе
				for _, df := range []int{-1, 1} {
					nf := f + df
					if !onBoard(nf, nr) {
						continue
					}
					to := sq(nf, nr)
					target := p.Board[to]

					if !target.Empty() && target.Color != p.Side {
						if nr == promoRank {
							moves = addPromos(from, to, Normal, moves)
						} else {
							moves = append(moves, Move{From: from, To: to, Flag: Normal})
						}
					} else if p.EP == to {
						moves = append(moves, Move{From: from, To: to, Flag: EnPassant})
					}
				}
			}

		case Knight:
			for _, d := range knightOffsets {
				nf, nr := f+d[0], r+d[1]
				if !onBoard(nf, nr) {
					continue
				}
				to := sq(nf, nr)
				target := p.Board[to]
				if target.Empty() || target.Color != p.Side {
					moves = append(moves, Move{From: from, To: to, Flag: Normal})
				}
			}

		case Bishop, Rook, Queen:
			var dirs [][2]int
			switch pc.Type {
			case Bishop:
				dirs = bishopDirs
			case Rook:
				dirs = rookDirs
			case Queen:
				dirs = queenDirs
			}

			for _, d := range dirs {
				cf, cr := f+d[0], r+d[1]
				for onBoard(cf, cr) {
					to := sq(cf, cr)
					target := p.Board[to]
					if target.Empty() {
						moves = append(moves, Move{From: from, To: to, Flag: Normal})
					} else {
						if target.Color != p.Side {
							moves = append(moves, Move{From: from, To: to, Flag: Normal})
						}
						break
					}
					cf += d[0]
					cr += d[1]
				}
			}

		case King:
			for _, d := range kingOffsets {
				nf, nr := f+d[0], r+d[1]
				if !onBoard(nf, nr) {
					continue
				}
				to := sq(nf, nr)
				target := p.Board[to]
				if target.Empty() || target.Color != p.Side {
					moves = append(moves, Move{From: from, To: to, Flag: Normal})
				}
			}

			// Рокировки. Проверяем: права есть, поля между пусты,
			// король не под шахом и не проходит через битое поле.
			// Поле назначения проверит legalMoves.
			if pc.Color == White && from == 4 {
				if p.Castling&WK != 0 &&
					p.Board[5].Empty() && p.Board[6].Empty() &&
					!p.isAttacked(4, Black) && !p.isAttacked(5, Black) {
					moves = append(moves, Move{From: 4, To: 6, Flag: Castle})
				}
				if p.Castling&WQ != 0 &&
					p.Board[3].Empty() && p.Board[2].Empty() && p.Board[1].Empty() &&
					!p.isAttacked(4, Black) && !p.isAttacked(3, Black) {
					moves = append(moves, Move{From: 4, To: 2, Flag: Castle})
				}
			}

			if pc.Color == Black && from == 60 {
				if p.Castling&BK != 0 &&
					p.Board[61].Empty() && p.Board[62].Empty() &&
					!p.isAttacked(60, White) && !p.isAttacked(61, White) {
					moves = append(moves, Move{From: 60, To: 62, Flag: Castle})
				}
				if p.Castling&BQ != 0 &&
					p.Board[59].Empty() && p.Board[58].Empty() && p.Board[57].Empty() &&
					!p.isAttacked(60, White) && !p.isAttacked(59, White) {
					moves = append(moves, Move{From: 60, To: 58, Flag: Castle})
				}
			}
		}
	}

	return moves
}

// legalMoves = pseudoMoves минус ходы, оставляющие своего короля под шахом.
func (p *Position) legalMoves() []Move {
	pseudo := p.pseudoMoves()
	res := make([]Move, 0, len(pseudo))
	side := p.Side
	opp := 1 - side

	for _, m := range pseudo {
		np := p.applyMove(m)
		kingSq := np.findKing(side)
		if kingSq >= 0 && !np.isAttacked(kingSq, opp) {
			res = append(res, m)
		}
	}
	return res
}

// perft — счётчик листьев дерева ходов на глубине depth.
// Проверка корректности генерации: startpos perft 1..5 = 20, 400, 8902, 197281, 4865609.
func perft(p Position, depth int) uint64 {
	if depth == 0 {
		return 1
	}
	var nodes uint64
	for _, m := range p.legalMoves() {
		nodes += perft(p.applyMove(m), depth-1)
	}
	return nodes
}

// parseSquare — "e2" → индекс клетки, -1 если не распарсили
func parseSquare(s string) int {
	if len(s) < 2 {
		return -1
	}
	f := int(s[0] - 'a')
	r := int(s[1] - '1')
	if !onBoard(f, r) {
		return -1
	}
	return sq(f, r)
}

// parseMove — "e2e4" / "e7e8q" → Move, ищем среди легальных
func parseMove(p *Position, s string) (Move, bool) {
	if len(s) < 4 {
		return Move{}, false
	}

	from := parseSquare(s[0:2])
	to := parseSquare(s[2:4])
	if from < 0 || to < 0 {
		return Move{}, false
	}

	promo := NoPiece
	if len(s) >= 5 {
		switch s[4] {
		case 'q':
			promo = Queen
		case 'r':
			promo = Rook
		case 'b':
			promo = Bishop
		case 'n':
			promo = Knight
		default:
			return Move{}, false
		}
	}

	for _, m := range p.legalMoves() {
		if m.From == from && m.To == to && m.Promo == promo {
			return m, true
		}
	}
	return Move{}, false
}
