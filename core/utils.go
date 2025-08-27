package core

import (
	"log"
	"reflect"
	"database/sql"
)

func InArray(arrayType interface{}, item interface{}) bool {
	arr := reflect.ValueOf(arrayType)

	kind := arr.Kind()
	if kind != reflect.Array && kind != reflect.Slice {
		log.Println("Error: InArray: kind:", kind)
		panic("Invalid data-type")
	}

	for i := 0; i < arr.Len(); i++ {
		if arr.Index(i).Interface() == item {
			return true
		}
	}

	return false
}

func ArrayIndexOf(arrayType interface{}, item interface{}) int {
	arr := reflect.ValueOf(arrayType)

	kind := arr.Kind()
	if kind != reflect.Array && kind != reflect.Slice {
		log.Println("Error: InArray: kind:", kind)
		panic("Invalid data-type")
	}

	for i := 0; i < arr.Len(); i++ {
		if arr.Index(i).Interface() == item {
			return i
		}
	}

	return -1
}

func NewNullString(s string) sql.NullString {
    if len(s) == 0 {
        return sql.NullString{}
    }
    return sql.NullString{
         String: s,
         Valid: true,
    }
}
