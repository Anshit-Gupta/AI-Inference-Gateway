

package worker




func (r *Registry)GetAffinity(key [32]byte)(string ,bool){
    r.mu.RLock()
	defer r.mu.RUnlock()
	value,exists:=r.prefixMap[key]


	 return value,exists
}


func (r *Registry)SetAffinity(key [32]byte ,workerId string){
	r.mu.Lock()
	defer r.mu.Unlock()
     r.prefixMap[key]=workerId

}