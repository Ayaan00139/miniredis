package store

import "errors"

var ErrKeyDoesNotExit=errors.New("key does not exist")
var ErrEmptyKey=errors.New("Key Is Mandatory")
var ErrMaxLimitReached=errors.New("Max Limit Reached")

type Storer interface{
	Get(key string) (string, error)
	Set(key,value string)error
	Keys() []string 
	Delete(key string)
	Len() int
	Rename(oldKey, newKey string)
	Pop(key string) (string, bool)
}