package model

import "errors"

var ErrTodoNotFound = errors.New("todo not found")
var ErrEmailConflict = errors.New("email already use")
var ErrAuth = errors.New("email or password wrong")
