package utils

import "reflect"

func InArrayCheck(val interface{}, array interface{}) (exists bool) {
	exists = false

	switch reflect.TypeOf(array).Kind() {
	case reflect.Slice:
		s := reflect.ValueOf(array)

		for i := 0; i < s.Len(); i++ {
			if reflect.DeepEqual(val, s.Index(i).Interface()) == true {
				exists = true
				return
			}
		}
	}

	return
}

func RemoveDuplicate[T string | int | int64](sliceList []T) []T {
	allKeys := make(map[T]bool)
	var list []T
	for _, item := range sliceList {
		if _, value := allKeys[item]; !value {
			allKeys[item] = true
			list = append(list, item)
		}
	}
	return list
}

func RemoveBlankItemInArrayString(arrStr []string) []string {
	list := make([]string, 0)
	for _, item := range arrStr {
		if item != "" {
			list = append(list, item)
		}
	}
	return list
}
