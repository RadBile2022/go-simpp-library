package convert

import (
	"fmt"
	"math/big"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/dev-digitalproject/go-simpp-library/pkg/utils"
	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/handling"
	"github.com/google/uuid"
)

func Param(r *http.Request, key string) string {
	return r.URL.Query().Get(key)
}

func GenerateOTP() int64 {
	// Create a new random number generator with a time-based seed
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Generate a 4-digit OTP
	otp := r.Int63n(9000) + 1000 // Generates a number between 1000 and 9999
	return otp
}

func IDUint(r *http.Request) uint {
	ID, err := strconv.ParseUint(r.PathValue("id"), 10, 32)
	if err != nil {
		return 0
	}
	return uint(ID)
}

func UUID(v string) (uuid.UUID, error) {
	value, err := uuid.Parse(v)
	if err != nil {
		return uuid.Nil, handling.NewHttpError400(err, "uuid is not valid", handling.ERR_BAD_REQUEST)
	}
	if value == uuid.Nil {
		return uuid.Nil, handling.NewHttpError404(nil, "tidak ditemukan")
	}
	return value, nil
}

func PathValueUUIDChi(r *http.Request, name string) (uuid.UUID, error) {
	uuid, err := uuid.Parse(r.PathValue(name))
	if err != nil {
		return uuid, handling.NewHttpError400(err, fmt.Sprintf("%s is not valid", name), handling.ERR_BAD_REQUEST)
	}
	return uuid, nil
}

func PathValueIDUintChi(r *http.Request) (uint, error) {
	ID, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, handling.NewHttpError400(err, "ID is not valid", handling.ERR_BAD_REQUEST)
	}
	return uint(ID), nil
}

func PathValueIDUUIDChi(r *http.Request) (uuid.UUID, error) {
	return PathValueUUIDChi(r, "id")
}

const base62 = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

func GenerateString(length int64) string {
	result := make([]byte, length)
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	for i := range result {
		result[i] = base62[r.Intn(len(base62))]
	}
	return string(result)
}

func GenerateFileName() string {
	dateNow := utils.DateFormat(time.Now(), "20060102150405")
	randomString := GenerateString(7)
	result := fmt.Sprintf("%s-%s", dateNow, randomString)
	return result
}

func GenerateFileNameWithSuffix(suffix string) string {
	filename := GenerateFileName()
	result := fmt.Sprintf("%s-%s", filename, suffix)
	return result
}

func GenerateFileNameWithExt(ext string) string {
	filename := GenerateFileName()
	result := fmt.Sprintf("%s.%s", filename, ext)
	return result
}

func FixFileName(filename string) string {
	filename = strings.ReplaceAll(filename, " ", "_")
	return filename
}

func TruncateFloat64(f float64, unit float64) float64 {
	bf := big.NewFloat(0).SetPrec(100).SetFloat64(f)
	bu := big.NewFloat(0).SetPrec(100).SetFloat64(unit)

	bf.Quo(bf, bu)

	// Truncate:
	i := big.NewInt(0)
	bf.Int(i)
	bf.SetInt(i)

	f, _ = bf.Mul(bf, bu).Float64()
	return f
}

func UintToStr(v uint) string {
	return strconv.FormatUint(uint64(v), 10)
}

func StrToUint(s string) uint {
	v, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0
	}
	return uint(v)
}

func StrToInt(s string) int {
	v, err := strconv.ParseInt(s, 10, 32)
	if err != nil {
		return 0
	}
	return int(v)
}

func StrToFloat64(s string) float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return v
}

func IntToStr(v int) string {
	return strconv.Itoa(v)
}

func Float64ToStr(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func PointerStr(v string) *string {
	return ToPointer(v)
}

func PointerBool(b bool) *bool {
	return ToPointer(b)
}

func BoolToStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func PointerTime(v time.Time) *time.Time {
	return ToPointer(v)
}

func ToPointer[T any](v T) *T {
	return &v
}

func FloatFixed2(v float64) float64 {
	str := fmt.Sprintf("%.2f", v)
	r, _ := strconv.ParseFloat(str, 64)
	return r
}

func FloatFixed3(v float64) float64 {
	str := fmt.Sprintf("%.3f", v)
	r, _ := strconv.ParseFloat(str, 64)
	return r
}

func FloatFixed5(v float64) float64 {
	str := fmt.Sprintf("%.5f", v)
	r, _ := strconv.ParseFloat(str, 64)
	return r
}
