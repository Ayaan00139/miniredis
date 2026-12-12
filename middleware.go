package main

import (
	"log"
	"os"
	store "github.com/Ayaan00139/miniredis/Stores"
)

type Logger struct{
	inner store.Storer
	logger *log.Logger
}

func LoggingMiddleware(inner store.Storer) *Logger{
	return &Logger{
		inner: inner, 
		logger: log.New(os.Stdout, "[log]", log.Ltime|log.Lmicroseconds),
	}
}

func (l *Logger) Set(key, value string ) error{
	l.logger.Printf("Set Value For Key: %v", key)
	return l.inner.Set(key, value)
}

func (l *Logger) Get(key string ) (string, error){
	l.logger.Printf("Get Value For Key: %v", key)
	val, err:=l.inner.Get(key)
	if err!=nil{
		l.logger.Printf("GET %v failed, error: %v", key, err)
	}else{
		l.logger.Printf("Get %v successful, value: %v",key, val )
	}
	return val, nil
}

func (l *Logger) Delete(key string){
	l.logger.Printf("Delete Key: %v", key)
	l.inner.Delete(key)
}
func (l *Logger) Len()int{
	got:=l.inner.Len()
	l.logger.Printf("Len : %v", got)
	return got
}
func (l *Logger) Keys()[]string{
	got:=l.inner.Keys()
	l.logger.Printf("Keys : %v", got)
	return got
}