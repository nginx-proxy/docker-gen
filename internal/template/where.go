package template

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/nginx-proxy/docker-gen/internal/context"
)

// Generalized where function
func generalizedWhere(funcName string, entries any, key string, test func(any) (bool, error)) (any, error) {
	entriesVal, err := getArrayValues(funcName, entries)

	if err != nil {
		return nil, err
	}

	selection := make([]any, 0)
	for i := 0; i < entriesVal.Len(); i++ {
		v := entriesVal.Index(i).Interface()

		value := deepGet(v, key)
		ok, err := test(value)
		if err != nil {
			return nil, err
		}
		if ok {
			selection = append(selection, v)
		}
	}

	return selection, nil
}

// selects entries based on key
func where(entries any, key string, cmp any) (any, error) {
	return generalizedWhere("where", entries, key, func(value any) (bool, error) {
		return reflect.DeepEqual(value, cmp), nil
	})
}

// select entries where a key is not equal to a value
func whereNot(entries any, key string, cmp any) (any, error) {
	return generalizedWhere("whereNot", entries, key, func(value any) (bool, error) {
		return !reflect.DeepEqual(value, cmp), nil
	})
}

// selects entries where a key exists
func whereExist(entries any, key string) (any, error) {
	return generalizedWhere("whereExist", entries, key, func(value any) (bool, error) {
		return value != nil, nil
	})
}

// selects entries where a key does not exist
func whereNotExist(entries any, key string) (any, error) {
	return generalizedWhere("whereNotExist", entries, key, func(value any) (bool, error) {
		return value == nil, nil
	})
}

// selects entries based on key.  Assumes key is delimited and breaks it apart before comparing
func whereAny(entries any, key, sep string, cmp []string) (any, error) {
	return generalizedWhere("whereAny", entries, key, func(value any) (bool, error) {
		if value == nil {
			return false, nil
		}
		str, ok := value.(string)
		if !ok {
			return false, fmt.Errorf("whereAny: value at key %q is %T, expected string", key, value)
		}
		items := strings.Split(str, sep)
		return len(intersect(cmp, items)) > 0, nil
	})
}

// selects entries based on key.  Assumes key is delimited and breaks it apart before comparing
func whereAll(entries any, key, sep string, cmp []string) (any, error) {
	required := make(map[string]bool, len(cmp))
	for _, v := range cmp {
		required[v] = true
	}
	return generalizedWhere("whereAll", entries, key, func(value any) (bool, error) {
		if value == nil {
			return false, nil
		}
		str, ok := value.(string)
		if !ok {
			return false, fmt.Errorf("whereAll: value at key %q is %T, expected string", key, value)
		}
		items := strings.Split(str, sep)
		return len(intersect(cmp, items)) == len(required), nil
	})
}

// generalized whereLabel function
func generalizedWhereLabel(containers context.Context, label string, test func(string, bool) bool) (context.Context, error) {
	selection := make([]*context.RuntimeContainer, 0)

	for i := range containers {
		container := containers[i]

		value, ok := container.Labels[label]
		if test(value, ok) {
			selection = append(selection, container)
		}
	}

	return selection, nil
}

// selects containers that have a particular label
func whereLabelExists(containers context.Context, label string) (context.Context, error) {
	return generalizedWhereLabel(containers, label, func(_ string, ok bool) bool {
		return ok
	})
}

// selects containers that have don't have a particular label
func whereLabelDoesNotExist(containers context.Context, label string) (context.Context, error) {
	return generalizedWhereLabel(containers, label, func(_ string, ok bool) bool {
		return !ok
	})
}

// selects containers with a particular label whose value matches a regular expression
func whereLabelValueMatches(containers context.Context, label, pattern string) (context.Context, error) {
	rx, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}

	return generalizedWhereLabel(containers, label, func(value string, ok bool) bool {
		return ok && rx.MatchString(value)
	})
}
