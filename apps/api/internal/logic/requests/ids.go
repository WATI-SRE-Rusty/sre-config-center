package requests

import (
	"fmt"
	"time"
)

var now = time.Now

var newID = func(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}

func newRequestNo(t time.Time) string {
	return fmt.Sprintf("REQ-%d", t.UTC().Unix())
}
