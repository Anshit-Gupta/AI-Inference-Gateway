package cache

import (
	"bytes"
	"sync"
	"time"
)

type Cache struct{
	 cacheMap  map[[32]byte]Entry
	 mu sync.RWMutex
}

type Entry struct{
	response []byte
	expiresAt time.Time
}

func NewCache()*Cache{
	 
      return &Cache{
		cacheMap:make(map[[32]byte][]byte),
	  }
}


func (c *Cache) Get(key [32]byte) ([]byte, bool){
	c.mu.RLock()
	defer c.mu.RUnlock()
	 value,exists:=c.cacheMap[key]
	if exists==false{
		return nil,false
	}

	return bytes.Clone(value), true
}


func (c *Cache) Set(key [32]byte, response []byte){
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cacheMap[key] = bytes.Clone(response)
}