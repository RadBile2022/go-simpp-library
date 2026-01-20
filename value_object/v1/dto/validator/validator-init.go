package validator

import (
	"fmt"
	"log/slog"
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/handling"
	"github.com/google/uuid"
)

// validateRecursive is a recursive function to validate struct
func validateRecursive(valElem reflect.Value, s reflect.Value, path string, cond map[string]string) error {
	// validate if valElem is pointer
	//
	if valElem.Kind() == reflect.Ptr {
		if valElem.IsNil() {
			return nil
		}

		// valElem is value in struct, ex. {BBQ Set submit BBQsf [0xc0000be000 0xc0000be060]}
		//
		valElem = valElem.Elem()
	}

	// typ is the type of valElem with package, ex. main.User
	// usually condition is struct
	//
	typ := valElem.Type()

	// Iterate over the fields of a struct
	//
	for i := range valElem.NumField() {
		// structField is a representation of a struct field., ex. {Name string 0 [0] false json:"name" validate:"required_if:status=submit"}
		//
		// validateTag validate tag in value, ex. required_if:Status=submit;gte=1;max=10;
		// currentPath current path in value, ex. name, list_meats[0].name,
		//
		// fieldValue value in value, ex. BBQ Set

		structField := typ.Field(i)

		jsonTag := structField.Tag.Get("json")
		if jsonTag != "" {
			// remove omitempty and other modifiers if present
			if commaIndex := strings.Index(jsonTag, ","); commaIndex != -1 {
				jsonTag = jsonTag[:commaIndex]
			}
		}

		validateTag := structField.Tag.Get("validate")
		fieldValue := valElem.Field(i)

		// check if validateTag is nil
		//
		// fixme : this is must activate if production, because this is warning of security standard implementation
		if validateTag == "" {
			structName := typ.Name()
			pkgPath := typ.PkgPath()
			fieldName := structField.Name

			if !structField.IsExported() || structField.Type.PkgPath() == "time" {
				continue
			}

			logValidate := fmt.Sprintf("Missing validation tag on field '%s.%s' in struct '%s' (package: %s)",
				structName, fieldName, structName, pkgPath)
			slog.Warn(logValidate)
		}

		// tracing the path of the field
		//
		currentPath := path
		if jsonTag != "" {
			if currentPath == "" {
				currentPath = jsonTag // the root struct, ex. name
			} else {
				currentPath += "." + jsonTag // ex. list_meats[1].type.woy.mai[0].name
			}
		}

		if fieldValue.Kind() == reflect.Struct {
			if err := validateRecursive(fieldValue, valElem, currentPath, cond); err != nil {
				return err
			}
		}
		if fieldValue.Kind() == reflect.Ptr {
			if fieldValue.IsNil() {
				// Handle nil pointer kalau perlu validasi "required"
				if err := extractValidateTag(validateTag, structField, valElem, fieldValue, currentPath, cond); err != nil {
					return err
				}
			} else {
				elem := fieldValue.Elem()
				elemKind := elem.Kind()

				switch elemKind {
				case reflect.Struct, reflect.Slice, reflect.Array:
					// Pointer ke struct/slice → recursive
					if err := validateRecursive(elem, valElem, currentPath, cond); err != nil {
						return err
					}
				default:
					// Pointer ke basic type → langsung validate tag
					if err := extractValidateTag(validateTag, structField, valElem, fieldValue, currentPath, cond); err != nil {
						return err
					}
				}
			}
		}
		if fieldValue.Kind() == reflect.Slice {
			for j := range fieldValue.Len() {
				elem := fieldValue.Index(j)
				kind := elem.Kind()
				if kind == reflect.Struct || kind == reflect.Interface || kind == reflect.Ptr {
					if err := validateRecursive(elem, valElem, fmt.Sprintf("%s[%d]", currentPath, j), cond); err != nil {
						return err
					}
				} else {
					if err := extractValidateTag(validateTag, structField, valElem, fieldValue, currentPath, cond); err != nil {
						return err
					}
					continue
				}
			}
		}

		if err := extractValidateTag(validateTag, structField, valElem, fieldValue, currentPath, cond); err != nil {
			return err
		}
	}

	return nil
}

func extractValidateTag(tag string, s reflect.StructField, valElem, fieldValue reflect.Value, currentPath string, cond map[string]string) error {
	isOptional := strings.Contains(tag, "optional")
	rules := strings.Split(tag, ";") // extract validate tag

	for _, rule := range rules {
		if err := validate(rule, s, valElem, fieldValue, currentPath, cond, isOptional); err != nil {
			return err
		}
	}

	return nil
}

func validate(rule string, s reflect.StructField, valElem, fieldValue reflect.Value, currentPath string, cond map[string]string, opt bool) error {
	if rule == "required" && !isRequired(fieldValue) {
		return handling.NewHttpError400(nil, fmt.Sprintf("%s is required", currentPath), handling.ERR_VALIDATION_ERROR)
	}

	if rule == "master" {
		var val string

		switch fieldValue.Kind() {
		case reflect.Bool:
			if fieldValue.Bool() {
				val = "true"
			} else {
				val = "false"
			}
		default:
			val = valElem.FieldByName(s.Name).String()
		}

		cond[s.Name] = val
	}

	if rule == "required_submit" {
		expectedValue := strings.TrimPrefix(rule, "required_")
		const expectedFieldName = "Status" // Ensure that the "Status" field exists in the root struct
		fieldVal := valElem.FieldByName(expectedFieldName)
		actualValue := cond[expectedFieldName] // direct access to map

		if (fieldVal.IsValid() && fieldVal.String() == expectedValue || actualValue == expectedValue) && !isRequired(fieldValue) {
			return handling.NewHttpError400(nil,
				fmt.Sprintf(
					"%s is required while %s is %s",
					currentPath, expectedFieldName, expectedValue,
				),
				handling.ERR_VALIDATION_ERROR)
		}
	}

	if ruleContent, ok := strings.CutPrefix(rule, "required_if:"); ok { // ex. required_if:Status=submit
		if ruleContent != "" {
			parts := strings.Split(ruleContent, "=") // ex. [Status submit]
			if len(parts) == 2 {
				fieldName := parts[0]          // "Status"
				expectedValue := parts[1]      // "submit"
				actualValue := cond[fieldName] // direct access to map

				if expectedValue == actualValue && !isRequired(fieldValue) {
					return handling.NewHttpError400(nil,
						fmt.Sprintf("%s is required while %s is %s",
							currentPath, fieldName, actualValue),
						handling.ERR_VALIDATION_ERROR)
				}
			}
		}
	}

	if strings.HasPrefix(rule, "enum=") {
		if opt && !isRequired(fieldValue) {
			return nil
		}
		enumValues := extractEnumValue(rule)
		if !slices.Contains(enumValues, fieldValue.String()) {
			return handling.NewHttpError(nil, http.StatusBadRequest, fmt.Sprintf("%s Value must be one of the following: %s", currentPath, strings.Join(enumValues[:], ",")), handling.ERR_VALIDATION_ERROR)
		}
	}

	// Check for valid email
	if strings.HasPrefix(rule, "email") {
		if !isEmail(fieldValue.String()) {
			return handling.NewHttpError(nil, http.StatusBadRequest, fmt.Sprintf("%s format email tidak valid", currentPath), handling.ERR_VALIDATION_ERROR)
		}
	}

	if strings.HasPrefix(rule, "phone") {
		if !isPhone(fieldValue.String()) {
			return handling.NewHttpError(nil, http.StatusBadRequest, fmt.Sprintf("%s format tidak valid", currentPath), handling.ERR_VALIDATION_ERROR)
		}
	}

	if strings.HasPrefix(rule, "password") {
		password := fieldValue.String()
		level := PasswordStrengthMeter(password)
		if Terrible == level {
			return handling.NewHttpError(nil, http.StatusBadRequest, fmt.Sprintf("%s kurang kuat", currentPath), handling.ERR_VALIDATION_ERROR)
		}
	}

	if strings.HasPrefix(rule, "number") {
		if !isNumberString(fieldValue.String()) {
			return handling.NewHttpError400(nil, fmt.Sprintf("%s bukan angka", currentPath), handling.ERR_VALIDATION_ERROR)
		}
	}

	if rule == "uuid" {
		if opt && fieldValue.IsZero() {
			return nil
		}

		if opt && isNilUuid(fieldValue.String()) {
			return nil
		}

		if opt && isEmpty(fieldValue.String()) {
			return nil
		}

		if isFaultUuid(fieldValue) {
			return handling.NewHttpError400(nil, fmt.Sprintf("%s is required uuid", currentPath), handling.ERR_VALIDATION_ERROR)
		}
	}

	if rule == "uuid2" {
		if opt && isEmpty(fieldValue.String()) {
			return nil
		}

		if !isUUID2(fieldValue.String()) {
			return handling.NewHttpError400(nil, fmt.Sprintf("%s bukan uuid", currentPath), handling.ERR_VALIDATION_ERROR)
		}
	}

	if strings.HasPrefix(rule, "date") {
		if !isDate(fieldValue.String()) {
			return handling.NewHttpError400(nil, fmt.Sprintf("%s format tidak valid DD-MM-YYYY", currentPath), handling.ERR_VALIDATION_ERROR)
		}
	}

	if strings.HasPrefix(rule, "min=") {
		minValue := extractMinValue(rule)
		if len(fieldValue.String()) < minValue {
			return handling.NewHttpError400(nil, fmt.Sprintf("%s minimal is %d characters", currentPath, minValue), handling.ERR_VALIDATION_ERROR)
		}
	}

	if strings.HasPrefix(rule, "max=") {
		maxValue := extractMaxValue(rule)
		if len(fieldValue.String()) > maxValue {
			return handling.NewHttpError400(nil, fmt.Sprintf("%s maximal is %d characters", currentPath, maxValue), handling.ERR_VALIDATION_ERROR)
		}
	}

	return nil
}

// Helper function to check if a string is empty or contains only whitespace
// fixme : in NilUuid is debt, i think nil pointer if optional, do not nil uuid because generate 000-000-000
// fixme : i mean uuid is always required
func isNilUuid(s string) bool {
	return strings.TrimSpace(s) == "00000000-0000-0000-0000-000000000000"
}

func isEmpty(s string) bool {
	return strings.TrimSpace(s) == ""
}

func isDate(date string) bool {
	_, err := time.Parse("02-01-2006", date)
	return err == nil
}

func isNumberString(numberString string) bool {
	_, err := strconv.Atoi(numberString)
	return err == nil
}

func isPhone(phone string) bool {
	const phoneRegex = `\b[+()]?(?<country>1939|1876|1869|1868|1849|1784|1767|1758|1684|1671|1670|1664|1649|1473|1441|1345|1340|1284|1268|1264|1246|1242|998|996|995|994|993|992|977|976|975|974|973|972|971|970|968|967|966|965|964|963|962|961|960|886|880|856|855|853|852|850|692|691|690|689|688|687|686|685|683|682|681|680|679|678|677|676|675|674|673|672|670|598|597|596|595|594|593|592|591|590|509|508|507|506|505|504|503|502|501|500|423|421|420|389|387|386|385|382|381|380|379|378|377|376|375|374|373|372|371|370|359|358|357|356|355|354|353|352|351|350|299|298|297|291|290|269|268|267|266|265|264|263|262|261|260|258|257|256|255|254|253|252|251|250|249|248|246|245|244|243|242|241|240|239|238|237|236|235|234|233|232|231|230|229|228|227|226|225|224|223|222|221|220|218|216|213|212|211|98|95|94|93|92|91|90|86|84|82|81|66|65|64|63|62|61|60|58|57|56|55|54|53|52|51|49|48|47|46|45|44|43|41|40|39|36|34|33|32|31|30|27|20|7|1)[+()]?(?<number>[\d]{4,})\b`
	re := regexp.MustCompile(phoneRegex)
	return re.MatchString(phone)
}

// Helper function to validate email format
func isEmail(email string) bool {
	const emailRegex = `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	re := regexp.MustCompile(emailRegex)
	return re.MatchString(email)
}

func isFaultUuid(v reflect.Value) bool {
	if !v.IsValid() || v.IsZero() {
		return true
	}

	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return true
		}
		v = v.Elem()
	}

	if v.Type() != reflect.TypeOf(uuid.UUID{}) {
		return true
	}

	u, ok := v.Interface().(uuid.UUID)
	if !ok {
		return true
	}

	return u == uuid.Nil
}

// fixme : "pengguna_jasa_id": "749490c7-3fbd-4bce-b51d-10341214e7e0", biasanya di MustParse yang mana ketika nil
// fixme - dan bentuk bukan uuid, makan bakal panic hang
// isUUID2 uuid from dto string
func isUUID2(v string) bool {
	// UUID version 4 using format: 8-4-4-4-12 => total 36 chars
	if len(v) != 36 {
		return false
	}

	u, err := uuid.Parse(v)
	if err != nil {
		return false
	}
	if u == uuid.Nil {
		return false
	}

	return true
}

func isRequired(field reflect.Value) bool {
	switch field.Kind() {
	case reflect.String:
		if isEmpty(field.String()) {
			return false
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if field.Int() == 0 { // 0 dianggap kosong untuk integer
			return false
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if field.Uint() == 0 { // 0 dianggap kosong untuk integer
			return false
		}
	case reflect.Float32, reflect.Float64:
		if field.Float() == 0.0 { // 0.0 dianggap kosong untuk float
			return false
		}
	case reflect.Slice, reflect.Array:
		if field.Len() == 0 { // Panjang array/slice kosong
			return false
		}
	case reflect.Ptr:
		if field.IsNil() { // Pointer nil
			return false
		}
		return isRequired(field.Elem()) // Cek nilai yang ditunjuk pointer
	case reflect.Bool:
		// Nilai boolean false dianggap valid
		return true
	default:
		if !field.IsValid() || field.IsZero() { // Nilai default dianggap kosong
			return false
		}
	}
	return true
}

func extractMinValue(rule string) int {
	return extractValue(rule, "min=")
}

func extractMaxValue(rule string) int {
	return extractValue(rule, "max=")
}

func extractValue(rule, prefix string) int {
	valStr := strings.TrimPrefix(rule, prefix)
	val, err := strconv.Atoi(valStr)
	if err != nil {
		return 1
	}
	return val
}

func extractEnumValue(rule string) []string {
	return strings.Split(strings.TrimPrefix(rule, "enum="), "|")
}
