package main

import "errors"

// errDegradedRefresh signals a successfully published but incomplete source or
// EPG refresh. Callers must not report it as fully successful.
var errDegradedRefresh = errors.New("published verified channels with incomplete upstream coverage")
