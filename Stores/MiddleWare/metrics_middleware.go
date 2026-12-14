package middleware

import (
	"fmt"
	"sync"
	"time"
	inter "github.com/Ayaan00139/miniredis/Stores/Store"
)

type MetricsMiddleware struct{
	mu sync.Mutex

	inner 		inter.Methods
	getCalls 	int
	setCalls 	int
	deleteCalls int
	lenCalls 	int
	keyCalls 	int
	incrCalls 	int
	getmisses 	int

	totalGetLatency time.Duration
	totalSetLatency time.Duration
	
}

func NewMetricsMiddleware(inner inter.Methods) *MetricsMiddleware{
	return &MetricsMiddleware{inner:inner}
}

func (m *MetricsMiddleware) Set(key, value string, ttl ...time.Duration ) error{
	m.mu.Lock()
	defer m.mu.Unlock()
	start:=time.Now()
	m.setCalls++
	err:=m.inner.Set(key, value, ttl...)

	timeSince:=time.Since(start)
	m.totalSetLatency+=timeSince
	return err
}

func (m *MetricsMiddleware) Get(key string ) (string, error){
	m.mu.Lock()
	defer m.mu.Unlock()
	start:=time.Now()
	m.getCalls++
	val,err:=m.inner.Get(key)
	if err!=nil{
		m.getmisses++
	}
	timeSince:=time.Since(start)
	m.totalGetLatency+=timeSince
	return val,err
}

func (m *MetricsMiddleware) Delete(key string){
	m.mu.Lock()
	defer m.mu.Unlock()
	m.deleteCalls++
	m.inner.Delete(key)
}

func (m *MetricsMiddleware) Len()int{
	m.mu.Lock()
	defer m.mu.Unlock()
	got:=m.inner.Len()
	m.lenCalls++
	return got
}

func (m *MetricsMiddleware) Keys()[]string{
	m.mu.Lock()
	defer m.mu.Unlock()
	got:=m.inner.Keys()
	m.keyCalls++
	return got
}

func (m *MetricsMiddleware) Incr(key string) (int, error){
	m.mu.Lock()
	defer m.mu.Unlock()
	m.incrCalls++
	got, err:=m.inner.Incr(key)
	if err!=nil{
		return 0, err
	}
	return got, nil
}

func (m *MetricsMiddleware) Report(){
	fmt.Printf("GetCalls: %d, GetMisses: %d\nSetCalls: %d\nDeleteCalls:%d\nLenCalls:%d\nKeyCalls: %d\nIncrCalls:%d\n", m.getCalls, m.getmisses, m.setCalls, m.deleteCalls, m.lenCalls, m.keyCalls, m.incrCalls)
	if m.getCalls>0{
		avg:=m.totalGetLatency/time.Duration(m.getCalls)
		fmt.Printf("Average Get Latency: %v\n", avg)
	}
	if m.setCalls>0{
		avg:=m.totalSetLatency/time.Duration(m.setCalls)
		fmt.Printf("Average Set Latency: %v\n", avg)
	}
}
