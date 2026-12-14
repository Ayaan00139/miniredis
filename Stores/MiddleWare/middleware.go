package middleware

import (
	"log"
	"os"
	"time"
		inter "github.com/Ayaan00139/miniredis/Stores/Store"
)

type Logger struct{
	inner inter.Methods
	logger *log.Logger
}

func LoggingMiddleware(inner inter.Methods) *Logger{
	return &Logger{
		inner: inner, 
		logger: log.New(os.Stdout, "[log]", log.Ltime|log.Lmicroseconds),
	}
}

func (l *Logger) Set(key, value string, ttl ...time.Duration ) error{
	// l.logger.Printf("Set Value: w%v For Key: %v", value, key)
	return l.inner.Set(key, value, ttl...)
}

func (l *Logger) Get(key string ) (string, error){
	// l.logger.Printf("Get Value For Key: %v", key)
	val, err:=l.inner.Get(key)
	if err!=nil{
		l.logger.Printf("GET %v failed, error: %v", key, err)
	}else{
		l.logger.Printf("Get %v successful, value: %v",key, val )
	}
	return val, err
}

func (l *Logger) Delete(key string){
	// l.logger.Printf("Delete Key: %v", key)
	l.inner.Delete(key)
}
func (l *Logger) Len()int{
	got:=l.inner.Len()
	// l.logger.Printf("Len : %v", got)
	return got
}
func (l *Logger) Keys()[]string{
	got:=l.inner.Keys()
	// l.logger.Printf("Keys : %v", got)
	return got
}
func (l *Logger) Incr(key string) (int, error){
	got, err:=l.inner.Incr(key)
	if err!=nil{
		return 0, err
	}
	// l.logger.Printf("INCR : %v to:%d", key, got)
	return got, nil
}