package main

import (
	"encoding/json"
	"fmt"
	"reflect"
)

type person struct {
	Name string
	Age  int
}

// func main() {
// 	fmt.Println("shortner")
// 	p := person{"neerat", 21}
// 	t := reflect.TypeOf(p)
// 	v := reflect.ValueOf(p)
// 	for i := 0; i < t.NumField(); i++ {
// 		reftype := t.Field(i)
// 		refval := v.Field(i)
// 		fmt.Println(reftype.Name, refval.Interface())

// 	}
// }

// // JSON (bytes/string)
// //    ↓ json.Unmarshal
// // map[string]interface{} / []interface{}
// //    ↓ reflect.ValueOf
// // Reflection traversal

func walk(v reflect.Value, indent string) {
	if !v.IsValid() {
		return
	}
	switch v.Kind() {
	case reflect.Map:
		fmt.Println(indent + "map")
		for _, key := range v.MapKeys() {
			fmt.Println(indent+"key:", key.Interface())
			walk(v.MapIndex(key), indent+" ")
		}
	case reflect.Slice:
		fmt.Println(indent, "slice")
		for i := 0; i < v.Len(); i++ {
			fmt.Println(indent+"index:", i)
			walk(v.Index(i), indent+" ")
		}
	default:
		fmt.Println(indent+"type:", v.Kind(), "value: ", v.Interface())
	}

}

func main() {
	jsondata := []byte(`
{
  "name": "Tolexo Online Pvt. Ltd",
  "age_in_years": 8.5,
  "origin": "Noida",
  "head_office": "Noida, Uttar Pradesh",
  "address": [
    {
      "street": "91 Springboard",
      "landmark": "Axis Bank",
      "city": "Noida",
      "pincode": 201301,
      "state": "Uttar Pradesh"
    }
  ],
  "sponsers": {
    "name": "One"
  },
  "revenue": "19.8 million$",
  "no_of_employee": 630,
  "str_text": ["one", "two"],
  "int_text": [1, 3, 4]
}
`)

	var input map[string]interface{}
	if err := json.Unmarshal(jsondata, &input); err != nil {
		panic(err)
	}

	walk(reflect.ValueOf(input), "")
}
