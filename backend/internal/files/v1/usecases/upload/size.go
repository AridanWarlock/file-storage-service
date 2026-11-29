package upload

import (
	"math"
	"strconv"
	"strings"
)

func formatSizeLimit(bytes int64) string {
	units := [...]string{"Б", "КиБ", "МиБ", "ГиБ", "ТиБ", "ПиБ", "ЭиБ"}
	value := float64(bytes)
	unit := 0
	for value >= 1024 && unit < len(units)-1 {
		value /= 1024
		unit++
	}
	number := strconv.FormatFloat(math.Floor(value*100)/100, 'f', 2, 64)
	number = strings.TrimRight(strings.TrimRight(number, "0"), ".")
	return strings.Replace(number, ".", ",", 1) + " " + units[unit]
}
