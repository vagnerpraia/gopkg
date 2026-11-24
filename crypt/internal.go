package gpcrypt

import (
	"encoding/base64"
	"fmt"
	"hash"
	"reflect"
	"sort"
	"time"
)

func digest(input interface{}, hasher hash.Hash) (string, error) {

	if err := process(input, &hasher); err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(hasher.Sum(nil)), nil
}

func process(in interface{}, hasher *hash.Hash) error {

	if in == nil {
		_, err := fmt.Fprint(*hasher, "<nil>")
		return err
	}

	fieldValue := reflect.ValueOf(in)

	for fieldValue.IsValid() {
		switch fieldValue.Kind() {
		case reflect.Interface, reflect.Ptr:
			if fieldValue.IsNil() {
				_, err := fmt.Fprint(*hasher, "<nil>")
				return err
			}

			fieldValue = fieldValue.Elem()

		default:
			goto resolved
		}
	}

resolved:
	if !fieldValue.IsValid() {
		return nil
	}

	if fieldValue.CanInterface() {
		if t, ok := fieldValue.Interface().(time.Time); ok {
			return process(t.Format(time.RFC3339Nano), hasher)
		}
	}

	switch fieldValue.Kind() {
	case reflect.Map:
		keyHash := make([]string, len(fieldValue.MapKeys()))
		keyHashValue := make(map[string]reflect.Value)

		for i, key := range fieldValue.MapKeys() {
			kh, err := digest(key.Interface(), *hasher)
			if err != nil {
				return err
			}

			keyHash[i] = kh
			keyHashValue[kh] = fieldValue.MapIndex(key)
		}

		sort.Strings(keyHash)

		for _, kh := range keyHash {
			if _, err := fmt.Fprint(*hasher, kh); err != nil {
				return err
			}

			vh, err := digest(keyHashValue[kh].Interface(), *hasher)
			if err != nil {
				return err
			}

			if _, err := fmt.Fprint(*hasher, vh); err != nil {
				return err
			}
		}

	case reflect.Struct:
		for i := 0; i < fieldValue.NumField(); i++ {
			field := fieldValue.Type().Field(i)
			fv := fieldValue.Field(i)

			if field.Tag.Get("hash") == "ignore" {
				continue
			}

			if !fv.IsValid() {
				continue
			}

			if !fv.CanInterface() {
				return fmt.Errorf(
					"cannot hash unexported field %s of %s",
					field.Name,
					fieldValue.Type(),
				)
			}

			if err := process(fv.Interface(), hasher); err != nil {
				return err
			}
		}

	case reflect.Slice, reflect.Array:
		var hashesAr []string

		for it := 0; it < fieldValue.Len(); it++ {
			item := fieldValue.Index(it)

			if !item.CanInterface() {
				return fmt.Errorf(
					"cannot hash element %d of %s",
					it,
					fieldValue.Type(),
				)
			}

			itH, err := digest(item.Interface(), *hasher)
			if err != nil {
				return err
			}

			hashesAr = append(hashesAr, itH)
		}

		sort.Strings(hashesAr)

		for _, h := range hashesAr {
			if err := process(h, hasher); err != nil {
				return err
			}
		}

	default:
		if !fieldValue.CanInterface() {
			return fmt.Errorf("cannot hash value of type %s", fieldValue.Type())
		}

		if _, err := fmt.Fprint(*hasher, fieldValue.Interface()); err != nil {
			return err
		}
	}

	return nil
}
