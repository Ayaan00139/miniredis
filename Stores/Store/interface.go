package store

import (
	"errors"
	"time"
)

var ErrKeyDoesNotExit=errors.New("key does not exist")
var ErrEmptyKey=errors.New("Key Is Mandatory")
var ErrMaxLimitReached=errors.New("Max Limit Reached")

type Methods interface{
	Get(key string) (string, error)
	Set(key,value string, ttl ...time.Duration)error
	Keys() []string 
	Delete(key string)
	Len() int
	Incr(key string) (int, error)
}