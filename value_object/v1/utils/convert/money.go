package convert

import (
	"strings"

	"github.com/paimanbandi/rupiah"
)

func ToRupiah(value float64) string {
	return strings.TrimSuffix(rupiah.FormatFloat64ToRp(value), ",00")
}
