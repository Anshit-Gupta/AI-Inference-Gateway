package cache

import (
	"bytes"
	
	"sync"
	"time"
)

type Cache struct{
	 cacheMap  map[[32]byte]Entry
	 mu sync.Mutex
	 ttl time.Duration
}

type Entry struct{
	response []byte
	expiresAt time.Time
}

func NewCache(ttl time.Duration)*Cache{
	 
      return &Cache{
		cacheMap:make(map[[32]byte]Entry),
		ttl: ttl,
	  }
}


func (c *Cache) Get(key [32]byte) ([]byte, bool){
	c.mu.Lock()
	defer c.mu.Unlock()
	 value,exists:=c.cacheMap[key]
	if exists==false{
		return bytes.Clone(value.response),false
	}

	if value.expiresAt.Before(time.Now()) || value.expiresAt.Equal(time.Now()) {
	 delete(c.cacheMap,key)
       return bytes.Clone(value.response),false
	}

	return bytes.Clone(value.response), true
}


func (c *Cache) Set(key [32]byte, response []byte){
	c.mu.Lock()
	defer c.mu.Unlock()
	var entry Entry
	entry.response=bytes.Clone(response)
	entry.expiresAt=time.Now().Add(c.ttl)
	c.cacheMap[key] = entry
}