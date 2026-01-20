package templtype

type TableCell struct {
	Value string
	Class string
	Width string
}

type TableHeader struct {
	Title   string
	Colspan int
	Width   string
}

type TableRow struct {
	Cells     []TableCell
	Evidences []TableRow
	Children  []TableRow
}

type TableFooter struct {
	Title   string
	Colspan int
	Class   string
}

type TableExport struct {
	DocumentTitle string

	Headers []TableHeader
	Rows    []TableRow
	Footers []TableFooter
}
