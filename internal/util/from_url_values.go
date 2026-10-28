package util

import (
	"net/url"
	"strconv"
	"time"
)

func UrlToInt32(q url.Values, field string) (*int32, error) {
	valStr := q.Get(field)
	if valStr == "" {
		return nil, nil
	}

	val, err := strconv.Atoi(valStr)
	if err != nil {

		return nil, err
	}

	res := int32(val)
	return &res, err
}

func UrlToString(q url.Values, field string) *string {
	valStr := q.Get(field)
	if valStr == "" {
		return nil
	}

	return &valStr
}

func UrlToTimestamptz(q url.Values, field string) (*time.Time, error) {
	valStr := q.Get(field)
	if valStr == "" {
		return nil, nil
	}

	val, err := time.Parse(time.RFC3339Nano, valStr)
	if err != nil {
		return nil, err
	}

	return &val, nil
}
