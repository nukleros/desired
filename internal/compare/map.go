package compare

import (
	"reflect"

	"github.com/nukleros/desired/internal/convert"
)

// equalMap ensures any map type is equal.  keys that only exist in the actual map are not enforced,
// but a desired key that is missing from the actual map makes the maps unequal, unless its desired
// value is empty, because the api server drops empty values from the objects it stores.
func equalMap(desired, actual interface{}) (bool, error) {
	desiredMap, err := convert.ToMapInterfaceInterface(desired)
	if err != nil {
		return false, ErrConvertDesired
	}

	actualMap, err := convert.ToMapInterfaceInterface(actual)
	if err != nil {
		return false, ErrConvertActual
	}

	for desiredKey, desiredValue := range desiredMap {
		actualValue, found := actualMap[desiredKey]
		if !found {
			if isEmpty(desiredValue) {
				continue
			}

			return false, nil
		}

		equal, err := Compare(desiredValue, actualValue)
		if !equal || err != nil {
			return false, err
		}
	}

	return true, nil
}

// isEmpty returns whether a value is nil, a zero value or an empty map or list.
func isEmpty(value interface{}) bool {
	if isNil(value) {
		return true
	}

	reflected := reflect.ValueOf(value)

	switch reflected.Kind() {
	case reflect.Map, reflect.Slice, reflect.Array:
		return reflected.Len() == 0
	default:
		return reflected.IsZero()
	}
}
