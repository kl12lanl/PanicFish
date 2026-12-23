ckage main

// Цвет стороны
type Color int

const (
	White Color = iota
	Black
)

// Тип фигуры
type PieceType int

const (
	NoPiece PieceType = iota
	Pawn
	Knight
	Bishop
	Rook
	Queen
	King
)

// Фигура = цвет + тип
type Piece struct {
	Color Color
	Type  PieceType
}

// Empty — пустая ли клетка (тип NoPiece)
func (p Piece) Empty() bool { return p.Type == NoPiece }

// Вид хода: обычный, двойной ход пешки, взятие на проходе, рокировка
type MoveFlag int

const (
	Normal MoveFlag = iota
	DoublePawn
	EnPassant
	Castle
)

// Ход. Promo = NoPiece для не-превращений.
type Move struct {
	From  int
	To    int
	Promo PieceType
	Flag  MoveFlag
}

// Позиция. Доска — обычный массив 64 клетки (mailbox, без битбордов).
type Position struct {
	Board    [64]Piece
	Side     Color
	Castling uint8 // битовая маска прав рокировки
	EP       int   // поле для взятия на проходе, -1 если нет
	Halfmove int   // счётчик полуходов без взятий/ходов пешкой
	Fullmove int   // номер полного хода
}

// Биты прав рокировки
const (
	WK uint8 = 1 << iota // белые могут O-O
	WQ                   // белые могут O-O-O
	BK                   // чёрные могут O-O
	BQ                   // чёрные могут O-O-O
)

// file — файл клетки (0..7 = a..h)
func file(sq int) int { return sq % 8 }

// rank — горизонталь клетки (0..7 = 1..8)
func rank(sq int) int { return sq / 8 }

// sq — индекс клетки по файлу и горизонтали
func sq(f, r int) int { return r*8 + f }

// onBoard — лежит ли (f, r) на доске
func onBoard(f, r int) bool {
	return f >= 0 && f < 8 && r >= 0 && r < 8
}

// Initial — начальная расстановка
func Initial() Position {
	var p Position
	p.EP = -1
	p.Fullmove = 1
	p.Castling = WK | WQ | BK | BQ

	back := []PieceType{Rook, Knight, Bishop, Queen, King, Bishop, Knight, Rook}

	for f := 0; f < 8; f++ {
		p.Board[sq(f, 0)] = Piece{White, back[f]}
		p.Board[sq(f, 1)] = Piece{White, Pawn}
		p.Board[sq(f, 6)] = Piece{Black, Pawn}
		p.Board[sq(f, 7)] = Piece{Black, back[f]}
	}
	return p
}

// findKing — индекс поля с королём данного цвета, -1 если не найден
func (p *Position) findKing(c Color) int {
	for i := 0; i < 64; i++ {
		pc := p.Board[i]
		if pc.Color == c && pc.Type == King {
			return i
		}
	}
	return -1
}

// clearCastleForSquare — снять право рокировки, если тронуто/взято
// угловое поле: a1 (0) → WQ, h1 (7) → WK, a8 (56) → BQ, h8 (63) → BK
func clearCastleForSquare(p *Position, s int) {
	switch s {
	case 0:
		p.Castling &^= WQ
	case 7:
		p.Castling &^= WK
	case 56:
		p.Castling &^= BQ
	case 63:
		p.Castling &^= BK
	}
}

// applyMove возвращает НОВУЮ позицию (копия по значению).
// Так безопаснее: не нужно откатывать ход вручную при переборе.
func (p *Position) applyMove(m Move) Position {
	np := *p
	pc := np.Board[m.From]

	// Взятие на проходе: снимаем пешку не на m.To, а на соседнем поле
	capSq := m.To
	var capPiece Piece

	if m.Flag == EnPassant {
		if pc.Color == White {
			capSq = m.To - 8
		} else {
			capSq = m.To + 8
		}
		capPiece = np.Board[capSq]
		np.Board[capSq] = Piece{}
	} else {
		capPiece = np.Board[m.To]
	}

	// Ставим фигуру на новое поле
	np.Board[m.From] = Piece{}
	np.Board[m.To] = pc

	// Превращение пешки
	if m.Promo != NoPiece {
		np.Board[m.To].Type = m.Promo
	}

	// Рокировка: переставляем ладью
	if m.Flag == Castle {
		if pc.Color == White {
			if m.To == 6 { // O-O: король 4→6, ладья 7→5
				np.Board[7] = Piece{}
				np.Board[5] = Piece{White, Rook}
			} else if m.To == 2 { // O-O-O: король 4→2, ладья 0→3
				np.Board[0] = Piece{}
				np.Board[3] = Piece{White, Rook}
			}
		} else {
			if m.To == 62 { // O-O: король 60→62, ладья 63→61
				np.Board[63] = Piece{}
				np.Board[61] = Piece{Black, Rook}
			} else if m.To == 58 { // O-O-O: король 60→58, ладья 56→59
				np.Board[56] = Piece{}
				np.Board[59] = Piece{Black, Rook}
			}
		}
	}

	// Сброс прав рокировки, если тронут король
	if pc.Type == King {
		if pc.Color == White {
			np.Castling &^= WK | WQ
		} else {
			np.Castling &^= BK | BQ
		}
	}

	// Сброс прав, если тронута ладья с угла
	if pc.Type == Rook {
		clearCastleForSquare(&np, m.From)
	}

	// Сброс прав, если ладья взята
	if !capPiece.Empty() && capPiece.Type == Rook {
		clearCastleForSquare(&np, capSq)
	}

	// Поле для взятия на проходе
	if m.Flag == DoublePawn {
		np.EP = (m.From + m.To) / 2
	} else {
		np.EP = -1
	}

	// Счётчики
	if pc.Type == Pawn || !capPiece.Empty() {
		np.Halfmove = 0
	} else {
		np.Halfmove++
	}
	if p.Side == Black {
		np.Fullmove++
	}

	// Смена стороны
	np.Side = 1 - p.Side
	return np
}
