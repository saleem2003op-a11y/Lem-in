package parser

func Parse(file string) {
	lines := checkFile(file)
	parseFile(lines)
}
