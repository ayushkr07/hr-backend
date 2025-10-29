package utils

import "fmt"

func Isset(dataset interface{}, key string, defaultVal string) (string, bool) {
	defer PanicHandler(true, false, "Panic Error encountered in Isset Function")
	val := defaultVal
	exists := false
	switch x := dataset.(type) {
	case map[string]string:
		data := dataset.(map[string]string)
		value, Valueexists := data[key]
		if Valueexists {
			exists = true
			val = value
		}
	case map[string]interface{}:
		data := dataset.(map[string]interface{})
		value, Valueexists := data[key]
		if Valueexists {
			exists = true
			val = InterfaceToString(value)
		}
	default:
		fmt.Println("Unsupported interface type : ", x)
	}
	return val, exists
}
func Contains(array []string, str string) bool {
	defer PanicHandler(true, false, "Panic Error encountered in Contains Function")
	for _, val := range array {
		if val == str {
			return true
		}
	}
	return false
}
