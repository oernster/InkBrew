package paint

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkbrew/internal/application"
)

// The sizes in a list of moments.
const (
	rowDatePx, rowSortPx, rowNamePx = 36, 34, 38
	rowLeast                        = 34
	rowChevron                      = 44
	rowAir                          = 22 // between two things on one line
	rowWide                         = 1100
	rowDates                        = 320 // what the dates take of a wide row
)

// momentRow writes a moment in a list from x and y on, so wide. It answers how high it is; draws says whether
// it writes it.
func (s *sheet) momentRow(r application.HistoryRow, x, y, w int, draws bool) int {
	switch {
	case r.Date == "":
		return s.placedRow(r, x, y, w, draws)
	case r.Who != "" && w >= rowWide:
		return s.wideNamedRow(r, x, y, w, draws)
	case r.Who != "":
		return s.namedRow(r, x, y, w, draws)
	case w >= rowWide:
		return s.wideRow(r, x, y, w, draws)
	}
	return s.narrowRow(r, x, y, w, draws)
}

// onwardAt is how high in its row the mark stands that says a moment opens: at the names where there are any,
// which leaves the title the whole width.
func onwardAt(r application.HistoryRow, cell image.Rectangle) int {
	if r.Who != "" && cell.Dx() < rowWide {
		return cell.Max.Y - whoStep*2/3
	}
	return cell.Min.Y + cell.Dy()/2
}

// placedRow is a legend: it has its place under its name in the stead of a date.
func (s *sheet) placedRow(r application.HistoryRow, x, y, w int, draws bool) int {
	const step, most = 44, 2
	name, px := s.InLines(r.Label, w-rowChevron, rowNamePx, rowLeast, most)
	place := s.Broken(r.Place, w-rowChevron, rowSortPx, canvas.Sans)
	if draws {
		for i, l := range name {
			s.Label(l, image.Pt(x, y+(i+1)*step), w-rowChevron, px, canvas.SansBold, canvas.Start)
		}
		for i, l := range place {
			s.Label(l, image.Pt(x, y+(len(name)+i+1)*step), w-rowChevron, rowSortPx, canvas.Sans, canvas.Start)
		}
	}
	return (len(name)+len(place))*step + rowAir
}

// wideRow has the date beside the title and the sort at the end.
func (s *sheet) wideRow(r application.HistoryRow, x, y, w int, draws bool) int {
	const step, most = 44, 2
	sorts := s.WidthOf(r.Sort, rowSortPx, canvas.SerifItalic) + rowAir
	room := w - rowDates - sorts - rowChevron
	name, px := s.InLines(r.Label, room, rowNamePx, rowLeast, most)
	high := max(1, len(name))*step + rowAir + rowAir/2
	if draws {
		mid := y + high/2
		s.InTwo(r.Date, image.Pt(x, mid), rowDates-rowAir, rowDatePx, canvas.Sans, canvas.Start)
		for i, l := range name {
			s.Label(l, image.Pt(x+rowDates, mid+screens.LabelDrop(px)+(i+i+1-len(name))*step/2), room, px, canvas.SansBold, canvas.Start)
		}
		s.Shrunk(r.Sort, image.Pt(x+w-rowChevron, mid+screens.LabelDrop(rowSortPx)), sorts-rowAir, canvas.SerifItalic, canvas.End, rowSortPx, atlas.LeastPx)
	}
	return high
}

// narrowRow has the date and the sort over the title; the sort stands under it where they have no room for both.
func (s *sheet) narrowRow(r application.HistoryRow, x, y, w int, draws bool) int {
	const step, air, few, most, narrow = 42, 14, 2, 3, 600
	room, lines := w-rowChevron, few
	if w < narrow {
		lines = most
	}
	name, px := s.InLines(r.Label, room, rowNamePx, rowLeast, lines)
	high, base := (len(name)+1)*step+air, y+step
	under := r.Sort != "" && s.WidthOf(r.Date, atlas.AxisPx, canvas.Sans)+rowAir+s.WidthOf(r.Sort, atlas.LeastPx, canvas.SerifItalic) > room
	if under {
		high += step
	}
	if draws {
		end := s.Shrunk(r.Date, image.Pt(x, base), room, canvas.Sans, canvas.Start, rowDatePx, atlas.AxisPx)
		if under {
			s.Shrunk(r.Sort, image.Pt(x, base+(len(name)+1)*step), room, canvas.SerifItalic, canvas.Start, rowSortPx, atlas.LeastPx)
		} else {
			s.Shrunk(r.Sort, image.Pt(x+room, base), x+room-end-rowAir/2, canvas.SerifItalic, canvas.End, rowSortPx, atlas.LeastPx)
		}
		for i, l := range name {
			s.Label(l, image.Pt(x, base+(i+1)*step), room, px, canvas.SansBold, canvas.Start)
		}
	}
	return high
}

// The rows that name who had a part in a moment.
const (
	whoStep, whoAir = 38, 10
	whoPx, whoLeast = 34, 30
	whoTitle        = 30 // the least size of the title over them
)

// namedRow has the date and the sort, the title, then the names.
func (s *sheet) namedRow(r application.HistoryRow, x, y, w int, draws bool) int {
	const rest = 2 // the other lines
	name, px := s.InLines(r.Label, w, rowNamePx, whoTitle, 1)
	if draws {
		end := s.Shrunk(r.Date, image.Pt(x, y+whoStep), w, canvas.Sans, canvas.Start, whoPx, whoLeast)
		s.Shrunk(r.Sort, image.Pt(x+w, y+whoStep), x+w-end-rowAir, canvas.SerifItalic, canvas.End, whoPx, whoLeast)
		for i, l := range name {
			s.Label(l, image.Pt(x, y+(i+2)*whoStep), w, px, canvas.SansBold, canvas.Start)
		}
		s.Shrunk(r.Who, image.Pt(x, y+(len(name)+rest)*whoStep), w-rowChevron, canvas.Sans, canvas.Start, whoPx, whoLeast)
	}
	return (len(name)+rest)*whoStep + whoAir*2
}

// wideNamedRow has the sort under the date and the names under the title.
func (s *sheet) wideNamedRow(r application.HistoryRow, x, y, w int, draws bool) int {
	const most = 2
	room := w - rowDates - rowChevron
	name, px := s.InLines(r.Label, room, rowNamePx, whoTitle, most)
	if draws {
		s.Shrunk(r.Date, image.Pt(x, y+whoStep), rowDates-rowAir, canvas.Sans, canvas.Start, rowDatePx, whoLeast)
		s.Shrunk(r.Sort, image.Pt(x, y+2*whoStep), rowDates-rowAir, canvas.SerifItalic, canvas.Start, whoPx, whoLeast)
		for i, l := range name {
			s.Label(l, image.Pt(x+rowDates, y+(i+1)*whoStep), room, px, canvas.SansBold, canvas.Start)
		}
		s.Shrunk(r.Who, image.Pt(x+rowDates, y+(len(name)+1)*whoStep), room, canvas.Sans, canvas.Start, whoPx, whoLeast)
	}
	return (len(name)+1)*whoStep + whoAir + whoAir/2
}
